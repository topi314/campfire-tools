package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/topi314/campfire-tools/server"
)

func TestBearerToken(t *testing.T) {
	tests := []struct {
		header string
		token  string
		ok     bool
	}{
		{"", "", false},
		{"Bearer cft_abc", "cft_abc", true},
		{"bearer  cft_abc ", "cft_abc", true},
		{"Basic dXNlcjpwYXNz", "", false},
		{"Bearer ", "", false},
	}
	for _, tt := range tests {
		r := httptest.NewRequest(http.MethodGet, "/api/events", nil)
		if tt.header != "" {
			r.Header.Set("Authorization", tt.header)
		}
		token, ok := bearerToken(r)
		if token != tt.token || ok != tt.ok {
			t.Errorf("bearerToken(%q) = %q, %t, want %q, %t", tt.header, token, ok, tt.token, tt.ok)
		}
	}
}

func TestNewAPIToken(t *testing.T) {
	token, hash := NewToken()
	if !strings.HasPrefix(token, apiTokenPrefix) || len(token) < len(apiTokenPrefix)+20 {
		t.Fatalf("unexpected token %q", token)
	}
	if hash != hashAPIToken(token) || hash == token {
		t.Fatalf("unexpected hash %q", hash)
	}
	if other, _ := NewToken(); other == token {
		t.Fatal("tokens repeat")
	}
}

// The usage counters rely on the mux setting the matched pattern on the request it was given.
func TestMuxSetsPatternForMiddleware(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET  /api/clubs/{club_id}/stats", func(http.ResponseWriter, *http.Request) {})

	r := httptest.NewRequest(http.MethodGet, "/api/clubs/123/stats", nil)
	mux.ServeHTTP(httptest.NewRecorder(), r)

	if got := strings.Join(strings.Fields(r.Pattern), " "); got != "GET /api/clubs/{club_id}/stats" {
		t.Fatalf("pattern = %q", got)
	}
}

func TestHandlerRequiresToken(t *testing.T) {
	srv := &server.Server{}
	srv.Cfg.API.RequireToken = true
	h := Handler(srv)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/events", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("GET /api/events without a token = %d, want 401", rec.Code)
	}

	// Preflights carry no token, so they must get through to the CORS answer.
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodOptions, "/api/events", nil))
	if rec.Code == http.StatusUnauthorized {
		t.Error("OPTIONS /api/events was refused for a missing token")
	}
}
