package tracker

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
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

func TestIsProtectedAPIPath(t *testing.T) {
	tests := []struct {
		method, path string
		want         bool
	}{
		{http.MethodGet, "/api/events", true},
		{http.MethodPost, "/api/events", true},
		{http.MethodGet, "/api/clubs/1/stats", true},
		{http.MethodGet, "/api/docs", false},
		{http.MethodOptions, "/api/events", false},
		{http.MethodGet, "/tracker", false},
	}
	for _, tt := range tests {
		if got := isProtectedAPIPath(httptest.NewRequest(tt.method, tt.path, nil)); got != tt.want {
			t.Errorf("isProtectedAPIPath(%s %s) = %t, want %t", tt.method, tt.path, got, tt.want)
		}
	}
}

func TestNewAPIToken(t *testing.T) {
	token, hash := newAPIToken()
	if !strings.HasPrefix(token, apiTokenPrefix) || len(token) < len(apiTokenPrefix)+20 {
		t.Fatalf("unexpected token %q", token)
	}
	if hash != hashAPIToken(token) || hash == token {
		t.Fatalf("unexpected hash %q", hash)
	}
	if other, _ := newAPIToken(); other == token {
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
