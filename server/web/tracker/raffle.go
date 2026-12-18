package tracker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"slices"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/lib/pq"

	"github.com/topi314/campfire-tools/server/campfire"
	"github.com/topi314/campfire-tools/server/database"
	"github.com/topi314/campfire-tools/server/web/models"
)

type RaffleNotice struct {
	Person string
	Marker string
	At     time.Time
	HasAt  bool
	Gone   bool
}

func (h *handler) raffleWinners(ctx context.Context, raffle database.Raffle, pastWinners []database.RaffleWinnerWithMember) ([]campfire.Member, error) {
	var blockedMemberIDs []string
	if raffle.UserID != "" {
		var err error
		blockedMemberIDs, err = h.DB.GetDiscordUserRaffleBlockedMemberIDs(ctx, raffle.UserID)
		if err != nil {
			return nil, fmt.Errorf("failed to get raffle blocked members: %w", err)
		}
	}

	eg, egCtx := errgroup.WithContext(ctx)
	var eventIDs []string
	var members []campfire.Member
	var mu sync.Mutex
	for _, eventID := range raffle.Events {
		eg.Go(func() error {
			event, err := h.fetchEvent(egCtx, eventID)
			if err != nil {
				return fmt.Errorf("failed to fetch event id %q: %w", eventID, err)
			}

			mu.Lock()
			defer mu.Unlock()

			eventIDs = append(eventIDs, event.ID)

			if len(event.RSVPStatuses) == 0 {
				return nil
			}

			for _, rsvpStatus := range event.RSVPStatuses {
				// Only consider checked-in members if `onlyCheckedIn` is true
				if rsvpStatus.RSVPStatus == "DECLINED" || (raffle.OnlyCheckedIn && rsvpStatus.RSVPStatus != "CHECKED_IN") {
					continue
				}

				// Skip if the user is already in the members
				if raffle.SingleEntry && slices.ContainsFunc(members, func(member campfire.Member) bool {
					return member.ID == rsvpStatus.UserID
				}) {
					continue
				}

				// Skip if the user is blocked from the raffle owner's draws
				if slices.Contains(blockedMemberIDs, rsvpStatus.UserID) {
					continue
				}

				// Confirmed winners stay out. Current winners are locked so another draw cannot pick them.
				if slices.ContainsFunc(pastWinners, func(pastWinner database.RaffleWinnerWithMember) bool {
					return winnerLocked(pastWinner, rsvpStatus.UserID)
				}) {
					continue
				}

				// Skip if we don't have the member's information
				member, ok := campfire.FindMember(rsvpStatus.UserID, *event)
				if !ok {
					continue
				}

				members = append(members, member)
			}

			return nil
		})
	}
	if err := eg.Wait(); err != nil {
		return nil, err
	}

	winners := make([]campfire.Member, 0, raffle.WinnerCount)
	for {
		if len(members) == 0 || len(winners) >= raffle.WinnerCount {
			break
		}
		num := rand.N(len(members))
		member := members[num]
		members = slices.Delete(members, num, num+1) // Remove selected member to avoid duplicates

		// If the member has already won, skip them.
		// This can happen if singleEntry is false.
		if slices.ContainsFunc(winners, func(winner campfire.Member) bool {
			return winner.ID == member.ID
		}) {
			continue
		}

		winners = append(winners, member)
	}

	return winners, nil
}

func (h *handler) fetchRaffleRenderEvents(ctx context.Context, clubID string, eventIDs []string) ([]models.Event, error) {
	if len(eventIDs) == 0 {
		return nil, nil
	}

	eg, egCtx := errgroup.WithContext(ctx)
	results := make([]models.Event, len(eventIDs))
	for i, eventID := range eventIDs {
		eg.Go(func() error {
			if dbEvent, err := h.DB.GetEvent(egCtx, eventID); err == nil {
				event := models.NewEvent(dbEvent.Event, 32, "")
				if clubID == "" {
					event.URL = fmt.Sprintf("/event/%s", event.ID)
				}
				results[i] = event
				return nil
			}

			event, err := h.fetchEvent(egCtx, eventID)
			if err != nil {
				return fmt.Errorf("failed to fetch event id %q: %w", eventID, err)
			}

			renderEvent := models.Event{
				ID:                           event.ID,
				Name:                         event.Name,
				CoverPhotoURL:                models.ImageURL(event.CoverPhotoURL, 32),
				Details:                      event.Details,
				Time:                         event.EventTime,
				EndTime:                      event.EventEndTime,
				CreatedByCommunityAmbassador: event.CreatedByCommunityAmbassador,
			}
			if clubID != "" {
				renderEvent.URL = fmt.Sprintf("/tracker/event/%s", renderEvent.ID)
			} else {
				renderEvent.URL = fmt.Sprintf("/event/%s", renderEvent.ID)
			}
			results[i] = renderEvent
			return nil
		})
	}
	if err := eg.Wait(); err != nil {
		return nil, err
	}

	return results, nil
}

func (h *handler) processRaffleWinners(ctx context.Context, raffleID int, winners []campfire.Member, create bool) error {
	if len(winners) > 0 {
		members := make([]database.Member, 0, len(winners))
		for _, winner := range winners {
			members = append(members, database.Member{
				ID:          winner.ID,
				Username:    winner.Username,
				DisplayName: winner.DisplayName,
				AvatarURL:   winner.AvatarURL,
				RawJSON:     winner.Raw,
			})
		}
		if err := h.DB.InsertMembers(ctx, members); err != nil {
			return err
		}
	}

	if !create {
		if err := h.DB.DeleteNotConfirmedRaffleWinners(ctx, raffleID); err != nil {
			return err
		}
		if err := h.DB.MarkRaffleWinnersAsPast(ctx, raffleID); err != nil {
			return err
		}
	}

	if len(winners) > 0 {
		winnerIDs := make([]string, 0, len(winners))
		for _, winner := range winners {
			winnerIDs = append(winnerIDs, winner.ID)
		}
		if err := h.DB.InsertRaffleWinners(ctx, raffleID, winnerIDs); err != nil {
			return err
		}
	}

	return nil
}

func (h *handler) fetchEventID(ctx context.Context, event string) (string, error) {
	if strings.HasPrefix(event, "https://") {
		eventID, err := h.Campfire.ResolveEventID(ctx, event)
		if err != nil {
			return "", fmt.Errorf("failed to resolve event ID from URL %q: %w", event, err)
		}
		return eventID, nil
	}

	dbEvent, err := h.DB.GetEvent(ctx, event)
	if err == nil {
		return dbEvent.Event.ID, nil
	}

	campfireEvent, err := h.Campfire.GetEvent(ctx, event)
	if err != nil {
		return "", fmt.Errorf("failed to fetch event %q: %w", event, err)
	}

	return campfireEvent.ID, nil
}

func (h *handler) fetchEvent(ctx context.Context, event string) (*campfire.Event, error) {
	event = strings.TrimSpace(event)

	if strings.HasPrefix(event, "https://") {
		eventID, err := h.Campfire.ResolveEventID(ctx, event)
		if err != nil {
			return nil, fmt.Errorf("failed to resolve event ID from URL %q: %w", event, err)
		}
		event = eventID
	}

	dbEvent, dbErr := h.DB.GetEvent(ctx, event)
	if dbErr == nil && dbEvent.Finished {
		return h.unmarshalEvent(ctx, *dbEvent)
	}

	// Not stored, or not finished yet: fetch from Campfire. For an event that has just ended this is
	// its final import, which also marks it finished. Never mark it finished without that import.
	fullEvent, err := h.Campfire.GetEvent(ctx, event)
	if err != nil {
		if dbErr == nil && !errors.Is(err, campfire.ErrEventNotFound) {
			slog.WarnContext(ctx, "Failed to fetch event from Campfire, serving stored copy", slog.String("event_id", event), slog.Any("err", err))
			return h.unmarshalEvent(ctx, *dbEvent)
		}
		return nil, err
	}
	if importErr := h.ProcessFullEventImport(ctx, *fullEvent); importErr != nil {
		slog.ErrorContext(ctx, "Failed to update event in database", slog.String("event_id", event), slog.Any("err", importErr))
	}
	return fullEvent, nil
}

func (h *handler) unmarshalEvent(ctx context.Context, event database.EventWithCreator) (*campfire.Event, error) {
	var fullEvent campfire.Event
	if err := json.Unmarshal(event.Event.RawJSON, &fullEvent); err != nil {
		return nil, err
	}

	members, err := h.DB.GetEventMembers(ctx, event.Event.ID)
	if err != nil {
		return nil, err
	}

	fullEvent.RSVPStatuses = nil
	fullEvent.Members.Edges = nil
	fullEvent.Members.TotalCount = 0

	for _, member := range members {
		fullEvent.RSVPStatuses = append(fullEvent.RSVPStatuses, campfire.RSVPStatus{
			UserID:     member.ID,
			RSVPStatus: member.Status,
		})
		fullEvent.Members.TotalCount++

		var fullMember campfire.Member
		if err = json.Unmarshal(member.RawJSON, &fullMember); err != nil {
			return nil, err
		}
		fullEvent.Members.Edges = append(fullEvent.Members.Edges, campfire.Edge[campfire.Member]{
			Node:   fullMember,
			Cursor: "",
		})
	}

	return &fullEvent, nil
}

func (h *handler) insertRaffle(ctx context.Context, raffle database.Raffle) (database.Raffle, error) {
	var lastErr error
	for range 3 {
		token, err := newChecklistToken()
		if err != nil {
			return raffle, err
		}
		raffle.Token = token

		id, err := h.DB.InsertRaffle(ctx, raffle)
		if err == nil {
			raffle.ID = id
			return raffle, nil
		}

		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			lastErr = err
			continue
		}
		return raffle, err
	}
	if lastErr == nil {
		lastErr = errors.New("failed to create raffle")
	}
	return raffle, lastErr
}
