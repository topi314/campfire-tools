package webapi

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/topi314/campfire-tools/internal/xio"
	"github.com/topi314/campfire-tools/server/auth"
	"github.com/topi314/campfire-tools/server/database"
	"github.com/topi314/campfire-tools/server/database/dbsqlc"
	"github.com/yeqown/go-qrcode/v2"
	"github.com/yeqown/go-qrcode/writer/standard"
)

func CodeURL(code string) string {
	return fmt.Sprintf("https://store.pokemongo.com/offer-redemption?passcode=%s", code)
}

func RewardCodeURL(publicURL string, code string) string {
	return fmt.Sprintf("%s/redeem?code=%s", publicURL, code)
}

func NewRewardCode(code dbsqlc.GetRewardCodeRow, importedBy database.DiscordUser, redeemedBy *database.DiscordUser) RewardCode {
	var user *DiscordUser
	if redeemedBy != nil {
		u := NewDiscordUser(*redeemedBy)
		user = &u
	}
	return RewardCode{
		ID:           code.ID,
		Code:         code.Code,
		QRURL:        fmt.Sprintf("/api/web/rewards/%d/codes/%d/qr", code.RewardID, code.ID),
		ImportedAt:   code.ImportedAt,
		ImportedBy:   NewDiscordUser(importedBy),
		RedeemCode:   code.RedeemCode,
		RedeemedAt:   code.RedeemedAt,
		RedeemedBy:   user,
		VisitedCount: code.VisitedCount,
	}
}

type RewardCode struct {
	ID           int          `json:"id"`
	Code         string       `json:"code"`
	QRURL        string       `json:"qrUrl"`
	ImportedAt   time.Time    `json:"importedAt"`
	ImportedBy   DiscordUser  `json:"importedBy"`
	RedeemCode   string       `json:"redeemCode"`
	RedeemedAt   *time.Time   `json:"redeemedAt"`
	RedeemedBy   *DiscordUser `json:"redeemedBy"`
	VisitedCount int          `json:"visitedCount"`
}

func (c RewardCode) IsRedeemed() bool {
	return c.RedeemedAt != nil
}

func (c RewardCode) RedeemCodeURL() string {
	return CodeURL(c.Code)
}

func (h *handler) getRewardCodeQR(w http.ResponseWriter, r *http.Request) {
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

	if _, err = h.DB.GetReward(ctx, dbsqlc.GetRewardParams{ID: id, UserID: session.UserID}); err != nil {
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

	qr, err := qrcode.New(RewardCodeURL(h.Cfg.Server.PublicRewardsURL, code.RedeemCode))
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

// rewardCodeView is a reward code with the links the website shows for it.
type rewardCodeView struct {
	RewardCode
	// StoreURL opens the redemption page of the web store with the code filled in.
	StoreURL string `json:"storeUrl"`
	// RewardURL is the public link to the redeem page, the one in the QR code.
	RewardURL string `json:"rewardUrl"`
}

type rewardHandOut struct {
	Reward Reward `json:"reward"`
	// Code is the next code to hand out, null when all are handed out.
	Code *rewardCodeView `json:"code"`
}

func (h *handler) newRewardCode(code dbsqlc.GetRewardCodeRow) rewardCodeView {
	var redeemedBy *database.DiscordUser
	if code.RedeemerID != nil {
		redeemedBy = &database.DiscordUser{
			ID:          *code.RedeemerID,
			Username:    *code.RedeemerUsername,
			DisplayName: *code.RedeemerDisplayName,
			AvatarURL:   *code.RedeemerAvatarUrl,
		}
	}
	importedBy := database.DiscordUser{
		ID:          code.ImporterID,
		Username:    code.ImporterUsername,
		DisplayName: code.ImporterDisplayName,
		AvatarURL:   code.ImporterAvatarUrl,
	}
	return rewardCodeView{
		RewardCode: NewRewardCode(code, importedBy, redeemedBy),
		StoreURL:   CodeURL(code.Code),
		RewardURL:  RewardCodeURL(h.Cfg.Server.PublicRewardsURL, code.RedeemCode),
	}
}

// rewardCodeView loads a code of the reward in the path, or answers 404.
func (h *handler) loadRewardCode(w http.ResponseWriter, r *http.Request, rewardID int) (*dbsqlc.GetRewardCodeRow, bool) {
	codeID, err := strconv.Atoi(r.PathValue("code_id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "Code not found")
		return nil, false
	}

	code, err := h.DB.GetRewardCode(r.Context(), codeID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "Code not found")
			return nil, false
		}
		writeServerError(w, r, "Failed to load the code", err)
		return nil, false
	}
	// The reward check only covers the reward in the path, so the code must belong to it.
	if code.RewardID != rewardID {
		writeError(w, http.StatusNotFound, "Code not found")
		return nil, false
	}
	return &code, true
}

// getRewardHandOut returns the next code to hand out: the newest one nobody got yet, like the old codes page.
func (h *handler) getRewardHandOut(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	reward, ok := h.loadReward(w, r, session.UserID)
	if !ok {
		return
	}

	codes, err := h.DB.GetRewardCodes(r.Context(), dbsqlc.GetRewardCodesParams{ID: reward.Reward.ID, Filter: "unredeemed"})
	if err != nil {
		writeServerError(w, r, "Failed to load the codes", err)
		return
	}

	res := rewardHandOut{Reward: NewReward(*reward)}
	if len(codes) > 0 {
		code := h.newRewardCode(dbsqlc.GetRewardCodeRow(codes[0]))
		res.Code = &code
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) markRewardCodeUsed(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	h.setRewardCodeRedeemed(w, r, &now)
}

func (h *handler) markRewardCodeUnused(w http.ResponseWriter, r *http.Request) {
	h.setRewardCodeRedeemed(w, r, nil)
}

// setRewardCodeRedeemed marks a code as handed out by the logged-in user (at != nil) or as not handed out, and
// returns the code.
func (h *handler) setRewardCodeRedeemed(w http.ResponseWriter, r *http.Request, at *time.Time) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	reward, ok := h.loadReward(w, r, session.UserID)
	if !ok {
		return
	}
	code, ok := h.loadRewardCode(w, r, reward.Reward.ID)
	if !ok {
		return
	}

	var by *string
	if at != nil {
		by = &session.UserID
	}
	ctx := r.Context()
	if err := h.DB.UpdateRewardCodeRedeemed(ctx, dbsqlc.UpdateRewardCodeRedeemedParams{ID: code.ID, RedeemedAt: at, RedeemedBy: by}); err != nil {
		writeServerError(w, r, "Failed to update the code", err)
		return
	}

	updated, err := h.DB.GetRewardCode(ctx, code.ID)
	if err != nil {
		writeServerError(w, r, "Failed to load the code", err)
		return
	}
	writeJSON(w, http.StatusOK, h.newRewardCode(updated))
}

func (h *handler) deleteRewardCode(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	reward, ok := h.loadReward(w, r, session.UserID)
	if !ok {
		return
	}
	code, ok := h.loadRewardCode(w, r, reward.Reward.ID)
	if !ok {
		return
	}

	if err := h.DB.DeleteRewardCode(r.Context(), code.ID); err != nil {
		writeServerError(w, r, "Failed to delete the code", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
