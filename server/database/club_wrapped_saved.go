package database

import (
	"context"
	"fmt"
	"time"
)

// SavedWrapped describes the Wrapped that is saved for a club and year, without its content.
type SavedWrapped struct {
	ClubID        string    `db:"club_wrapped_club_id"`
	Year          int       `db:"club_wrapped_year"`
	Version       int64     `db:"club_wrapped_version"`
	SavedAt       time.Time `db:"club_wrapped_saved_at"`
	HasPoster     bool      `db:"has_poster"`
	SavedBy       *string   `db:"club_wrapped_saved_by"`
	SavedByName   *string   `db:"discord_user_display_name"`
	ClubName      string    `db:"club_name"`
	ClubAvatarURL string    `db:"club_avatar_url"`
}

const savedWrappedQuery = `
	SELECT club_wrapped_club_id,
		club_wrapped_year,
		club_wrapped_version,
		club_wrapped_saved_at,
		club_wrapped_poster IS NOT NULL AS has_poster,
		club_wrapped_saved_by,
		discord_users.discord_user_display_name,
		clubs.club_name,
		clubs.club_avatar_url
	FROM club_wrapped
	JOIN clubs ON clubs.club_id = club_wrapped_club_id
	LEFT JOIN discord_users ON discord_users.discord_user_id = club_wrapped_saved_by
`

// GetSavedWrappeds returns what is saved for all clubs, the newest first.
func (d *Database) GetSavedWrappeds(ctx context.Context) ([]SavedWrapped, error) {
	var saved []SavedWrapped
	if err := d.db.SelectContext(ctx, &saved, savedWrappedQuery+" ORDER BY club_wrapped_saved_at DESC"); err != nil {
		return nil, fmt.Errorf("failed to get saved wrappeds: %w", err)
	}

	return saved, nil
}

// GetSavedWrapped returns sql.ErrNoRows when nothing is saved for the club and year.
func (d *Database) GetSavedWrapped(ctx context.Context, clubID string, year int) (*SavedWrapped, error) {
	var saved SavedWrapped
	if err := d.db.GetContext(ctx, &saved, savedWrappedQuery+" WHERE club_wrapped_club_id = $1 AND club_wrapped_year = $2", clubID, year); err != nil {
		return nil, fmt.Errorf("failed to get saved wrapped: %w", err)
	}

	return &saved, nil
}

// GetSavedWrappedProject returns the saved project as JSON.
func (d *Database) GetSavedWrappedProject(ctx context.Context, clubID string, year int) (string, error) {
	query := `
		SELECT club_wrapped_project
		FROM club_wrapped
		WHERE club_wrapped_club_id = $1 AND club_wrapped_year = $2
	`

	var project string
	if err := d.db.GetContext(ctx, &project, query, clubID, year); err != nil {
		return "", fmt.Errorf("failed to get saved wrapped project: %w", err)
	}

	return project, nil
}

// GetSavedWrappedPoster returns the title picture as JPEG.
func (d *Database) GetSavedWrappedPoster(ctx context.Context, clubID string, year int) ([]byte, error) {
	query := `
		SELECT club_wrapped_poster
		FROM club_wrapped
		WHERE club_wrapped_club_id = $1 AND club_wrapped_year = $2 AND club_wrapped_poster IS NOT NULL
	`

	var poster []byte
	if err := d.db.GetContext(ctx, &poster, query, clubID, year); err != nil {
		return nil, fmt.Errorf("failed to get saved wrapped poster: %w", err)
	}

	return poster, nil
}

// SaveWrapped saves the project for the club and year. It replaces the saved one only when that still has the
// version the user has seen, which is 0 for none. Otherwise it returns false and changes nothing.
func (d *Database) SaveWrapped(ctx context.Context, clubID string, year int, seenVersion int64, project string, poster []byte, userID string) (bool, error) {
	query := `
		INSERT INTO club_wrapped (club_wrapped_club_id, club_wrapped_year, club_wrapped_project, club_wrapped_poster, club_wrapped_saved_by)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (club_wrapped_club_id, club_wrapped_year) DO UPDATE
		SET club_wrapped_version = DEFAULT,
			club_wrapped_project = EXCLUDED.club_wrapped_project,
			club_wrapped_poster = EXCLUDED.club_wrapped_poster,
			club_wrapped_saved_by = EXCLUDED.club_wrapped_saved_by,
			club_wrapped_saved_at = now()
		WHERE club_wrapped.club_wrapped_version = $6
	`

	res, err := d.db.ExecContext(ctx, query, clubID, year, project, poster, userID, seenVersion)
	if err != nil {
		return false, fmt.Errorf("failed to save wrapped: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("failed to save wrapped: %w", err)
	}

	return rows > 0, nil
}

func (d *Database) DeleteSavedWrapped(ctx context.Context, clubID string, year int) error {
	query := `
		DELETE FROM club_wrapped
		WHERE club_wrapped_club_id = $1 AND club_wrapped_year = $2
	`

	if _, err := d.db.ExecContext(ctx, query, clubID, year); err != nil {
		return fmt.Errorf("failed to delete saved wrapped: %w", err)
	}

	return nil
}
