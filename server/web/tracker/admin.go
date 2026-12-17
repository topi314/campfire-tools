package tracker

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/topi314/campfire-tools/server"
	"github.com/topi314/campfire-tools/server/auth"
	"github.com/topi314/campfire-tools/server/database"
	"github.com/topi314/campfire-tools/server/web/models"
)

type AdminVars struct {
	Tokens           []models.Token
	WhitelistedUsers []database.WhitelistedUserWithDiscordUser
	// OutdatedCategories is how many events are stored with a category that isn't right anymore.
	OutdatedCategories int
	Resync             server.EventResyncStatus
	Success            string
	Errors             []string
}

func (h *handler) Admin(w http.ResponseWriter, r *http.Request) {
	session := auth.GetSession(r)

	if !session.Admin {
		h.NotFound(w, r)
		return
	}

	h.renderAdmin(w, r)
}

func (h *handler) renderAdmin(w http.ResponseWriter, r *http.Request, errorMessages ...string) {
	ctx := r.Context()

	tokens, err := h.DB.GetCampfireTokens(ctx)
	if err != nil {
		http.Error(w, "Failed to fetch tokens: "+err.Error(), http.StatusInternalServerError)
		return
	}
	var tokenList []models.Token
	for _, t := range tokens {
		tokenList = append(tokenList, models.NewToken(t))
	}

	whitelistedUsers, err := h.DB.GetWhitelistedUsers(ctx)
	if err != nil {
		http.Error(w, "Failed to fetch whitelisted users: "+err.Error(), http.StatusInternalServerError)
		return
	}

	outdatedCategories, err := h.DB.CountOutdatedEventCategories(ctx)
	if err != nil {
		http.Error(w, "Failed to count outdated event categories: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if err = h.Templates().ExecuteTemplate(w, "admin.gohtml", AdminVars{
		Tokens:             tokenList,
		WhitelistedUsers:   whitelistedUsers,
		OutdatedCategories: outdatedCategories,
		Resync:             h.EventResyncStatus(),
		Success:           r.URL.Query().Get("success"),
		Errors:             errorMessages,
	}); err != nil {
		slog.ErrorContext(ctx, "Failed to render tracker template", slog.Any("err", err))
	}
}

func (h *handler) AdminTokens(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	session := auth.GetSession(r)

	if !session.Admin {
		h.NotFound(w, r)
		return
	}

	token := r.FormValue("token")
	if token == "" {
		h.renderAdmin(w, r, "Token cannot be empty")
		return
	}

	campfireToken, err := parseToken(token)
	if err != nil {
		h.renderAdmin(w, r, "Invalid token: "+err.Error())
		return
	}

	if err = h.DB.InsertCampfireToken(ctx, *campfireToken); err != nil {
		h.renderAdmin(w, r, "Failed to insert token: "+err.Error())
		return
	}

	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func (h *handler) AdminAddWhitelistedUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	session := auth.GetSession(r)

	if !session.Admin {
		h.NotFound(w, r)
		return
	}

	userID := strings.TrimSpace(r.FormValue("user_id"))
	if _, err := strconv.ParseUint(userID, 10, 64); err != nil {
		h.renderAdmin(w, r, "Invalid Discord user ID: "+userID)
		return
	}
	note := strings.TrimSpace(r.FormValue("note"))

	var addedBy *string
	if session.UserID != "" {
		addedBy = &session.UserID
	}

	if err := h.DB.AddWhitelistedUser(ctx, userID, note, addedBy); err != nil {
		slog.ErrorContext(ctx, "Failed to add whitelisted user", slog.Any("err", err))
		h.renderAdmin(w, r, "Failed to add whitelisted user: "+err.Error())
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/admin?success=%s#whitelist", url.QueryEscape("Whitelisted "+userID+".")), http.StatusSeeOther)
}

func (h *handler) AdminRemoveWhitelistedUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	session := auth.GetSession(r)

	if !session.Admin {
		h.NotFound(w, r)
		return
	}

	userID := r.FormValue("user_id")
	if err := h.DB.RemoveWhitelistedUser(ctx, userID); err != nil {
		slog.ErrorContext(ctx, "Failed to remove whitelisted user", slog.Any("err", err))
		h.renderAdmin(w, r, "Failed to remove whitelisted user: "+err.Error())
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/admin?success=%s#whitelist", url.QueryEscape("Removed "+userID+" from the whitelist.")), http.StatusSeeOther)
}

func (h *handler) AdminFixEventCategories(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	session := auth.GetSession(r)

	if !session.Admin {
		h.NotFound(w, r)
		return
	}

	updated, err := h.DB.FixEventCategories(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "Failed to fix event categories", slog.Any("err", err))
		h.renderAdmin(w, r, "Failed to fix event categories: "+err.Error())
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/admin?success=%s", url.QueryEscape(fmt.Sprintf("Updated the category of %d events.", updated))), http.StatusSeeOther)
}

func (h *handler) AdminStartEventResync(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	session := auth.GetSession(r)

	if !session.Admin {
		h.NotFound(w, r)
		return
	}

	if err := h.StartEventResync(); err != nil {
		h.renderAdmin(w, r, "Failed to start the resync: "+err.Error())
		return
	}
	slog.InfoContext(ctx, "Event resync started", slog.String("user_id", session.UserID))

	http.Redirect(w, r, fmt.Sprintf("/admin?success=%s#resync", url.QueryEscape("Started the event resync.")), http.StatusSeeOther)
}

func (h *handler) AdminStopEventResync(w http.ResponseWriter, r *http.Request) {
	session := auth.GetSession(r)

	if !session.Admin {
		h.NotFound(w, r)
		return
	}

	h.StopEventResync()

	http.Redirect(w, r, fmt.Sprintf("/admin?success=%s#resync", url.QueryEscape("Stopping the event resync.")), http.StatusSeeOther)
}

func parseToken(token string) (*database.CampfireToken, error) {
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

	return &database.CampfireToken{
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
