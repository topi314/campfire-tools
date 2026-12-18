package api

import (
	"errors"
	"net/http"
	"syscall"

	"github.com/topi314/campfire-tools/internal/middlewares"
	"github.com/topi314/campfire-tools/server"
)

// The public API for other sites and bots, under /api. It uses API tokens, not the login of the website.

type handler struct {
	*server.Server
	clubStatsCache *clubStatsCache
}

// Handler serves the public API. The website mounts it at /api/; its own API under /api/web/ is more specific and
// never reaches this handler.
func Handler(srv *server.Server) http.Handler {
	h := &handler{
		Server:         srv,
		clubStatsCache: newClubStatsCache(),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/events", h.exportEvents)
	mux.HandleFunc("POST /api/events", h.importEvents)
	mux.HandleFunc("GET /api/clubs/{club_id}/events", h.listClubEvents)
	mux.Handle("GET /api/clubs/{club_id}/stats", middlewares.CacheWithMaxAge(86400)(http.HandlerFunc(h.getClubStats)))

	return h.checkToken(mux)
}

// clientGone reports whether a response write failed because the client closed the connection.
func clientGone(err error) bool {
	return errors.Is(err, syscall.EPIPE) || errors.Is(err, syscall.ECONNRESET)
}
