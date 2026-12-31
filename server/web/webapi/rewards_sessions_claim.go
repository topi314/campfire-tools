package webapi

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/topi314/campfire-tools/internal/xrand"
	"github.com/topi314/campfire-tools/server/database"
	"github.com/topi314/campfire-tools/server/database/dbsqlc"
)

const (
	// deviceTagCookie keeps the tag of a device, which tells sessions who got codes already. The claim page keeps it
	// in local storage too, so it survives when one of them is cleared.
	deviceTagCookie   = "device_tag"
	deviceTagLength   = 24
	deviceTagLifetime = 400 * 24 * time.Hour
	maxClaimUsername  = 100
	maxFingerprint    = 2048
)

type claimRequest struct {
	// Tag is the device tag from local storage.
	Tag string `json:"tag"`
	// Fingerprint is a few traits of the browser that private windows keep, like the screen size and the time zone.
	Fingerprint string `json:"fingerprint"`
	Username    string `json:"username"`
	// Visit is the stamp the status of the link gave, see handoutSessionVisit.
	Visit string `json:"visit"`
}

type claimHandoutSessionReward struct {
	Name string `json:"name"`
	// CodesPerPerson is how many codes of the reward one person gets, 0 for the rewards of codes they got.
	CodesPerPerson int        `json:"codesPerPerson,omitempty"`
	Description    string     `json:"description"`
	ExpiresAt      *time.Time `json:"expiresAt"`
}

type claimHandoutSession struct {
	// AskName is whether to ask for a Trainername: no, optional or required.
	AskName  string                      `json:"askName"`
	Name     string                      `json:"name"`
	Status   handoutSessionStatus        `json:"status"`
	StartsAt time.Time                   `json:"startsAt"`
	EndsAt   time.Time                   `json:"endsAt"`
	Rewards  []claimHandoutSessionReward `json:"rewards"`
}

type claimCode struct {
	Code     string                    `json:"code"`
	StoreURL string                    `json:"storeUrl"`
	Reward   claimHandoutSessionReward `json:"reward"`
}

type claimView struct {
	Username  string      `json:"username"`
	CreatedAt time.Time   `json:"createdAt"`
	Codes     []claimCode `json:"codes"`
}

type claimResponse struct {
	HandoutSession claimHandoutSession `json:"session"`
	// LinkValid tells whether the link lets people claim codes, false when the QR code changed too long ago.
	LinkValid bool `json:"linkValid"`
	// Claim is what the person got already, null when they got nothing yet.
	Claim *claimView `json:"claim"`
	// Tag is the device tag to keep in local storage.
	Tag string `json:"tag"`
	// Visit is the stamp to send with the claim, see handoutSessionVisit.
	Visit string `json:"visit"`
	// KnownName is the Trainername the device gave last, in any session, so it isn't asked again. Empty when none.
	KnownName string `json:"knownName"`
}

// writeClaimError answers with an error of the claim page. key names its text in frontend/app/lang/redeem, so the page
// shows it in the language of the visitor; message is the English one for everything else.
func writeClaimError(w http.ResponseWriter, status int, key string, message string) {
	writeJSON(w, status, map[string]string{"error": message, "key": key})
}

func validDeviceTag(tag string) bool {
	if len(tag) != deviceTagLength {
		return false
	}
	for _, c := range tag {
		if (c < 'a' || c > 'z') && (c < '0' || c > '9') {
			return false
		}
	}
	return true
}

// deviceTags returns the tags the device sent, from the cookie first and then from local storage.
func deviceTags(r *http.Request, bodyTag string) []string {
	var tags []string
	for _, cookie := range r.CookiesNamed(deviceTagCookie) {
		if validDeviceTag(cookie.Value) {
			tags = append(tags, cookie.Value)
			break
		}
	}
	if validDeviceTag(bodyTag) && (len(tags) == 0 || tags[0] != bodyTag) {
		tags = append(tags, bodyTag)
	}
	return tags
}

func setDeviceTagCookie(w http.ResponseWriter, tag string) {
	http.SetCookie(w, &http.Cookie{
		Name:     deviceTagCookie,
		Value:    tag,
		Path:     "/",
		Expires:  time.Now().Add(deviceTagLifetime),
		SameSite: http.SameSiteLaxMode,
		HttpOnly: true,
	})
}

// clientIP is the address of the visitor. Behind proxies it is the entry of X-Forwarded-For that the first of them
// added, counted from the right, see ServerConfig.TrustedProxies; the entries left of it are the visitor's own and can be
// made up. IPv6 addresses are cut to their /64 network, which is one device or home and changes less often.
func clientIP(r *http.Request, trustedProxies int) string {
	raw := r.RemoteAddr
	if host, _, err := net.SplitHostPort(raw); err == nil {
		raw = host
	}
	if trustedProxies > 0 {
		var entries []string
		for _, header := range r.Header.Values("X-Forwarded-For") {
			for entry := range strings.SplitSeq(header, ",") {
				entries = append(entries, strings.TrimSpace(entry))
			}
		}
		if len(entries) >= trustedProxies {
			raw = entries[len(entries)-trustedProxies]
		}
	}
	addr, err := netip.ParseAddr(strings.TrimSpace(raw))
	if err != nil {
		return strings.TrimSpace(raw)
	}
	addr = addr.Unmap()
	if addr.Is6() {
		if prefix, err := addr.Prefix(64); err == nil {
			return prefix.String()
		}
	}
	return addr.String()
}

// claimFingerprint identifies a browser without its storage, for people who come back in a private window: the
// traits the claim page sent, the address and the headers of the browser.
func claimFingerprint(r *http.Request, trustedProxies int, traits string) string {
	if len(traits) > maxFingerprint {
		traits = traits[:maxFingerprint]
	}
	sum := sha256.Sum256([]byte(strings.Join([]string{
		traits,
		clientIP(r, trustedProxies),
		r.UserAgent(),
		r.Header.Get("Accept-Language"),
	}, "\n")))
	return hex.EncodeToString(sum[:])
}

// answerTag is the device tag to give back: the one the device sent, or a new one for a device without. A device without
// a tag that was found by its fingerprint, like a private window, gets none: it is found by its fingerprint again next
// time anyway.
func answerTag(sent []string, claim *dbsqlc.HandoutClaim) string {
	if len(sent) > 0 {
		return sent[0]
	}
	if claim != nil {
		return ""
	}
	return xrand.Code(deviceTagLength)
}

// handoutSessionVisitTTL is how long after opening the claim page its codes can be claimed.
const handoutSessionVisitTTL = 10 * time.Minute

// handoutSessionVisit is the stamp the claim page gets with the status of a link: when it was opened, signed with the
// secret of the session for the code of the link and the fingerprint of the device. Claims have to bring it, so they
// come from a device that opened the page of that link a moment ago, not from a script calling the API alone.
func handoutSessionVisit(g dbsqlc.HandoutSession, code string, fingerprint string, at time.Time) string {
	unix := strconv.FormatInt(at.Unix(), 10)
	mac := hmac.New(sha256.New, []byte(g.Secret))
	_, _ = fmt.Fprintf(mac, "visit:%s:%s:%s", code, fingerprint, unix)
	return unix + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil)[:12])
}

// validHandoutSessionVisit tells whether a stamp is one of handoutSessionVisit for the link and device, from the last
// handoutSessionVisitTTL.
func validHandoutSessionVisit(g dbsqlc.HandoutSession, code string, fingerprint string, visit string, now time.Time) bool {
	raw, _, ok := strings.Cut(visit, ".")
	if !ok {
		return false
	}
	unix, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return false
	}
	at := time.Unix(unix, 0)
	if at.After(now.Add(time.Minute)) || now.Sub(at) > handoutSessionVisitTTL {
		return false
	}
	return hmac.Equal([]byte(handoutSessionVisit(g, code, fingerprint, at)), []byte(visit))
}

// claimAddress is the network address of a visitor as claims keep it: hashed with the secret of the session, so it can
// be counted but not read.
func claimAddress(g dbsqlc.HandoutSession, ip string) string {
	sum := sha256.Sum256([]byte(g.Secret + "|" + ip))
	return hex.EncodeToString(sum[:16])
}

// loadClaimHandoutSession loads the session of a claim link, or answers 404.
func (h *handler) loadClaimHandoutSession(w http.ResponseWriter, r *http.Request) (*dbsqlc.HandoutSession, bool) {
	token, _ := splitHandoutSessionCode(r.PathValue("code"))
	g, err := h.DB.GetHandoutSessionByToken(r.Context(), token)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "This link doesn't work")
			return nil, false
		}
		writeServerError(w, r, "Failed to load the session", err)
		return nil, false
	}
	return &g, true
}

// getClaim answers POST /api/web/claim/{code}/status: the session and the codes the visitor got from it already.
// It is a POST because the fingerprint is too long and too private for a URL.
func (h *handler) getClaim(w http.ResponseWriter, r *http.Request) {
	g, ok := h.loadClaimHandoutSession(w, r)
	if !ok {
		return
	}
	_, signature := splitHandoutSessionCode(r.PathValue("code"))
	var body claimRequest
	if !decodeJSON(w, r, &body) {
		return
	}

	ctx := r.Context()
	tags := deviceTags(r, body.Tag)
	fingerprint := claimFingerprint(r, h.Cfg.Server.TrustedProxies, body.Fingerprint)
	claim, err := database.FindHandoutClaim(ctx, h.DB.Queries, g.ID, g.Recognize, tags, fingerprint)
	if err != nil {
		writeServerError(w, r, "Failed to load your codes", err)
		return
	}

	// Only the status of a link tells the name, for the page to fill in; a device without a tag has none to go by.
	knownName := ""
	if claim == nil && len(tags) > 0 && g.AskName != askNameNo {
		name, err := h.DB.GetLastHandoutClaimName(ctx, tags)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			writeServerError(w, r, "Failed to load your Trainername", err)
			return
		}
		knownName = name
	}
	h.writeClaim(w, r, *g, claim, signature, answerTag(tags, claim), handoutSessionVisit(*g, r.PathValue("code"), fingerprint, time.Now()), knownName, http.StatusOK)
}

// claimHandoutSession answers POST /api/web/claim/{code}: it hands out the codes to the visitor, or answers with the ones
// they got already.
func (h *handler) claimHandoutSession(w http.ResponseWriter, r *http.Request) {
	g, ok := h.loadClaimHandoutSession(w, r)
	if !ok {
		return
	}
	_, signature := splitHandoutSessionCode(r.PathValue("code"))
	var body claimRequest
	if !decodeJSON(w, r, &body) {
		return
	}

	username := strings.TrimSpace(body.Username)
	if g.AskName == askNameNo {
		username = ""
	}
	if utf8.RuneCountInString(username) > maxClaimUsername {
		writeClaimError(w, http.StatusBadRequest, "errNameTooLong", "Your Trainername is too long.")
		return
	}

	ctx := r.Context()
	now := time.Now()
	// The tags the device sent find its claim, or else its fingerprint does (see database.FindHandoutClaim). A new claim
	// gets the device's tag, or a new one for a device without.
	tags := deviceTags(r, body.Tag)
	newTag := xrand.Code(deviceTagLength)
	if len(tags) > 0 {
		newTag = tags[0]
	}
	fingerprint := claimFingerprint(r, h.Cfg.Server.TrustedProxies, body.Fingerprint)

	// People who got their codes already see them again, whatever the link or the time.
	existing, err := database.FindHandoutClaim(ctx, h.DB.Queries, g.ID, g.Recognize, tags, fingerprint)
	if err != nil {
		writeServerError(w, r, "Failed to load your codes", err)
		return
	}
	if existing != nil {
		h.writeClaim(w, r, *g, existing, signature, answerTag(tags, existing), "", "", http.StatusOK)
		return
	}

	// People who got codes already are let through above, so a name is only needed for new claims.
	if g.AskName == askNameRequired && username == "" {
		writeClaimError(w, http.StatusBadRequest, "errNameRequired", "Please enter your Trainername.")
		return
	}

	switch handoutSessionStatusAt(*g, now) {
	case handoutSessionUpcoming:
		writeClaimError(w, http.StatusConflict, "errNotStarted", "Not started yet.")
		return
	case handoutSessionEnded:
		writeClaimError(w, http.StatusGone, "errOver", "It's over.")
		return
	case handoutSessionPaused:
		writeClaimError(w, http.StatusConflict, "errPaused", "Paused. Try again in a moment.")
		return
	}
	if !handoutSessionLinkValid(*g, signature, now) {
		writeClaimError(w, http.StatusForbidden, "errExpired", "Link expired. Scan the QR code again.")
		return
	}

	rewards, err := h.DB.GetHandoutSessionRewards(ctx, g.ID)
	if err != nil {
		writeServerError(w, r, "Failed to load the rewards", err)
		return
	}
	handout := make([]database.HandoutReward, 0, len(rewards))
	for _, reward := range rewards {
		if reward.Claimable && (reward.ExpiresAt == nil || now.Before(*reward.ExpiresAt)) {
			handout = append(handout, database.HandoutReward{RewardID: reward.ID, PerPerson: reward.CodesPerPerson})
		}
	}

	// Only new claims count; the limit is per address, as that is what a script can't change at will.
	// A claim comes from the page that showed the link: it brings the stamp the status of the same link and device gave.
	if !validHandoutSessionVisit(*g, r.PathValue("code"), fingerprint, body.Visit, now) {
		writeClaimError(w, http.StatusForbidden, "errExpired", "Link expired. Scan the QR code again.")
		return
	}

	ip := clientIP(r, h.Cfg.Server.TrustedProxies)
	if !h.claims.allow(g.ID, ip, now) {
		writeClaimError(w, http.StatusTooManyRequests, "wrong", "Too many claims at once. Please try again in a moment.")
		return
	}

	claim, created, err := h.DB.ClaimHandoutSession(ctx, g.ID, handout, g.Recognize, tags, newTag, fingerprint, claimAddress(*g, ip), g.MaxPerAddress, username)
	if err != nil {
		if errors.Is(err, database.ErrAddressLimit) {
			writeClaimError(w, http.StatusTooManyRequests, "errNetworkLimit", "Too many codes were claimed on this network.")
			return
		}
		if errors.Is(err, database.ErrNoCodesLeft) {
			writeClaimError(w, http.StatusGone, "errNoCodes", "Sorry, all codes are gone.")
			return
		}
		writeServerError(w, r, "Failed to hand out your codes", err)
		return
	}

	// A claim made just now by another request of the same person, like a double tap, is theirs already: the device
	// gets the tag that finds it again, not the new one, which no claim has.
	status, tag := http.StatusOK, answerTag(tags, &claim)
	if created {
		status, tag = http.StatusCreated, newTag
	}
	h.writeClaim(w, r, *g, &claim, signature, tag, "", "", status)
}

// writeClaim answers with the session and the claim of the visitor, and keeps their device tag in the cookie. signature
// is the one of the link they opened.
func (h *handler) writeClaim(w http.ResponseWriter, r *http.Request, g dbsqlc.HandoutSession, claim *dbsqlc.HandoutClaim, signature string, tag string, visit string, knownName string, status int) {
	ctx := r.Context()
	now := time.Now()

	rewardRows, err := h.DB.GetHandoutSessionRewards(ctx, g.ID)
	if err != nil {
		writeServerError(w, r, "Failed to load the rewards", err)
		return
	}
	rewards := make([]claimHandoutSessionReward, 0, len(rewardRows))
	for _, reward := range rewardRows {
		if !reward.Claimable || (reward.ExpiresAt != nil && !now.Before(*reward.ExpiresAt)) {
			continue
		}
		rewards = append(rewards, claimHandoutSessionReward{
			Name:           reward.Name,
			CodesPerPerson: reward.CodesPerPerson,
			Description:    reward.Description,
			ExpiresAt:      reward.ExpiresAt,
		})
	}

	res := claimResponse{
		HandoutSession: claimHandoutSession{
			AskName:  g.AskName,
			Name:     g.Name,
			Status:   handoutSessionStatusAt(g, now),
			StartsAt: g.StartsAt,
			EndsAt:   g.EndsAt,
			Rewards:  rewards,
		},
		LinkValid: handoutSessionLinkValid(g, signature, now),
		Tag:       tag,
		Visit:     visit,
		KnownName: knownName,
	}

	if claim != nil {
		codeRows, err := h.DB.GetHandoutClaimCodes(ctx, []int{claim.ID})
		if err != nil {
			writeServerError(w, r, "Failed to load your codes", err)
			return
		}
		codes := make([]claimCode, len(codeRows))
		for i, code := range codeRows {
			codes[i] = claimCode{
				Code:     code.Code,
				StoreURL: CodeURL(code.Code),
				Reward:   claimHandoutSessionReward{Name: code.Name, Description: code.Description, ExpiresAt: code.ExpiresAt},
			}
		}
		res.Claim = &claimView{Username: claim.Username, CreatedAt: claim.CreatedAt, Codes: codes}
	}

	if tag != "" {
		setDeviceTagCookie(w, tag)
	}
	writeJSON(w, status, res)
}
