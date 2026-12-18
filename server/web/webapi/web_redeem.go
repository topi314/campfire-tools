package webapi

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"

	"github.com/topi314/campfire-tools/server"
	"github.com/topi314/campfire-tools/server/web/models"
)

// RewardsRoutes serves the rewards site: the redeem page of the website, which people reach by scanning the QR code
// of a reward, and the little of the API it needs. Nobody logs in there.
func RewardsRoutes(srv *server.Server) http.Handler {
	h := &handler{Server: srv}

	mux := http.NewServeMux()

	// The redeem page is all there is.
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/redeem", http.StatusFound)
	})

	// The website asks who is logged in on every page, and on this site it is nobody.
	mux.HandleFunc("GET /api/web/me", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, webMe{Settings: webSettings{Theme: "system"}})
	})
	mux.HandleFunc("GET /api/web/redeem", h.WebRedeem)
	mux.HandleFunc("/api/web/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "Not found")
	})

	mux.Handle("/", websiteHandler())

	return mux
}

// redeemCode is what the redeem page shows for a reward link.
type redeemCode struct {
	Code string `json:"code"`
	// StoreURL opens the redemption page of the web store with the code filled in.
	StoreURL string `json:"storeUrl"`
}

// WebRedeem answers GET /api/web/redeem?code=... for the redeem page. Both the tracker and the rewards site serve it,
// since the redeem page is part of the same website.
func (h *handler) WebRedeem(w http.ResponseWriter, r *http.Request) {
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
		StoreURL: models.CodeURL(code.Code),
	}, nil
}
