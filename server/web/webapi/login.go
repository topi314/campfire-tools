package webapi

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/disgoorg/disgo/discord"
	"github.com/topi314/campfire-tools/server/auth"
	"github.com/topi314/campfire-tools/server/database"
	"github.com/topi314/campfire-tools/server/database/dbsqlc"
	"golang.org/x/oauth2"
)

func (h *handler) loginCallback(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	query := r.URL.Query()

	oauthState, _ := r.Cookie("oauthstate")
	state := query.Get("state")
	code := query.Get("code")

	if oauthState == nil || state != oauthState.Value {
		http.Error(w, "Invalid OAuth state", http.StatusBadRequest)
		return
	}

	redirectURL, ok := h.Auth.GetState(state)
	if !ok {
		http.Error(w, "Unknown OAuth state", http.StatusBadRequest)
		return
	}

	token, err := h.Auth.Config().Exchange(ctx, code)
	if err != nil {
		slog.ErrorContext(ctx, "failed to exchange OAuth code", slog.Any("error", err))
		http.Error(w, "Failed to exchange OAuth code", http.StatusInternalServerError)
		return
	}

	user, err := h.getDiscordUser(ctx, token.AccessToken)
	if err != nil {
		slog.ErrorContext(ctx, "failed to get user info from Discord", slog.Any("error", err))
		http.Error(w, "Failed to get user info from Discord", http.StatusInternalServerError)
		return
	}

	admin := slices.Contains(h.Cfg.DiscordAuth.Admins, user.ID.String())

	whitelisted, err := h.DB.IsUserWhitelisted(ctx, user.ID.String())
	if err != nil {
		slog.ErrorContext(ctx, "failed to check user whitelist", slog.Any("error", err))
		http.Error(w, "Failed to check user whitelist", http.StatusInternalServerError)
		return
	}

	if !admin && !whitelisted {
		var member bool
		for _, guildID := range h.Cfg.DiscordAuth.GuildIDs {
			ok, err := h.isDiscordGuildMember(ctx, token.AccessToken, guildID)
			if err != nil {
				slog.ErrorContext(ctx, "failed to check Discord guild membership", slog.String("guild_id", guildID), slog.Any("error", err))
				http.Error(w, "Failed to check Discord guild membership", http.StatusInternalServerError)
				return
			}
			if ok {
				member = true
				break
			}
		}
		if !member {
			slog.ErrorContext(ctx, "user is not whitelisted or a member of the required Discord guild", slog.String("guild_ids", strings.Join(h.Cfg.DiscordAuth.GuildIDs, ", ")))
			http.Error(w, "You are not whitelisted or a member of the required Discord guilds", http.StatusForbidden)
			return
		}
	}

	now := time.Now()
	expiration := now.AddDate(1, 0, 0)
	session := auth.RandomStr(32)
	if err = h.DB.UpsertDiscordUser(ctx, database.DiscordUser{
		ID:          user.ID.String(),
		Username:    user.Username,
		DisplayName: user.EffectiveName(),
		AvatarURL:   user.EffectiveAvatarURL(),
	}); err != nil {
		slog.ErrorContext(ctx, "failed to upsert discord user", slog.Any("error", err))
		http.Error(w, "Failed to create user", http.StatusInternalServerError)
		return
	}

	if err = h.DB.CreateSession(ctx, dbsqlc.CreateSessionParams{
		ID:        session,
		CreatedAt: now,
		ExpiresAt: expiration,
		UserID:    user.ID.String(),
		Admin:     admin,
	}); err != nil {
		slog.ErrorContext(ctx, "failed to create session", slog.Any("error", err))
		http.Error(w, "Failed to create session", http.StatusInternalServerError)
		return
	}

	addSessionCookie(w, session, expiration)
	http.Redirect(w, r, redirectURL, http.StatusFound)
}

func (h *handler) getDiscordUser(ctx context.Context, accessToken string) (*discord.OAuth2User, error) {
	rq, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://discord.com/api/v10/users/@me", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	rq.Header.Set("Authorization", "Bearer "+accessToken)

	rs, err := h.HttpClient.Do(rq)
	if err != nil {
		return nil, fmt.Errorf("failed to do request: %w", err)
	}
	defer rs.Body.Close()

	if rs.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", rs.StatusCode)
	}

	var user discord.OAuth2User
	if err = json.NewDecoder(rs.Body).Decode(&user); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &user, nil
}

func (h *handler) isDiscordGuildMember(ctx context.Context, accessToken string, guildID string) (bool, error) {
	rq, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://discord.com/api/v10/users/@me/guilds/"+guildID+"/member", nil)
	if err != nil {
		return false, fmt.Errorf("failed to create request: %w", err)
	}
	rq.Header.Set("Authorization", "Bearer "+accessToken)

	rs, err := h.HttpClient.Do(rq)
	if err != nil {
		return false, fmt.Errorf("failed to do request: %w", err)
	}
	defer rs.Body.Close()

	switch rs.StatusCode {
	case http.StatusOK:
		return true, nil
	case http.StatusNotFound:
		return false, nil
	default:
		return false, fmt.Errorf("unexpected status code: %d", rs.StatusCode)
	}
}

func addOauthCookie(w http.ResponseWriter, state string, expiration time.Time) {
	cookie := http.Cookie{
		Name:     "oauthstate",
		Value:    state,
		Expires:  expiration,
		SameSite: http.SameSiteLaxMode,
		Secure:   false, // Can use via http reqs
		HttpOnly: true,  // Can't be accessed by JS
		Path:     "/tracker/login/callback",
	}

	http.SetCookie(w, &cookie)
}

func removeOauthCookie(w http.ResponseWriter) {
	cookie := http.Cookie{
		Name:     "oauthstate",
		Value:    "",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		SameSite: http.SameSiteLaxMode,
		Secure:   false, // Can use via http reqs
		HttpOnly: true,  // Can't be accessed by JS
		Path:     "/tracker/login/callback",
	}

	http.SetCookie(w, &cookie)
}

// Login sends the visitor to Discord. The callback stays at /tracker/login/callback, which is registered with Discord.
func (h *handler) login(w http.ResponseWriter, r *http.Request) {
	redirect := localRedirect(r.URL.Query().Get("rd"), "/")

	state := h.Auth.NewState(redirect)

	scopes := strings.Join(h.Auth.Config().Scopes, " ")
	opts := []oauth2.AuthCodeOption{oauth2.SetAuthURLParam("scope", scopes)}

	expiration := time.Now().Add(auth.MaxLoginFlowDuration)
	addOauthCookie(w, state, expiration)
	http.Redirect(w, r, h.Auth.Config().AuthCodeURL(state, opts...), http.StatusFound)
}

// Logout ends the session and forgets the session cookie.
func (h *handler) logout(w http.ResponseWriter, r *http.Request) {
	session := auth.GetSession(r)
	if session.ID != "" {
		if err := h.DB.DeleteSession(r.Context(), session.ID); err != nil {
			writeServerError(w, r, "Failed to log out", err)
			return
		}
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		SameSite: http.SameSiteLaxMode,
		HttpOnly: true,
	})
	w.WriteHeader(http.StatusNoContent)
}
