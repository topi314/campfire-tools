package tracker

import (
	"context"
	"database/sql"
	"net/http"
	"strings"

	"github.com/topi314/campfire-tools/server/auth"
	"github.com/topi314/campfire-tools/server/database"
)

func (h *handler) getAuthorizedRaffle(ctx context.Context, r *http.Request, token string) (int, *database.Raffle, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return 0, nil, sql.ErrNoRows
	}

	raffle, err := h.DB.GetRaffleByToken(ctx, token)
	if err != nil {
		return 0, nil, err
	}

	session := auth.GetSession(r)
	if raffle.UserID != "" && raffle.UserID != session.UserID {
		if session.UserID == "" {
			return 0, nil, sql.ErrNoRows
		}
		member, memberErr := h.DB.IsRaffleUser(ctx, raffle.ID, session.UserID)
		if memberErr != nil {
			return 0, nil, memberErr
		}
		if !member {
			return 0, nil, sql.ErrNoRows
		}
	}

	return raffle.ID, raffle, nil
}

func winnerLocked(winner database.RaffleWinnerWithMember, memberID string) bool {
	if winner.Member.ID != memberID {
		return false
	}
	if winner.Confirmed {
		return true
	}
	return !winner.Past
}

func countUniqueEventIDs(existing, additional []string) int {
	seen := make(map[string]struct{}, len(existing)+len(additional))
	for _, id := range existing {
		seen[id] = struct{}{}
	}
	for _, id := range additional {
		seen[id] = struct{}{}
	}
	return len(seen)
}
