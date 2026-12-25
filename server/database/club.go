package database

import (
	"context"
	"fmt"

	"github.com/topi314/campfire-tools/server/database/dbsqlc"
)

// InsertClubs creates or updates the clubs in one transaction, and keeps their member counts of today.
func (d *Database) InsertClubs(ctx context.Context, clubs []Club) error {
	return d.InTx(ctx, func(q *dbsqlc.Queries) error {
		for _, club := range clubs {
			if err := q.UpsertClub(ctx, dbsqlc.UpsertClubParams{
				ID:                           club.ID,
				Name:                         club.Name,
				AvatarURL:                    club.AvatarURL,
				CreatorID:                    club.CreatorID,
				CreatedByCommunityAmbassador: club.CreatedByCommunityAmbassador,
				RawJSON:                      club.RawJSON,
			}); err != nil {
				return fmt.Errorf("failed to create or update club: %w", err)
			}
			if err := q.SaveClubMemberCount(ctx, club.ID); err != nil {
				return fmt.Errorf("failed to save club member count: %w", err)
			}
		}
		return nil
	})
}
