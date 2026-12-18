package api

import (
	"context"
	"encoding/json"
	"github.com/topi314/campfire-tools/internal/xquery"
	"github.com/topi314/campfire-tools/server"
	"github.com/topi314/campfire-tools/server/campfire"
	"log/slog"
	"net/http"
	"time"
)

type Event struct {
	ID                           string       `json:"id"`
	Name                         string       `json:"name"`
	Address                      string       `json:"address"`
	Lat                          *float64     `json:"lat"`
	Long                         *float64     `json:"long"`
	CoverPhotoURL                string       `json:"cover_photo_url"`
	Details                      string       `json:"details"`
	URL                          string       `json:"url"`
	Time                         time.Time    `json:"time"`
	EndTime                      time.Time    `json:"end_time"`
	Club                         Club         `json:"club"`
	Creator                      Member       `json:"creator"`
	DiscordInterested            int          `json:"discord_interested"`
	CreatedByCommunityAmbassador bool         `json:"created_by_community_ambassador"`
	Badges                       []string     `json:"badges"`
	CampfireLiveEvent            LiveEvent    `json:"campfire_live_event"`
	Members                      []RSVPMember `json:"members"`
}

type Club struct {
	ID                           string   `json:"id"`
	Name                         string   `json:"name"`
	AvatarURL                    string   `json:"avatar_url"`
	Badges                       []string `json:"badges"`
	CreatedByCommunityAmbassador bool     `json:"created_by_community_ambassador"`
	Creator                      Member   `json:"creator"`
}

type LiveEvent struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Member struct {
	ID          string   `json:"id"`
	Username    string   `json:"username"`
	DisplayName string   `json:"display_name"`
	AvatarURL   string   `json:"avatar_url"`
	Badges      []string `json:"badges"`
}

type RSVPMember struct {
	Member
	RSVPStatus string `json:"rsvp_status"`
}

func (h *handler) exportEvents(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	query := r.URL.Query()

	events := xquery.ParseStringSlice(query, "events", nil)

	slog.InfoContext(ctx, "Received API events request", slog.String("url", r.URL.String()), slog.Any("events", events))

	if len(events) == 0 {
		http.Error(w, "Missing or empty 'events' parameter", http.StatusBadRequest)
		return
	}

	campfireEvents, err := h.FetchEventsWithMembers(ctx, events)
	if err != nil {
		slog.ErrorContext(ctx, "Failed to get all events for export", slog.Any("error", err))
		http.Error(w, "Failed to get events for export: "+err.Error(), http.StatusInternalServerError)
		return
	}

	writeEvents(ctx, w, campfireEvents, nil)
}

func badgeTypes(badges []campfire.Badge) []string {
	var badgeList []string
	for _, badge := range badges {
		badgeList = append(badgeList, badge.BadgeType)
	}
	return badgeList
}

func newEvent(event campfire.Event, loc *time.Location) Event {
	if loc == nil {
		loc = time.UTC
	}

	exportEvent := Event{
		ID:            event.ID,
		Name:          event.Name,
		Address:       event.Address,
		CoverPhotoURL: event.CoverPhotoURL,
		Details:       event.Details,
		URL:           server.EventURL(event.ID),
		Time:          event.EventTime.In(loc),
		EndTime:       event.EventEndTime.In(loc),
		Club: Club{
			ID:                           event.ClubID,
			Name:                         event.Club.Name,
			AvatarURL:                    event.Club.AvatarURL,
			Badges:                       event.Club.BadgeGrants,
			CreatedByCommunityAmbassador: event.Club.CreatedByCommunityAmbassador,
			Creator: Member{
				ID:          event.Club.Creator.ID,
				Username:    event.Club.Creator.Username,
				DisplayName: event.Club.Creator.DisplayName,
				AvatarURL:   event.Club.Creator.AvatarURL,
				Badges:      badgeTypes(event.Club.Creator.Badges),
			},
		},
		Creator: Member{
			ID:          event.Creator.ID,
			Username:    event.Creator.Username,
			DisplayName: event.Creator.DisplayName,
		},
		DiscordInterested:            event.DiscordInterested,
		CreatedByCommunityAmbassador: event.CreatedByCommunityAmbassador,
		Badges:                       event.BadgeGrants,
		CampfireLiveEvent: LiveEvent{
			ID:   event.CampfireLiveEventID,
			Name: event.CampfireLiveEvent.EventName,
		},
	}

	if lat, lng, ok := campfire.ParseLocation(event.Location); ok {
		exportEvent.Lat = &lat
		exportEvent.Long = &lng
	}

	return exportEvent
}

func writeEvents(ctx context.Context, w http.ResponseWriter, events []campfire.Event, loc *time.Location) {
	var exportEvents []Event
	for _, event := range events {
		exportEvent := newEvent(event, loc)

		for _, rsvpStatus := range event.RSVPStatuses {
			member, _ := campfire.FindMember(rsvpStatus.UserID, event)

			exportEvent.Members = append(exportEvent.Members, RSVPMember{
				Member: Member{
					ID:          rsvpStatus.UserID,
					Username:    member.Username,
					DisplayName: member.DisplayName,
					AvatarURL:   member.AvatarURL,
					Badges:      badgeTypes(member.Badges),
				},
				RSVPStatus: rsvpStatus.RSVPStatus,
			})
		}
		exportEvents = append(exportEvents, exportEvent)
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(exportEvents); err != nil {
		if clientGone(err) {
			return
		}
		slog.ErrorContext(ctx, "Failed to encode export members to JSON", slog.Any("error", err))
		return
	}

	slog.InfoContext(ctx, "Export completed successfully", slog.Int("events", len(exportEvents)))
}

func (h *handler) importEvents(w http.ResponseWriter, r *http.Request) {
	ctx := context.WithoutCancel(r.Context())

	slog.InfoContext(ctx, "Received API import events request", slog.String("url", r.URL.String()))

	var events []string
	if err := json.NewDecoder(r.Body).Decode(&events); err != nil {
		http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	if len(events) == 0 {
		http.Error(w, "Missing or empty events list", http.StatusBadRequest)
		return
	}

	if err := h.ImportEvents(ctx, events); err != nil {
		slog.ErrorContext(ctx, "Failed to import events", slog.Any("error", err))
		http.Error(w, "Failed to import events: "+err.Error(), http.StatusInternalServerError)
		return
	}

	slog.InfoContext(ctx, "Successfully imported events", slog.Int("count", len(events)))
	w.WriteHeader(http.StatusNoContent)
}
