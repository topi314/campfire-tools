package tracker

import (
	"context"
	"log/slog"
	"net/http"
	"slices"

	"github.com/topi314/campfire-tools/server/auth"
	"github.com/topi314/campfire-tools/server/database"
	"github.com/topi314/campfire-tools/server/web/models"
)

type TrackerClubsVars struct {
	Sort   string
	Clubs  []models.ClubWithEvents
	Errors []string
}

func (h *handler) TrackerClubs(w http.ResponseWriter, r *http.Request) {
	h.renderTrackerClubs(w, r)
}

func (h *handler) renderTrackerClubs(w http.ResponseWriter, r *http.Request, errorMessages ...string) {
	ctx := r.Context()
	query := r.URL.Query()

	sort := query.Get("sort")

	trackerClubs, err := h.userClubs(ctx, auth.GetSession(r).UserID, sort)
	if err != nil {
		slog.ErrorContext(ctx, "Failed to fetch clubs", slog.Any("err", err))
		http.Error(w, "Failed to fetch clubs: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if err = h.Templates().ExecuteTemplate(w, "tracker_clubs.gohtml", TrackerClubsVars{
		Sort:   sort,
		Clubs:  trackerClubs,
		Errors: errorMessages,
	}); err != nil {
		slog.ErrorContext(ctx, "Failed to render tracker template", slog.Any("err", err))
	}
}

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
