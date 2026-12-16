package tracker

import (
	"log/slog"
	"net/http"
	"slices"

	"github.com/topi314/campfire-tools/server/auth"
	"github.com/topi314/campfire-tools/server/web/models"
)

type TrackerWrappedVars struct {
	Clubs []models.ClubWithEvents
	Saved []SavedWrappedCard
}

// SavedWrappedCard is a saved Wrapped that can be watched.
type SavedWrappedCard struct {
	ClubID    string
	ClubName  string
	AvatarURL string
	Year      int
	PosterURL string
	SavedBy   string
}

// TrackerWrapped shows what clubs have made and lets the user pick a club to make a Wrapped for.
func (h *handler) TrackerWrapped(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	clubs, err := h.userClubs(ctx, auth.GetSession(r).UserID, "")
	if err != nil {
		slog.ErrorContext(ctx, "Failed to fetch clubs", slog.Any("err", err))
		http.Error(w, "Failed to fetch clubs: "+err.Error(), http.StatusInternalServerError)
		return
	}
	// Without events there is nothing to look back at.
	clubs = slices.DeleteFunc(clubs, func(c models.ClubWithEvents) bool { return c.Events == 0 })

	saved, err := h.DB.GetSavedWrappeds(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "Failed to fetch saved wrappeds", slog.Any("err", err))
		http.Error(w, "Failed to fetch saved Wrappeds: "+err.Error(), http.StatusInternalServerError)
		return
	}
	cards := make([]SavedWrappedCard, 0, len(saved))
	for _, s := range saved {
		card := SavedWrappedCard{
			ClubID:    s.ClubID,
			ClubName:  s.ClubName,
			AvatarURL: models.ImageURL(s.ClubAvatarURL, wrappedAvatarSize),
			Year:      s.Year,
			PosterURL: wrappedPosterURL(s),
		}
		if s.SavedByName != nil {
			card.SavedBy = *s.SavedByName
		}
		cards = append(cards, card)
	}

	if err = h.Templates().ExecuteTemplate(w, "tracker_wrapped.gohtml", TrackerWrappedVars{Clubs: clubs, Saved: cards}); err != nil {
		slog.ErrorContext(ctx, "Failed to render wrapped clubs template", slog.Any("err", err))
	}
}
