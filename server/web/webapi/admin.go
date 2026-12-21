package webapi

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/topi314/campfire-tools/server"
	"github.com/topi314/campfire-tools/server/database"
	"github.com/topi314/campfire-tools/server/database/dbsqlc"
	"github.com/topi314/campfire-tools/server/web/api"
)

func NewToken(token dbsqlc.CampfireToken) Token {
	return Token{
		ID:        token.ID,
		Token:     token.Token,
		ExpiresAt: token.ExpiresAt,
		Email:     token.Email,
	}
}

type Token struct {
	ID        int       `json:"id"`
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expiresAt"`
	Email     string    `json:"email"`
}

func parseToken(token string) (*dbsqlc.InsertCampfireTokenParams, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, errors.New("invalid token format")
	}

	tokenData, err := base64.RawStdEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, fmt.Errorf("invalid token data: %w", err)
	}

	var t jwtToken
	if err = json.Unmarshal(tokenData, &t); err != nil {
		return nil, fmt.Errorf("invalid token json: %w", err)
	}

	return &dbsqlc.InsertCampfireTokenParams{
		Token:     token,
		ExpiresAt: time.Unix(t.Exp, 0),
		Email:     t.Email,
	}, nil
}

type jwtToken struct {
	Email string `json:"email"`
	Exp   int64  `json:"exp"`
	Iat   int64  `json:"iat"`
	Iss   string `json:"iss"`
	Sub   string `json:"sub"`
}

type adminOverview struct {
	APITokens []apiTokenView `json:"apiTokens"`
	// APIRequireToken tells whether the API rejects requests without a token (api.require_token).
	APIRequireToken    bool              `json:"apiRequireToken"`
	Whitelist          []whitelistedUser `json:"whitelist"`
	OutdatedCategories int               `json:"outdatedCategories"`
	Resync             eventResyncStatus `json:"resync"`
	CampfireTokens     []Token           `json:"campfireTokens"`
}

type apiTokenView struct {
	ID int `json:"id"`
	// Prefix is the start of the token, to tell tokens apart. The token itself is only shown once.
	Prefix     string          `json:"prefix"`
	Comment    string          `json:"comment"`
	CreatedAt  time.Time       `json:"createdAt"`
	RevokedAt  *time.Time      `json:"revokedAt"`
	Requests   int             `json:"requests"`
	LastUsedAt *time.Time      `json:"lastUsedAt"`
	Usage      []apiTokenUsage `json:"usage"`
}

type apiTokenUsage struct {
	Path       string    `json:"path"`
	Count      int       `json:"count"`
	LastUsedAt time.Time `json:"lastUsedAt"`
}

// newAPITokenResponse is the answer of creating or regenerating a token, the only time the token is shown.
type newAPITokenResponse struct {
	Token string `json:"token"`
}

type whitelistedUser struct {
	ID          string    `json:"id"`
	Note        string    `json:"note"`
	AddedAt     time.Time `json:"addedAt"`
	AddedByName string    `json:"addedByName"`
	// Username, DisplayName and AvatarURL are empty until the user logged in once.
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	AvatarURL   string `json:"avatarUrl"`
}

type eventResyncStatus struct {
	Running     bool       `json:"running"`
	Stopping    bool       `json:"stopping"`
	StartedAt   *time.Time `json:"startedAt"`
	FinishedAt  *time.Time `json:"finishedAt"`
	Clubs       int        `json:"clubs"`
	ClubsDone   int        `json:"clubsDone"`
	CurrentClub string     `json:"currentClub"`
	Checked     int        `json:"checked"`
	Missing     int        `json:"missing"`
	Imported    int        `json:"imported"`
	Failed      int        `json:"failed"`
	LastError   string     `json:"lastError"`
}

type fixedCategories struct {
	Updated int `json:"updated"`
}

func newAPITokenView(token database.APITokenWithUsage) apiTokenView {
	usage := make([]apiTokenUsage, len(token.Usage))
	for i, u := range token.Usage {
		usage[i] = apiTokenUsage{Path: u.Path, Count: u.Count, LastUsedAt: u.LastUsedAt}
	}
	return apiTokenView{
		ID:         token.ID,
		Prefix:     token.Prefix,
		Comment:    token.Comment,
		CreatedAt:  token.CreatedAt,
		RevokedAt:  token.RevokedAt,
		Requests:   token.Requests,
		LastUsedAt: token.LastUsedAt,
		Usage:      usage,
	}
}

func newEventResyncStatus(status server.EventResyncStatus) eventResyncStatus {
	timeOrNil := func(t time.Time) *time.Time {
		if t.IsZero() {
			return nil
		}
		return &t
	}
	return eventResyncStatus{
		Running:     status.Running,
		Stopping:    status.Stopping,
		StartedAt:   timeOrNil(status.StartedAt),
		FinishedAt:  timeOrNil(status.FinishedAt),
		Clubs:       status.Clubs,
		ClubsDone:   status.ClubsDone,
		CurrentClub: status.CurrentClub,
		Checked:     status.Checked,
		Missing:     status.Missing,
		Imported:    status.Imported,
		Failed:      status.Failed,
		LastError:   status.LastError,
	}
}

// getAdmin returns everything the admin page shows.
func (h *handler) getAdmin(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireAdmin(w, r); !ok {
		return
	}
	ctx := r.Context()

	apiTokens, err := h.DB.GetAPITokens(ctx)
	if err != nil {
		writeServerError(w, r, "Failed to load the API tokens", err)
		return
	}

	campfireTokens, err := h.DB.GetCampfireTokens(ctx)
	if err != nil {
		writeServerError(w, r, "Failed to load the Campfire tokens", err)
		return
	}

	whitelist, err := h.DB.GetWhitelistedUsers(ctx)
	if err != nil {
		writeServerError(w, r, "Failed to load the whitelist", err)
		return
	}

	outdatedCategories, err := h.DB.CountOutdatedEventCategories(ctx)
	if err != nil {
		writeServerError(w, r, "Failed to count the outdated event categories", err)
		return
	}

	res := adminOverview{
		APITokens:          make([]apiTokenView, len(apiTokens)),
		APIRequireToken:    h.Cfg.API.RequireToken,
		Whitelist:          make([]whitelistedUser, len(whitelist)),
		OutdatedCategories: outdatedCategories,
		Resync:             newEventResyncStatus(h.EventResyncStatus()),
		CampfireTokens:     make([]Token, len(campfireTokens)),
	}
	for i, token := range apiTokens {
		res.APITokens[i] = newAPITokenView(token)
	}
	for i, user := range whitelist {
		res.Whitelist[i] = whitelistedUser{
			ID:          user.WhitelistedUser.ID,
			Note:        user.WhitelistedUser.Note,
			AddedAt:     user.WhitelistedUser.AddedAt,
			AddedByName: user.AddedByName,
			Username:    user.Username,
			DisplayName: user.DisplayName,
			AvatarURL:   user.AvatarURL,
		}
	}
	for i, token := range campfireTokens {
		res.CampfireTokens[i] = NewToken(token)
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) createAPIToken(w http.ResponseWriter, r *http.Request) {
	session, ok := requireAdmin(w, r)
	if !ok {
		return
	}

	var body struct {
		Comment string `json:"comment"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	comment := strings.TrimSpace(body.Comment)
	if comment == "" {
		writeError(w, http.StatusBadRequest, "A comment is required, so you know later who uses the token.")
		return
	}

	ctx := r.Context()
	token, hash := api.NewToken()
	if err := h.DB.CreateAPIToken(ctx, dbsqlc.CreateAPITokenParams{Hash: hash, Prefix: api.TokenDisplayPrefix(token), Comment: comment}); err != nil {
		writeServerError(w, r, "Failed to create the API token", err)
		return
	}
	slog.InfoContext(ctx, "API token created", slog.String("user_id", session.UserID), slog.String("comment", comment))

	writeJSON(w, http.StatusCreated, newAPITokenResponse{Token: token})
}

func (h *handler) regenerateAPIToken(w http.ResponseWriter, r *http.Request) {
	session, ok := requireAdmin(w, r)
	if !ok {
		return
	}

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "API token not found")
		return
	}

	ctx := r.Context()
	token, hash := api.NewToken()
	regenerated, err := h.DB.RegenerateAPIToken(ctx, dbsqlc.RegenerateAPITokenParams{ID: id, Hash: hash, Prefix: api.TokenDisplayPrefix(token)})
	if err != nil {
		writeServerError(w, r, "Failed to regenerate the API token", err)
		return
	}
	if regenerated == 0 {
		writeError(w, http.StatusNotFound, "The API token doesn't exist or was revoked.")
		return
	}
	slog.InfoContext(ctx, "API token regenerated", slog.String("user_id", session.UserID), slog.Int("api_token_id", id))

	writeJSON(w, http.StatusOK, newAPITokenResponse{Token: token})
}

func (h *handler) revokeAPIToken(w http.ResponseWriter, r *http.Request) {
	session, ok := requireAdmin(w, r)
	if !ok {
		return
	}

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "API token not found")
		return
	}

	ctx := r.Context()
	if err = h.DB.RevokeAPIToken(ctx, id); err != nil {
		writeServerError(w, r, "Failed to revoke the API token", err)
		return
	}
	slog.InfoContext(ctx, "API token revoked", slog.String("user_id", session.UserID), slog.Int("api_token_id", id))

	w.WriteHeader(http.StatusNoContent)
}

func (h *handler) addWhitelistedUser(w http.ResponseWriter, r *http.Request) {
	session, ok := requireAdmin(w, r)
	if !ok {
		return
	}

	var body struct {
		UserID string `json:"userId"`
		Note   string `json:"note"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	userID := strings.TrimSpace(body.UserID)
	if _, err := strconv.ParseUint(userID, 10, 64); err != nil {
		writeError(w, http.StatusBadRequest, "A Discord user ID is a number, like 123456789012345678.")
		return
	}

	if err := h.DB.AddWhitelistedUser(r.Context(), dbsqlc.AddWhitelistedUserParams{ID: userID, Note: strings.TrimSpace(body.Note), AddedBy: &session.UserID}); err != nil {
		writeServerError(w, r, "Failed to add the user to the whitelist", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *handler) removeWhitelistedUser(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireAdmin(w, r); !ok {
		return
	}

	if err := h.DB.RemoveWhitelistedUser(r.Context(), r.PathValue("user_id")); err != nil {
		writeServerError(w, r, "Failed to remove the user from the whitelist", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *handler) fixEventCategories(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireAdmin(w, r); !ok {
		return
	}

	updated, err := h.DB.FixEventCategories(r.Context())
	if err != nil {
		writeServerError(w, r, "Failed to update the event categories", err)
		return
	}
	writeJSON(w, http.StatusOK, fixedCategories{Updated: updated})
}

// getEventResync returns the progress of the running or last event resync, which the admin page polls.
func (h *handler) getEventResync(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireAdmin(w, r); !ok {
		return
	}
	writeJSON(w, http.StatusOK, newEventResyncStatus(h.EventResyncStatus()))
}

func (h *handler) startEventResync(w http.ResponseWriter, r *http.Request) {
	session, ok := requireAdmin(w, r)
	if !ok {
		return
	}

	if err := h.StartEventResync(); err != nil {
		if errors.Is(err, server.ErrResyncRunning) {
			writeError(w, http.StatusConflict, "A resync is already running.")
			return
		}
		writeServerError(w, r, "Failed to start the resync", err)
		return
	}
	slog.InfoContext(r.Context(), "Event resync started", slog.String("user_id", session.UserID))

	writeJSON(w, http.StatusOK, newEventResyncStatus(h.EventResyncStatus()))
}

func (h *handler) stopEventResync(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireAdmin(w, r); !ok {
		return
	}

	h.StopEventResync()
	writeJSON(w, http.StatusOK, newEventResyncStatus(h.EventResyncStatus()))
}

func (h *handler) addCampfireToken(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireAdmin(w, r); !ok {
		return
	}

	var body struct {
		Token string `json:"token"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	token := strings.TrimSpace(body.Token)
	if token == "" {
		writeError(w, http.StatusBadRequest, "Paste a token.")
		return
	}

	campfireToken, err := parseToken(token)
	if err != nil {
		writeError(w, http.StatusBadRequest, "That doesn't look like a Campfire token: "+err.Error())
		return
	}

	if err = h.DB.InsertCampfireToken(r.Context(), *campfireToken); err != nil {
		writeServerError(w, r, "Failed to add the token", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
