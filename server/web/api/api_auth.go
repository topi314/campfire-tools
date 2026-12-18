package api

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"log/slog"
	"net/http"
	"strings"
)

const apiTokenPrefix = "cft_"

// NewToken returns a new random API token and the hash to store for it.
func NewToken() (token string, hash string) {
	token = apiTokenPrefix + rand.Text()
	return token, hashAPIToken(token)
}

// TokenDisplayPrefix is the start of the token shown on the admin page to tell tokens apart.
func TokenDisplayPrefix(token string) string {
	return token[:len(apiTokenPrefix)+4]
}

func hashAPIToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// apiAuth checks the API token of every request and counts how often each token uses each route.
// Requests without a token are only rejected when the config requires a token.
func (h *handler) apiAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Browsers ask before cross-site requests without the token; CORS answers those.
		if r.Method == http.MethodOptions {
			next.ServeHTTP(w, r)
			return
		}
		ctx := r.Context()

		token, hasToken := bearerToken(r)
		if !hasToken {
			if h.Cfg.API.RequireToken {
				w.Header().Set("WWW-Authenticate", `Bearer realm="api"`)
				http.Error(w, "Missing API token: send it as \"Authorization: Bearer <token>\"", http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(w, r)
			return
		}

		apiToken, err := h.DB.GetActiveAPIToken(ctx, hashAPIToken(token))
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				w.Header().Set("WWW-Authenticate", `Bearer realm="api", error="invalid_token"`)
				http.Error(w, "Invalid or revoked API token", http.StatusUnauthorized)
				return
			}
			slog.ErrorContext(ctx, "Failed to check API token", slog.Any("err", err))
			http.Error(w, "Failed to check API token", http.StatusInternalServerError)
			return
		}

		next.ServeHTTP(w, r)

		// The mux sets the matched route on the request, so club IDs and the like don't count as different paths.
		// Some routes are registered with two spaces after the method, so the pattern is normalized.
		pattern := strings.Join(strings.Fields(r.Pattern), " ")
		if pattern == "" {
			return
		}
		if err = h.DB.IncrementAPITokenUsage(context.WithoutCancel(ctx), apiToken.ID, pattern); err != nil {
			slog.ErrorContext(ctx, "Failed to count API token usage", slog.Int64("api_token_id", apiToken.ID), slog.Any("err", err))
		}
	})
}

func bearerToken(r *http.Request) (string, bool) {
	header := r.Header.Get("Authorization")
	scheme, token, ok := strings.Cut(header, " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return "", false
	}
	token = strings.TrimSpace(token)
	return token, token != ""
}
