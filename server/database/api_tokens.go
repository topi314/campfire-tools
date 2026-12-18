package database

import (
	"context"
	"fmt"
	"time"
)

type APIToken struct {
	ID        int64      `db:"api_token_id"`
	Hash      string     `db:"api_token_hash"`
	Prefix    string     `db:"api_token_prefix"`
	Comment   string     `db:"api_token_comment"`
	CreatedAt time.Time  `db:"api_token_created_at"`
	RevokedAt *time.Time `db:"api_token_revoked_at"`
}

type APITokenWithUsage struct {
	APIToken
	Requests   int64      `db:"api_token_requests"`
	LastUsedAt *time.Time `db:"api_token_last_used_at"`
	Usage      []APITokenUsage
}

type APITokenUsage struct {
	TokenID    int64     `db:"api_token_usage_token_id"`
	Path       string    `db:"api_token_usage_path"`
	Count      int64     `db:"api_token_usage_count"`
	LastUsedAt time.Time `db:"api_token_usage_last_used_at"`
}

func (d *Database) CreateAPIToken(ctx context.Context, hash, prefix, comment string) error {
	query := `
		INSERT INTO api_tokens (api_token_hash, api_token_prefix, api_token_comment)
		VALUES ($1, $2, $3)
	`

	if _, err := d.db.ExecContext(ctx, query, hash, prefix, comment); err != nil {
		return fmt.Errorf("failed to create api token: %w", err)
	}

	return nil
}

// GetAPITokens returns all tokens with their usage, active ones first.
func (d *Database) GetAPITokens(ctx context.Context) ([]APITokenWithUsage, error) {
	query := `
		SELECT
			api_tokens.*,
			COALESCE(u.requests, 0) AS api_token_requests,
			u.last_used_at          AS api_token_last_used_at
		FROM api_tokens
		LEFT JOIN (
			SELECT
				api_token_usage_token_id          AS token_id,
				SUM(api_token_usage_count)        AS requests,
				MAX(api_token_usage_last_used_at) AS last_used_at
			FROM api_token_usage
			GROUP BY api_token_usage_token_id
		) u ON u.token_id = api_token_id
		ORDER BY api_token_revoked_at IS NOT NULL, api_token_created_at DESC
	`

	var tokens []APITokenWithUsage
	if err := d.db.SelectContext(ctx, &tokens, query); err != nil {
		return nil, fmt.Errorf("failed to get api tokens: %w", err)
	}

	var usage []APITokenUsage
	if err := d.db.SelectContext(ctx, &usage, `SELECT * FROM api_token_usage ORDER BY api_token_usage_count DESC, api_token_usage_path`); err != nil {
		return nil, fmt.Errorf("failed to get api token usage: %w", err)
	}

	byToken := make(map[int64][]APITokenUsage, len(tokens))
	for _, u := range usage {
		byToken[u.TokenID] = append(byToken[u.TokenID], u)
	}
	for i := range tokens {
		tokens[i].Usage = byToken[tokens[i].ID]
	}

	return tokens, nil
}

func (d *Database) RevokeAPIToken(ctx context.Context, id int64) error {
	query := `
		UPDATE api_tokens
		SET api_token_revoked_at = now()
		WHERE api_token_id = $1 AND api_token_revoked_at IS NULL
	`

	if _, err := d.db.ExecContext(ctx, query, id); err != nil {
		return fmt.Errorf("failed to revoke api token: %w", err)
	}

	return nil
}

// RegenerateAPIToken gives an active token a new secret, so the old one stops working. The comment and usage stay.
// It returns false when the token doesn't exist or was revoked.
func (d *Database) RegenerateAPIToken(ctx context.Context, id int64, hash, prefix string) (bool, error) {
	query := `
		UPDATE api_tokens
		SET api_token_hash = $2, api_token_prefix = $3
		WHERE api_token_id = $1 AND api_token_revoked_at IS NULL
	`

	res, err := d.db.ExecContext(ctx, query, id, hash, prefix)
	if err != nil {
		return false, fmt.Errorf("failed to regenerate api token: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("failed to regenerate api token: %w", err)
	}

	return n > 0, nil
}

// GetActiveAPIToken returns the token with the given hash, or sql.ErrNoRows when it doesn't exist or was revoked.
func (d *Database) GetActiveAPIToken(ctx context.Context, hash string) (*APIToken, error) {
	query := `
		SELECT *
		FROM api_tokens
		WHERE api_token_hash = $1 AND api_token_revoked_at IS NULL
	`

	var token APIToken
	if err := d.db.GetContext(ctx, &token, query, hash); err != nil {
		return nil, err
	}

	return &token, nil
}

func (d *Database) IncrementAPITokenUsage(ctx context.Context, tokenID int64, path string) error {
	query := `
		INSERT INTO api_token_usage (api_token_usage_token_id, api_token_usage_path, api_token_usage_count)
		VALUES ($1, $2, 1)
		ON CONFLICT (api_token_usage_token_id, api_token_usage_path) DO UPDATE
		SET api_token_usage_count = api_token_usage.api_token_usage_count + 1,
		    api_token_usage_last_used_at = now()
	`

	if _, err := d.db.ExecContext(ctx, query, tokenID, path); err != nil {
		return fmt.Errorf("failed to increment api token usage: %w", err)
	}

	return nil
}
