package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/topi314/campfire-tools/internal/eventcategory"
	"github.com/topi314/campfire-tools/server/campfire"
	"github.com/topi314/campfire-tools/server/database"
	"github.com/topi314/campfire-tools/server/database/dbsqlc"
)

func (s *Server) importEvents() {
	for {
		s.doImportEvents()
		time.Sleep(10 * time.Second)
	}
}

func (s *Server) doImportEvents() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	if err := s.doImportNextEvent(ctx); err != nil {
		slog.ErrorContext(ctx, "Failed to import next event", slog.Any("err", err))
	}
}

func (s *Server) doImportNextEvent(ctx context.Context) error {
	club, err := s.DB.GetNextClubImport(ctx)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return err
	}

	slog.InfoContext(ctx, "Importing events for club", slog.String("club_id", club.ID), slog.String("club_name", club.Name))

	importErr := s.ImportActiveClubEvents(ctx, club.ID)

	// The import may have used up ctx; the mark must still be written, or this club is picked again in 10s.
	markCtx, cancel := bookkeepingContext(ctx)
	defer cancel()
	if err = s.DB.UpdateClubLastAutoEventImported(markCtx, club.ID); err != nil {
		slog.ErrorContext(ctx, "Failed to update club last auto event import", slog.String("club_id", club.ID), slog.Any("err", err))
	}

	return importErr
}

func (s *Server) ImportActiveClubEvents(ctx context.Context, clubID string) error {
	club, events, err := s.Campfire.GetFutureEvents(ctx, clubID, nil)
	if err != nil {
		if errors.Is(err, campfire.ErrClubNotFound) {
			slog.WarnContext(ctx, "Club no longer exists on Campfire, stopping auto import", slog.String("club_id", clubID))
			if err = s.DB.MarkClubUnavailable(ctx, clubID); err != nil {
				return fmt.Errorf("failed to mark club unavailable: %w", err)
			}
			return nil
		}
		return err
	}
	if err = s.saveClub(ctx, club); err != nil {
		return err
	}

	if err = s.importActiveEvents(ctx, clubID, events); err != nil {
		return err
	}

	// A meetup created and finished between two runs never shows up in the active feed.
	if err = s.importMissedPastEvents(ctx, clubID); err != nil {
		slog.ErrorContext(ctx, "Failed to import missed past events", slog.String("club_id", clubID), slog.Any("err", err))
	}

	return nil
}

const missedEventsPageSize = 20

// importMissedPastEvents imports the club's most recent past events that were never stored.
func (s *Server) importMissedPastEvents(ctx context.Context, clubID string) error {
	pastEvents, err := s.Campfire.GetRecentPastEvents(ctx, clubID, missedEventsPageSize)
	if err != nil {
		return err
	}

	var ids []string
	for _, event := range pastEvents {
		if event.ID != "" {
			ids = append(ids, event.ID)
		}
	}
	if len(ids) == 0 {
		return nil
	}

	stored, err := s.DB.GetStoredEventIDs(ctx, ids)
	if err != nil {
		return err
	}

	for _, id := range ids {
		if slices.Contains(stored, id) {
			continue
		}
		slog.InfoContext(ctx, "Importing missed past event", slog.String("club_id", clubID), slog.String("event_id", id))
		if err = s.importEvent(ctx, id); err != nil {
			slog.ErrorContext(ctx, "Failed to import missed past event", slog.String("club_id", clubID), slog.String("event_id", id), slog.Any("err", err))
		}
	}

	return nil
}

func (s *Server) importActiveEvents(ctx context.Context, clubID string, events []campfire.Event) error {
	if len(events) == 0 {
		return nil
	}

	var err error

	slog.InfoContext(ctx, "Found future events to import", slog.String("club_id", clubID), slog.Int("events", len(events)))

	for _, event := range events {
		members := eventMembers(event)
		if eventMembersIncomplete(event) {
			members, _, err = s.Campfire.GetEventMembers(ctx, event.ID, nil)
			if err != nil {
				return err
			}
		}

		if processErr := s.ProcessEventImport(ctx, event, members); processErr != nil {
			slog.ErrorContext(ctx, "Failed to insert event RSVPs", slog.String("club_id", clubID), slog.String("event_id", event.ID), slog.Any("err", processErr))
			continue
		}
		slog.InfoContext(ctx, "Imported event",
			slog.String("club_id", clubID),
			slog.String("event_id", event.ID),
			slog.String("event_name", event.Name),
			slog.Int("rsvps", len(event.RSVPStatuses)),
			slog.Int("members", len(members)),
		)
	}

	return nil
}

func eventMembers(event campfire.Event) []campfire.Member {
	members := make([]campfire.Member, 0, len(event.Members.Edges))
	for _, edge := range event.Members.Edges {
		members = append(members, edge.Node)
	}
	return members
}

func eventMembersIncomplete(event campfire.Event) bool {
	return event.Members.PageInfo.HasNextPage || event.Members.TotalCount > len(event.Members.Edges)
}

func (s *Server) saveClub(ctx context.Context, club *campfire.Club) error {
	if club == nil || club.ID == "" {
		return fmt.Errorf("failed to fetch club")
	}

	if err := s.DB.InsertMembers(ctx, []database.Member{{
		ID:          club.Creator.ID,
		Username:    club.Creator.Username,
		DisplayName: club.Creator.DisplayName,
		AvatarURL:   club.Creator.AvatarURL,
		RawJSON:     club.Creator.Raw,
	}}); err != nil {
		return fmt.Errorf("failed to insert club creator: %w", err)
	}

	if err := s.DB.InsertClubs(ctx, []database.Club{{
		ID:                           club.ID,
		Name:                         club.Name,
		AvatarURL:                    club.AvatarURL,
		CreatorID:                    club.Creator.ID,
		CreatedByCommunityAmbassador: club.CreatedByCommunityAmbassador,
		RawJSON:                      club.Raw,
	}}); err != nil {
		return fmt.Errorf("failed to insert club: %w", err)
	}

	return nil
}

// ensureClub stores a club that isn't stored yet, without touching an existing one
// (saveClub would reset its auto import schedule on every event update).
func (s *Server) ensureClub(ctx context.Context, club campfire.Club) error {
	if err := s.DB.InsertMembers(ctx, []database.Member{{
		ID:          club.Creator.ID,
		Username:    club.Creator.Username,
		DisplayName: club.Creator.DisplayName,
		AvatarURL:   club.Creator.AvatarURL,
		RawJSON:     club.Creator.Raw,
	}}); err != nil {
		return fmt.Errorf("failed to insert club creator: %w", err)
	}

	if err := s.DB.InsertClubIfMissing(ctx, dbsqlc.InsertClubIfMissingParams{
		ID:                           club.ID,
		Name:                         club.Name,
		AvatarURL:                    club.AvatarURL,
		CreatorID:                    club.Creator.ID,
		CreatedByCommunityAmbassador: club.CreatedByCommunityAmbassador,
		RawJSON:                      club.Raw,
	}); err != nil {
		return fmt.Errorf("failed to insert club: %w", err)
	}

	return nil
}

// ProcessFullEventImport stores an event fetched with GetEvent. If Campfire paged its members,
// the rest are fetched first, so the event is never stored (and marked finished) with only some of them.
func (s *Server) ProcessFullEventImport(ctx context.Context, event campfire.Event) error {
	members := eventMembers(event)
	if eventMembersIncomplete(event) {
		var err error
		members, _, err = s.Campfire.GetEventMembers(ctx, event.ID, nil)
		if err != nil {
			return fmt.Errorf("failed to fetch remaining event members: %w", err)
		}
	}
	return s.ProcessEventImport(ctx, event, members)
}

func (s *Server) ProcessEventImport(ctx context.Context, event campfire.Event, members []campfire.Member) error {
	// The event references its club, which may not be stored yet (e.g. an event opened on the raffle page).
	if event.Club.ID != "" {
		if err := s.ensureClub(ctx, event.Club); err != nil {
			return err
		}
	} else if event.ClubID != "" {
		return fmt.Errorf("event %s has club %s but Campfire returned no club details", event.ID, event.ClubID)
	}

	dbEvent := database.Event{
		ID:                           event.ID,
		Name:                         event.Name,
		Details:                      event.Details,
		Address:                      event.Address,
		Location:                     event.Location,
		CreatorID:                    event.Creator.ID,
		CoverPhotoURL:                event.CoverPhotoURL,
		Time:                         event.EventTime,
		EndTime:                      event.EventEndTime,
		Finished:                     event.EventEndTime.Before(time.Now()),
		DiscordInterested:            event.DiscordInterested,
		CreatedByCommunityAmbassador: event.CreatedByCommunityAmbassador,
		CampfireLiveEventID:          event.CampfireLiveEventID,
		CampfireLiveEventName:        event.CampfireLiveEvent.EventName,
		Category:                     eventcategory.FromName(event.CampfireLiveEvent.EventName),
		ClubID:                       event.ClubID,
		RawJSON:                      event.Raw,
	}

	allMembers := make([]database.Member, 0, len(members)+1)
	for _, member := range members {
		allMembers = append(allMembers, database.Member{
			ID:          member.ID,
			Username:    member.Username,
			DisplayName: member.DisplayName,
			AvatarURL:   member.AvatarURL,
			RawJSON:     member.Raw,
		})
	}
	if !slices.ContainsFunc(allMembers, func(m database.Member) bool {
		return m.ID == event.Creator.ID
	}) {
		allMembers = append(allMembers, database.Member{
			ID:          event.Creator.ID,
			Username:    event.Creator.Username,
			DisplayName: event.Creator.DisplayName,
			AvatarURL:   event.Creator.AvatarURL,
			RawJSON:     event.Creator.Raw,
		})
	}

	var rsvps []database.EventRSVP
	for _, rsvp := range event.RSVPStatuses {
		rsvps = append(rsvps, database.EventRSVP{
			EventID:  event.ID,
			MemberID: rsvp.UserID,
			Status:   rsvp.RSVPStatus,
		})
		if !slices.ContainsFunc(allMembers, func(m database.Member) bool {
			return m.ID == rsvp.UserID
		}) {
			allMembers = append(allMembers, database.Member{
				ID:          rsvp.UserID,
				Username:    "",
				DisplayName: "",
				AvatarURL:   "",
				RawJSON:     []byte("{}"),
			})
		}
	}

	// One transaction: the event is never stored as finished without its members and RSVPs.
	if err := s.DB.ImportEvent(ctx, dbEvent, allMembers, rsvps); err != nil {
		return fmt.Errorf("failed to import event: %w", err)
	}

	return nil
}
