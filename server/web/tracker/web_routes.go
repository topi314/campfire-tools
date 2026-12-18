package tracker

import (
	"log/slog"
	"net/http"

	"github.com/topi314/campfire-tools/frontend"
)

// webRoutes registers the API of the website. Each area keeps its routes in its own web_*.go file.
func (h *handler) webRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/web/me", h.WebMe)
	mux.HandleFunc("GET /api/web/settings/timezones", h.WebTimeZones)
	mux.HandleFunc("PUT /api/web/settings", h.WebSaveSettings)
	mux.HandleFunc("POST /auth/logout", h.Logout)
	h.devLoginRoutes(mux)

	h.clubWebRoutes(mux)
	h.toolWebRoutes(mux)
	h.rewardWebRoutes(mux)
	h.adminWebRoutes(mux)
	h.wrappedWebRoutes(mux)

	// Unknown API paths get a JSON 404 instead of the website.
	mux.HandleFunc("/api/web/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "Not found")
	})
}

// websiteHandler serves the embedded Nuxt website. Paths that aren't files get the app shell, and the website shows
// the page for them.
func websiteHandler() http.Handler {
	handler, err := frontend.Handler()
	if err != nil {
		slog.Error("Failed to load the embedded website", slog.Any("err", err))
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "The website is not available", http.StatusInternalServerError)
		})
	}
	return handler
}
