package database

import (
	"context"
	"fmt"
	"slices"

	"github.com/topi314/campfire-tools/server/database/dbsqlc"
)

const batchSize = 10_000

// InsertEventRSVPs creates or updates the RSVPs in one transaction, batchSize at a time.
func (d *Database) InsertEventRSVPs(ctx context.Context, rsvps []EventRSVP) error {
	if len(rsvps) == 0 {
		return nil
	}
	return d.InTx(ctx, func(q *dbsqlc.Queries) error {
		return insertEventRSVPs(ctx, q, rsvps)
	})
}

func insertEventRSVPs(ctx context.Context, q *dbsqlc.Queries, rsvps []EventRSVP) error {
	for chunk := range slices.Chunk(rsvps, batchSize) {
		params := dbsqlc.UpsertEventRSVPsParams{
			EventIds:  make([]string, len(chunk)),
			MemberIds: make([]string, len(chunk)),
			Statuses:  make([]string, len(chunk)),
		}
		for i, rsvp := range chunk {
			params.EventIds[i] = rsvp.EventID
			params.MemberIds[i] = rsvp.MemberID
			params.Statuses[i] = rsvp.Status
		}
		if err := q.UpsertEventRSVPs(ctx, params); err != nil {
			return fmt.Errorf("failed to insert event RSVPs: %w", err)
		}
	}
	return nil
}
