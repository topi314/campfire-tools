package webapi

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/topi314/campfire-tools/server/auth"
	"github.com/topi314/campfire-tools/server/database"
	"github.com/topi314/campfire-tools/server/database/dbsqlc"
)

const raffleBlockedSearchLimit = 100

func raffleCanBlock(r *http.Request, raffle *database.Raffle) bool {
	if raffle == nil || raffle.UserID == "" {
		return false
	}
	return auth.GetSession(r).UserID == raffle.UserID
}

func (h *handler) blockRaffleMember(w http.ResponseWriter, r *http.Request) {
	h.setRaffleBlock(w, r, true)
}

func (h *handler) unblockRaffleMember(w http.ResponseWriter, r *http.Request) {
	h.setRaffleBlock(w, r, false)
}

// setRaffleBlock blocks or unblocks a member from all raffles of the owner. Blocking also removes them as a current
// winner of this raffle.
func (h *handler) setRaffleBlock(w http.ResponseWriter, r *http.Request, block bool) {
	ctx := r.Context()
	raffle, ok := h.loadRaffle(w, r)
	if !ok {
		return
	}
	if !raffleCanBlock(r, raffle) {
		writeError(w, http.StatusForbidden, "Only the owner of the raffle can change the block list")
		return
	}
	memberID := strings.TrimSpace(r.PathValue("member_id"))
	if memberID == "" {
		writeError(w, http.StatusBadRequest, "Member ID is required")
		return
	}

	if block {
		if _, err := h.DB.GetMember(ctx, memberID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				writeError(w, http.StatusNotFound, "Member not found")
				return
			}
			writeServerError(w, r, "Failed to block the member", err)
			return
		}
		if err := h.DB.AddDiscordUserRaffleBlockedMember(ctx, dbsqlc.AddDiscordUserRaffleBlockedMemberParams{UserID: raffle.UserID, BlockedMemberID: memberID}); err != nil {
			writeServerError(w, r, "Failed to block the member", err)
			return
		}
		if err := h.DB.DeleteCurrentRaffleWinner(ctx, dbsqlc.DeleteCurrentRaffleWinnerParams{ID: raffle.ID, WinnerMemberID: memberID}); err != nil {
			writeServerError(w, r, "Failed to block the member", err)
			return
		}
	} else if err := h.DB.RemoveDiscordUserRaffleBlockedMember(ctx, dbsqlc.RemoveDiscordUserRaffleBlockedMemberParams{UserID: raffle.UserID, BlockedMemberID: memberID}); err != nil {
		writeServerError(w, r, "Failed to unblock the member", err)
		return
	}
	h.writeRaffleLive(w, r, raffle)
}

type blockedMember struct {
	Member
	ImportedAt time.Time `json:"importedAt"`
	// Blocked is set in search results for members who are already on the list.
	Blocked bool `json:"blocked"`
}

type blocklistSearch struct {
	Members []blockedMember `json:"members"`
	// Limited is true when there were more results than shown.
	Limited bool `json:"limited"`
}

func (h *handler) loadBlocklist(ctx context.Context, userID string) ([]blockedMember, error) {
	blocked, err := h.DB.GetDiscordUserRaffleBlockedMembers(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]blockedMember, len(blocked))
	for i, member := range blocked {
		out[i] = blockedMember{Member: NewImportedMember(member, 64), ImportedAt: member.ImportedAt, Blocked: true}
	}
	return out, nil
}

func (h *handler) writeBlocklist(w http.ResponseWriter, r *http.Request, userID string) {
	list, err := h.loadBlocklist(r.Context(), userID)
	if err != nil {
		writeServerError(w, r, "Failed to get blocked members", err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// getBlocklist lists the members the user blocked from all their raffles.
func (h *handler) getBlocklist(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	h.writeBlocklist(w, r, session.UserID)
}

// searchBlocklist finds members to block by username, display name or id.
func (h *handler) searchBlocklist(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	if len([]rune(query)) < 2 {
		writeJSON(w, http.StatusOK, blocklistSearch{Members: []blockedMember{}})
		return
	}

	members, err := h.DB.SearchMembers(ctx, query, raffleBlockedSearchLimit)
	if err != nil {
		writeServerError(w, r, "Failed to search members", err)
		return
	}
	blockedIDs, err := h.DB.GetDiscordUserRaffleBlockedMemberIDs(ctx, session.UserID)
	if err != nil {
		writeServerError(w, r, "Failed to get blocked members", err)
		return
	}
	blocked := make(map[string]bool, len(blockedIDs))
	for _, id := range blockedIDs {
		blocked[id] = true
	}

	out := make([]blockedMember, len(members))
	for i, member := range members {
		out[i] = blockedMember{Member: NewImportedMember(member, 64), ImportedAt: member.ImportedAt, Blocked: blocked[member.ID]}
	}
	writeJSON(w, http.StatusOK, blocklistSearch{Members: out, Limited: len(members) >= raffleBlockedSearchLimit})
}

func (h *handler) addToBlocklist(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	var req struct {
		MemberID string `json:"memberId"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	memberID := strings.TrimSpace(req.MemberID)
	if memberID == "" {
		writeError(w, http.StatusBadRequest, "Member ID is required")
		return
	}
	if _, err := h.DB.GetMember(ctx, memberID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "Member not found")
			return
		}
		writeServerError(w, r, "Failed to block the member", err)
		return
	}
	if err := h.DB.AddDiscordUserRaffleBlockedMember(ctx, dbsqlc.AddDiscordUserRaffleBlockedMemberParams{UserID: session.UserID, BlockedMemberID: memberID}); err != nil {
		writeServerError(w, r, "Failed to block the member", err)
		return
	}
	h.writeBlocklist(w, r, session.UserID)
}

func (h *handler) removeFromBlocklist(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	memberID := strings.TrimSpace(r.PathValue("member_id"))
	if err := h.DB.RemoveDiscordUserRaffleBlockedMember(r.Context(), dbsqlc.RemoveDiscordUserRaffleBlockedMemberParams{UserID: session.UserID, BlockedMemberID: memberID}); err != nil {
		writeServerError(w, r, "Failed to unblock the member", err)
		return
	}
	h.writeBlocklist(w, r, session.UserID)
}
