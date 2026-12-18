package database

import (
	"context"
	"fmt"
	"time"

	"github.com/topi314/campfire-tools/server/database/dbsqlc"
)

// APITokenWithUsage is a token with its requests per route and their sum.
type APITokenWithUsage struct {
	dbsqlc.ApiToken
	Requests   int
	LastUsedAt *time.Time
	Usage      []dbsqlc.ApiTokenUsage
}

// GetAPITokens returns all tokens with their usage, active ones first.
func (d *Database) GetAPITokens(ctx context.Context) ([]APITokenWithUsage, error) {
	tokens, err := d.ListAPITokens(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get api tokens: %w", err)
	}

	usage, err := d.ListAPITokenUsage(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get api token usage: %w", err)
	}

	byToken := make(map[int][]dbsqlc.ApiTokenUsage, len(tokens))
	for _, u := range usage {
		byToken[u.TokenID] = append(byToken[u.TokenID], u)
	}

	withUsage := make([]APITokenWithUsage, len(tokens))
	for i, token := range tokens {
		t := APITokenWithUsage{ApiToken: token, Usage: byToken[token.ID]}
		for _, u := range t.Usage {
			t.Requests += u.Count
			if t.LastUsedAt == nil || u.LastUsedAt.After(*t.LastUsedAt) {
				t.LastUsedAt = &u.LastUsedAt
			}
		}
		withUsage[i] = t
	}

	return withUsage, nil
}
