package webapi

import (
	"net/http"

	"github.com/topi314/campfire-tools/internal/middlewares"
	"github.com/topi314/campfire-tools/server"
	"github.com/topi314/campfire-tools/server/web/api"
)

type handler struct {
	*server.Server
}

func Routes(srv *server.Server) http.Handler {
	h := &handler{
		Server: srv,
	}

	static := middlewares.Cache(http.FileServer(h.StaticFS))

	mux := http.NewServeMux()

	// The login with Discord. The callback path is registered with Discord, so it keeps its old place.
	mux.HandleFunc("GET /tracker/login", h.Login)
	mux.HandleFunc("GET /tracker/login/callback", h.LoginCallback)

	// The QR codes of rewards are pictures, the website shows them with an <img>.
	mux.Handle("GET /tracker/rewards/{id}/codes/{code_id}/qr", middlewares.Cache(http.HandlerFunc(h.TrackerRewardCodeQR)))

	// The public API, with API tokens. The API of the website under /api/web/ is more specific and stays here.
	mux.Handle("/api/", api.Handler(srv))

	mux.HandleFunc("GET /images/{image_id}", h.Image)
	mux.HandleFunc("GET /images/live/{name...}", h.LiveImage)

	// Fonts, music and pictures of Wrapped.
	mux.Handle("GET  /static/", static)
	mux.Handle("HEAD /static/", static)

	h.webRoutes(mux)
	legacyRedirects(mux)

	// Everything else is a page of the website.
	mux.Handle("/", websiteHandler())

	return middlewares.CORS(h.auth(h.sameOrigin(mux)))
}
