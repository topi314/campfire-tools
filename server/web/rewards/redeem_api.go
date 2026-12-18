package rewards

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/topi314/campfire-tools/server/database"
	"github.com/topi314/campfire-tools/server/web/models"
)

// RedeemCode is what the redeem page shows for a reward link.
type RedeemCode struct {
	Code string `json:"code"`
	// StoreURL opens the redemption page of the web store with the code filled in.
	StoreURL string `json:"storeUrl"`
}

// LookupRedeemCode finds the reward code of a reward link and counts the visit. It returns nil when the link is unknown.
func LookupRedeemCode(ctx context.Context, db *database.Database, redeemCode string) (*RedeemCode, error) {
	if redeemCode == "" {
		return nil, nil
	}

	code, err := db.GetRewardCodeByRedeemCodeAndIncreaseVisitedCount(ctx, redeemCode)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get reward code by redeem code: %w", err)
	}

	return &RedeemCode{
		Code:     code.Code,
		StoreURL: models.CodeURL(code.Code),
	}, nil
}

// RedeemAPI answers GET /api/web/redeem?code=... for the redeem page. Both the tracker and the rewards site serve it,
// since the redeem page is part of the same website.
func RedeemAPI(db *database.Database) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		code, err := LookupRedeemCode(ctx, db, r.URL.Query().Get("code"))
		if err != nil {
			slog.ErrorContext(ctx, "Failed to look up redeem code", slog.Any("err", err))
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to look up the reward"})
			return
		}
		if code == nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "This reward link is not valid"})
			return
		}

		writeJSON(w, http.StatusOK, code)
	}
}

// webMe is the logged-out answer of GET /api/web/me. Nobody logs in on the rewards site, but the website asks anyway.
func webMe(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"user":  nil,
		"admin": false,
		"settings": map[string]string{
			"timezone":  "",
			"hourCycle": "",
			"theme":     "system",
		},
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Debug("Failed to write JSON response", slog.Any("err", err))
	}
}
