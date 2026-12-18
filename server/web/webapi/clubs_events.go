package webapi

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/topi314/campfire-tools/internal/eventcategory"
	"github.com/topi314/campfire-tools/server"
	"github.com/topi314/campfire-tools/server/database/dbsqlc"
)

type clubEvents struct {
	Events []TopEvent `json:"events"`
	Totals totals     `json:"totals"`
}

// listClubEvents lists the events of the filter, most check-ins first.
func (h *handler) listClubEvents(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
		return
	}
	club, ok := h.clubFromPath(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	clubID := club.Club.ID
	filter := parseEventsFilter(r.URL.Query())

	events, err := h.DB.GetTopEventsByClub(ctx, dbsqlc.GetTopEventsByClubParams{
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
		writeServerError(w, r, "Failed to load the events", err)
		return
	}
	total, err := h.DB.GetClubTotalCheckInsAccepted(ctx, dbsqlc.GetClubTotalCheckInsAcceptedParams{
		ClubID:       clubID,
		From:         filter.From,
		To:           filter.To,
		CaOnly:       filter.OnlyCA,
		EventCreator: filter.Creator,
		Category:     filter.Category,
	})
	if err != nil {
		writeServerError(w, r, "Failed to load the totals", err)
		return
	}

	clubAvatarURL := server.ImageURL(club.Club.AvatarURL, 32)
	result := clubEvents{
		Events: make([]TopEvent, len(events)),
		Totals: newTotals(len(events), total.Accepted, total.CheckIns),
	}
	for i, event := range events {
		result.Events[i] = NewTopEvent(event, 64, clubAvatarURL)
		result.Events[i].Details = ""
	}
	writeJSON(w, http.StatusOK, result)
}

type clubEventOptions struct {
	Club       lookupClub       `json:"club"`
	Events     []Event          `json:"events"`
	Creators   []Member         `json:"creators"`
	Categories []categoryOption `json:"categories"`
}

// listClubEventOptions lists all events of a club for the event pickers of the raffle, checklist and export pages. The
// website filters them itself.
func (h *handler) listClubEventOptions(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
		return
	}
	ctx := r.Context()
	clubID := r.PathValue("club_id")

	club, err := h.DB.GetClub(ctx, clubID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "Club not found")
			return
		}
		writeServerError(w, r, "Failed to get club", err)
		return
	}
	events, err := h.DB.GetEvents(ctx, dbsqlc.GetEventsParams{ClubID: clubID})
	if err != nil {
		writeServerError(w, r, "Failed to get the events of the club", err)
		return
	}
	creators, err := h.getEventCreators(ctx, clubID)
	if err != nil {
		writeServerError(w, r, "Failed to get the event creators of the club", err)
		return
	}
	categories, err := h.DB.GetClubEventCategories(ctx, clubID)
	if err != nil {
		writeServerError(w, r, "Failed to get the event categories of the club", err)
		return
	}

	clubAvatarURL := server.ImageURL(club.Club.AvatarURL, 64)
	out := clubEventOptions{
		Club: lookupClub{
			ID:                           club.Club.ID,
			Name:                         club.Club.Name,
			AvatarURL:                    clubAvatarURL,
			CreatedByCommunityAmbassador: NewClub(club.Club, club.Member).CreatedByCommunityAmbassador,
			Tracked:                      true,
		},
		Events:     make([]Event, len(events)),
		Creators:   nonNil(creators),
		Categories: make([]categoryOption, len(categories)),
	}
	for i, event := range events {
		e := NewEventWithCheckIns(event.Event, event.Accepted, event.CheckIns, 64, clubAvatarURL)
		// Pickers only show names, dates and counts; descriptions would make the list many times larger.
		e.Details, e.Address, e.Location, e.MapURL = "", "", "", ""
		out.Events[i] = e
	}
	for i, category := range categories {
		out.Categories[i] = categoryOption{Value: category, Label: eventcategory.Format(category)}
	}
	writeJSON(w, http.StatusOK, out)
}
