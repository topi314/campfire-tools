package webapi

import (
	"context"
	"errors"
	"net/http"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/topi314/campfire-tools/server"
	"github.com/topi314/campfire-tools/server/database/dbsqlc"
)

// userClubs returns all clubs in the given order, with the ones the user pinned first.
func (h *handler) userClubs(ctx context.Context, userID string, sort string) ([]ClubWithEvents, error) {
	clubs, err := h.DB.GetClubs(ctx, sort)
	if err != nil {
		return nil, err
	}

	pinnedClubs, err := h.DB.GetDiscordUserPinnedClubs(ctx, userID)
	if err != nil {
		return nil, err
	}

	trackerClubs := make([]ClubWithEvents, 0, len(clubs))
	for _, club := range pinnedClubs {
		i := slices.IndexFunc(clubs, func(c dbsqlc.GetClubsRow) bool {
			return c.Club.ID == club
		})
		if i == -1 {
			continue
		}

		trackerClubs = append(trackerClubs, NewPinnedClubWithEvents(clubs[i]))
		clubs = append(clubs[:i], clubs[i+1:]...)
	}

	for _, club := range clubs {
		trackerClubs = append(trackerClubs, NewClubWithEvents(club))
	}

	return trackerClubs, nil
}

type clubSummary struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	AvatarURL string `json:"avatarUrl"`
}

type clubDetail struct {
	Club
	Pinned bool `json:"pinned"`
}

// clubFromPath loads the club of the path, or answers 404/500 and returns false.
func (h *handler) clubFromPath(w http.ResponseWriter, r *http.Request) (*dbsqlc.GetClubRow, bool) {
	club, err := h.DB.GetClub(r.Context(), r.PathValue("club_id"))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "Club not found")
			return nil, false
		}
		writeServerError(w, r, "Failed to load the club", err)
		return nil, false
	}
	return &club, true
}

// listPinnedClubs lists the pinned clubs of the user in their order.
func (h *handler) listPinnedClubs(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	h.writePinnedClubs(w, r, session.UserID)
}

type pinnedClubsOrder struct {
	ClubIDs []string `json:"clubIds"`
}

// orderPinnedClubs saves the order of the pinned clubs, as the user dragged them in the sidebar.
func (h *handler) orderPinnedClubs(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	var body pinnedClubsOrder
	if !decodeJSON(w, r, &body) {
		return
	}
	if err := h.DB.SetDiscordUserPinnedClubOrder(r.Context(), session.UserID, body.ClubIDs); err != nil {
		writeServerError(w, r, "Failed to save the order of the pinned clubs", err)
		return
	}
	h.writePinnedClubs(w, r, session.UserID)
}

func (h *handler) writePinnedClubs(w http.ResponseWriter, r *http.Request, userID string) {
	ctx := r.Context()

	pinned, err := h.DB.GetDiscordUserPinnedClubs(ctx, userID)
	if err != nil {
		writeServerError(w, r, "Failed to load pinned clubs", err)
		return
	}

	// People pin a handful of clubs, so loading them one by one is cheaper than loading all clubs.
	clubs := make([]clubSummary, 0, len(pinned))
	for _, clubID := range pinned {
		club, err := h.DB.GetClub(ctx, clubID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				continue
			}
			writeServerError(w, r, "Failed to load pinned clubs", err)
			return
		}
		clubs = append(clubs, clubSummary{
			ID:        club.Club.ID,
			Name:      club.Club.Name,
			AvatarURL: server.ImageURL(club.Club.AvatarURL, 48),
		})
	}
	writeJSON(w, http.StatusOK, clubs)
}

// listClubs lists all clubs, the pinned ones of the user first.
func (h *handler) listClubs(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}

	clubs, err := h.userClubs(r.Context(), session.UserID, r.URL.Query().Get("sort"))
	if err != nil {
		writeServerError(w, r, "Failed to load clubs", err)
		return
	}
	if clubs == nil {
		clubs = []ClubWithEvents{}
	}
	writeJSON(w, http.StatusOK, clubs)
}

func (h *handler) loadClubDetail(ctx context.Context, userID string, club dbsqlc.GetClubRow) (clubDetail, error) {
	pinned, err := h.DB.GetDiscordUserPinnedClubs(ctx, userID)
	if err != nil {
		return clubDetail{}, err
	}
	return clubDetail{
		Club:   NewClub(club.Club, club.Member),
		Pinned: slices.Contains(pinned, club.Club.ID),
	}, nil
}

func (h *handler) getClub(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	club, ok := h.clubFromPath(w, r)
	if !ok {
		return
	}

	detail, err := h.loadClubDetail(r.Context(), session.UserID, *club)
	if err != nil {
		writeServerError(w, r, "Failed to load the club", err)
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

type updateClubRequest struct {
	Pinned          *bool `json:"pinned"`
	AutoEventImport *bool `json:"autoEventImport"`
}

// updateClub changes the pin of the user and the auto event import of a club. Fields left out stay as they are.
func (h *handler) updateClub(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	var body updateClubRequest
	if !decodeJSON(w, r, &body) {
		return
	}
	club, ok := h.clubFromPath(w, r)
	if !ok {
		return
	}
	ctx := r.Context()

	if body.Pinned != nil {
		var err error
		if *body.Pinned {
			err = h.DB.AddDiscordUserPinnedClub(ctx, dbsqlc.AddDiscordUserPinnedClubParams{
				UserID:       session.UserID,
				PinnedClubID: club.Club.ID,
			})
		} else {
			err = h.DB.RemoveDiscordUserPinnedClub(ctx, dbsqlc.RemoveDiscordUserPinnedClubParams{
				UserID:       session.UserID,
				PinnedClubID: club.Club.ID,
			})
		}
		if err != nil {
			writeServerError(w, r, "Failed to pin the club", err)
			return
		}
	}

	if body.AutoEventImport != nil {
		// The verification channel is set elsewhere, so it is kept.
		if err := h.DB.UpdateClub(ctx, dbsqlc.UpdateClubParams{
			ID:                    club.Club.ID,
			AutoEventImport:       *body.AutoEventImport,
			VerificationChannelID: club.Club.ClubVerificationChannelID,
		}); err != nil {
			writeServerError(w, r, "Failed to save the club settings", err)
			return
		}
	}

	h.writeClubDetail(w, r, session.UserID)
}

func (h *handler) writeClubDetail(w http.ResponseWriter, r *http.Request, userID string) {
	club, ok := h.clubFromPath(w, r)
	if !ok {
		return
	}
	detail, err := h.loadClubDetail(r.Context(), userID, *club)
	if err != nil {
		writeServerError(w, r, "Failed to load the club", err)
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

// refreshClub imports the club and its active events from Campfire again.
func (h *handler) refreshClub(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	club, ok := h.clubFromPath(w, r)
	if !ok {
		return
	}

	// The import goes on when the browser stops waiting, so it isn't left half done.
	if err := h.ImportActiveClubEvents(context.WithoutCancel(r.Context()), club.Club.ID); err != nil {
		writeServerError(w, r, "Failed to refresh the club", err)
		return
	}
	h.writeClubDetail(w, r, session.UserID)
}

type clubOverview struct {
	Totals totals  `json:"totals"`
	Events []Event `json:"events"`
}

// getClubOverview has the totals and all events of a club, newest first.
func (h *handler) getClubOverview(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
		return
	}
	club, ok := h.clubFromPath(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	clubID := club.Club.ID

	events, err := h.DB.GetTopEventsByClub(ctx, dbsqlc.GetTopEventsByClubParams{
		ClubID:   clubID,
		Sort:     "time",
		RowLimit: -1,
	})
	if err != nil {
		writeServerError(w, r, "Failed to load the events", err)
		return
	}
	total, err := h.DB.GetClubTotalCheckInsAccepted(ctx, dbsqlc.GetClubTotalCheckInsAcceptedParams{ClubID: clubID})
	if err != nil {
		writeServerError(w, r, "Failed to load the club totals", err)
		return
	}

	clubAvatarURL := server.ImageURL(club.Club.AvatarURL, 32)
	trackerEvents := make([]Event, len(events))
	for i, event := range events {
		trackerEvents[i] = NewEventWithCheckIns(event.EventSummary, event.Accepted, event.CheckIns, 64, clubAvatarURL)
		// Lists don't show the description, and it makes up most of the size.
		trackerEvents[i].Details = ""
	}

	writeJSON(w, http.StatusOK, clubOverview{
		Totals: newTotals(len(events), total.Accepted, total.CheckIns),
		Events: trackerEvents,
	})
}
