package webapi

import (
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/topi314/campfire-tools/internal/eventcategory"
	"github.com/topi314/campfire-tools/server/campfire"
	"github.com/topi314/campfire-tools/server/web/models"
)

// exportFields are the columns the export knows, in the order the website offers them.
var exportFields = []string{
	FieldUserID,
	FieldUsername,
	FieldDisplayName,
	FieldRSVPStatus,
	FieldEventID,
	FieldEventName,
	FieldEventURL,
	FieldEventTime,
	FieldEventClubID,
	FieldEventCreatorUserID,
	FieldEventCreatorUsername,
	FieldEventCreatorDisplayName,
	FieldEventDiscordInterested,
	FieldEventCreatedByCommunityAmbassador,
	FieldEventCampfireLiveEventID,
	FieldEventCampfireLiveEventName,
}

type toolExportRequest struct {
	Events                string   `json:"events"`
	EventIDs              []string `json:"eventIds"`
	Fields                []string `json:"fields"`
	IncludeMissingMembers bool     `json:"includeMissingMembers"`
	Combine               bool     `json:"combine"`
}

// WebExport answers with a CSV of the RSVPs of the events, or a ZIP with one CSV per event.
func (h *handler) WebExport(w http.ResponseWriter, r *http.Request) {
	h.webExport(w, r)
}

// WebClubExport is the export of the club pages, which need login like all club pages.
func (h *handler) WebClubExport(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
		return
	}
	h.webExport(w, r)
}

func (h *handler) webExport(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req toolExportRequest
	if !decodeJSON(w, r, &req) {
		return
	}

	pasted, all := toolsEventInputs(req.Events, req.EventIDs)
	if len(all) == 0 {
		writeError(w, http.StatusBadRequest, "Add at least one event")
		return
	}
	if len(pasted) > 50 {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("Please limit the number of links to 50, got %d", len(pasted)))
		return
	}

	// Unknown fields would add columns without values.
	var fields []string
	for _, field := range req.Fields {
		if slices.Contains(exportFields, field) && !slices.Contains(fields, field) {
			fields = append(fields, field)
		}
	}
	if len(fields) == 0 {
		fields = defaultFields
	}

	events, err := h.FetchEventsWithMembers(ctx, all)
	if err != nil {
		slog.Log(ctx, logLevelFor(err), "Failed to get events for export", slog.Any("err", err))
		writeError(w, http.StatusBadRequest, "Failed to get the events: "+err.Error())
		return
	}

	var allRecords []Records
	if req.Combine {
		records := [][]string{fields}
		for _, event := range events {
			records = append(records, getRecords(event, req.IncludeMissingMembers, fields)...)
		}
		allRecords = append(allRecords, Records{name: exportName(), records: records})
	} else {
		for _, event := range events {
			records := [][]string{fields}
			records = append(records, getRecords(event, req.IncludeMissingMembers, fields)...)
			allRecords = append(allRecords, Records{
				name:    fmt.Sprintf("export_%s_%s", event.ID, cleanFilename(event.Name)),
				records: records,
			})
		}
	}
	w.Header().Set("Cache-Control", "no-store")
	h.exportRecords(ctx, w, allRecords, req.Combine)
}

type toolLookupClub struct {
	ID                           string `json:"id"`
	Name                         string `json:"name"`
	AvatarURL                    string `json:"avatarUrl"`
	CreatedByCommunityAmbassador bool   `json:"createdByCommunityAmbassador"`
	// Tracked clubs have pages in the tracker.
	Tracked bool `json:"tracked"`
}

type toolLookup struct {
	Event         models.Event    `json:"event"`
	Club          toolLookupClub  `json:"club"`
	CheckedIn     []models.Member `json:"checkedIn"`
	Accepted      []models.Member `json:"accepted"`
	TotalAccepted int             `json:"totalAccepted"`
	TotalCheckIns int             `json:"totalCheckIns"`
	CheckInRate   float64         `json:"checkInRate"`
}

// WebLookupEvent shows who accepted and checked in to any event, without login. The event is the id in the path, or
// a link or id in ?event=.
func (h *handler) WebLookupEvent(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	input := strings.TrimSpace(r.PathValue("event_id"))
	if input == "" {
		input = strings.TrimSpace(r.URL.Query().Get("event"))
	}
	if input == "" {
		writeError(w, http.StatusBadRequest, "Enter an event link or id")
		return
	}

	event, err := h.FetchEvent(ctx, input)
	if err != nil {
		if errors.Is(err, campfire.ErrEventNotFound) || errors.Is(err, campfire.ErrEventUnavailable) {
			writeError(w, http.StatusNotFound, "Event not found")
			return
		}
		if errors.Is(err, campfire.ErrInvalidEventURL) || errors.Is(err, campfire.ErrUnsupportedMeetup) {
			slog.Log(ctx, logLevelFor(err), "Failed to look up event", slog.String("event", input), slog.Any("err", err))
			writeError(w, http.StatusBadRequest, "This is not a Campfire event link")
			return
		}
		slog.ErrorContext(ctx, "Failed to look up event", slog.String("event", input), slog.Any("err", err))
		writeError(w, http.StatusBadGateway, "Failed to fetch the event details")
		return
	}

	var tracked bool
	if club, err := h.DB.GetClub(ctx, event.ClubID); err == nil {
		tracked = !club.Club.ImportedAt.IsZero()
	}

	checkedIn := getEventMembers(*event, "CHECKED_IN", "name")
	accepted := getEventMembers(*event, "ACCEPTED", "name")
	for _, list := range [][]models.Member{checkedIn, accepted} {
		for i := range list {
			list[i].AvatarURL = toolsImageSize(list[i].AvatarURL, 64)
		}
	}
	totalCheckIns := len(checkedIn)
	totalAccepted := totalCheckIns + len(accepted)

	writeJSON(w, http.StatusOK, toolLookup{
		Event: models.Event{
			ID:                           event.ID,
			Name:                         event.Name,
			CoverPhotoURL:                models.ImageURL(event.CoverPhotoURL, 128),
			ClubAvatarURL:                models.ImageURL(event.Club.AvatarURL, 128),
			Details:                      event.Details,
			Address:                      event.Address,
			Location:                     event.Location,
			MapURL:                       models.EventMapURL(event.Location, event.Address),
			Time:                         event.EventTime,
			EndTime:                      event.EventEndTime,
			Finished:                     !event.EventEndTime.IsZero() && event.EventEndTime.Before(time.Now()),
			DiscordInterested:            event.DiscordInterested,
			CampfireLiveEventID:          event.CampfireLiveEventID,
			CampfireLiveEventName:        event.CampfireLiveEvent.EventName,
			Creator:                      models.NewMemberFromCampfire(event.Creator, event.ClubID, 64),
			CreatedByCommunityAmbassador: event.CreatedByCommunityAmbassador,
		},
		Club: toolLookupClub{
			ID:                           event.ClubID,
			Name:                         event.Club.Name,
			AvatarURL:                    models.ImageURL(event.Club.AvatarURL, 64),
			CreatedByCommunityAmbassador: event.Club.CreatedByCommunityAmbassador,
			Tracked:                      tracked,
		},
		CheckedIn:     toolsNonNil(checkedIn),
		Accepted:      toolsNonNil(accepted),
		TotalAccepted: totalAccepted,
		TotalCheckIns: totalCheckIns,
		CheckInRate:   models.CalcCheckInRate(totalAccepted, totalCheckIns),
	})
}

type toolCategory struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type toolClubEvents struct {
	Club       toolLookupClub  `json:"club"`
	Events     []models.Event  `json:"events"`
	Creators   []models.Member `json:"creators"`
	Categories []toolCategory  `json:"categories"`
}

// WebToolClubEvents lists all events of a club for the event pickers of the raffle, checklist and export pages. The
// website filters them itself.
func (h *handler) WebToolClubEvents(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
		return
	}
	ctx := r.Context()
	clubID := r.PathValue("club_id")

	club, err := h.DB.GetClub(ctx, clubID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "Club not found")
			return
		}
		writeServerError(w, r, "Failed to get club", err)
		return
	}
	events, err := h.DB.GetEvents(ctx, clubID, time.Time{}, time.Time{}, false, "", "")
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

	clubAvatarURL := models.ImageURL(club.Club.AvatarURL, 64)
	out := toolClubEvents{
		Club: toolLookupClub{
			ID:                           club.Club.ID,
			Name:                         club.Club.Name,
			AvatarURL:                    clubAvatarURL,
			CreatedByCommunityAmbassador: models.NewClub(*club).CreatedByCommunityAmbassador,
			Tracked:                      true,
		},
		Events:     make([]models.Event, len(events)),
		Creators:   toolsNonNil(creators),
		Categories: make([]toolCategory, len(categories)),
	}
	for i, event := range events {
		e := models.NewEventWithCheckIns(event, 64, clubAvatarURL)
		// Pickers only show names, dates and counts; descriptions would make the list many times larger.
		e.Details, e.Address, e.Location, e.MapURL = "", "", "", ""
		out.Events[i] = e
	}
	for i, category := range categories {
		out.Categories[i] = toolCategory{Value: category, Label: eventcategory.Format(category)}
	}
	writeJSON(w, http.StatusOK, out)
}
