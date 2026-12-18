//go:build dev

package webapi

import (
	"net/http"
	"time"

	"github.com/topi314/campfire-tools/server/auth"
	"github.com/topi314/campfire-tools/server/database/dbsqlc"
)

// devLoginRoutes adds /auth/dev-login, which logs in as the first admin of the config without Discord. Discord only
// accepts the registered callback, so a second server on another port can't use the real login. It only exists in
// builds with -tags dev and only answers when the config has dev = true.
func (h *handler) devLoginRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /auth/dev-login", func(w http.ResponseWriter, r *http.Request) {
		if !h.Cfg.Dev || len(h.Cfg.DiscordAuth.Admins) == 0 {
			http.NotFound(w, r)
			return
		}
		userID := h.Cfg.DiscordAuth.Admins[0]

		now := time.Now()
		expiration := now.AddDate(0, 0, 7)
		session := auth.RandomStr(32)
		if err := h.DB.CreateSession(r.Context(), dbsqlc.CreateSessionParams{
			ID:        session,
			CreatedAt: now,
			ExpiresAt: expiration,
			UserID:    userID,
			Admin:     true,
		}); err != nil {
			http.Error(w, "Failed to create session: "+err.Error(), http.StatusInternalServerError)
			return
		}
		addSessionCookie(w, session, expiration)
		http.Redirect(w, r, localRedirect(r.URL.Query().Get("rd"), "/"), http.StatusFound)
	})
}
