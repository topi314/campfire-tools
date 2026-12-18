package tracker

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"github.com/topi314/campfire-tools/server/auth"
	"github.com/topi314/campfire-tools/server/database"
)

// The website talks to the backend through /api/web. Those routes use the login session, unlike the public /api
// routes, which use API tokens.

const webAPIPrefix = "/api/web/"

// maxWebBody limits request bodies of the website API. Saved Wrappeds have their own, larger limit.
const maxWebBody = 1 << 20

func isWebAPIPath(path string) bool {
	return strings.HasPrefix(path, webAPIPrefix)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if v == nil {
		return
	}
	if err := json.NewEncoder(w).Encode(v); err != nil && !clientGone(err) {
		slog.Error("Failed to write JSON response", slog.Any("err", err))
	}
}

// writeError answers with {"error": message}, which the website shows to the user.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// writeServerError logs err and answers with a generic message, so internals don't leak to the website.
func writeServerError(w http.ResponseWriter, r *http.Request, message string, err error) {
	slog.ErrorContext(r.Context(), message, slog.Any("err", err))
	writeError(w, http.StatusInternalServerError, message)
}

func decodeJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxWebBody))
	if err := decoder.Decode(v); err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			writeError(w, http.StatusRequestEntityTooLarge, "The request is too large")
			return false
		}
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return false
	}
	return true
}

// requireUser returns the session of the logged-in user, or answers 401 and returns false.
func requireUser(w http.ResponseWriter, r *http.Request) (database.SessionWithUser, bool) {
	session := auth.GetSession(r)
	if session.UserID == "" {
		writeError(w, http.StatusUnauthorized, "Please log in")
		return session, false
	}
	return session, true
}

// requireAdmin returns the session of a logged-in admin, or answers 401/403 and returns false.
func requireAdmin(w http.ResponseWriter, r *http.Request) (database.SessionWithUser, bool) {
	session, ok := requireUser(w, r)
	if !ok {
		return session, false
	}
	if !session.Admin {
		writeError(w, http.StatusForbidden, "Only admins can do this")
		return session, false
	}
	return session, true
}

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

// localRedirect returns rd when it is a path on this site, otherwise fallback. It keeps the login from sending people
// to other sites.
func localRedirect(rd string, fallback string) string {
	if rd == "" || !strings.HasPrefix(rd, "/") || strings.HasPrefix(rd, "//") || strings.HasPrefix(rd, "/\\") {
		return fallback
	}
	return rd
}
