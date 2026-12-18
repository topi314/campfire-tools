package tracker

import (
	"context"
	"slices"

	"github.com/topi314/campfire-tools/server/database"
	"github.com/topi314/campfire-tools/server/web/models"
)

// userClubs returns all clubs in the given order, with the ones the user pinned first.
func (h *handler) userClubs(ctx context.Context, userID string, sort string) ([]models.ClubWithEvents, error) {
	clubs, err := h.DB.GetClubs(ctx, sort)
	if err != nil {
		return nil, err
	}

	pinnedClubs, err := h.DB.GetDiscordUserPinnedClubs(ctx, userID)
	if err != nil {
		return nil, err
	}

	trackerClubs := make([]models.ClubWithEvents, 0, len(clubs))
	for _, club := range pinnedClubs {
		i := slices.IndexFunc(clubs, func(c database.ClubWithEvents) bool {
			return c.ID == club
		})
		if i == -1 {
			continue
		}

		trackerClubs = append(trackerClubs, models.NewPinnedClubWithEvents(clubs[i]))
		clubs = append(clubs[:i], clubs[i+1:]...)
	}

	for _, club := range clubs {
		trackerClubs = append(trackerClubs, models.NewClubWithEvents(club))
	}

	return trackerClubs, nil
}
