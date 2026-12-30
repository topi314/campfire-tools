package middlewares

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func serve(t *testing.T, acceptGzip bool, contentType string, status int, body string) *httptest.ResponseRecorder {
	t.Helper()
	h := GzipJSON(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if contentType != "" {
			w.Header().Set("Content-Type", contentType)
		}
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	if acceptGzip {
		r.Header.Set("Accept-Encoding", "gzip, deflate, br")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

func TestGzipJSON(t *testing.T) {
	big := `{"clubs":"` + strings.Repeat("abc", 2000) + `"}`

	rec := serve(t, true, "application/json", http.StatusOK, big)
	if rec.Header().Get("Content-Encoding") != "gzip" || rec.Code != http.StatusOK {
		t.Fatalf("big JSON: encoding %q, status %d", rec.Header().Get("Content-Encoding"), rec.Code)
	}
	gz, err := gzip.NewReader(rec.Body)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := io.ReadAll(gz)
	if string(got) != big {
		t.Fatal("big JSON doesn't decode to the same body")
	}

	for _, tt := range []struct {
		name        string
		accept      bool
		contentType string
		status      int
		body        string
	}{
		{"small JSON", true, "application/json", http.StatusOK, `{"ok":true}`},
		{"not JSON", true, "text/csv", http.StatusOK, strings.Repeat("a,b\n", 1000)},
		{"no gzip accepted", false, "application/json", http.StatusOK, big},
		{"error status", true, "application/json", http.StatusNotFound, `{"error":"x"}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(t, tt.accept, tt.contentType, tt.status, tt.body)
			if rec.Header().Get("Content-Encoding") != "" {
				t.Fatalf("compressed, but shouldn't be")
			}
			if rec.Code != tt.status || rec.Body.String() != tt.body {
				t.Fatalf("status %d, body changed: %v", rec.Code, rec.Body.String() != tt.body)
			}
		})
	}
}
