package webapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/topi314/campfire-tools/server"
)

func TestRewardsHome(t *testing.T) {
	website := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) })

	h := &handler{Server: &server.Server{}}
	h.Cfg.Server.PublicTrackerURL = "https://campfire-tools.example"
	h.Cfg.Server.PublicRewardsURL = "https://rewards.example"
	home := h.rewardsHome(website)

	for host, want := range map[string]int{
		"rewards.example":        http.StatusFound,
		"campfire-tools.example": http.StatusTeapot,
	} {
		rec := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		r.Host = host
		home.ServeHTTP(rec, r)
		if rec.Code != want {
			t.Errorf("GET / on %s = %d, want %d", host, rec.Code, want)
		}
	}

	// With one address for both, the start page stays the start page.
	h.Cfg.Server.PublicRewardsURL = h.Cfg.Server.PublicTrackerURL
	rec := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Host = "campfire-tools.example"
	h.rewardsHome(website).ServeHTTP(rec, r)
	if rec.Code != http.StatusTeapot {
		t.Errorf("GET / with one shared address = %d, want the website", rec.Code)
	}
}

// TestAPIRoutes registers the routes of the website API, which panics when two of them overlap without one being more
// specific, like /rewards/{id}/hand-out and /rewards/sessions/{id}.
func TestAPIRoutes(t *testing.T) {
	h := &handler{Server: &server.Server{}}
	h.apiRoutes(http.NewServeMux())
}
