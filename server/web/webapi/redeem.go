package webapi

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
)

// redeemCode is what the redeem page shows for a reward link.
type redeemCode struct {
	Code string `json:"code"`
	// StoreURL opens the redemption page of the web store with the code filled in.
	StoreURL string `json:"storeUrl"`
}

// WebRedeem answers GET /api/web/redeem?code=... for the redeem page. Both the tracker and the rewards site serve it,
// since the redeem page is part of the same website.
func (h *handler) redeem(w http.ResponseWriter, r *http.Request) {
	code, err := h.lookupRedeemCode(r.Context(), r.URL.Query().Get("code"))
	if err != nil {
		writeServerError(w, r, "Failed to look up the reward", err)
		return
	}
	if code == nil {
		writeError(w, http.StatusNotFound, "This reward link is not valid")
		return
	}
	writeJSON(w, http.StatusOK, code)
}

// lookupRedeemCode finds the reward code of a reward link and counts the visit. It returns nil when the link is unknown.
func (h *handler) lookupRedeemCode(ctx context.Context, redeem string) (*redeemCode, error) {
	if redeem == "" {
		return nil, nil
	}

	code, err := h.DB.GetRewardCodeByRedeemCodeAndIncreaseVisitedCount(ctx, redeem)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get reward code by redeem code: %w", err)
	}

	return &redeemCode{
		Code:     code.Code,
		StoreURL: CodeURL(code.Code),
	}, nil
}
