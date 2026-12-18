package webapi

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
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
			event, err := h.FetchEvent(egCtx, eventID)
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
				results[i] = event
				return nil
			}

			event, err := h.FetchEvent(egCtx, eventID)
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
