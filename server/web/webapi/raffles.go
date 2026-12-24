package webapi

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/topi314/campfire-tools/server"
	"github.com/topi314/campfire-tools/server/auth"
	"github.com/topi314/campfire-tools/server/database"
	"github.com/topi314/campfire-tools/server/database/dbsqlc"
	"golang.org/x/sync/errgroup"
)

func (h *handler) fetchRaffleRenderEvents(ctx context.Context, clubID string, eventIDs []string) ([]Event, error) {
	if len(eventIDs) == 0 {
		return nil, nil
	}

	eg, egCtx := errgroup.WithContext(ctx)
	results := make([]Event, len(eventIDs))
	for i, eventID := range eventIDs {
		eg.Go(func() error {
			if dbEvent, err := h.DB.GetEvent(egCtx, eventID); err == nil {
				event := NewEvent(database.NewEventSummary(dbEvent.Event), 32, "")
				results[i] = event
				return nil
			}

			event, err := h.FetchEvent(egCtx, eventID)
			if err != nil {
				return fmt.Errorf("failed to fetch event id %q: %w", eventID, err)
			}

			renderEvent := Event{
				ID:                           event.ID,
				Name:                         event.Name,
				CoverPhotoURL:                server.ImageURL(event.CoverPhotoURL, 32),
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

func (h *handler) insertRaffle(ctx context.Context, raffle database.Raffle) (database.Raffle, error) {
	var lastErr error
	for range 3 {
		token, err := newChecklistToken()
		if err != nil {
			return raffle, err
		}
		raffle.Token = token

		id, err := h.DB.InsertRaffle(ctx, dbsqlc.InsertRaffleParams{
			Token:         raffle.Token,
			UserID:        raffle.UserID,
			Title:         raffle.Title,
			Events:        raffle.Events,
			WinnerCount:   raffle.WinnerCount,
			OnlyCheckedIn: raffle.OnlyCheckedIn,
			SingleEntry:   raffle.SingleEntry,
		})
		if err == nil {
			raffle.ID = id
			return raffle, nil
		}

		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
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

func (h *handler) getAuthorizedRaffle(ctx context.Context, r *http.Request, token string) (int, *database.Raffle, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return 0, nil, pgx.ErrNoRows
	}

	raffle, err := h.DB.GetRaffleByToken(ctx, token)
	if err != nil {
		return 0, nil, err
	}

	session := auth.GetSession(r)
	if raffle.UserID != "" && raffle.UserID != session.UserID {
		if session.UserID == "" {
			return 0, nil, pgx.ErrNoRows
		}
		member, memberErr := h.DB.IsRaffleUser(ctx, dbsqlc.IsRaffleUserParams{ID: raffle.ID, UserID: session.UserID})
		if memberErr != nil {
			return 0, nil, memberErr
		}
		if !member {
			return 0, nil, pgx.ErrNoRows
		}
	}

	return raffle.ID, &raffle, nil
}

const raffleEventLimit = 50

type raffleSummary struct {
	ID            int       `json:"id"`
	Token         string    `json:"token"`
	Title         string    `json:"title"`
	WinnerCount   int       `json:"winnerCount"`
	OnlyCheckedIn bool      `json:"onlyCheckedIn"`
	SingleEntry   bool      `json:"singleEntry"`
	CreatedAt     time.Time `json:"createdAt"`
	EventCount    int       `json:"eventCount"`
	// Public raffles were made without login: everyone with the link can see and run them.
	Public bool `json:"public"`
}

type raffleDetail struct {
	raffleSummary
	raffleLiveState
	Events []Event `json:"events"`
}

type createRaffleRequest struct {
	Title         string   `json:"title"`
	Events        string   `json:"events"`
	EventIDs      []string `json:"eventIds"`
	WinnerCount   int      `json:"winnerCount"`
	OnlyCheckedIn bool     `json:"onlyCheckedIn"`
	SingleEntry   bool     `json:"singleEntry"`
}

type raffleSettingsRequest struct {
	Title         string `json:"title"`
	WinnerCount   int    `json:"winnerCount"`
	OnlyCheckedIn bool   `json:"onlyCheckedIn"`
	SingleEntry   bool   `json:"singleEntry"`
}

type eventsChangeRequest struct {
	Events   string   `json:"events"`
	EventIDs []string `json:"eventIds"`
}

func newRaffleSummary(raffle database.Raffle) raffleSummary {
	return raffleSummary{
		ID:            raffle.ID,
		Token:         raffle.Token,
		Title:         raffle.Title,
		WinnerCount:   raffle.WinnerCount,
		OnlyCheckedIn: raffle.OnlyCheckedIn,
		SingleEntry:   raffle.SingleEntry,
		CreatedAt:     raffle.CreatedAt,
		EventCount:    len(raffle.Events),
		Public:        raffle.UserID == "",
	}
}

func cleanRaffleTitle(title string) (string, string) {
	title = strings.TrimSpace(title)
	if title == "" {
		return "", "Name is required"
	}
	if len([]rune(title)) > 200 {
		return "", "Name must be 200 characters or fewer"
	}
	return title, ""
}

// listRaffles lists the raffles of the user and the ones shared with them. Logged-out visitors have none.
func (h *handler) listRaffles(w http.ResponseWriter, r *http.Request) {
	session := auth.GetSession(r)
	if session.UserID == "" {
		writeJSON(w, http.StatusOK, []raffleSummary{})
		return
	}
	raffles, err := h.DB.GetRafflesByUserID(r.Context(), session.UserID)
	if err != nil {
		writeServerError(w, r, "Failed to get raffles", err)
		return
	}
	out := make([]raffleSummary, len(raffles))
	for i, raffle := range raffles {
		out[i] = newRaffleSummary(raffle)
	}
	writeJSON(w, http.StatusOK, out)
}

// createRaffle creates a raffle and draws its first winners. Without login it has no owner and is public by its link.
func (h *handler) createRaffle(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req createRaffleRequest
	if !decodeJSON(w, r, &req) {
		return
	}

	title, titleErr := cleanRaffleTitle(req.Title)
	if titleErr != "" {
		writeError(w, http.StatusBadRequest, titleErr)
		return
	}
	if req.WinnerCount < 1 {
		writeError(w, http.StatusBadRequest, "Number of winners must be at least 1")
		return
	}
	pasted, all := eventInputs(req.Events, req.EventIDs)
	if len(all) == 0 {
		writeError(w, http.StatusBadRequest, "Add at least one event")
		return
	}
	// Like before, only pasted links count against the limit; club pages can pick any number of events.
	if len(pasted) > raffleEventLimit {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("Please limit the number of events to %d, got %d", raffleEventLimit, len(pasted)))
		return
	}

	eventIDs, err := h.resolveEventIDs(ctx, all)
	if err != nil {
		slog.Log(ctx, logLevelFor(err), "Failed to fetch events for raffle", slog.Any("err", err))
		writeError(w, http.StatusBadRequest, "Failed to fetch events: "+err.Error())
		return
	}

	session := auth.GetSession(r)
	raffle := database.Raffle{
		UserID:        session.UserID,
		Title:         title,
		Events:        eventIDs,
		WinnerCount:   req.WinnerCount,
		OnlyCheckedIn: req.OnlyCheckedIn,
		SingleEntry:   req.SingleEntry,
	}

	winners, err := h.raffleWinners(ctx, raffle, nil)
	if err != nil {
		writeServerError(w, r, "Failed to run raffle", err)
		return
	}
	raffle, err = h.insertRaffle(ctx, raffle)
	if err != nil {
		writeServerError(w, r, "Failed to create raffle", err)
		return
	}
	if session.UserID != "" {
		if err = h.DB.AddRaffleUser(ctx, dbsqlc.AddRaffleUserParams{ID: raffle.ID, UserID: session.UserID}); err != nil {
			writeServerError(w, r, "Failed to create raffle", err)
			return
		}
	}
	if err = h.processRaffleWinners(ctx, raffle.ID, winners, true); err != nil {
		writeServerError(w, r, "Failed to save raffle winners", err)
		return
	}

	raffle.CreatedAt = time.Now()
	writeJSON(w, http.StatusCreated, newRaffleSummary(raffle))
}

// loadRaffle loads the raffle of the path and checks access like the old pages: raffles without owner are public, others
// are for the owner and the users who opened the share link. Missing and forbidden raffles both answer 404.
func (h *handler) loadRaffle(w http.ResponseWriter, r *http.Request) (*database.Raffle, bool) {
	_, raffle, err := h.getAuthorizedRaffle(r.Context(), r, r.PathValue("token"))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "Raffle not found")
			return nil, false
		}
		writeServerError(w, r, "Failed to get raffle", err)
		return nil, false
	}
	return raffle, true
}

func (h *handler) writeRaffleDetail(w http.ResponseWriter, r *http.Request, raffle *database.Raffle) {
	ctx := r.Context()
	live, err := h.raffleLive(ctx, r, raffle)
	if err != nil {
		writeServerError(w, r, "Failed to get raffle winners", err)
		return
	}
	events, err := h.fetchRaffleRenderEvents(ctx, "", raffle.Events)
	if err != nil {
		writeServerError(w, r, "Failed to get raffle events", err)
		return
	}
	writeJSON(w, http.StatusOK, raffleDetail{
		raffleSummary:   newRaffleSummary(*raffle),
		raffleLiveState: live,
		Events:          nonNil(events),
	})
}

// reloadRaffle reads the raffle again after a change.
func (h *handler) reloadRaffle(w http.ResponseWriter, r *http.Request, raffle *database.Raffle) (*database.Raffle, bool) {
	updated, err := h.DB.GetRaffleByToken(r.Context(), raffle.Token)
	if err != nil {
		writeServerError(w, r, "Failed to get raffle", err)
		return nil, false
	}
	return &updated, true
}

func (h *handler) getRaffle(w http.ResponseWriter, r *http.Request) {
	raffle, ok := h.loadRaffle(w, r)
	if !ok {
		return
	}
	h.writeRaffleDetail(w, r, raffle)
}

func (h *handler) updateRaffle(w http.ResponseWriter, r *http.Request) {
	raffle, ok := h.loadRaffle(w, r)
	if !ok {
		return
	}
	var req raffleSettingsRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	title, titleErr := cleanRaffleTitle(req.Title)
	if titleErr != "" {
		writeError(w, http.StatusBadRequest, titleErr)
		return
	}
	if req.WinnerCount < 1 {
		writeError(w, http.StatusBadRequest, "Number of winners must be at least 1")
		return
	}
	if err := h.DB.UpdateRaffleSettings(r.Context(), dbsqlc.UpdateRaffleSettingsParams{
		Title:         title,
		WinnerCount:   req.WinnerCount,
		OnlyCheckedIn: req.OnlyCheckedIn,
		SingleEntry:   req.SingleEntry,
		ID:            raffle.ID,
	}); err != nil {
		writeServerError(w, r, "Failed to save the raffle", err)
		return
	}
	if raffle, ok = h.reloadRaffle(w, r, raffle); !ok {
		return
	}
	h.writeRaffleDetail(w, r, raffle)
}

// joinRaffle gives the logged-in user access to a raffle through its share link.
func (h *handler) joinRaffle(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	raffle, err := h.DB.GetRaffleByToken(ctx, strings.TrimSpace(r.PathValue("token")))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "Raffle not found")
			return
		}
		writeServerError(w, r, "Failed to get raffle", err)
		return
	}
	if err = h.DB.AddRaffleUser(ctx, dbsqlc.AddRaffleUserParams{ID: raffle.ID, UserID: session.UserID}); err != nil {
		writeServerError(w, r, "Failed to open the raffle", err)
		return
	}
	writeJSON(w, http.StatusOK, newRaffleSummary(raffle))
}

func (h *handler) addRaffleEvents(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	raffle, ok := h.loadRaffle(w, r)
	if !ok {
		return
	}
	var req eventsChangeRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	_, all := eventInputs(req.Events, req.EventIDs)
	if len(all) == 0 {
		writeError(w, http.StatusBadRequest, "Add at least one event")
		return
	}
	if len(all) > raffleEventLimit {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("Please limit the number of events to add to %d, got %d", raffleEventLimit, len(all)))
		return
	}
	eventIDs, err := h.resolveEventIDs(ctx, all)
	if err != nil {
		slog.Log(ctx, logLevelFor(err), "Failed to fetch events for raffle", slog.Any("err", err))
		writeError(w, http.StatusBadRequest, "Failed to fetch events: "+err.Error())
		return
	}
	if count := countUniqueEventIDs(raffle.Events, eventIDs); count > raffleEventLimit {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("A raffle can't have more than %d events, it would have %d", raffleEventLimit, count))
		return
	}
	if err = h.DB.AppendRaffleEvents(ctx, dbsqlc.AppendRaffleEventsParams{EventIds: eventIDs, ID: raffle.ID}); err != nil {
		writeServerError(w, r, "Failed to add events", err)
		return
	}
	if raffle, ok = h.reloadRaffle(w, r, raffle); !ok {
		return
	}
	h.writeRaffleDetail(w, r, raffle)
}

func (h *handler) removeRaffleEvents(w http.ResponseWriter, r *http.Request) {
	raffle, ok := h.loadRaffle(w, r)
	if !ok {
		return
	}
	var req eventsChangeRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if len(req.EventIDs) == 0 {
		writeError(w, http.StatusBadRequest, "Pick at least one event to remove")
		return
	}
	if err := h.DB.RemoveRaffleEvents(r.Context(), dbsqlc.RemoveRaffleEventsParams{EventIds: req.EventIDs, ID: raffle.ID}); err != nil {
		writeServerError(w, r, "Failed to remove events", err)
		return
	}
	if raffle, ok = h.reloadRaffle(w, r, raffle); !ok {
		return
	}
	h.writeRaffleDetail(w, r, raffle)
}
