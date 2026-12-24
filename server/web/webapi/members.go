package webapi

import (
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/topi314/campfire-tools/server/database"
)

const searchMembersLimit = 100

func countUniqueClubs(groups ...[]ClubMemberEvents) int {
	seen := make(map[string]struct{})
	for _, groupList := range groups {
		for _, group := range groupList {
			seen[group.Club.ID] = struct{}{}
		}
	}
	return len(seen)
}

type memberSearch struct {
	Members []ImportedMember `json:"members"`
	// Limit is the most results a search returns.
	Limit int `json:"limit"`
}

// searchMembers searches members by username, display name or ID. Searches need at least 2 characters.
func (h *handler) searchMembers(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
		return
	}
	query := strings.TrimSpace(r.URL.Query().Get("q"))

	result := memberSearch{Members: []ImportedMember{}, Limit: searchMembersLimit}
	if len([]rune(query)) < 2 {
		writeJSON(w, http.StatusOK, result)
		return
	}

	members, err := h.DB.SearchMembers(r.Context(), query, searchMembersLimit)
	if err != nil {
		writeServerError(w, r, "Failed to search members", err)
		return
	}
	for _, member := range members {
		result.Members = append(result.Members, ImportedMember{
			Member:     NewImportedMember(member, 32),
			ImportedAt: member.ImportedAt,
		})
	}
	writeJSON(w, http.StatusOK, result)
}

type memberDetail struct {
	Member    ImportedMember     `json:"member"`
	CheckedIn []ClubMemberEvents `json:"checkedIn"`
	Missed    []ClubMemberEvents `json:"missed"`
	Totals    memberTotals       `json:"totals"`
}

// getMember has the events of all clubs a member checked in to or missed, grouped by club.
func (h *handler) getMember(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
		return
	}
	ctx := r.Context()
	memberID := r.PathValue("member_id")

	member, err := h.DB.GetMember(ctx, memberID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "Member not found")
			return
		}
		writeServerError(w, r, "Failed to load the member", err)
		return
	}

	checkedIn, err := h.DB.GetCheckedInEventsByMember(ctx, memberID)
	if err != nil {
		writeServerError(w, r, "Failed to load the events of the member", err)
		return
	}
	missed, err := h.DB.GetAcceptedEventsByMember(ctx, memberID)
	if err != nil {
		writeServerError(w, r, "Failed to load the events of the member", err)
		return
	}

	checkedInEvents, checkedInClubs := make([]database.EventSummary, len(checkedIn)), make([]database.Club, len(checkedIn))
	for i, row := range checkedIn {
		checkedInEvents[i], checkedInClubs[i] = row.EventSummary, row.Club
	}
	missedEvents, missedClubs := make([]database.EventSummary, len(missed)), make([]database.Club, len(missed))
	for i, row := range missed {
		missedEvents[i], missedClubs[i] = row.EventSummary, row.Club
	}

	checkedInByClub := withoutEventDetails(GroupEventsByClub(checkedInEvents, checkedInClubs, 64))
	missedByClub := withoutEventDetails(GroupEventsByClub(missedEvents, missedClubs, 64))
	writeJSON(w, http.StatusOK, memberDetail{
		Member: ImportedMember{
			Member:     NewImportedMember(member, 96),
			ImportedAt: member.ImportedAt,
		},
		CheckedIn: checkedInByClub,
		Missed:    missedByClub,
		Totals: memberTotals{
			CheckIns:    len(checkedIn),
			Missed:      len(missed),
			Clubs:       countUniqueClubs(checkedInByClub, missedByClub),
			CheckInRate: CalcCheckInRate(len(checkedIn)+len(missed), len(checkedIn)),
		},
	})
}
