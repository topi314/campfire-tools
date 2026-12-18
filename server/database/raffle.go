package database

import (
	"context"
	"fmt"

	"github.com/topi314/campfire-tools/server/database/dbsqlc"
)

// RunRaffleDraw holds the raffle row so two people cannot draw the same person.
// Anyone already drawn and still current, or already confirmed, is left out of this draw.
func (d *Database) RunRaffleDraw(ctx context.Context, raffleID int, draw func(existing []RaffleWinner) ([]string, error)) error {
	return d.InTx(ctx, func(q *dbsqlc.Queries) error {
		if err := q.LockRaffle(ctx, raffleID); err != nil {
			return fmt.Errorf("failed to lock raffle: %w", err)
		}

		existing, err := q.GetRaffleWinnersForDraw(ctx, raffleID)
		if err != nil {
			return fmt.Errorf("failed to read raffle winners: %w", err)
		}

		locked := make(map[string]struct{}, len(existing))
		for _, row := range existing {
			if row.Confirmed || !row.Past {
				locked[row.MemberID] = struct{}{}
			}
		}

		memberIDs, err := draw(existing)
		if err != nil {
			return err
		}

		filtered := make([]string, 0, len(memberIDs))
		seen := make(map[string]struct{}, len(memberIDs))
		for _, memberID := range memberIDs {
			if _, ok := locked[memberID]; ok {
				continue
			}
			if _, ok := seen[memberID]; ok {
				continue
			}
			seen[memberID] = struct{}{}
			filtered = append(filtered, memberID)
		}

		if err = q.DeleteCurrentRaffleWinners(ctx, raffleID); err != nil {
			return fmt.Errorf("failed to clear current raffle winners: %w", err)
		}
		if err = q.MarkCurrentRaffleWinnersAsPast(ctx, raffleID); err != nil {
			return fmt.Errorf("failed to keep confirmed raffle winners: %w", err)
		}
		for _, memberID := range filtered {
			if err = q.AddRaffleWinner(ctx, dbsqlc.AddRaffleWinnerParams{ID: raffleID, WinnerMemberID: memberID}); err != nil {
				return fmt.Errorf("failed to insert raffle winner: %w", err)
			}
		}
		return nil
	})
}
