package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/topi314/campfire-tools/internal/eventcategory"
	"github.com/topi314/campfire-tools/internal/tsync"
	"github.com/topi314/campfire-tools/server/campfire"
	"github.com/topi314/campfire-tools/server/database"
	"golang.org/x/sync/errgroup"
)

// FetchEventID returns the ID of an event given as a link or an ID.
func (s *Server) FetchEventID(ctx context.Context, event string) (string, error) {
	if strings.HasPrefix(event, "https://") {
		eventID, err := s.Campfire.ResolveEventID(ctx, event)
		if err != nil {
			return "", fmt.Errorf("failed to resolve event ID from URL %q: %w", event, err)
		}
		return eventID, nil
	}

	dbEvent, err := s.DB.GetEvent(ctx, event)
	if err == nil {
		return dbEvent.Event.ID, nil
	}

	campfireEvent, err := s.Campfire.GetEvent(ctx, event)
	if err != nil {
		return "", fmt.Errorf("failed to fetch event %q: %w", event, err)
	}

	return campfireEvent.ID, nil
}

// FetchEvent returns an event with its members, given as a link or an ID. Finished events come from the database,
// others from Campfire, which also updates the stored copy.
func (s *Server) FetchEvent(ctx context.Context, event string) (*campfire.Event, error) {
	event = strings.TrimSpace(event)

	if strings.HasPrefix(event, "https://") {
		eventID, err := s.Campfire.ResolveEventID(ctx, event)
		if err != nil {
			return nil, fmt.Errorf("failed to resolve event ID from URL %q: %w", event, err)
		}
		event = eventID
	}

	dbEvent, dbErr := s.DB.GetEvent(ctx, event)
	if dbErr == nil && dbEvent.Event.Finished {
		return s.storedEvent(ctx, dbEvent.Event)
	}

	// Not stored, or not finished yet: fetch from Campfire. For an event that has just ended this is
	// its final import, which also marks it finished. Never mark it finished without that import.
	fullEvent, err := s.Campfire.GetEvent(ctx, event)
	if err != nil {
		if dbErr == nil && !errors.Is(err, campfire.ErrEventNotFound) {
			slog.WarnContext(ctx, "Failed to fetch event from Campfire, serving stored copy", slog.String("event_id", event), slog.Any("err", err))
			return s.storedEvent(ctx, dbEvent.Event)
		}
		return nil, err
	}
	if importErr := s.ProcessFullEventImport(ctx, *fullEvent); importErr != nil {
		slog.ErrorContext(ctx, "Failed to update event in database", slog.String("event_id", event), slog.Any("err", importErr))
	}
	return fullEvent, nil
}

// storedEvent rebuilds a Campfire event with its members from the database.
func (s *Server) storedEvent(ctx context.Context, event database.Event) (*campfire.Event, error) {
	var fullEvent campfire.Event
	if err := json.Unmarshal(event.RawJSON, &fullEvent); err != nil {
		return nil, err
	}

	members, err := s.DB.GetEventMembers(ctx, event.ID)
	if err != nil {
		return nil, err
	}

	fullEvent.RSVPStatuses = nil
	fullEvent.Members.Edges = nil
	fullEvent.Members.TotalCount = 0

	for _, member := range members {
		fullEvent.RSVPStatuses = append(fullEvent.RSVPStatuses, campfire.RSVPStatus{
			UserID:     member.Member.ID,
			RSVPStatus: member.EventRsvp.Status,
		})
		fullEvent.Members.TotalCount++

		var fullMember campfire.Member
		if err = json.Unmarshal(member.Member.RawJSON, &fullMember); err != nil {
			return nil, err
		}
		fullEvent.Members.Edges = append(fullEvent.Members.Edges, campfire.Edge[campfire.Member]{
			Node:   fullMember,
			Cursor: "",
		})
	}

	return &fullEvent, nil
}

// FetchEventsWithMembers fetches events given as links or IDs and leaves out the ones without anybody who said
// yes or no, like the exports and raffles need.
func (s *Server) FetchEventsWithMembers(ctx context.Context, allEvents []string) ([]campfire.Event, error) {
	var (
		events []campfire.Event
		mu     sync.Mutex
	)

	eg, ctx := errgroup.WithContext(ctx)
	for _, eventID := range allEvents {
		eg.Go(func() error {
			event, err := s.FetchEvent(ctx, eventID)
			if err != nil {
				if errors.Is(err, campfire.ErrUnsupportedMeetup) {
					return nil
				}

				return fmt.Errorf("failed to fetch event %q: %w", eventID, err)
			}

			if len(event.RSVPStatuses) == 0 {
				return nil
			}

			mu.Lock()
			defer mu.Unlock()
			events = append(events, *event)

			return nil
		})
	}

	if err := eg.Wait(); err != nil {
		return nil, fmt.Errorf("failed to fetch events: %w", err)
	}

	if len(events) == 0 {
		return nil, errors.New("no valid events found in the provided list")
	}

	return events, nil
}

// ImportEvents fetches events given as links or IDs and stores them with their clubs and members.
func (s *Server) ImportEvents(ctx context.Context, eventIDs []string) error {
	var (
		events []campfire.Event
		mu     sync.Mutex
	)

	var eg tsync.ErrorGroup
	for _, eventID := range eventIDs {
		eg.Go(func() error {
			event, err := s.FetchEvent(ctx, eventID)
			if err != nil {
				return fmt.Errorf("failed to fetch event %q: %w", eventID, err)
			}
			if event.ID == "" {
				return nil
			}

			mu.Lock()
			events = append(events, *event)
			mu.Unlock()

			return nil
		})
	}

	if err := eg.Wait(); err != nil {
		return fmt.Errorf("failed to fetch events: %w", err)
	}

	if len(events) == 0 {
		return errors.New("no valid events to import")
	}

	slog.InfoContext(ctx, "Fetched all events", slog.Int("count", len(events)))

	return s.BulkProcessEvents(ctx, events)
}

// BulkProcessEvents stores events with their clubs, members and RSVPs.
func (s *Server) BulkProcessEvents(ctx context.Context, allEvents []campfire.Event) error {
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

	if err := s.DB.InsertMembers(ctx, members); err != nil {
		return fmt.Errorf("failed to insert members: %w", err)
	}

	if err := s.DB.InsertClubs(ctx, clubs); err != nil {
		return fmt.Errorf("failed to insert clubs: %w", err)
	}

	if err := s.DB.InsertEvents(ctx, events); err != nil {
		return fmt.Errorf("failed to insert events: %w", err)
	}

	if err := s.DB.InsertEventRSVPs(ctx, rsvps); err != nil {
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

// EventURL is the link of an event in Campfire.
func EventURL(id string) string {
	return fmt.Sprintf("https://campfire.scopely.com/discover/meetup/%s", id)
}
