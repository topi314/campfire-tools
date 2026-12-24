package database

import (
	"github.com/topi314/campfire-tools/server/database/dbsqlc"
)

type Club = dbsqlc.Club

type Event = dbsqlc.Event

// EventSummary is an event without its raw JSON.
type EventSummary = dbsqlc.EventSummary

// NewEventSummary drops the raw JSON of an event.
func NewEventSummary(event Event) EventSummary {
	return EventSummary{
		ID:                           event.ID,
		Name:                         event.Name,
		Details:                      event.Details,
		Address:                      event.Address,
		Location:                     event.Location,
		CreatorID:                    event.CreatorID,
		CoverPhotoURL:                event.CoverPhotoURL,
		Time:                         event.Time,
		EndTime:                      event.EndTime,
		DiscordInterested:            event.DiscordInterested,
		CreatedByCommunityAmbassador: event.CreatedByCommunityAmbassador,
		CampfireLiveEventID:          event.CampfireLiveEventID,
		CampfireLiveEventName:        event.CampfireLiveEventName,
		ClubID:                       event.ClubID,
		ImportedAt:                   event.ImportedAt,
		Finished:                     event.Finished,
		LastAutoImportedAt:           event.LastAutoImportedAt,
		Category:                     event.Category,
		UnavailableAt:                event.UnavailableAt,
	}
}

type Member = dbsqlc.Member

type EventRSVP = dbsqlc.EventRsvp

type Raffle = dbsqlc.Raffle

type RaffleWinner = dbsqlc.RaffleWinner

type Checklist = dbsqlc.Checklist

type DiscordUser = dbsqlc.DiscordUser
