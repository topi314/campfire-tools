package server

import (
	"strings"
	"testing"
	"time"

	"github.com/topi314/campfire-tools/server/database/dbsqlc"
)

func TestRemainingTokens(t *testing.T) {
	now := time.Now()
	tokens := []dbsqlc.CampfireToken{
		{ID: 1, Email: "soon@example.com", ExpiresAt: now.Add(time.Hour)},
		{ID: 2, Email: "later@example.com", ExpiresAt: now.Add(48 * time.Hour)},
	}

	// After the first one expires, only the second is left.
	got := remainingTokens(tokens, tokens[0].ExpiresAt)
	if !strings.Contains(got, "later@example.com") || strings.Contains(got, "soon@example.com") {
		t.Errorf("remainingTokens after the first = %q, want only the second token", got)
	}

	// After the last one there is nothing left, which has to stand out.
	if got := remainingTokens(tokens, tokens[1].ExpiresAt); !strings.Contains(got, "No other Campfire token") {
		t.Errorf("remainingTokens after the last = %q, want the warning", got)
	}
}
