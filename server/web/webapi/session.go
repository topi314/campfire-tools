package webapi

import (
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/topi314/campfire-tools/server/auth"
	"github.com/topi314/campfire-tools/server/database"
)

// sameOrigin guards the website API against requests from other sites, which would carry the session cookie.
// Browsers send Origin with every request that changes something.
func (h *handler) sameOrigin(next http.Handler) http.Handler {
	allowed := map[string]bool{}
	for _, raw := range []string{h.Cfg.Server.PublicTrackerURL, h.Cfg.Server.PublicRewardsURL} {
		if u, err := url.Parse(raw); err == nil && u.Host != "" {
			allowed[u.Host] = true
		}
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isWebAPIPath(r.URL.Path) && r.URL.Path != "/auth/logout" {
			next.ServeHTTP(w, r)
			return
		}
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			next.ServeHTTP(w, r)
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" {
			parsed, err := url.Parse(origin)
			if err != nil || (parsed.Host != r.Host && !allowed[parsed.Host]) {
				writeError(w, http.StatusForbidden, "Cross-site requests are not allowed")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (h *handler) loadSession(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		var session *database.SessionWithUser
		if !strings.HasPrefix(r.URL.Path, "/tracker/login") {
			for _, cookie := range r.CookiesNamed("session") {
				var err error
				session, err = h.DB.GetSession(ctx, cookie.Value)
				if err != nil {
					if !errors.Is(err, sql.ErrNoRows) {
						slog.ErrorContext(ctx, "failed to get session from database", slog.Any("error", err), slog.String("session_id", cookie.Value))
					}
					continue
				}
				break
			}

		}

		if session == nil {
			session = &database.SessionWithUser{
				Session: database.Session{
					ID:        "",
					CreatedAt: time.Time{},
					ExpiresAt: time.Time{},
					UserID:    "",
				},
				DiscordUser: database.DiscordUser{
					ID:          "",
					Username:    "",
					DisplayName: "",
					AvatarURL:   "",
					ImportedAt:  time.Time{},
				},
			}
		}

		// Admins come from the config and are checked on every request, so changes apply without logging in again.
		session.Admin = session.UserID != "" && slices.Contains(h.Cfg.DiscordAuth.Admins, session.UserID)

		r = r.WithContext(auth.SetSession(ctx, *session))
		next.ServeHTTP(w, r)
	})
}

func addSessionCookie(w http.ResponseWriter, session string, expiration time.Time) {
	cookie := http.Cookie{
		Name:     "session",
		Value:    session,
		Expires:  expiration,
		SameSite: http.SameSiteLaxMode,
		Secure:   false, // Can use via http reqs
		HttpOnly: true,  // Can't be accessed by JS
		Path:     "/",   // Only valid for tracker endpoints
	}

	http.SetCookie(w, &cookie)
	removeOauthCookie(w)
}
