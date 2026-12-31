package webapi

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/topi314/campfire-tools/internal/xio"
	"github.com/topi314/campfire-tools/internal/xrand"
	"github.com/topi314/campfire-tools/server"
	"github.com/topi314/campfire-tools/server/database"
	"github.com/topi314/campfire-tools/server/database/dbsqlc"
	"github.com/yeqown/go-qrcode/v2"
	"github.com/yeqown/go-qrcode/writer/standard"
)

// Limits of the session settings.
const (
	maxHandoutSessionCodesPerPerson = 100
	maxHandoutSessionPerAddress     = 10000
	maxHandoutSessionDuration       = 7 * 24 * time.Hour
	minHandoutSessionQRInterval     = 5
	maxHandoutSessionQRInterval     = 300
	maxHandoutSessionQRValid        = 3600
	// handoutSessionClockSkew is how much earlier than its window a link of the changing QR code is accepted, for clocks
	// that are a bit off.
	handoutSessionClockSkew = 5 * time.Second
)

// askName is whether the claim page asks for a Trainername.
const (
	askNameNo       = "no"
	askNameOptional = "optional"
	askNameRequired = "required"
)

type handoutSessionStatus string

const (
	handoutSessionUpcoming handoutSessionStatus = "upcoming"
	handoutSessionActive   handoutSessionStatus = "active"
	handoutSessionPaused   handoutSessionStatus = "paused"
	handoutSessionEnded    handoutSessionStatus = "ended"
)

func handoutSessionStatusAt(g dbsqlc.HandoutSession, now time.Time) handoutSessionStatus {
	// The end comes first: a session stopped before it started has ended, not still to come.
	switch {
	case !now.Before(g.EndsAt):
		return handoutSessionEnded
	case g.PausedAt != nil:
		return handoutSessionPaused
	case now.Before(g.StartsAt):
		return handoutSessionUpcoming
	default:
		return handoutSessionActive
	}
}

// HandoutSession is a session as its organizer sees it.
type HandoutSession struct {
	ID        int                  `json:"id"`
	Name      string               `json:"name"`
	ClubID    *string              `json:"clubId"`
	Status    handoutSessionStatus `json:"status"`
	CreatedAt time.Time            `json:"createdAt"`
	StartsAt  time.Time            `json:"startsAt"`
	EndsAt    time.Time            `json:"endsAt"`
	// PausedAt is when the session was paused, null when it isn\'t.
	PausedAt   *time.Time `json:"pausedAt"`
	StaticQR   bool       `json:"staticQr"`
	QRInterval int        `json:"qrInterval"`
	QRValid    int        `json:"qrValid"`
	// AskName is whether the claim page asks for a Trainername: no, optional or required.
	AskName string `json:"askName"`
	// MaxPerAddress is how many people behind one network address can claim codes, 0 for any.
	MaxPerAddress int `json:"maxPerAddress"`
	// Recognize is how people who got codes already are told apart: device, both or fingerprint.
	Recognize string `json:"recognize"`
	// EventID is the Campfire event of the session, null for none. FollowEvent: it starts and ends with the event.
	EventID     *string `json:"eventId"`
	FollowEvent bool    `json:"followEvent"`
	Claims      int     `json:"claims"`
}

func newHandoutSession(g dbsqlc.HandoutSession, claims int, now time.Time) HandoutSession {
	return HandoutSession{
		ID:            g.ID,
		Name:          g.Name,
		ClubID:        g.ClubID,
		Status:        handoutSessionStatusAt(g, now),
		CreatedAt:     g.CreatedAt,
		StartsAt:      g.StartsAt,
		EndsAt:        g.EndsAt,
		PausedAt:      g.PausedAt,
		StaticQR:      g.StaticQR,
		QRInterval:    g.QRInterval,
		QRValid:       g.QRValid,
		AskName:       g.AskName,
		MaxPerAddress: g.MaxPerAddress,
		Recognize:     g.Recognize,
		EventID:       g.EventID,
		FollowEvent:   g.FollowEvent,
		Claims:        claims,
	}
}

type handoutSessionReward struct {
	ID        int        `json:"id"`
	Name      string     `json:"name"`
	ExpiresAt *time.Time `json:"expiresAt"`
	Expired   bool       `json:"expired"`
	// Unavailable is a reward people don't get codes of anymore: it was archived, or the creator of the session can't
	// reach it now.
	Unavailable bool `json:"unavailable"`
	// CodesPerPerson is how many codes of the reward one person gets.
	CodesPerPerson int `json:"codesPerPerson"`
	CodesLeft      int `json:"codesLeft"`
	CodesClaimed   int `json:"codesClaimed"`
}

type handoutSessionClaimCode struct {
	Code       string `json:"code"`
	RewardID   int    `json:"rewardId"`
	RewardName string `json:"rewardName"`
}

type handoutSessionClaim struct {
	ID        int                       `json:"id"`
	Username  string                    `json:"username"`
	CreatedAt time.Time                 `json:"createdAt"`
	Codes     []handoutSessionClaimCode `json:"codes"`
}

// handoutSessionClub is the club of a session, as the session page shows it.
type handoutSessionClub struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	AvatarURL string `json:"avatarUrl"`
}

// handoutSessionEvent is the Campfire event of a session, as the session page shows it.
type handoutSessionEvent struct {
	ID      string    `json:"id"`
	Name    string    `json:"name"`
	Time    time.Time `json:"time"`
	EndTime time.Time `json:"endTime"`
}

type handoutSessionDetail struct {
	HandoutSession HandoutSession `json:"session"`
	// Club is the club of the session, null for none.
	Club *handoutSessionClub `json:"club"`
	// Event is the Campfire event of the session, null for none.
	Event   *handoutSessionEvent   `json:"event"`
	Rewards []handoutSessionReward `json:"rewards"`
	Claims  []handoutSessionClaim  `json:"claims"`
	// StaticURL is the link of the QR code that never changes, empty when it changes.
	StaticURL string `json:"staticUrl"`
}

type handoutSessionRewardRequest struct {
	RewardID       int `json:"rewardId"`
	CodesPerPerson int `json:"codesPerPerson"`
}

type handoutSessionRequest struct {
	Name string `json:"name"`
	// ClubID is the club the session is for, its picture is in the middle of the QR code. Empty for none.
	ClubID string `json:"clubId"`
	// EventID is the Campfire event the session is for. Empty for none.
	EventID string `json:"eventId"`
	// FollowEvent lets the session start and end with its event, also when the times of the event change.
	FollowEvent bool `json:"followEvent"`
	// AskName is whether the claim page asks for a Trainername: no, optional (the default) or required.
	AskName string `json:"askName"`
	// MaxPerAddress is how many people behind one network address can claim codes, 0 for any.
	MaxPerAddress int `json:"maxPerAddress"`
	// Recognize is how people who got codes already are told apart: device, both (the default) or fingerprint.
	Recognize string `json:"recognize"`
	// Rewards are the rewards to hand out, each with how many of its codes one person gets.
	Rewards []handoutSessionRewardRequest `json:"rewards"`
	// StartsAt is when people can start to claim codes, null for now. Editing only moves it before the session started.
	StartsAt *time.Time `json:"startsAt"`
	// EndsAt is the end, when editing a session. New sessions use Duration.
	EndsAt *time.Time `json:"endsAt"`
	// Duration is how long the session runs after it started, in minutes.
	Duration   int  `json:"duration"`
	StaticQR   bool `json:"staticQr"`
	QRInterval int  `json:"qrInterval"`
	QRValid    int  `json:"qrValid"`
}

// handoutSessionLink is the link the QR code shows right now.
type handoutSessionLink struct {
	URL string `json:"url"`
	// QRURL is the picture of the QR code of URL.
	QRURL string `json:"qrUrl"`
	// RefreshAt is when the QR code changes next, null when it never changes.
	RefreshAt *time.Time `json:"refreshAt"`
}

// A claim link is /claim?code={code}, like the /redeem?code= of the links of single codes. The code is the token of
// the session, and for the changing QR code a signature of the time window it was shown in right after it. The window
// itself isn't in the link: the server tries the few that are still valid, which keeps the link and the QR code short.
const (
	handoutSessionTokenLength = 16
	// handoutSessionSignatureLength is 6 bytes of the signature in base64. A link only has to hold up for the minutes it
	// is valid.
	handoutSessionSignatureLength = 8
)

// handoutSessionClaimURL is the public link of a session for a code.
func handoutSessionClaimURL(publicURL string, code string) string {
	return fmt.Sprintf("%s/claim?code=%s", publicURL, url.QueryEscape(code))
}

// handoutSessionSignature signs a time window of the changing QR code.
func handoutSessionSignature(g dbsqlc.HandoutSession, window int64) string {
	mac := hmac.New(sha256.New, []byte(g.Secret))
	_, _ = fmt.Fprintf(mac, "%s:%d", g.Token, window)
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil)[:6])
}

// handoutSessionCode is the code of the link the QR code shows in a window, only the token for the static QR code.
func handoutSessionCode(g dbsqlc.HandoutSession, window int64) string {
	if g.StaticQR {
		return g.Token
	}
	return g.Token + handoutSessionSignature(g, window)
}

// splitHandoutSessionCode splits the code of a link into the token of the session and the signature, which is empty
// for the static QR code.
func splitHandoutSessionCode(code string) (token string, signature string) {
	if len(code) <= handoutSessionTokenLength {
		return code, ""
	}
	return code[:handoutSessionTokenLength], code[handoutSessionTokenLength:]
}

func handoutSessionWindow(g dbsqlc.HandoutSession, now time.Time) int64 {
	return now.Unix() / int64(g.QRInterval)
}

// handoutSessionSignedWindow finds the window a signature is for among the ones a link can still be valid in: from
// the next one (clocks that are a bit off) back to the oldest one that hasn't run out.
func handoutSessionSignedWindow(g dbsqlc.HandoutSession, signature string, now time.Time) (int64, bool) {
	if len(signature) != handoutSessionSignatureLength {
		return 0, false
	}
	current := handoutSessionWindow(g, now)
	oldest := (now.Unix() - int64(g.QRValid)) / int64(g.QRInterval)
	for window := current + 1; window >= oldest && window >= 0; window-- {
		if hmac.Equal([]byte(handoutSessionSignature(g, window)), []byte(signature)) {
			return window, true
		}
	}
	return 0, false
}

// handoutSessionLinkValid tells whether a link opened at now lets people claim codes. Links of the changing QR code work
// for QRValid seconds after their window started; the static link only works when the QR code is static.
func handoutSessionLinkValid(g dbsqlc.HandoutSession, signature string, now time.Time) bool {
	if signature == "" {
		return g.StaticQR
	}
	window, ok := handoutSessionSignedWindow(g, signature, now)
	if !ok {
		return false
	}
	start := time.Unix(window*int64(g.QRInterval), 0)
	return !now.Before(start.Add(-handoutSessionClockSkew)) && now.Before(start.Add(time.Duration(g.QRValid)*time.Second))
}

// loadHandoutSession loads a session of the logged-in user, or answers 404.
func (h *handler) loadHandoutSession(w http.ResponseWriter, r *http.Request, userID string) (*dbsqlc.GetHandoutSessionRow, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "Session not found")
		return nil, false
	}

	g, err := h.DB.GetHandoutSession(r.Context(), dbsqlc.GetHandoutSessionParams{ID: id, UserID: userID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "Session not found")
			return nil, false
		}
		writeServerError(w, r, "Failed to load the session", err)
		return nil, false
	}
	return &g, true
}

func (h *handler) listHandoutSessions(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}

	rows, err := h.DB.GetHandoutSessions(r.Context(), session.UserID)
	if err != nil {
		writeServerError(w, r, "Failed to load sessions", err)
		return
	}

	now := time.Now()
	list := make([]HandoutSession, len(rows))
	for i, row := range rows {
		list[i] = newHandoutSession(row.HandoutSession, row.Claims, now)
	}
	writeJSON(w, http.StatusOK, list)
}

// handoutSessionSettings are the checked settings of a session request, apart from its times.
type handoutSessionSettings struct {
	name          string
	clubID        *string
	askName       string
	maxPerAddress int
	recognize     string
	// event is the event of the session, nil for none. followEvent is only set with one.
	event       *dbsqlc.Event
	followEvent bool
	rewardIDs   []int
	perPerson   []int
	staticQR    bool
	qrInterval  int
	qrValid     int
}

// checkHandoutSessionRequest checks the settings of a request to create or edit a session. It answers with an error
// and returns false when one doesn't fit.
func (h *handler) checkHandoutSessionRequest(w http.ResponseWriter, r *http.Request, userID string, body handoutSessionRequest) (handoutSessionSettings, bool) {
	settings := handoutSessionSettings{
		name:       strings.TrimSpace(body.Name),
		askName:    body.AskName,
		staticQR:   body.StaticQR,
		qrInterval: body.QRInterval,
		qrValid:    body.QRValid,
	}
	if len(body.Rewards) == 0 {
		writeError(w, http.StatusBadRequest, "Pick at least one reward.")
		return settings, false
	}
	if body.MaxPerAddress < 0 || body.MaxPerAddress > maxHandoutSessionPerAddress {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("Allow 0 (anyone) to %d people per network.", maxHandoutSessionPerAddress))
		return settings, false
	}
	settings.maxPerAddress = body.MaxPerAddress

	switch settings.recognize = body.Recognize; settings.recognize {
	case "":
		settings.recognize = database.RecognizeBoth
	case database.RecognizeDevice, database.RecognizeBoth, database.RecognizeFingerprint:
	default:
		writeError(w, http.StatusBadRequest, "People are recognized by device, both or fingerprint.")
		return settings, false
	}

	switch settings.askName {
	case "":
		settings.askName = askNameOptional
	case askNameNo, askNameOptional, askNameRequired:
	default:
		writeError(w, http.StatusBadRequest, "Asking for the Trainername is no, optional or required.")
		return settings, false
	}

	for _, reward := range body.Rewards {
		if reward.CodesPerPerson < 1 || reward.CodesPerPerson > maxHandoutSessionCodesPerPerson {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("Each person can get 1 to %d codes of a reward.", maxHandoutSessionCodesPerPerson))
			return settings, false
		}
		if slices.Contains(settings.rewardIDs, reward.RewardID) {
			writeError(w, http.StatusBadRequest, "Each reward can only be picked once.")
			return settings, false
		}
		settings.rewardIDs = append(settings.rewardIDs, reward.RewardID)
		settings.perPerson = append(settings.perPerson, reward.CodesPerPerson)
	}

	if settings.staticQR {
		// Not used by the static QR code, but kept valid in case.
		settings.qrInterval, settings.qrValid = 10, 120
	} else if settings.qrInterval < minHandoutSessionQRInterval || settings.qrInterval > maxHandoutSessionQRInterval {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("The QR code changes every %d to %d seconds.", minHandoutSessionQRInterval, maxHandoutSessionQRInterval))
		return settings, false
	} else if settings.qrValid < settings.qrInterval || settings.qrValid > maxHandoutSessionQRValid {
		writeError(w, http.StatusBadRequest, "A QR code link works at least as long as it is shown, and at most an hour.")
		return settings, false
	}

	ctx := r.Context()
	if id := strings.TrimSpace(body.EventID); id != "" {
		event, err := h.DB.GetEvent(ctx, id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				writeError(w, http.StatusBadRequest, "That event doesn't exist.")
				return settings, false
			}
			writeServerError(w, r, "Failed to load the event", err)
			return settings, false
		}
		settings.event = &event.Event
		// Without a name of its own, a session is called like its event.
		if settings.name == "" {
			settings.name = strings.TrimSpace(event.Event.Name)
		}
		settings.followEvent = body.FollowEvent
		// The club of the event gives the QR code its picture, unless another club was picked.
		if strings.TrimSpace(body.ClubID) == "" {
			body.ClubID = event.Event.ClubID
		}
	}

	if settings.name == "" {
		writeError(w, http.StatusBadRequest, "Give the session a name, or pick an event.")
		return settings, false
	}

	if id := strings.TrimSpace(body.ClubID); id != "" {
		if _, err := h.DB.GetClub(ctx, id); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				writeError(w, http.StatusBadRequest, "That club doesn't exist.")
				return settings, false
			}
			writeServerError(w, r, "Failed to load the club", err)
			return settings, false
		}
		settings.clubID = &id
	}

	for _, rewardID := range settings.rewardIDs {
		if _, err := h.DB.GetReward(ctx, dbsqlc.GetRewardParams{ID: rewardID, UserID: userID}); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				writeError(w, http.StatusBadRequest, "One of the rewards doesn't exist anymore.")
				return settings, false
			}
			writeServerError(w, r, "Failed to load the rewards", err)
			return settings, false
		}
	}
	return settings, true
}

func (h *handler) createHandoutSession(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}

	var body handoutSessionRequest
	if !decodeJSON(w, r, &body) {
		return
	}
	if body.Duration < 1 || time.Duration(body.Duration)*time.Minute > maxHandoutSessionDuration {
		writeError(w, http.StatusBadRequest, "A session runs for 1 minute to 7 days.")
		return
	}
	settings, ok := h.checkHandoutSessionRequest(w, r, session.UserID, body)
	if !ok {
		return
	}

	ctx := r.Context()
	now := time.Now()
	startsAt := now
	if body.StartsAt != nil && body.StartsAt.After(now) {
		startsAt = *body.StartsAt
	}
	endsAt := startsAt.Add(time.Duration(body.Duration) * time.Minute)
	if settings.followEvent {
		startsAt, endsAt = settings.event.Time, settings.event.EndTime
		if !checkEventTimes(w, startsAt, endsAt, now) {
			return
		}
	}

	id, err := h.DB.InsertHandoutSession(ctx, dbsqlc.InsertHandoutSessionParams{
		Token:         xrand.SecureCode(handoutSessionTokenLength),
		Secret:        xrand.SecureCode(32),
		Name:          settings.name,
		Club:          settings.clubID,
		CreatedBy:     session.UserID,
		StartsAt:      startsAt,
		EndsAt:        endsAt,
		StaticQr:      settings.staticQR,
		QrInterval:    settings.qrInterval,
		QrValid:       settings.qrValid,
		AskName:       settings.askName,
		MaxPerAddress: settings.maxPerAddress,
		Recognize:     settings.recognize,
		Event:         eventID(settings.event),
		FollowEvent:   settings.followEvent,
	})
	if err != nil {
		writeServerError(w, r, "Failed to create the session", err)
		return
	}
	if err = h.DB.InsertHandoutSessionRewards(ctx, dbsqlc.InsertHandoutSessionRewardsParams{ID: id, RewardIds: settings.rewardIDs, CodesPerPerson: settings.perPerson}); err != nil {
		writeServerError(w, r, "The session was created, but adding the rewards failed", err)
		return
	}

	g, err := h.DB.GetHandoutSession(ctx, dbsqlc.GetHandoutSessionParams{ID: id, UserID: session.UserID})
	if err != nil {
		writeServerError(w, r, "Failed to load the session", err)
		return
	}
	writeJSON(w, http.StatusCreated, newHandoutSession(g.HandoutSession, g.Claims, time.Now()))
}

// checkEventTimes checks the times of an event for a session that follows it, and answers with an error when they
// don't fit.
func checkEventTimes(w http.ResponseWriter, startsAt time.Time, endsAt time.Time, now time.Time) bool {
	switch {
	case !endsAt.After(now):
		writeError(w, http.StatusBadRequest, "That event is over already. Pick another one, or set the times yourself.")
		return false
	case !endsAt.After(startsAt):
		writeError(w, http.StatusBadRequest, "That event ends before it starts.")
		return false
	case endsAt.Sub(startsAt) > maxHandoutSessionDuration:
		writeError(w, http.StatusBadRequest, "That event runs longer than 7 days, longer than a session can. Set the times yourself.")
		return false
	}
	return true
}

func eventID(event *dbsqlc.Event) *string {
	if event == nil {
		return nil
	}
	return &event.ID
}

// updateHandoutSession saves the settings of a session. The start only moves while the session hasn't started; the
// end can move to any time after now, up to 7 days after the start. Codes people got already stay theirs.
func (h *handler) updateHandoutSession(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	g, ok := h.loadHandoutSession(w, r, session.UserID)
	if !ok {
		return
	}

	var body handoutSessionRequest
	if !decodeJSON(w, r, &body) {
		return
	}
	settings, ok := h.checkHandoutSessionRequest(w, r, session.UserID, body)
	if !ok {
		return
	}

	now := time.Now()
	startsAt, endsAt := g.HandoutSession.StartsAt, g.HandoutSession.EndsAt
	if settings.followEvent {
		startsAt, endsAt = settings.event.Time, settings.event.EndTime
		if !checkEventTimes(w, startsAt, endsAt, now) {
			return
		}
	} else if body.StartsAt != nil && !body.StartsAt.Equal(startsAt) {
		if handoutSessionStatusAt(g.HandoutSession, now) != handoutSessionUpcoming {
			writeError(w, http.StatusBadRequest, "The session has started already, its start can't move anymore.")
			return
		}
		startsAt = *body.StartsAt
		if startsAt.Before(now) {
			startsAt = now
		}
	}
	if !settings.followEvent && body.EndsAt != nil && !body.EndsAt.Equal(endsAt) {
		endsAt = *body.EndsAt
		if !endsAt.After(now) {
			writeError(w, http.StatusBadRequest, "The end has to be in the future. Stop the session to end it now.")
			return
		}
	}
	if !endsAt.After(startsAt) {
		writeError(w, http.StatusBadRequest, "The session has to end after it starts.")
		return
	}
	if endsAt.Sub(startsAt) > maxHandoutSessionDuration {
		writeError(w, http.StatusBadRequest, "A session runs for at most 7 days.")
		return
	}

	ctx := r.Context()
	if err := h.DB.UpdateHandoutSession(ctx, dbsqlc.UpdateHandoutSessionParams{
		ID:            g.HandoutSession.ID,
		Name:          settings.name,
		Club:          settings.clubID,
		AskName:       settings.askName,
		MaxPerAddress: settings.maxPerAddress,
		Recognize:     settings.recognize,
		Event:         eventID(settings.event),
		FollowEvent:   settings.followEvent,
		StaticQr:      settings.staticQR,
		QrInterval:    settings.qrInterval,
		QrValid:       settings.qrValid,
		StartsAt:      startsAt,
		EndsAt:        endsAt,
	}, settings.rewardIDs, settings.perPerson); err != nil {
		writeServerError(w, r, "Failed to save the session", err)
		return
	}

	updated, err := h.DB.GetHandoutSession(ctx, dbsqlc.GetHandoutSessionParams{ID: g.HandoutSession.ID, UserID: session.UserID})
	if err != nil {
		writeServerError(w, r, "Failed to load the session", err)
		return
	}
	writeJSON(w, http.StatusOK, newHandoutSession(updated.HandoutSession, updated.Claims, time.Now()))
}

func (h *handler) getHandoutSession(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	g, ok := h.loadHandoutSession(w, r, session.UserID)
	if !ok {
		return
	}

	ctx := r.Context()
	now := time.Now()
	rewardRows, err := h.DB.GetHandoutSessionRewards(ctx, g.HandoutSession.ID)
	if err != nil {
		writeServerError(w, r, "Failed to load the rewards of the session", err)
		return
	}
	rewards := make([]handoutSessionReward, len(rewardRows))
	for i, row := range rewardRows {
		rewards[i] = handoutSessionReward{
			ID:             row.ID,
			Name:           row.Name,
			ExpiresAt:      row.ExpiresAt,
			Expired:        row.ExpiresAt != nil && !now.Before(*row.ExpiresAt),
			CodesPerPerson: row.CodesPerPerson,
			Unavailable:    !row.Claimable,
			CodesLeft:      row.CodesLeft,
			CodesClaimed:   row.CodesClaimed,
		}
	}

	claimRows, err := h.DB.GetHandoutClaims(ctx, g.HandoutSession.ID)
	if err != nil {
		writeServerError(w, r, "Failed to load the claims of the session", err)
		return
	}
	claimIDs := make([]int, len(claimRows))
	for i, claim := range claimRows {
		claimIDs[i] = claim.ID
	}
	codeRows, err := h.DB.GetHandoutClaimCodes(ctx, claimIDs)
	if err != nil {
		writeServerError(w, r, "Failed to load the codes of the session", err)
		return
	}
	codes := make(map[int][]handoutSessionClaimCode, len(claimRows))
	for _, code := range codeRows {
		codes[code.ClaimID] = append(codes[code.ClaimID], handoutSessionClaimCode{Code: code.Code, RewardID: code.CodeRewardID, RewardName: code.Name})
	}
	claims := make([]handoutSessionClaim, len(claimRows))
	for i, claim := range claimRows {
		claimCodes := codes[claim.ID]
		if claimCodes == nil {
			claimCodes = []handoutSessionClaimCode{}
		}
		claims[i] = handoutSessionClaim{ID: claim.ID, Username: claim.Username, CreatedAt: claim.CreatedAt, Codes: claimCodes}
	}

	detail := handoutSessionDetail{
		HandoutSession: newHandoutSession(g.HandoutSession, g.Claims, now),
		Rewards:        rewards,
		Claims:         claims,
	}
	if g.HandoutSession.ClubID != nil {
		club, err := h.DB.GetClub(ctx, *g.HandoutSession.ClubID)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			writeServerError(w, r, "Failed to load the club of the session", err)
			return
		}
		if err == nil {
			detail.Club = &handoutSessionClub{ID: club.Club.ID, Name: club.Club.Name, AvatarURL: server.ImageURL(club.Club.AvatarURL, 64)}
		}
	}
	if g.HandoutSession.EventID != nil {
		event, err := h.DB.GetEvent(ctx, *g.HandoutSession.EventID)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			writeServerError(w, r, "Failed to load the event of the session", err)
			return
		}
		if err == nil {
			detail.Event = &handoutSessionEvent{ID: event.Event.ID, Name: event.Event.Name, Time: event.Event.Time, EndTime: event.Event.EndTime}
		}
	}
	if g.HandoutSession.StaticQR {
		detail.StaticURL = handoutSessionClaimURL(h.Cfg.Server.PublicRewardsURL, g.HandoutSession.Token)
	}
	writeJSON(w, http.StatusOK, detail)
}

// getHandoutSessionLink returns the link the QR code of a session shows right now.
func (h *handler) getHandoutSessionLink(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	g, ok := h.loadHandoutSession(w, r, session.UserID)
	if !ok {
		return
	}

	window := handoutSessionWindow(g.HandoutSession, time.Now())
	code := handoutSessionCode(g.HandoutSession, window)
	link := handoutSessionLink{
		URL:   handoutSessionClaimURL(h.Cfg.Server.PublicRewardsURL, code),
		QRURL: fmt.Sprintf("/api/web/handout-sessions/%d/qr?code=%s", g.HandoutSession.ID, url.QueryEscape(code)),
	}
	if !g.HandoutSession.StaticQR {
		refreshAt := time.Unix((window+1)*int64(g.HandoutSession.QRInterval), 0)
		link.RefreshAt = &refreshAt
	}
	writeJSON(w, http.StatusOK, link)
}

// getHandoutSessionQR answers with the QR code of a link of the session: ?code= is the code of the link, the static one
// without it.
func (h *handler) getHandoutSessionQR(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	g, ok := h.loadHandoutSession(w, r, session.UserID)
	if !ok {
		return
	}

	// Only codes of this session that it could show now make a picture; the page asks for the one of /link.
	code := r.URL.Query().Get("code")
	if code == "" {
		code = g.HandoutSession.Token
	}
	token, signature := splitHandoutSessionCode(code)
	valid := token == g.HandoutSession.Token
	if valid && signature == "" {
		valid = g.HandoutSession.StaticQR
	} else if valid {
		_, valid = handoutSessionSignedWindow(g.HandoutSession, signature, time.Now())
	}
	if !valid {
		writeError(w, http.StatusNotFound, "Unknown QR code")
		return
	}

	h.writeQR(w, r, handoutSessionClaimURL(h.Cfg.Server.PublicRewardsURL, code), h.handoutSessionLogo(r.Context(), g.HandoutSession))
}

// stopHandoutSession ends a session now.
func (h *handler) stopHandoutSession(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	g, ok := h.loadHandoutSession(w, r, session.UserID)
	if !ok {
		return
	}

	ctx := r.Context()
	if _, err := h.DB.StopHandoutSession(ctx, dbsqlc.StopHandoutSessionParams{ID: g.HandoutSession.ID, UserID: session.UserID, Now: time.Now()}); err != nil {
		writeServerError(w, r, "Failed to stop the session", err)
		return
	}

	updated, err := h.DB.GetHandoutSession(ctx, dbsqlc.GetHandoutSessionParams{ID: g.HandoutSession.ID, UserID: session.UserID})
	if err != nil {
		writeServerError(w, r, "Failed to load the session", err)
		return
	}
	writeJSON(w, http.StatusOK, newHandoutSession(updated.HandoutSession, updated.Claims, time.Now()))
}

func (h *handler) pauseHandoutSession(w http.ResponseWriter, r *http.Request) {
	h.setHandoutSessionPaused(w, r, true)
}

func (h *handler) resumeHandoutSession(w http.ResponseWriter, r *http.Request) {
	h.setHandoutSessionPaused(w, r, false)
}

// setHandoutSessionPaused pauses a session, so nobody can claim codes for a while, or lets it go on. Its end stays.
func (h *handler) setHandoutSessionPaused(w http.ResponseWriter, r *http.Request, paused bool) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	g, ok := h.loadHandoutSession(w, r, session.UserID)
	if !ok {
		return
	}

	ctx := r.Context()
	changed, err := h.DB.SetHandoutSessionPaused(ctx, dbsqlc.SetHandoutSessionPausedParams{ID: g.HandoutSession.ID, UserID: session.UserID, Paused: paused, Now: time.Now()})
	if err != nil {
		writeServerError(w, r, "Failed to update the session", err)
		return
	}
	// Pausing a paused session or resuming a running one changes nothing, which is fine. Only an ended one can't.
	if changed == 0 && handoutSessionStatusAt(g.HandoutSession, time.Now()) == handoutSessionEnded {
		writeError(w, http.StatusBadRequest, "The session has ended. Open it again first.")
		return
	}

	updated, err := h.DB.GetHandoutSession(ctx, dbsqlc.GetHandoutSessionParams{ID: g.HandoutSession.ID, UserID: session.UserID})
	if err != nil {
		writeServerError(w, r, "Failed to load the session", err)
		return
	}
	writeJSON(w, http.StatusOK, newHandoutSession(updated.HandoutSession, updated.Claims, time.Now()))
}

type extendHandoutSessionRequest struct {
	// Minutes is how much longer the session runs.
	Minutes int `json:"minutes"`
}

// extendHandoutSession lets a session run longer, or opens an ended one again until the new end.
func (h *handler) extendHandoutSession(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	g, ok := h.loadHandoutSession(w, r, session.UserID)
	if !ok {
		return
	}

	var body extendHandoutSessionRequest
	if !decodeJSON(w, r, &body) {
		return
	}
	if body.Minutes < 1 || time.Duration(body.Minutes)*time.Minute > maxHandoutSessionDuration {
		writeError(w, http.StatusBadRequest, "A session can be extended by 1 minute to 7 days.")
		return
	}

	ctx := r.Context()
	extended, err := h.DB.ExtendHandoutSession(ctx, dbsqlc.ExtendHandoutSessionParams{ID: g.HandoutSession.ID, UserID: session.UserID, Minutes: body.Minutes, Now: time.Now()})
	if err != nil {
		writeServerError(w, r, "Failed to extend the session", err)
		return
	}
	if extended == 0 {
		writeError(w, http.StatusBadRequest, "A session can't run longer than 7 days from now.")
		return
	}

	updated, err := h.DB.GetHandoutSession(ctx, dbsqlc.GetHandoutSessionParams{ID: g.HandoutSession.ID, UserID: session.UserID})
	if err != nil {
		writeServerError(w, r, "Failed to load the session", err)
		return
	}
	writeJSON(w, http.StatusOK, newHandoutSession(updated.HandoutSession, updated.Claims, time.Now()))
}

// deleteHandoutSession deletes a session. The codes people got stay handed out.
func (h *handler) deleteHandoutSession(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "Session not found")
		return
	}

	deleted, err := h.DB.DeleteHandoutSession(r.Context(), dbsqlc.DeleteHandoutSessionParams{ID: id, UserID: session.UserID})
	if err != nil {
		writeServerError(w, r, "Failed to delete the session", err)
		return
	}
	if deleted == 0 {
		writeError(w, http.StatusNotFound, "Session not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// writeQR answers with a QR code of the link, with the logo in the middle, ours when logo is nil.
func (h *handler) writeQR(w http.ResponseWriter, r *http.Request, link string, logo image.Image) {
	if logo == nil {
		logo = h.Logo
	}
	ctx := r.Context()
	qr, err := qrcode.New(link)
	if err != nil {
		slog.ErrorContext(ctx, "Failed to create qrcode", slog.String("err", err.Error()))
		http.Error(w, "Failed to create qrcode", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "image/png")
	qrW := standard.NewWithWriter(xio.NewResponseWriteCloser(w), standard.WithLogoImage(logo),
		standard.WithBgTransparent(),
		standard.WithBuiltinImageEncoder(standard.PNG_FORMAT),
		standard.WithLogoSafeZone(),
		standard.WithLogoSizeMultiplier(2),
	)
	defer func() {
		_ = qrW.Close()
	}()
	if err = qr.Save(qrW); err != nil {
		slog.ErrorContext(ctx, "Failed to save qrcode", slog.String("err", err.Error()))
	}
}
