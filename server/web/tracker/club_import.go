package tracker

import (
	"context"
	"fmt"
	"log/slog"
	"regexp"
	"slices"
	"time"

	"github.com/topi314/campfire-tools/internal/eventcategory"
	"github.com/topi314/campfire-tools/server/campfire"
	"github.com/topi314/campfire-tools/server/database"
)

// Example URL: https://campfire.onelink.me/eBr8?af_dp=campfire://&af_force_deeplink=true&deep_link_sub1=cj1jbHVicyZjPWI2MzJmYzhlLTBiNDEtNDlkZS1hZGUyLTIxYjBjZDgxZGI2OSZpPXRydWU=

// Regex matching urls like: https://campfire.onelink.me/ with query parameters
var clubURLRegex = regexp.MustCompile(`https://campfire\.onelink\.me/[a-zA-Z0-9]+(?:\?[^ ]*)?`)

func (h *handler) bulkProcessEvents(ctx context.Context, allEvents []campfire.Event) error {
	now := time.Now()
	var (
		members []database.Member
		clubs   []database.Club
		events  []database.Event
		rsvps   []database.EventRSVP
	)

	for _, event := range allEvents {
		for _, member := range event.Members.Edges {
			if containsMember(members, member.Node.ID) {
				continue
			}
			members = append(members, database.Member{
				ID:          member.Node.ID,
				Username:    member.Node.Username,
				DisplayName: member.Node.DisplayName,
				AvatarURL:   member.Node.AvatarURL,
				RawJSON:     member.Node.Raw,
			})
		}

		if !slices.ContainsFunc(clubs, func(c database.Club) bool {
			return c.ID == event.Club.ID
		}) {
			clubs = append(clubs, database.Club{
				ID:                           event.Club.ID,
				Name:                         event.Club.Name,
				AvatarURL:                    event.Club.AvatarURL,
				CreatorID:                    event.Club.Creator.ID,
				CreatedByCommunityAmbassador: event.Club.CreatedByCommunityAmbassador,
				RawJSON:                      event.Club.Raw,
			})

			if !containsMember(members, event.Club.Creator.ID) {
				members = append(members, database.Member{
					ID:          event.Club.Creator.ID,
					Username:    event.Club.Creator.Username,
					DisplayName: event.Club.Creator.DisplayName,
					AvatarURL:   event.Club.Creator.AvatarURL,
					RawJSON:     event.Club.Creator.Raw,
				})
			}
		}

		if !slices.ContainsFunc(events, func(e database.Event) bool {
			return e.ID == event.ID
		}) {
			events = append(events, database.Event{
				ID:                           event.ID,
				Name:                         event.Name,
				Details:                      event.Details,
				Address:                      event.Address,
				Location:                     event.Location,
				CreatorID:                    event.Creator.ID,
				CoverPhotoURL:                event.CoverPhotoURL,
				Time:                         event.EventTime,
				EndTime:                      event.EventEndTime,
				Finished:                     event.EventEndTime.Before(now),
				DiscordInterested:            event.DiscordInterested,
				CreatedByCommunityAmbassador: event.CreatedByCommunityAmbassador,
				CampfireLiveEventID:          event.CampfireLiveEventID,
				CampfireLiveEventName:        event.CampfireLiveEvent.EventName,
				Category:                     eventcategory.FromName(event.CampfireLiveEvent.EventName),
				ClubID:                       event.ClubID,
				RawJSON:                      event.Raw,
			})

			for _, rsvpStatus := range event.RSVPStatuses {
				if !containsMember(members, rsvpStatus.UserID) {
					members = append(members, database.Member{
						ID:          rsvpStatus.UserID,
						Username:    "",
						DisplayName: "",
						AvatarURL:   "",
						RawJSON:     []byte("{}"),
					})
				}
				rsvps = append(rsvps, database.EventRSVP{
					EventID:  event.ID,
					MemberID: rsvpStatus.UserID,
					Status:   rsvpStatus.RSVPStatus,
				})
			}
		}
	}

	if err := h.DB.InsertMembers(ctx, members); err != nil {
		return fmt.Errorf("failed to insert members: %w", err)
	}

	if err := h.DB.InsertClubs(ctx, clubs); err != nil {
		return fmt.Errorf("failed to insert clubs: %w", err)
	}

	if err := h.DB.InsertEvents(ctx, events); err != nil {
		return fmt.Errorf("failed to insert events: %w", err)
	}

	if err := h.DB.InsertEventRSVPs(ctx, rsvps); err != nil {
		return fmt.Errorf("failed to add event RSVPs: %w", err)
	}

	slog.InfoContext(ctx, "Members added for events",
		slog.Int("member_count", len(members)),
		slog.Int("club_count", len(clubs)),
		slog.Int("event_count", len(events)),
		slog.Int("rsvp_count", len(rsvps)),
	)

	return nil
}

func containsMember(members []database.Member, memberID string) bool {
	return slices.ContainsFunc(members, func(m database.Member) bool {
		return m.ID == memberID
	})
}
