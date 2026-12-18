package webapi

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/topi314/campfire-tools/server"
	"github.com/topi314/campfire-tools/server/campfire"
)

type lookupClub struct {
	ID                           string `json:"id"`
	Name                         string `json:"name"`
	AvatarURL                    string `json:"avatarUrl"`
	CreatedByCommunityAmbassador bool   `json:"createdByCommunityAmbassador"`
	// Tracked clubs have pages in the tracker.
	Tracked bool `json:"tracked"`
}

type lookupResult struct {
	Event         Event      `json:"event"`
	Club          lookupClub `json:"club"`
	CheckedIn     []Member   `json:"checkedIn"`
	Accepted      []Member   `json:"accepted"`
	TotalAccepted int        `json:"totalAccepted"`
	TotalCheckIns int        `json:"totalCheckIns"`
	CheckInRate   float64    `json:"checkInRate"`
}

// WebLookupEvent shows who accepted and checked in to any event, without login. The event is the id in the path, or
// a link or id in ?event=.
func (h *handler) lookupEvent(w http.ResponseWriter, r *http.Request) {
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
	for _, list := range [][]Member{checkedIn, accepted} {
		for i := range list {
			list[i].AvatarURL = avatarImageSize(list[i].AvatarURL, 64)
		}
	}
	totalCheckIns := len(checkedIn)
	totalAccepted := totalCheckIns + len(accepted)

	writeJSON(w, http.StatusOK, lookupResult{
		Event: Event{
			ID:                           event.ID,
			Name:                         event.Name,
			CoverPhotoURL:                server.ImageURL(event.CoverPhotoURL, 128),
			ClubAvatarURL:                server.ImageURL(event.Club.AvatarURL, 128),
			Details:                      event.Details,
			Address:                      event.Address,
			Location:                     event.Location,
			MapURL:                       EventMapURL(event.Location, event.Address),
			Time:                         event.EventTime,
			EndTime:                      event.EventEndTime,
			Finished:                     !event.EventEndTime.IsZero() && event.EventEndTime.Before(time.Now()),
			DiscordInterested:            event.DiscordInterested,
			CampfireLiveEventID:          event.CampfireLiveEventID,
			CampfireLiveEventName:        event.CampfireLiveEvent.EventName,
			Creator:                      NewMemberFromCampfire(event.Creator, event.ClubID, 64),
			CreatedByCommunityAmbassador: event.CreatedByCommunityAmbassador,
		},
		Club: lookupClub{
			ID:                           event.ClubID,
			Name:                         event.Club.Name,
			AvatarURL:                    server.ImageURL(event.Club.AvatarURL, 64),
			CreatedByCommunityAmbassador: event.Club.CreatedByCommunityAmbassador,
			Tracked:                      tracked,
		},
		CheckedIn:     nonNil(checkedIn),
		Accepted:      nonNil(accepted),
		TotalAccepted: totalAccepted,
		TotalCheckIns: totalCheckIns,
		CheckInRate:   CalcCheckInRate(totalAccepted, totalCheckIns),
	})
}
