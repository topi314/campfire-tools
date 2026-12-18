package tracker

import (
	"log/slog"
	"net/http"
	"strconv"

	"github.com/yeqown/go-qrcode/v2"
	"github.com/yeqown/go-qrcode/writer/standard"

	"github.com/topi314/campfire-tools/internal/xio"
	"github.com/topi314/campfire-tools/server/auth"
	"github.com/topi314/campfire-tools/server/web/models"
)

// TrackerRewardCodeVars is only rendered by the template, never as JSON. The json:"-" tags keep the id fields of the
// embedded models from clashing.
type TrackerRewardCodeVars struct {
	models.Reward     `json:"-"`
	models.RewardCode `json:"-"`
	BackURL           string
	MarkAsUsedURL     string
	MarkAsUnusedURL   string
	URL               string
	RewardCodeURL     string
}

func (h *handler) TrackerRewardCodeQR(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	session := auth.GetSession(r)

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}

	codeID, err := strconv.Atoi(r.PathValue("code_id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}

	if _, err = h.DB.GetReward(ctx, id, session.UserID); err != nil {
		slog.ErrorContext(ctx, "Failed to get reward ", slog.String("err", err.Error()))
		http.Error(w, "Failed to get reward", http.StatusInternalServerError)
		return
	}

	code, err := h.DB.GetRewardCode(ctx, codeID)
	if err != nil {
		slog.ErrorContext(ctx, "Failed to get reward codes", slog.String("err", err.Error()))
		http.Error(w, "Failed to get reward codes", http.StatusInternalServerError)
		return
	}
	// The reward check above is only worth something when the code belongs to that reward.
	if code.RewardID != id {
		http.NotFound(w, r)
		return
	}

	qr, err := qrcode.New(models.RewardCodeURL(h.Cfg.Server.PublicRewardsURL, code.RedeemCode))
	if err != nil {
		slog.ErrorContext(ctx, "Failed to create qrcode", slog.String("err", err.Error()))
		http.Error(w, "Failed to create qrcode", http.StatusInternalServerError)
		return
	}

	qrW := standard.NewWithWriter(xio.NewResponseWriteCloser(w), standard.WithLogoImage(h.Logo),
		standard.WithBgTransparent(),
		standard.WithBuiltinImageEncoder(standard.PNG_FORMAT),
		standard.WithLogoSafeZone(),
		standard.WithLogoSizeMultiplier(2),
	)

	defer func() {
		_ = qrW.Close()
	}()
	if err = qr.Save(qrW); err != nil {
		slog.ErrorContext(ctx, "Failed to save qrcode", slog.String("err", err.Error()))
	}
}
