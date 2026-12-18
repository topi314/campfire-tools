package database

import (
	"context"
	"fmt"

	"github.com/topi314/campfire-tools/internal/xrand"
	"github.com/topi314/campfire-tools/server/database/dbsqlc"
)

// InsertRewardCodes adds the codes to the reward, each with a new redeem code. Codes that exist already are skipped.
func (d *Database) InsertRewardCodes(ctx context.Context, rewardID int, codes []string, userID string) error {
	redeemCodes := make([]string, len(codes))
	for i := range codes {
		redeemCodes[i] = xrand.Code(12)
	}

	if err := d.InsertRewardCodeBatch(ctx, dbsqlc.InsertRewardCodeBatchParams{
		Codes:       codes,
		ID:          rewardID,
		ImportedBy:  userID,
		RedeemCodes: redeemCodes,
	}); err != nil {
		return fmt.Errorf("failed to insert reward codes: %w", err)
	}

	return nil
}

// GetRewardCodeByRedeemCodeAndIncreaseVisitedCount returns the code of a reward link and counts the visit.
func (d *Database) GetRewardCodeByRedeemCodeAndIncreaseVisitedCount(ctx context.Context, redeemCode string) (*dbsqlc.GetRewardCodeByRedeemCodeRow, error) {
	code, err := d.GetRewardCodeByRedeemCode(ctx, redeemCode)
	if err != nil {
		return nil, fmt.Errorf("failed to get reward code by redeem code: %w", err)
	}

	if err = d.IncreaseRewardCodeVisitedCount(ctx, code.ID); err != nil {
		return nil, fmt.Errorf("failed to increase reward code visited count: %w", err)
	}

	return &code, nil
}
