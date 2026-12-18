package tracker

import (
	"context"
	"net/http"

	"github.com/topi314/campfire-tools/server/auth"
	"github.com/topi314/campfire-tools/server/database"
	"github.com/topi314/campfire-tools/server/web/models"
)

func (h *handler) raffleConfirmNotice(ctx context.Context, raffleID int, memberID string) RaffleNotice {
	state, err := h.DB.GetRaffleConfirmState(ctx, raffleID, memberID)
	if err != nil || state == nil {
		return RaffleNotice{Person: "This winner", Gone: true}
	}
	notice := RaffleNotice{Person: state.DisplayName}
	if state.DisplayName == "" {
		notice.Person = "This winner"
	}
	if !state.Confirmed.Valid || !state.Confirmed.Bool {
		notice.Gone = true
		return notice
	}
	if state.MarkerName.Valid {
		notice.Marker = state.MarkerName.String
	}
	if state.ConfirmedAt.Valid {
		notice.At = state.ConfirmedAt.Time
		notice.HasAt = true
	}
	return notice
}

func splitRaffleWinners(rows []database.RaffleWinnerWithMember, clubID, token string) (current, confirmed, past []models.Winner) {
	for _, row := range rows {
		winner := models.NewWinner(row, clubID, token)
		switch {
		case row.Past:
			past = append(past, winner)
		default:
			current = append(current, winner)
		}
	}
	return current, confirmed, past
}

func raffleCanBlock(r *http.Request, raffle *database.Raffle) bool {
	if raffle == nil || raffle.UserID == "" {
		return false
	}
	return auth.GetSession(r).UserID == raffle.UserID
}
