package webapi

import (
	"cmp"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/topi314/campfire-tools/internal/eventcategory"
	"github.com/topi314/campfire-tools/server"
	"github.com/topi314/campfire-tools/server/campfire"
	"github.com/topi314/campfire-tools/server/database"
	"github.com/topi314/campfire-tools/server/database/dbsqlc"
)

func sortEventMembers(members []Member, sortBy string) {
	slices.SortFunc(members, func(a, b Member) int {
		return compareEventMemberNames(a, b, sortBy)
	})
}

// sortEventMembersWithCheckIns sorts by "check-ins" or "name". By default Community Ambassadors come first, then the
// others by name.
func sortEventMembersWithCheckIns(members []MemberWithCheckIns, sortBy string, desc bool) {
	slices.SortFunc(members, func(a, b MemberWithCheckIns) int {
		var c int
		switch sortBy {
		case "check-ins":
			c = cmp.Compare(a.CheckIns, b.CheckIns)
		case "name":
			c = strings.Compare(strings.ToLower(a.DisplayName), strings.ToLower(b.DisplayName))
		}
		if desc {
			c = -c
		}
		if c != 0 {
			return c
		}
		return compareEventMemberNames(a.Member, b.Member, "name")
	})
}

// matchesMember tells whether a name of the member contains the search, or the search is their ID.
func matchesMember(member Member, search string) bool {
	q := strings.ToLower(search)
	return strings.Contains(strings.ToLower(member.DisplayName), q) || strings.Contains(strings.ToLower(member.Username), q) || member.ID == search
}

func compareEventMemberNames(a, b Member, sortBy string) int {
	if a.IsCommunityAmbassador != b.IsCommunityAmbassador {
		if a.IsCommunityAmbassador {
			return -1
		}
		return 1
	}

	nameCmp := strings.Compare(strings.ToLower(a.DisplayName), strings.ToLower(b.DisplayName))
	if nameCmp == 0 {
		nameCmp = strings.Compare(strings.ToLower(a.Username), strings.ToLower(b.Username))
	}
	if nameCmp == 0 {
		nameCmp = strings.Compare(a.ID, b.ID)
	}
	if sortBy == "name-desc" {
		return -nameCmp
	}
	return nameCmp
}

func (h *handler) getEventCategory(eventName string) string {
	category := eventcategory.FromName(eventName)
	if category == eventcategory.Other && h.Cfg.WarnUnknownEventCategories {
		slog.Warn("Unknown event category", slog.String("event_name", eventName))
	}
	return category
}

func getEventMembers(event campfire.Event, status string, sortBy string) []Member {
	var members []Member
	for _, rsvpStatus := range event.RSVPStatuses {
		if rsvpStatus.RSVPStatus != status {
			continue
		}
		member, ok := campfire.FindMember(rsvpStatus.UserID, event)
		if !ok {
			continue
		}
		members = append(members, NewMemberFromCampfire(member, event.ClubID, 32))
	}
	sortEventMembers(members, sortBy)
	return members
}

type eventDetail struct {
	Event Event `json:"event"`
	// Status is upcoming, running or finished.
	Status     string           `json:"status"`
	Club       Club             `json:"club"`
	Categories []categoryOption `json:"categories"`
	Totals     totals           `json:"totals"`
}

// getEvent has a tracked event. Its members come in pages, see listEventMembers.
func (h *handler) getEvent(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
		return
	}
	ctx := r.Context()
	eventID := r.PathValue("event_id")

	event, err := h.DB.GetEvent(ctx, eventID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "Event not found")
			return
		}
		writeServerError(w, r, "Failed to load the event", err)
		return
	}

	club, err := h.DB.GetClub(ctx, event.Event.ClubID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "Club of the event not found")
			return
		}
		writeServerError(w, r, "Failed to load the club", err)
		return
	}

	categories, err := h.DB.GetClubEventCategories(ctx, event.Event.ClubID)
	if err != nil {
		writeServerError(w, r, "Failed to load the event categories", err)
		return
	}
	// Every preset can be picked, also one no meet of the club has yet.
	categories = append(categories, eventcategory.Presets()...)
	if event.Event.Category != "" {
		categories = append(categories, event.Event.Category)
	}
	slices.Sort(categories)
	categories = eventcategory.Sort(slices.Compact(categories))

	counts, err := h.DB.GetEventRSVPCounts(ctx, eventID)
	if err != nil {
		writeServerError(w, r, "Failed to count the members", err)
		return
	}

	clubModel := NewClub(club.Club, club.Member)
	eventModel := NewEventWithCreator(database.NewEventSummary(event.Event), event.Member, clubModel.AvatarURL)
	// The page shows the cover photo large.
	eventModel.CoverPhotoURL = server.ImageURL(event.Event.CoverPhotoURL, 512)

	result := eventDetail{
		Event:      eventModel,
		Status:     strings.ToLower(eventModel.Status()),
		Club:       clubModel,
		Categories: newCategoryOptions(categories),
		Totals:     newTotals(1, counts.Accepted, counts.CheckIns),
	}
	writeJSON(w, http.StatusOK, result)
}

type eventMembers struct {
	listPage
	Members []MemberWithCheckIns `json:"members"`
}

// listEventMembers has a page of the members who checked in to an event, or with status=missed of the ones who accepted
// but didn't. The check-ins of the members count all meets of the club.
func (h *handler) listEventMembers(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
		return
	}
	list := parseListQuery(r.URL.Query())
	status := "CHECKED_IN"
	if r.URL.Query().Get("status") == "missed" {
		status = "ACCEPTED"
	}

	rows, err := h.DB.GetEventMembersWithClubCheckIns(r.Context(), r.PathValue("event_id"))
	if err != nil {
		writeServerError(w, r, "Failed to load the members", err)
		return
	}
	members := make([]MemberWithCheckIns, 0, len(rows))
	for _, row := range rows {
		if row.Status != status {
			continue
		}
		member := NewMemberWithCheckIns(row, "", 32)
		if list.Search == "" || matchesMember(member.Member, list.Search) {
			members = append(members, member)
		}
	}
	sortEventMembersWithCheckIns(members, list.Sort, list.Desc)

	var result eventMembers
	result.Members, result.listPage = pageOf(members, list.Page, list.PageSize)
	writeJSON(w, http.StatusOK, result)
}

type eventCategoryResponse struct {
	Category string `json:"category"`
}

func (h *handler) setEventCategory(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
		return
	}
	var body eventCategoryResponse
	if !decodeJSON(w, r, &body) {
		return
	}
	ctx := r.Context()
	eventID := r.PathValue("event_id")

	category := strings.TrimSpace(body.Category)
	if category == "" {
		writeError(w, http.StatusBadRequest, "Choose a category.")
		return
	}
	if len(category) > 100 {
		writeError(w, http.StatusBadRequest, "The category name is too long.")
		return
	}

	if _, err := h.DB.GetEvent(ctx, eventID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "Event not found")
			return
		}
		writeServerError(w, r, "Failed to load the event", err)
		return
	}

	if err := h.DB.UpdateEventCategory(ctx, dbsqlc.UpdateEventCategoryParams{
		ID:       eventID,
		Category: category,
	}); err != nil {
		writeServerError(w, r, "Failed to save the category", err)
		return
	}
	writeJSON(w, http.StatusOK, categoryOption{Value: category, Label: eventcategory.Format(category)})
}

type shareLink struct {
	URL string `json:"url"`
}

// createEventShareLink asks Campfire for a link to the event that people can open in the app.
func (h *handler) createEventShareLink(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
		return
	}
	ctx := r.Context()
	eventID := r.PathValue("event_id")

	link, err := h.Campfire.CreateEventLink(ctx, eventID)
	if err != nil {
		slog.ErrorContext(ctx, "Failed to create event share link", slog.String("event_id", eventID), slog.Any("err", err))
		writeError(w, http.StatusBadGateway, "Campfire didn't make a share link, please try again later")
		return
	}
	writeJSON(w, http.StatusOK, shareLink{URL: link})
}

type refreshedEvent struct {
	// Deleted is true when Campfire doesn't have the event anymore, so it was deleted here too.
	Deleted bool   `json:"deleted"`
	ClubID  string `json:"clubId"`
}

// refreshEvent imports an event from Campfire again. Events Campfire no longer has are deleted, like before.
func (h *handler) refreshEvent(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
		return
	}
	ctx := r.Context()
	eventID := r.PathValue("event_id")

	dbEvent, err := h.DB.GetEvent(ctx, eventID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "Event not found")
			return
		}
		writeServerError(w, r, "Failed to load the event", err)
		return
	}

	event, err := h.Campfire.GetEvent(ctx, eventID)
	if err != nil {
		if errors.Is(err, campfire.ErrEventNotFound) {
			if err = h.DB.DeleteEvent(ctx, eventID); err != nil {
				writeServerError(w, r, "Failed to delete the event", err)
				return
			}
			writeJSON(w, http.StatusOK, refreshedEvent{Deleted: true, ClubID: dbEvent.Event.ClubID})
			return
		}
		slog.ErrorContext(ctx, "Failed to fetch event", slog.String("event_id", eventID), slog.Any("err", err))
		writeError(w, http.StatusBadGateway, "Campfire didn't send the event, please try again later")
		return
	}

	if err = h.BulkProcessEvents(context.WithoutCancel(ctx), []campfire.Event{*event}); err != nil {
		writeServerError(w, r, "Failed to save the event", err)
		return
	}
	writeJSON(w, http.StatusOK, refreshedEvent{ClubID: dbEvent.Event.ClubID})
}

// withoutEventDetails drops the descriptions of the events, which lists don't show and which make up most of the size.
func withoutEventDetails(groups []ClubMemberEvents) []ClubMemberEvents {
	for _, group := range groups {
		for i := range group.Events {
			group.Events[i].Details = ""
		}
	}
	return groups
}
