package webapi

import (
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/topi314/campfire-tools/server"
	"github.com/topi314/campfire-tools/server/database/dbsqlc"
)

type clubMembers struct {
	Members []TopMember `json:"members"`
	Totals  totals      `json:"totals"`
}

// listClubMembers lists the members who went to the events of the filter, most check-ins first.
func (h *handler) listClubMembers(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
		return
	}
	club, ok := h.clubFromPath(w, r)
	if !ok {
		return
	}
	clubID := club.Club.ID
	filter := parseEventsFilter(r.URL.Query())

	members, err := h.DB.GetTopMembersByClub(r.Context(), dbsqlc.GetTopMembersByClubParams{
		ClubID:       clubID,
		From:         filter.From,
		To:           filter.To,
		CaOnly:       filter.OnlyCA,
		EventCreator: filter.Creator,
		Category:     filter.Category,
		Sort:         "check-ins",
		RowLimit:     -1,
	})
	if err != nil {
		writeServerError(w, r, "Failed to load the members", err)
		return
	}

	result := clubMembers{Members: make([]TopMember, len(members))}
	var totalAccepted, totalCheckIns int
	for i, member := range members {
		result.Members[i] = NewTopMember(member, clubID, 32)
		totalAccepted += member.Accepted
		totalCheckIns += member.CheckIns
	}
	result.Totals = newTotals(0, totalAccepted, totalCheckIns)
	writeJSON(w, http.StatusOK, result)
}

type memberTotals struct {
	CheckIns int `json:"checkIns"`
	// Missed are the events the member accepted but didn't check in to.
	Missed      int     `json:"missed"`
	Clubs       int     `json:"clubs,omitempty"`
	CheckInRate float64 `json:"checkInRate"`
}

type clubMember struct {
	Member     Member       `json:"member"`
	ImportedAt time.Time    `json:"importedAt"`
	Club       Club         `json:"club"`
	CheckedIn  []Event      `json:"checkedIn"`
	Missed     []Event      `json:"missed"`
	Totals     memberTotals `json:"totals"`
}

// getClubMember has the events of one club a member checked in to, and the ones they accepted but missed.
func (h *handler) getClubMember(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
		return
	}
	club, ok := h.clubFromPath(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	clubID := club.Club.ID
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

	checkedIn, err := h.DB.GetCheckedInClubEventsByMember(ctx, dbsqlc.GetCheckedInClubEventsByMemberParams{
		ClubID:   clubID,
		MemberID: memberID,
	})
	if err != nil {
		writeServerError(w, r, "Failed to load the events of the member", err)
		return
	}
	missed, err := h.DB.GetAcceptedClubEventsByMember(ctx, dbsqlc.GetAcceptedClubEventsByMemberParams{
		ClubID:   clubID,
		MemberID: memberID,
	})
	if err != nil {
		writeServerError(w, r, "Failed to load the events of the member", err)
		return
	}

	clubAvatarURL := server.ImageURL(club.Club.AvatarURL, 32)
	result := clubMember{
		Member:     NewMember(member, clubID, 96),
		ImportedAt: member.ImportedAt,
		Club:       NewClub(club.Club, club.Member),
		CheckedIn:  make([]Event, len(checkedIn)),
		Missed:     make([]Event, len(missed)),
		Totals: memberTotals{
			CheckIns:    len(checkedIn),
			Missed:      len(missed),
			CheckInRate: CalcCheckInRate(len(checkedIn)+len(missed), len(checkedIn)),
		},
	}
	for i, event := range checkedIn {
		result.CheckedIn[i] = NewEvent(event, 64, clubAvatarURL)
		result.CheckedIn[i].Details = ""
	}
	for i, event := range missed {
		result.Missed[i] = NewEvent(event, 64, clubAvatarURL)
		result.Missed[i].Details = ""
	}
	writeJSON(w, http.StatusOK, result)
}
