package database

import (
	"context"
	"fmt"

	"github.com/topi314/campfire-tools/server/database/dbsqlc"
)

// SetDiscordUserPinnedClubOrder saves the order of the pinned clubs of a user. Pinned clubs missing from clubIDs go
// after the given ones, in their old order.
func (d *Database) SetDiscordUserPinnedClubOrder(ctx context.Context, userID string, clubIDs []string) error {
	return d.InTx(ctx, func(q *dbsqlc.Queries) error {
		if err := q.MovePinnedClubsBehind(ctx, dbsqlc.MovePinnedClubsBehindParams{
			UserID:  userID,
			ClubIds: clubIDs,
		}); err != nil {
			return fmt.Errorf("failed to move the other pinned clubs: %w", err)
		}

		if err := q.SetPinnedClubPositions(ctx, dbsqlc.SetPinnedClubPositionsParams{
			UserID:  userID,
			ClubIds: clubIDs,
		}); err != nil {
			return fmt.Errorf("failed to save the order of pinned clubs: %w", err)
		}
		return nil
	})
}
