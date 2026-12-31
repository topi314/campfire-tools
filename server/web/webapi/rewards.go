package webapi

import (
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/topi314/campfire-tools/server/database/dbsqlc"
)

func NewReward(reward dbsqlc.GetRewardRow) Reward {
	return Reward{
		ID:            reward.Reward.ID,
		Name:          reward.Reward.Name,
		Description:   reward.Reward.Description,
		Archived:      reward.Reward.ArchivedAt != nil,
		ExpiresAt:     reward.Reward.ExpiresAt,
		RedeemedCodes: reward.RedeemedCodes,
		TotalCodes:    reward.TotalCodes,
	}
}

type Reward struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Archived    bool   `json:"archived"`
	// ExpiresAt is when the codes of the reward stop working, nil when they don't expire. Hand-out sessions skip expired
	// rewards.
	ExpiresAt     *time.Time `json:"expiresAt"`
	RedeemedCodes int        `json:"redeemedCodes"`
	TotalCodes    int        `json:"totalCodes"`
}

func parseCodes(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool {
		return r == '\n' || r == '\r' || r == ',' || r == ';' || r == ' ' || r == '\t'
	})
}

type rewardDetail struct {
	Reward Reward           `json:"reward"`
	Codes  []rewardCodeView `json:"codes"`
	Filter string           `json:"filter"`
}

type rewardRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	// ExpiresAt is when the codes stop working, null when they don't expire.
	ExpiresAt *time.Time `json:"expiresAt"`
	// Codes is pasted text with one code per line (commas, semicolons and spaces separate them too).
	Codes string `json:"codes"`
}

var rewardCodeFilters = []string{"all", "redeemed", "unredeemed"}

// loadReward loads a reward of the logged-in user (created by them or shared with them), or answers 404.
func (h *handler) loadReward(w http.ResponseWriter, r *http.Request, userID string) (*dbsqlc.GetRewardRow, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "Reward not found")
		return nil, false
	}

	reward, err := h.DB.GetReward(r.Context(), dbsqlc.GetRewardParams{ID: id, UserID: userID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "Reward not found")
			return nil, false
		}
		writeServerError(w, r, "Failed to load the reward", err)
		return nil, false
	}
	return &reward, true
}

// listRewards lists the rewards of the logged-in user. ?archived=true includes archived ones.
func (h *handler) listRewards(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}

	all := r.URL.Query().Get("archived") == "true"
	dbRewards, err := h.DB.GetRewards(r.Context(), dbsqlc.GetRewardsParams{UserID: session.UserID, IncludeArchived: all})
	if err != nil {
		writeServerError(w, r, "Failed to load rewards", err)
		return
	}

	list := make([]Reward, len(dbRewards))
	for i, reward := range dbRewards {
		list[i] = NewReward(dbsqlc.GetRewardRow(reward))
	}
	writeJSON(w, http.StatusOK, list)
}

func (h *handler) createReward(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}

	var body rewardRequest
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
	id, err := h.DB.InsertReward(ctx, dbsqlc.InsertRewardParams{
		Name:        name,
		Description: strings.TrimSpace(body.Description),
		ExpiresAt:   body.ExpiresAt,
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

	reward, err := h.DB.GetReward(ctx, dbsqlc.GetRewardParams{ID: id, UserID: session.UserID})
	if err != nil {
		writeServerError(w, r, "Failed to load the reward", err)
		return
	}
	writeJSON(w, http.StatusCreated, NewReward(reward))
}

// getReward returns a reward with its codes. ?filter= is all, redeemed or unredeemed (the default).
func (h *handler) getReward(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	reward, ok := h.loadReward(w, r, session.UserID)
	if !ok {
		return
	}

	filter := r.URL.Query().Get("filter")
	if !slices.Contains(rewardCodeFilters, filter) {
		filter = "unredeemed"
	}

	codes, err := h.DB.GetRewardCodes(r.Context(), dbsqlc.GetRewardCodesParams{ID: reward.Reward.ID, Filter: filter})
	if err != nil {
		writeServerError(w, r, "Failed to load the codes", err)
		return
	}

	list := make([]rewardCodeView, len(codes))
	for i, code := range codes {
		list[i] = h.newRewardCode(dbsqlc.GetRewardCodeRow(code))
	}
	writeJSON(w, http.StatusOK, rewardDetail{
		Reward: NewReward(*reward),
		Codes:  list,
		Filter: filter,
	})
}

// updateReward saves the name and description and adds the pasted codes, if any.
func (h *handler) updateReward(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	reward, ok := h.loadReward(w, r, session.UserID)
	if !ok {
		return
	}

	var body rewardRequest
	if !decodeJSON(w, r, &body) {
		return
	}
	name := strings.TrimSpace(body.Name)
	if name == "" {
		writeError(w, http.StatusBadRequest, "Give the reward a name.")
		return
	}

	ctx := r.Context()
	if err := h.DB.UpdateReward(ctx, dbsqlc.UpdateRewardParams{
		ID:          reward.Reward.ID,
		Name:        name,
		Description: strings.TrimSpace(body.Description),
		ExpiresAt:   body.ExpiresAt,
	}); err != nil {
		writeServerError(w, r, "Failed to save the reward", err)
		return
	}

	if codes := parseCodes(body.Codes); len(codes) > 0 {
		if err := h.DB.InsertRewardCodes(ctx, reward.Reward.ID, codes, session.UserID); err != nil {
			writeServerError(w, r, "The reward was saved, but adding the codes failed", err)
			return
		}
	}

	h.writeReward(w, r, reward.Reward.ID, session.UserID)
}

func (h *handler) archiveReward(w http.ResponseWriter, r *http.Request) {
	h.setRewardArchived(w, r, true)
}

func (h *handler) unarchiveReward(w http.ResponseWriter, r *http.Request) {
	h.setRewardArchived(w, r, false)
}

func (h *handler) setRewardArchived(w http.ResponseWriter, r *http.Request, archived bool) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "Reward not found")
		return
	}

	updated, err := h.DB.SetRewardArchived(r.Context(), dbsqlc.SetRewardArchivedParams{ID: id, UserID: session.UserID, Archived: archived})
	if err != nil {
		writeServerError(w, r, "Failed to update the reward", err)
		return
	}
	if updated == 0 {
		writeError(w, http.StatusNotFound, "Reward not found")
		return
	}

	h.writeReward(w, r, id, session.UserID)
}

func (h *handler) deleteReward(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	reward, ok := h.loadReward(w, r, session.UserID)
	if !ok {
		return
	}

	if err := h.DB.DeleteReward(r.Context(), reward.Reward.ID); err != nil {
		writeServerError(w, r, "Failed to delete the reward", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// writeReward answers with the reward as it is stored now, with its counts.
func (h *handler) writeReward(w http.ResponseWriter, r *http.Request, id int, userID string) {
	reward, err := h.DB.GetReward(r.Context(), dbsqlc.GetRewardParams{ID: id, UserID: userID})
	if err != nil {
		writeServerError(w, r, "Failed to load the reward", err)
		return
	}
	writeJSON(w, http.StatusOK, NewReward(reward))
}
