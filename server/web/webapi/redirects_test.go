package webapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLegacyRedirects(t *testing.T) {
	mux := http.NewServeMux()
	legacyRedirects(mux)

	for from, want := range map[string]string{
		"/tracker/club/123/stats?from=2026-01-01": "/clubs/123/stats?from=2026-01-01",
		"/tracker/club/1/raffle?event=9":          "/clubs/1?tool=raffle&event=9",
		"/tracker/club/1/member/2":                "/clubs/1/members/2",
		"/raffle/abc":                             "/raffles/abc",
		"/raffle/blocked":                         "/raffles/blocked",
		"/raffle/abc/share":                       "/raffles/abc/join",
		"/checklist/share/xyz":                    "/checklists/xyz/join",
		"/tracker/rewards/5/codes":                "/rewards/5/hand-out",
		"/event/9":                                "/lookup/9",
		"/api/docs":                               "/api-docs",
		"/tracker":                                "/",
		"/static/music/night-raid.mp3":            "/music/night-raid.mp3",
		"/static/wrapped/creatures/fire.webp":     "/creatures/fire.webp",
	} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, from, nil))
		if rec.Code != http.StatusMovedPermanently || rec.Header().Get("Location") != want {
			t.Errorf("GET %s = %d %q, want 301 %q", from, rec.Code, rec.Header().Get("Location"), want)
		}
	}
}
