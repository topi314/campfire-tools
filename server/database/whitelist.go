package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/lib/pq"
)

func (d *Database) AddWhitelistedUser(ctx context.Context, userID, note string, addedBy *string) error {
	query := `
		INSERT INTO whitelisted_users (whitelisted_user_id, whitelisted_user_note, whitelisted_user_added_by)
		VALUES ($1, $2, $3)
		ON CONFLICT (whitelisted_user_id) DO UPDATE
		SET whitelisted_user_note = EXCLUDED.whitelisted_user_note
	`

	if _, err := d.db.ExecContext(ctx, query, userID, note, addedBy); err != nil {
		return fmt.Errorf("failed to add whitelisted user: %w", err)
	}

	return nil
}

// SeedWhitelistedUsers inserts the given user IDs without overwriting existing entries.
func (d *Database) SeedWhitelistedUsers(ctx context.Context, userIDs []string) (int64, error) {
	query := `
		INSERT INTO whitelisted_users (whitelisted_user_id)
		SELECT unnest($1::VARCHAR[])
		ON CONFLICT DO NOTHING
	`

	res, err := d.db.ExecContext(ctx, query, pq.Array(userIDs))
	if err != nil {
		return 0, fmt.Errorf("failed to seed whitelisted users: %w", err)
	}

	return res.RowsAffected()
}

func (d *Database) RemoveWhitelistedUser(ctx context.Context, userID string) error {
	query := `
		DELETE FROM whitelisted_users
		WHERE whitelisted_user_id = $1
	`

	if _, err := d.db.ExecContext(ctx, query, userID); err != nil {
		return fmt.Errorf("failed to remove whitelisted user: %w", err)
	}

	return nil
}

func (d *Database) IsUserWhitelisted(ctx context.Context, userID string) (bool, error) {
	query := `
		SELECT 1
		FROM whitelisted_users
		WHERE whitelisted_user_id = $1
	`

	var exists int
	if err := d.db.GetContext(ctx, &exists, query, userID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, fmt.Errorf("failed to check whitelisted user: %w", err)
	}

	return true, nil
}

func (d *Database) GetWhitelistedUsers(ctx context.Context) ([]WhitelistedUserWithDiscordUser, error) {
	query := `
		SELECT
			whitelisted_users.*,
			COALESCE(u.discord_user_username, '')     AS whitelisted_user_username,
			COALESCE(u.discord_user_display_name, '') AS whitelisted_user_display_name,
			COALESCE(u.discord_user_avatar_url, '')   AS whitelisted_user_avatar_url,
			COALESCE(a.discord_user_display_name, '') AS whitelisted_user_added_by_name
		FROM whitelisted_users
		LEFT JOIN discord_users u ON u.discord_user_id = whitelisted_user_id
		LEFT JOIN discord_users a ON a.discord_user_id = whitelisted_user_added_by
		ORDER BY whitelisted_user_added_at
	`

	var users []WhitelistedUserWithDiscordUser
	if err := d.db.SelectContext(ctx, &users, query); err != nil {
		return nil, fmt.Errorf("failed to get whitelisted users: %w", err)
	}

	return users, nil
}
