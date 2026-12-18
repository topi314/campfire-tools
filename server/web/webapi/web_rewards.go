package webapi

import (
	"database/sql"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/topi314/campfire-tools/internal/middlewares"
	"github.com/topi314/campfire-tools/server/database"
	"github.com/topi314/campfire-tools/server/web/models"
	"github.com/topi314/campfire-tools/server/web/rewards"
)

func (h *handler) rewardWebRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/web/rewards", h.WebRewards)
	mux.HandleFunc("POST /api/web/rewards", h.WebCreateReward)
	mux.HandleFunc("GET /api/web/rewards/{id}", h.WebReward)
	mux.HandleFunc("PATCH /api/web/rewards/{id}", h.WebUpdateReward)
	mux.HandleFunc("DELETE /api/web/rewards/{id}", h.WebDeleteReward)
	mux.HandleFunc("POST /api/web/rewards/{id}/archive", h.WebArchiveReward)
	mux.HandleFunc("POST /api/web/rewards/{id}/unarchive", h.WebUnarchiveReward)
	mux.HandleFunc("GET /api/web/rewards/{id}/hand-out", h.WebRewardHandOut)
	mux.HandleFunc("POST /api/web/rewards/{id}/codes/{code_id}/mark-used", h.WebRewardCodeMarkUsed)
	mux.HandleFunc("POST /api/web/rewards/{id}/codes/{code_id}/mark-unused", h.WebRewardCodeMarkUnused)
	mux.HandleFunc("DELETE /api/web/rewards/{id}/codes/{code_id}", h.WebDeleteRewardCode)
	// The QR code is a picture, the website shows it with an <img>.
	mux.Handle("GET /api/web/rewards/{id}/codes/{code_id}/qr", middlewares.Cache(http.HandlerFunc(h.WebRewardCodeQR)))

	// The redeem page is public. The rewards site answers the same route.
	mux.HandleFunc("GET /api/web/redeem", rewards.RedeemAPI(h.DB))
}

// webRewardCode is a reward code with the links the website shows for it.
type webRewardCode struct {
	models.RewardCode
	// StoreURL opens the redemption page of the web store with the code filled in.
	StoreURL string `json:"storeUrl"`
	// RewardURL is the public link to the redeem page, the one in the QR code.
	RewardURL string `json:"rewardUrl"`
}

type webRewardDetail struct {
	Reward models.Reward   `json:"reward"`
	Codes  []webRewardCode `json:"codes"`
	Filter string          `json:"filter"`
}

type webRewardHandOut struct {
	Reward models.Reward `json:"reward"`
	// Code is the next code to hand out, null when all are handed out.
	Code *webRewardCode `json:"code"`
}

type webRewardBody struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	// Codes is pasted text with one code per line (commas, semicolons and spaces separate them too).
	Codes string `json:"codes"`
}

var rewardCodeFilters = []string{"all", "redeemed", "unredeemed"}

func (h *handler) newWebRewardCode(code database.RewardCodeWithUser) webRewardCode {
	var redeemedBy *database.DiscordUser
	if code.RedeemedByUser.ID != nil {
		redeemedBy = &database.DiscordUser{
			ID:          *code.RedeemedByUser.ID,
			Username:    *code.RedeemedByUser.Username,
			DisplayName: *code.RedeemedByUser.DisplayName,
			AvatarURL:   *code.RedeemedByUser.AvatarURL,
		}
	}
	return webRewardCode{
		RewardCode: models.NewRewardCode(code.RewardCode, code.ImportedByUser, redeemedBy),
		StoreURL:   models.CodeURL(code.Code),
		RewardURL:  models.RewardCodeURL(h.Cfg.Server.PublicRewardsURL, code.RedeemCode),
	}
}

// webReward loads a reward of the logged-in user (created by them or shared with them), or answers 404.
func (h *handler) webReward(w http.ResponseWriter, r *http.Request, userID string) (*database.Reward, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "Reward not found")
		return nil, false
	}

	reward, err := h.DB.GetReward(r.Context(), id, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "Reward not found")
			return nil, false
		}
		writeServerError(w, r, "Failed to load the reward", err)
		return nil, false
	}
	return reward, true
}

// webRewardCode loads a code of the reward in the path, or answers 404.
func (h *handler) webRewardCode(w http.ResponseWriter, r *http.Request, rewardID int) (*database.RewardCodeWithUser, bool) {
	codeID, err := strconv.Atoi(r.PathValue("code_id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "Code not found")
		return nil, false
	}

	code, err := h.DB.GetRewardCode(r.Context(), codeID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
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
	return code, true
}

// WebRewards lists the rewards of the logged-in user. ?archived=true includes archived ones.
func (h *handler) WebRewards(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}

	all := r.URL.Query().Get("archived") == "true"
	dbRewards, err := h.DB.GetRewards(r.Context(), session.UserID, all)
	if err != nil {
		writeServerError(w, r, "Failed to load rewards", err)
		return
	}

	list := make([]models.Reward, len(dbRewards))
	for i, reward := range dbRewards {
		list[i] = models.NewReward(reward)
	}
	writeJSON(w, http.StatusOK, list)
}

func (h *handler) WebCreateReward(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}

	var body webRewardBody
	if !decodeJSON(w, r, &body) {
		return
	}
	name := strings.TrimSpace(body.Name)
	if name == "" {
		writeError(w, http.StatusBadRequest, "Give the reward a name.")
		return
	}
	codes := parseCodes(body.Codes)
	if len(codes) == 0 {
		writeError(w, http.StatusBadRequest, "Paste at least one code.")
		return
	}

	ctx := r.Context()
	id, err := h.DB.InsertReward(ctx, database.Reward{
		Name:        name,
		Description: strings.TrimSpace(body.Description),
		CreatedBy:   session.UserID,
	})
	if err != nil {
		writeServerError(w, r, "Failed to create the reward", err)
		return
	}

	if err = h.DB.InsertRewardCodes(ctx, id, codes, session.UserID); err != nil {
		writeServerError(w, r, "The reward was created, but adding the codes failed", err)
		return
	}

	reward, err := h.DB.GetReward(ctx, id, session.UserID)
	if err != nil {
		writeServerError(w, r, "Failed to load the reward", err)
		return
	}
	writeJSON(w, http.StatusCreated, models.NewReward(*reward))
}

// WebReward returns a reward with its codes. ?filter= is all, redeemed or unredeemed (the default).
func (h *handler) WebReward(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	reward, ok := h.webReward(w, r, session.UserID)
	if !ok {
		return
	}

	filter := r.URL.Query().Get("filter")
	if !slices.Contains(rewardCodeFilters, filter) {
		filter = "unredeemed"
	}

	codes, err := h.DB.GetRewardCodes(r.Context(), reward.ID, filter)
	if err != nil {
		writeServerError(w, r, "Failed to load the codes", err)
		return
	}

	list := make([]webRewardCode, len(codes))
	for i, code := range codes {
		list[i] = h.newWebRewardCode(code)
	}
	writeJSON(w, http.StatusOK, webRewardDetail{
		Reward: models.NewReward(*reward),
		Codes:  list,
		Filter: filter,
	})
}

// WebUpdateReward saves the name and description and adds the pasted codes, if any.
func (h *handler) WebUpdateReward(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	reward, ok := h.webReward(w, r, session.UserID)
	if !ok {
		return
	}

	var body webRewardBody
	if !decodeJSON(w, r, &body) {
		return
	}
	name := strings.TrimSpace(body.Name)
	if name == "" {
		writeError(w, http.StatusBadRequest, "Give the reward a name.")
		return
	}

	ctx := r.Context()
	if err := h.DB.UpdateReward(ctx, database.Reward{
		ID:          reward.ID,
		Name:        name,
		Description: strings.TrimSpace(body.Description),
	}); err != nil {
		writeServerError(w, r, "Failed to save the reward", err)
		return
	}

	if codes := parseCodes(body.Codes); len(codes) > 0 {
		if err := h.DB.InsertRewardCodes(ctx, reward.ID, codes, session.UserID); err != nil {
			writeServerError(w, r, "The reward was saved, but adding the codes failed", err)
			return
		}
	}

	h.writeWebReward(w, r, reward.ID, session.UserID)
}

func (h *handler) WebArchiveReward(w http.ResponseWriter, r *http.Request) {
	h.setWebRewardArchived(w, r, true)
}

func (h *handler) WebUnarchiveReward(w http.ResponseWriter, r *http.Request) {
	h.setWebRewardArchived(w, r, false)
}

func (h *handler) setWebRewardArchived(w http.ResponseWriter, r *http.Request, archived bool) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "Reward not found")
		return
	}

	if err = h.DB.SetRewardArchived(r.Context(), id, session.UserID, archived); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "Reward not found")
			return
		}
		writeServerError(w, r, "Failed to update the reward", err)
		return
	}

	h.writeWebReward(w, r, id, session.UserID)
}

func (h *handler) WebDeleteReward(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	reward, ok := h.webReward(w, r, session.UserID)
	if !ok {
		return
	}

	if err := h.DB.DeleteReward(r.Context(), reward.ID); err != nil {
		writeServerError(w, r, "Failed to delete the reward", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// WebRewardHandOut returns the next code to hand out: the newest one nobody got yet, like the old codes page.
func (h *handler) WebRewardHandOut(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	reward, ok := h.webReward(w, r, session.UserID)
	if !ok {
		return
	}

	codes, err := h.DB.GetRewardCodes(r.Context(), reward.ID, "unredeemed")
	if err != nil {
		writeServerError(w, r, "Failed to load the codes", err)
		return
	}

	res := webRewardHandOut{Reward: models.NewReward(*reward)}
	if len(codes) > 0 {
		code := h.newWebRewardCode(codes[0])
		res.Code = &code
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) WebRewardCodeMarkUsed(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	h.setWebRewardCodeRedeemed(w, r, &now)
}

func (h *handler) WebRewardCodeMarkUnused(w http.ResponseWriter, r *http.Request) {
	h.setWebRewardCodeRedeemed(w, r, nil)
}

// setWebRewardCodeRedeemed marks a code as handed out by the logged-in user (at != nil) or as not handed out, and
// returns the code.
func (h *handler) setWebRewardCodeRedeemed(w http.ResponseWriter, r *http.Request, at *time.Time) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	reward, ok := h.webReward(w, r, session.UserID)
	if !ok {
		return
	}
	code, ok := h.webRewardCode(w, r, reward.ID)
	if !ok {
		return
	}

	var by *string
	if at != nil {
		by = &session.UserID
	}
	ctx := r.Context()
	if err := h.DB.UpdateRewardCodeRedeemed(ctx, code.ID, at, by); err != nil {
		writeServerError(w, r, "Failed to update the code", err)
		return
	}

	updated, err := h.DB.GetRewardCode(ctx, code.ID)
	if err != nil {
		writeServerError(w, r, "Failed to load the code", err)
		return
	}
	writeJSON(w, http.StatusOK, h.newWebRewardCode(*updated))
}

func (h *handler) WebDeleteRewardCode(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	reward, ok := h.webReward(w, r, session.UserID)
	if !ok {
		return
	}
	code, ok := h.webRewardCode(w, r, reward.ID)
	if !ok {
		return
	}

	if err := h.DB.DeleteRewardCode(r.Context(), code.ID); err != nil {
		writeServerError(w, r, "Failed to delete the code", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// writeWebReward answers with the reward as it is stored now, with its counts.
func (h *handler) writeWebReward(w http.ResponseWriter, r *http.Request, id int, userID string) {
	reward, err := h.DB.GetReward(r.Context(), id, userID)
	if err != nil {
		writeServerError(w, r, "Failed to load the reward", err)
		return
	}
	writeJSON(w, http.StatusOK, models.NewReward(*reward))
}
