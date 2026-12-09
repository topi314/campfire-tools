package database

import (
	"context"
	"fmt"
	"slices"

	"github.com/jmoiron/sqlx"
)

const batchSize = 10_000

func (d *Database) InsertEventRSVPs(ctx context.Context, rsvps []EventRSVP) error {
	if len(rsvps) == 0 {
		return nil
	}
	return d.inTx(ctx, func(tx *sqlx.Tx) error {
		return insertEventRSVPs(ctx, tx, rsvps)
	})
}

func insertEventRSVPs(ctx context.Context, tx *sqlx.Tx, rsvps []EventRSVP) error {
	for chunk := range slices.Chunk(rsvps, batchSize) {
		query := `
			INSERT INTO event_rsvps (event_rsvp_event_id, event_rsvp_member_id, event_rsvp_status, event_rsvp_imported_at)
			VALUES (:event_rsvp_event_id, :event_rsvp_member_id, :event_rsvp_status, now())
			ON CONFLICT (event_rsvp_event_id, event_rsvp_member_id) DO UPDATE SET
				event_rsvp_status = EXCLUDED.event_rsvp_status,
				event_rsvp_imported_at = now()
			`

		if _, err := tx.NamedExecContext(ctx, query, chunk); err != nil {
			return fmt.Errorf("failed to insert event RSVPs: %w", err)
		}
	}
	return nil
}
