package rewards

import (
	"log/slog"
	"net/http"

	"github.com/topi314/campfire-tools/frontend"
	"github.com/topi314/campfire-tools/server"
)

type handler struct {
	*server.Server
}

// Routes serves the rewards site: the redeem page of the website and the little API it needs.
func Routes(srv *server.Server) http.Handler {
	h := &handler{
		Server: srv,
	}

	fs := srv.Reloader.CacheMiddleware(http.FileServer(h.StaticFS))

	mux := http.NewServeMux()

	// The sign-up pages are gone for now, so the redeem page is all there is.
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/redeem", http.StatusFound)
	})

	// mux.HandleFunc("GET  /campfire", h.CampfireLogin)
	// mux.HandleFunc("GET  /signup", h.SignUp)
	// mux.HandleFunc("POST /signup", h.PostSignUp)
	// mux.HandleFunc("POST /signup/callback", h.SignUpCallback)
	// mux.HandleFunc("POST /login", h.PostSignUp)

	mux.HandleFunc("GET /api/web/me", webMe)
	mux.HandleFunc("GET /api/web/redeem", RedeemAPI(srv.DB))
	mux.HandleFunc("/api/web/", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Not found"})
	})

	mux.Handle("GET  /static/", fs)
	mux.Handle("HEAD /static/", fs)

	mux.Handle(server.ReloadRoute, srv.Reloader.Handler())

	mux.Handle("/", websiteHandler())

	return mux
}

// websiteHandler serves the embedded website, which shows the redeem page for /redeem.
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

func (h *handler) NotFound(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	if err := h.Templates().ExecuteTemplate(w, "not_found.gohtml", nil); err != nil {
		slog.ErrorContext(ctx, "Failed to render not found template", slog.String("err", err.Error()))
		return
	}
}
