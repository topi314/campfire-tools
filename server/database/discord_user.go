package database

import (
	"context"
	"fmt"

	"github.com/lib/pq"
)

func (d *Database) UpsertDiscordUser(ctx context.Context, user DiscordUser) error {
	query := `
		INSERT INTO discord_users (discord_user_id, discord_user_username, discord_user_display_name, discord_user_avatar_url)
		VALUES (:discord_user_id, :discord_user_username, :discord_user_display_name, :discord_user_avatar_url)
		ON CONFLICT (discord_user_id) DO UPDATE
		SET discord_user_username = EXCLUDED.discord_user_username,
		    discord_user_display_name = EXCLUDED.discord_user_display_name,
		    discord_user_avatar_url = EXCLUDED.discord_user_avatar_url,
		    discord_user_imported_at = now()
	`

	if _, err := d.db.NamedExecContext(ctx, query, user); err != nil {
		return fmt.Errorf("failed to upsert discord user: %w", err)
	}

	return nil
}

func (d *Database) AddDiscordUserPinnedClub(ctx context.Context, userID, clubID string) error {
	query := `
		INSERT INTO discord_user_pinned_clubs (discord_user_pinned_club_user_id, discord_user_pinned_club_club_id, discord_user_pinned_club_position)
		-- New pins go to the end.
		VALUES ($1::varchar, $2, (SELECT COALESCE(MAX(discord_user_pinned_club_position), 0) + 1 FROM discord_user_pinned_clubs WHERE discord_user_pinned_club_user_id = $1::varchar))
		ON CONFLICT DO NOTHING
	`

	if _, err := d.db.ExecContext(ctx, query, userID, clubID); err != nil {
		return fmt.Errorf("failed to add pinned club for discord user: %w", err)
	}

	return nil
}

func (d *Database) RemoveDiscordUserPinnedClub(ctx context.Context, userID, clubID string) error {
	query := `
		DELETE FROM discord_user_pinned_clubs
		WHERE discord_user_pinned_club_user_id = $1 AND discord_user_pinned_club_club_id = $2
	`

	if _, err := d.db.ExecContext(ctx, query, userID, clubID); err != nil {
		return fmt.Errorf("failed to remove pinned club for discord user: %w", err)
	}

	return nil
}

func (d *Database) GetDiscordUserPinnedClubs(ctx context.Context, userID string) ([]string, error) {
	query := `
		SELECT discord_user_pinned_club_club_id
		FROM discord_user_pinned_clubs
		WHERE discord_user_pinned_club_user_id = $1
		ORDER BY discord_user_pinned_club_position, discord_user_pinned_club_pinned_at
	`

	var clubIDs []string
	if err := d.db.SelectContext(ctx, &clubIDs, query, userID); err != nil {
		return nil, fmt.Errorf("failed to get pinned clubs for discord user: %w", err)
	}

	return clubIDs, nil
}

// SetDiscordUserPinnedClubOrder saves the order of the pinned clubs of a user. Pinned clubs missing from clubIDs go
// after the given ones, in their old order.
func (d *Database) SetDiscordUserPinnedClubOrder(ctx context.Context, userID string, clubIDs []string) error {
	tx, err := d.db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to start transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	if _, err = tx.ExecContext(ctx, `
		UPDATE discord_user_pinned_clubs
		SET discord_user_pinned_club_position = cardinality($2::varchar[]) + discord_user_pinned_club_position
		WHERE discord_user_pinned_club_user_id = $1
		  AND NOT discord_user_pinned_club_club_id = ANY ($2::varchar[])
	`, userID, pq.Array(clubIDs)); err != nil {
		return fmt.Errorf("failed to move the other pinned clubs: %w", err)
	}

	if _, err = tx.ExecContext(ctx, `
		UPDATE discord_user_pinned_clubs p
		SET discord_user_pinned_club_position = o.position
		FROM unnest($2::varchar[]) WITH ORDINALITY AS o(club_id, position)
		WHERE p.discord_user_pinned_club_user_id = $1
		  AND p.discord_user_pinned_club_club_id = o.club_id
	`, userID, pq.Array(clubIDs)); err != nil {
		return fmt.Errorf("failed to save the order of pinned clubs: %w", err)
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}
	return nil
}
