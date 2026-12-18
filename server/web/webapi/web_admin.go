package webapi

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/topi314/campfire-tools/server"
	"github.com/topi314/campfire-tools/server/database"
	"github.com/topi314/campfire-tools/server/web/api"
	"github.com/topi314/campfire-tools/server/web/models"
)

func (h *handler) adminWebRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/web/admin", h.WebAdmin)
	mux.HandleFunc("POST /api/web/admin/api-tokens", h.WebAdminCreateAPIToken)
	mux.HandleFunc("POST /api/web/admin/api-tokens/{id}/regenerate", h.WebAdminRegenerateAPIToken)
	mux.HandleFunc("POST /api/web/admin/api-tokens/{id}/revoke", h.WebAdminRevokeAPIToken)
	mux.HandleFunc("POST /api/web/admin/whitelist", h.WebAdminAddWhitelistedUser)
	mux.HandleFunc("DELETE /api/web/admin/whitelist/{user_id}", h.WebAdminRemoveWhitelistedUser)
	mux.HandleFunc("POST /api/web/admin/event-categories/fix", h.WebAdminFixEventCategories)
	mux.HandleFunc("GET /api/web/admin/event-resync", h.WebAdminEventResync)
	mux.HandleFunc("POST /api/web/admin/event-resync", h.WebAdminStartEventResync)
	mux.HandleFunc("POST /api/web/admin/event-resync/stop", h.WebAdminStopEventResync)
	mux.HandleFunc("POST /api/web/admin/campfire-tokens", h.WebAdminAddCampfireToken)
}

type webAdmin struct {
	APITokens []webAPIToken `json:"apiTokens"`
	// APIRequireToken tells whether the API rejects requests without a token (api.require_token).
	APIRequireToken    bool                 `json:"apiRequireToken"`
	Whitelist          []webWhitelistedUser `json:"whitelist"`
	OutdatedCategories int                  `json:"outdatedCategories"`
	Resync             webEventResync       `json:"resync"`
	CampfireTokens     []models.Token       `json:"campfireTokens"`
}

type webAPIToken struct {
	ID int64 `json:"id"`
	// Prefix is the start of the token, to tell tokens apart. The token itself is only shown once.
	Prefix     string             `json:"prefix"`
	Comment    string             `json:"comment"`
	CreatedAt  time.Time          `json:"createdAt"`
	RevokedAt  *time.Time         `json:"revokedAt"`
	Requests   int64              `json:"requests"`
	LastUsedAt *time.Time         `json:"lastUsedAt"`
	Usage      []webAPITokenUsage `json:"usage"`
}

type webAPITokenUsage struct {
	Path       string    `json:"path"`
	Count      int64     `json:"count"`
	LastUsedAt time.Time `json:"lastUsedAt"`
}

// webNewAPIToken is the answer of creating or regenerating a token, the only time the token is shown.
type webNewAPIToken struct {
	Token string `json:"token"`
}

type webWhitelistedUser struct {
	ID          string    `json:"id"`
	Note        string    `json:"note"`
	AddedAt     time.Time `json:"addedAt"`
	AddedByName string    `json:"addedByName"`
	// Username, DisplayName and AvatarURL are empty until the user logged in once.
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	AvatarURL   string `json:"avatarUrl"`
}

type webEventResync struct {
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

type webFixedCategories struct {
	Updated int `json:"updated"`
}

func newWebAPIToken(token database.APITokenWithUsage) webAPIToken {
	usage := make([]webAPITokenUsage, len(token.Usage))
	for i, u := range token.Usage {
		usage[i] = webAPITokenUsage{Path: u.Path, Count: u.Count, LastUsedAt: u.LastUsedAt}
	}
	return webAPIToken{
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

func newWebEventResync(status server.EventResyncStatus) webEventResync {
	timeOrNil := func(t time.Time) *time.Time {
		if t.IsZero() {
			return nil
		}
		return &t
	}
	return webEventResync{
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

// WebAdmin returns everything the admin page shows.
func (h *handler) WebAdmin(w http.ResponseWriter, r *http.Request) {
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

	res := webAdmin{
		APITokens:          make([]webAPIToken, len(apiTokens)),
		APIRequireToken:    h.Cfg.API.RequireToken,
		Whitelist:          make([]webWhitelistedUser, len(whitelist)),
		OutdatedCategories: outdatedCategories,
		Resync:             newWebEventResync(h.EventResyncStatus()),
		CampfireTokens:     make([]models.Token, len(campfireTokens)),
	}
	for i, token := range apiTokens {
		res.APITokens[i] = newWebAPIToken(token)
	}
	for i, user := range whitelist {
		res.Whitelist[i] = webWhitelistedUser{
			ID:          user.ID,
			Note:        user.Note,
			AddedAt:     user.AddedAt,
			AddedByName: user.AddedByName,
			Username:    user.Username,
			DisplayName: user.DisplayName,
			AvatarURL:   user.AvatarURL,
		}
	}
	for i, token := range campfireTokens {
		res.CampfireTokens[i] = models.NewToken(token)
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) WebAdminCreateAPIToken(w http.ResponseWriter, r *http.Request) {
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
	if err := h.DB.CreateAPIToken(ctx, hash, api.TokenDisplayPrefix(token), comment); err != nil {
		writeServerError(w, r, "Failed to create the API token", err)
		return
	}
	slog.InfoContext(ctx, "API token created", slog.String("user_id", session.UserID), slog.String("comment", comment))

	writeJSON(w, http.StatusCreated, webNewAPIToken{Token: token})
}

func (h *handler) WebAdminRegenerateAPIToken(w http.ResponseWriter, r *http.Request) {
	session, ok := requireAdmin(w, r)
	if !ok {
		return
	}

	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusNotFound, "API token not found")
		return
	}

	ctx := r.Context()
	token, hash := api.NewToken()
	regenerated, err := h.DB.RegenerateAPIToken(ctx, id, hash, api.TokenDisplayPrefix(token))
	if err != nil {
		writeServerError(w, r, "Failed to regenerate the API token", err)
		return
	}
	if !regenerated {
		writeError(w, http.StatusNotFound, "The API token doesn't exist or was revoked.")
		return
	}
	slog.InfoContext(ctx, "API token regenerated", slog.String("user_id", session.UserID), slog.Int64("api_token_id", id))

	writeJSON(w, http.StatusOK, webNewAPIToken{Token: token})
}

func (h *handler) WebAdminRevokeAPIToken(w http.ResponseWriter, r *http.Request) {
	session, ok := requireAdmin(w, r)
	if !ok {
		return
	}

	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusNotFound, "API token not found")
		return
	}

	ctx := r.Context()
	if err = h.DB.RevokeAPIToken(ctx, id); err != nil {
		writeServerError(w, r, "Failed to revoke the API token", err)
		return
	}
	slog.InfoContext(ctx, "API token revoked", slog.String("user_id", session.UserID), slog.Int64("api_token_id", id))

	w.WriteHeader(http.StatusNoContent)
}

func (h *handler) WebAdminAddWhitelistedUser(w http.ResponseWriter, r *http.Request) {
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

	if err := h.DB.AddWhitelistedUser(r.Context(), userID, strings.TrimSpace(body.Note), &session.UserID); err != nil {
		writeServerError(w, r, "Failed to add the user to the whitelist", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *handler) WebAdminRemoveWhitelistedUser(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireAdmin(w, r); !ok {
		return
	}

	if err := h.DB.RemoveWhitelistedUser(r.Context(), r.PathValue("user_id")); err != nil {
		writeServerError(w, r, "Failed to remove the user from the whitelist", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *handler) WebAdminFixEventCategories(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireAdmin(w, r); !ok {
		return
	}

	updated, err := h.DB.FixEventCategories(r.Context())
	if err != nil {
		writeServerError(w, r, "Failed to update the event categories", err)
		return
	}
	writeJSON(w, http.StatusOK, webFixedCategories{Updated: updated})
}

// WebAdminEventResync returns the progress of the running or last event resync, which the admin page polls.
func (h *handler) WebAdminEventResync(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireAdmin(w, r); !ok {
		return
	}
	writeJSON(w, http.StatusOK, newWebEventResync(h.EventResyncStatus()))
}

func (h *handler) WebAdminStartEventResync(w http.ResponseWriter, r *http.Request) {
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

	writeJSON(w, http.StatusOK, newWebEventResync(h.EventResyncStatus()))
}

func (h *handler) WebAdminStopEventResync(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireAdmin(w, r); !ok {
		return
	}

	h.StopEventResync()
	writeJSON(w, http.StatusOK, newWebEventResync(h.EventResyncStatus()))
}

func (h *handler) WebAdminAddCampfireToken(w http.ResponseWriter, r *http.Request) {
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
