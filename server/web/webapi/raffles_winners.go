package webapi

import (
	"context"
	"fmt"
	"math/rand/v2"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/topi314/campfire-tools/server/auth"
	"github.com/topi314/campfire-tools/server/campfire"
	"github.com/topi314/campfire-tools/server/database"
	"github.com/topi314/campfire-tools/server/database/dbsqlc"
	"golang.org/x/sync/errgroup"
)

func NewWinner(winner dbsqlc.GetRaffleWinnersRow, clubID, raffleToken string) Winner {
	view := Winner{
		Member:    NewMember(winner.Member, clubID, 32),
		Accepted:  int(winner.Accepted),
		CheckIns:  int(winner.CheckIns),
		Confirmed: winner.RaffleWinner.Confirmed,
		Previous:  winner.RaffleWinner.Past,
	}
	if winner.RaffleWinner.ConfirmedAt != nil {
		view.HasConfirmedAt = true
		view.ConfirmedAt = *winner.RaffleWinner.ConfirmedAt
	}
	if winner.MarkerID != nil {
		view.HasMarker = true
		view.Marker = NewDiscordUser(database.DiscordUser{
			ID:          *winner.MarkerID,
			Username:    optString(winner.MarkerUsername),
			DisplayName: optString(winner.MarkerDisplayName),
			AvatarURL:   optString(winner.MarkerAvatarUrl),
		})
	}
	return view
}

type Winner struct {
	Member
	Accepted       int         `json:"accepted"`
	CheckIns       int         `json:"checkIns"`
	Confirmed      bool        `json:"confirmed"`
	ConfirmedAt    time.Time   `json:"confirmedAt"`
	HasConfirmedAt bool        `json:"hasConfirmedAt"`
	Marker         DiscordUser `json:"marker"`
	HasMarker      bool        `json:"hasMarker"`
	Previous       bool        `json:"previous"`
}

type RaffleNotice struct {
	Person string
	Marker string
	At     time.Time
	HasAt  bool
	Gone   bool
}

func (h *handler) raffleWinners(ctx context.Context, raffle database.Raffle, pastWinners []database.RaffleWinner) ([]campfire.Member, error) {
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
				if slices.ContainsFunc(pastWinners, func(pastWinner database.RaffleWinner) bool {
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
		if err := h.DB.InsertRaffleWinners(ctx, dbsqlc.InsertRaffleWinnersParams{ID: raffleID, WinnerMemberIds: winnerIDs}); err != nil {
			return err
		}
	}

	return nil
}

func winnerLocked(winner database.RaffleWinner, memberID string) bool {
	if winner.MemberID != memberID {
		return false
	}
	if winner.Confirmed {
		return true
	}
	return !winner.Past
}

func (h *handler) raffleConfirmNotice(ctx context.Context, raffleID int, memberID string) RaffleNotice {
	state, err := h.DB.GetRaffleConfirmState(ctx, dbsqlc.GetRaffleConfirmStateParams{ID: raffleID, WinnerMemberID: memberID})
	if err != nil {
		return RaffleNotice{Person: "This winner", Gone: true}
	}
	notice := RaffleNotice{Person: state.DisplayName}
	if state.DisplayName == "" {
		notice.Person = "This winner"
	}
	if state.Confirmed == nil || !*state.Confirmed {
		notice.Gone = true
		return notice
	}
	// The display name of who confirmed, or their username when it is empty.
	if state.MarkerDisplayName != nil && *state.MarkerDisplayName != "" {
		notice.Marker = *state.MarkerDisplayName
	} else if state.MarkerUsername != nil {
		notice.Marker = *state.MarkerUsername
	}
	if state.ConfirmedAt != nil {
		notice.At = *state.ConfirmedAt
		notice.HasAt = true
	}
	return notice
}

func splitRaffleWinners(rows []dbsqlc.GetRaffleWinnersRow, clubID, token string) (current, confirmed, past []Winner) {
	for _, row := range rows {
		winner := NewWinner(row, clubID, token)
		switch {
		case row.RaffleWinner.Past:
			past = append(past, winner)
		default:
			current = append(current, winner)
		}
	}
	return current, confirmed, past
}

// raffleLiveState is the part of a raffle that changes while people use it, which the website polls.
type raffleLiveState struct {
	Winners        []Winner      `json:"winners"`
	PastWinners    []Winner      `json:"pastWinners"`
	BlockedMembers []Member      `json:"blockedMembers"`
	Users          []DiscordUser `json:"users"`
	// CanBlock is true for the owner, who can block winners from all their raffles.
	CanBlock bool `json:"canBlock"`
}

func (h *handler) raffleLive(ctx context.Context, r *http.Request, raffle *database.Raffle) (raffleLiveState, error) {
	rows, err := h.DB.GetRaffleWinners(ctx, raffle.ID)
	if err != nil {
		return raffleLiveState{}, err
	}
	winners, _, past := splitRaffleWinners(rows, "", raffle.Token)
	// The website shows winners on big cards.
	for _, list := range [][]Winner{winners, past} {
		for i := range list {
			list[i].AvatarURL = avatarImageSize(list[i].AvatarURL, 128)
		}
	}

	var blocked []Member
	if raffle.UserID != "" {
		members, err := h.DB.GetDiscordUserRaffleBlockedMembers(ctx, raffle.UserID)
		if err != nil {
			return raffleLiveState{}, err
		}
		blocked = make([]Member, len(members))
		for i, member := range members {
			blocked[i] = NewImportedMember(member, 64)
		}
	}

	access, err := h.DB.GetRaffleUsers(ctx, raffle.ID)
	if err != nil {
		return raffleLiveState{}, err
	}
	users := make([]DiscordUser, len(access))
	for i, user := range access {
		users[i] = NewDiscordUser(user)
	}

	return raffleLiveState{
		Winners:        nonNil(winners),
		PastWinners:    nonNil(past),
		BlockedMembers: nonNil(blocked),
		Users:          users,
		CanBlock:       raffleCanBlock(r, raffle),
	}, nil
}

func (h *handler) writeRaffleLive(w http.ResponseWriter, r *http.Request, raffle *database.Raffle) {
	live, err := h.raffleLive(r.Context(), r, raffle)
	if err != nil {
		writeServerError(w, r, "Failed to get raffle winners", err)
		return
	}
	writeJSON(w, http.StatusOK, live)
}

func (h *handler) getRaffleWinners(w http.ResponseWriter, r *http.Request) {
	raffle, ok := h.loadRaffle(w, r)
	if !ok {
		return
	}
	h.writeRaffleLive(w, r, raffle)
}

// drawRaffle draws new winners. Confirmed winners stay as past winners, the others are replaced.
func (h *handler) drawRaffle(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	raffle, ok := h.loadRaffle(w, r)
	if !ok {
		return
	}
	if err := h.DB.RunRaffleDraw(ctx, raffle.ID, func(existing []database.RaffleWinner) ([]string, error) {
		winners, err := h.raffleWinners(ctx, *raffle, existing)
		if err != nil {
			return nil, err
		}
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
			if err = h.DB.InsertMembers(ctx, members); err != nil {
				return nil, err
			}
		}
		memberIDs := make([]string, 0, len(winners))
		for _, winner := range winners {
			memberIDs = append(memberIDs, winner.ID)
		}
		return memberIDs, nil
	}); err != nil {
		writeServerError(w, r, "Failed to run the raffle again", err)
		return
	}
	h.writeRaffleLive(w, r, raffle)
}

// confirmRaffleWinner marks a winner as confirmed. When someone else was faster, it answers 409 with who did it.
func (h *handler) confirmRaffleWinner(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	raffle, ok := h.loadRaffle(w, r)
	if !ok {
		return
	}
	memberID := strings.TrimSpace(r.PathValue("member_id"))
	updated, err := h.DB.ConfirmRaffleWinner(ctx, dbsqlc.ConfirmRaffleWinnerParams{
		UserID:         auth.GetSession(r).UserID,
		ID:             raffle.ID,
		WinnerMemberID: memberID,
	})
	if err != nil {
		writeServerError(w, r, "Failed to confirm the winner", err)
		return
	}
	if updated == 0 {
		notice := h.raffleConfirmNotice(ctx, raffle.ID, memberID)
		message := notice.Person + " is no longer a current winner"
		if !notice.Gone {
			message = notice.Person + " was already confirmed"
			if notice.Marker != "" {
				message += " by " + notice.Marker
			}
		}
		writeError(w, http.StatusConflict, message)
		return
	}
	h.writeRaffleLive(w, r, raffle)
}

func (h *handler) unconfirmRaffleWinner(w http.ResponseWriter, r *http.Request) {
	raffle, ok := h.loadRaffle(w, r)
	if !ok {
		return
	}
	if _, err := h.DB.UnconfirmRaffleWinner(r.Context(), dbsqlc.UnconfirmRaffleWinnerParams{
		ID:             raffle.ID,
		WinnerMemberID: strings.TrimSpace(r.PathValue("member_id")),
	}); err != nil {
		writeServerError(w, r, "Failed to unmark the winner", err)
		return
	}
	h.writeRaffleLive(w, r, raffle)
}

// optString returns the string or "" for nil, for nullable columns of LEFT JOINs.
func optString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
