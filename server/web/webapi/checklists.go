package webapi

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/topi314/campfire-tools/server/database"
	"github.com/topi314/campfire-tools/server/database/dbsqlc"
	"golang.org/x/sync/errgroup"
)

const (
	checklistEventLimit = 50
	checklistTitleLimit = 200
)

type ChecklistPerson struct {
	Member         Member
	SearchDisplay  string
	SearchUsername string
	Received       bool
	ReceivedAtUnix int64
	ReceivedAt     time.Time
	HasReceivedAt  bool
	Marker         DiscordUser
	HasMarker      bool
	CheckIns       int
}

func checklistIsPublic(checklist database.Checklist) bool {
	return checklist.CreatedBy == nil || *checklist.CreatedBy == ""
}

func (h *handler) checklistEventModels(ctx context.Context, eventIDs []string) []Event {
	events := make([]Event, 0, len(eventIDs))
	for _, eventID := range eventIDs {
		dbEvent, err := h.DB.GetEvent(ctx, eventID)
		if err != nil {
			events = append(events, Event{
				ID:   eventID,
				Name: eventID,
			})
			continue
		}
		event := NewEvent(database.NewEventSummary(dbEvent.Event), 32, "")
		events = append(events, event)
	}
	return events
}

func (h *handler) syncChecklistPeople(ctx context.Context, checklist database.Checklist) string {
	if err := h.refreshChecklistEvents(ctx, checklist); err != nil {
		slog.ErrorContext(ctx, "Failed to refresh checklist people", slog.Int("checklist_id", checklist.ID), slog.Any("err", err))
		return "Failed to update people from events"
	}
	return ""
}

func (h *handler) refreshChecklistEvents(ctx context.Context, checklist database.Checklist) error {
	if len(checklist.Events) == 0 {
		return nil
	}

	eg, egCtx := errgroup.WithContext(ctx)
	for _, eventID := range checklist.Events {
		eg.Go(func() error {
			if _, err := h.FetchEvent(egCtx, eventID); err != nil {
				return fmt.Errorf("failed to fetch event id %q: %w", eventID, err)
			}
			return nil
		})
	}
	return eg.Wait()
}

func (h *handler) resolveChecklistEventIDs(ctx context.Context, raw []string) ([]string, error) {
	if len(raw) == 0 {
		return nil, nil
	}

	eg, egCtx := errgroup.WithContext(ctx)
	var mu sync.Mutex
	var ids []string
	for _, event := range raw {
		eg.Go(func() error {
			eventID, err := h.FetchEventID(egCtx, event)
			if err != nil {
				return fmt.Errorf("failed to fetch event id %q: %w", event, err)
			}
			mu.Lock()
			ids = append(ids, eventID)
			mu.Unlock()
			return nil
		})
	}
	if err := eg.Wait(); err != nil {
		return nil, err
	}
	return uniqueStrings(ids), nil
}

func (h *handler) insertChecklist(ctx context.Context, checklist dbsqlc.InsertChecklistParams) (int, error) {
	var lastErr error
	for range 3 {
		token, err := newChecklistToken()
		if err != nil {
			return 0, err
		}
		checklist.Token = token
		id, err := h.DB.InsertChecklist(ctx, checklist)
		if err == nil {
			return id, nil
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			lastErr = err
			continue
		}
		return 0, err
	}
	if lastErr == nil {
		lastErr = errors.New("failed to create checklist")
	}
	return 0, lastErr
}

func checklistPersonFromRow(row dbsqlc.GetChecklistEntriesRow) ChecklistPerson {
	member := NewImportedMember(database.Member{
		ID:          row.ID,
		Username:    row.Username,
		DisplayName: row.DisplayName,
		AvatarURL:   row.AvatarURL,
	}, 32)
	person := ChecklistPerson{
		Member:         member,
		SearchDisplay:  strings.ToLower(member.DisplayName),
		SearchUsername: strings.ToLower(member.Username),
		Received:       row.ChecklistEntryReceived,
		CheckIns:       int(row.CheckIns),
	}
	if row.ChecklistEntryReceivedAt != nil {
		person.HasReceivedAt = true
		person.ReceivedAt = *row.ChecklistEntryReceivedAt
		person.ReceivedAtUnix = row.ChecklistEntryReceivedAt.Unix()
	}
	if row.MarkerID != nil {
		person.HasMarker = true
		person.Marker = NewDiscordUser(database.DiscordUser{
			ID:          *row.MarkerID,
			Username:    optString(row.MarkerUsername),
			DisplayName: optString(row.MarkerDisplayName),
			AvatarURL:   optString(row.MarkerAvatarUrl),
		})
	}
	return person
}

func cleanChecklistTitle(title string) (string, string) {
	title = strings.TrimSpace(title)
	if title == "" {
		return "", "Name is required"
	}
	if len([]rune(title)) > checklistTitleLimit {
		return "", fmt.Sprintf("Name must be %d characters or fewer", checklistTitleLimit)
	}
	return title, ""
}

func newChecklistToken() (string, error) {
	const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890"
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	for i, b := range buf {
		buf[i] = alphabet[int(b)%len(alphabet)]
	}
	return string(buf), nil
}

func checklistPathID(r *http.Request) int {
	id, _ := strconv.Atoi(r.PathValue("checklist_id"))
	return id
}

func (h *handler) checklistByPath(ctx context.Context, r *http.Request) (*database.Checklist, error) {
	value := strings.TrimSpace(r.PathValue("checklist_id"))
	if value == "" {
		return nil, pgx.ErrNoRows
	}
	var checklist database.Checklist
	var err error
	if _, convErr := strconv.Atoi(value); convErr == nil {
		checklist, err = h.DB.GetChecklistByID(ctx, checklistPathID(r))
	} else {
		checklist, err = h.DB.GetChecklistByToken(ctx, value)
	}
	if err != nil {
		return nil, err
	}
	return &checklist, nil
}

type checklistSummary struct {
	ID        int       `json:"id"`
	Token     string    `json:"token"`
	Title     string    `json:"title"`
	Received  int       `json:"received"`
	Total     int       `json:"total"`
	CreatedAt time.Time `json:"createdAt"`
}

type checklistEntry struct {
	Member     Member       `json:"member"`
	Received   bool         `json:"received"`
	ReceivedAt *time.Time   `json:"receivedAt"`
	Marker     *DiscordUser `json:"marker"`
	CheckIns   int          `json:"checkIns"`
}

type checklistDetail struct {
	ID            int              `json:"id"`
	Token         string           `json:"token"`
	Title         string           `json:"title"`
	Public        bool             `json:"public"`
	OnlyCheckedIn bool             `json:"onlyCheckedIn"`
	CreatedAt     time.Time        `json:"createdAt"`
	Received      int              `json:"received"`
	Total         int              `json:"total"`
	People        []checklistEntry `json:"people"`
	Events        []Event          `json:"events"`
	Users         []DiscordUser    `json:"users"`
	// SyncError is set when the people of the events could not be updated from Campfire; the list is still usable.
	SyncError string `json:"syncError,omitempty"`
}

type createChecklistRequest struct {
	Title         string   `json:"title"`
	Events        string   `json:"events"`
	EventIDs      []string `json:"eventIds"`
	OnlyCheckedIn bool     `json:"onlyCheckedIn"`
}

type checklistSettingsRequest struct {
	Title         string `json:"title"`
	OnlyCheckedIn bool   `json:"onlyCheckedIn"`
}

func (h *handler) listChecklists(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	rows, err := h.DB.GetChecklistsByUserID(r.Context(), session.UserID)
	if err != nil {
		writeServerError(w, r, "Failed to get checklists", err)
		return
	}
	out := make([]checklistSummary, len(rows))
	for i, row := range rows {
		out[i] = checklistSummary{
			ID:        row.Checklist.ID,
			Token:     row.Checklist.Token,
			Title:     row.Checklist.Title,
			Received:  int(row.Received),
			Total:     int(row.Total),
			CreatedAt: row.Checklist.CreatedAt,
		}
	}
	writeJSON(w, http.StatusOK, out)
}

// createChecklist creates a checklist, imports the people of its events and gives the creator access.
func (h *handler) createChecklist(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	var req createChecklistRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	title, titleErr := cleanChecklistTitle(req.Title)
	if titleErr != "" {
		writeError(w, http.StatusBadRequest, titleErr)
		return
	}
	_, all := eventInputs(req.Events, req.EventIDs)
	if len(all) > checklistEventLimit {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("Please limit the number of events to %d, got %d", checklistEventLimit, len(all)))
		return
	}
	eventIDs, err := h.resolveChecklistEventIDs(ctx, all)
	if err != nil {
		slog.Log(ctx, logLevelFor(err), "Failed to resolve checklist events", slog.Any("err", err))
		writeError(w, http.StatusBadRequest, "Failed to fetch events: "+err.Error())
		return
	}

	checklistID, err := h.insertChecklist(ctx, dbsqlc.InsertChecklistParams{
		Title:         title,
		CreatedBy:     &session.UserID,
		OnlyCheckedIn: req.OnlyCheckedIn,
		Events:        eventIDs,
	})
	if err != nil {
		writeServerError(w, r, "Failed to create checklist", err)
		return
	}
	if err = h.DB.AddChecklistUser(ctx, dbsqlc.AddChecklistUserParams{ID: checklistID, UserID: session.UserID}); err != nil {
		writeServerError(w, r, "Failed to create checklist", err)
		return
	}
	checklist, err := h.DB.GetChecklistByID(ctx, checklistID)
	if err != nil {
		writeServerError(w, r, "Failed to load the new checklist", err)
		return
	}
	// The page loads the people again, so a failed import only shows up there.
	if err = h.refreshChecklistEvents(ctx, checklist); err != nil {
		slog.ErrorContext(ctx, "Failed to import checklist people", slog.Any("err", err))
	}
	writeJSON(w, http.StatusCreated, checklistSummary{
		ID:        checklist.ID,
		Token:     checklist.Token,
		Title:     checklist.Title,
		CreatedAt: checklist.CreatedAt,
	})
}

// loadChecklist loads the checklist of the path for a user who has access to it. Like before, checklists without
// access answer 404.
func (h *handler) loadChecklist(w http.ResponseWriter, r *http.Request) (*database.Checklist, string, bool) {
	session, ok := requireUser(w, r)
	if !ok {
		return nil, "", false
	}
	ctx := r.Context()
	checklist, err := h.checklistByPath(ctx, r)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "Checklist not found")
			return nil, "", false
		}
		writeServerError(w, r, "Failed to get checklist", err)
		return nil, "", false
	}
	member, err := h.DB.IsChecklistUser(ctx, dbsqlc.IsChecklistUserParams{ID: checklist.ID, UserID: session.UserID})
	if err != nil {
		writeServerError(w, r, "Failed to get checklist", err)
		return nil, "", false
	}
	if !member {
		writeError(w, http.StatusNotFound, "Checklist not found")
		return nil, "", false
	}
	return checklist, session.UserID, true
}

func (h *handler) writeChecklist(w http.ResponseWriter, r *http.Request, checklist database.Checklist, syncError string) {
	ctx := r.Context()
	rows, err := h.DB.GetChecklistEntries(ctx, checklist.ID)
	if err != nil {
		writeServerError(w, r, "Failed to load checklist", err)
		return
	}
	access, err := h.DB.GetChecklistUsers(ctx, checklist.ID)
	if err != nil {
		writeServerError(w, r, "Failed to load checklist", err)
		return
	}
	users := make([]DiscordUser, len(access))
	for i, user := range access {
		users[i] = NewDiscordUser(user)
	}

	out := checklistDetail{
		ID:            checklist.ID,
		Token:         checklist.Token,
		Title:         checklist.Title,
		Public:        checklistIsPublic(checklist),
		OnlyCheckedIn: checklist.OnlyCheckedIn,
		CreatedAt:     checklist.CreatedAt,
		People:        make([]checklistEntry, 0, len(rows)),
		Events:        nonNil(h.checklistEventModels(ctx, checklist.Events)),
		Users:         users,
		SyncError:     syncError,
	}
	for _, row := range rows {
		person := checklistPersonFromRow(row)
		out.Total++
		if person.Received {
			out.Received++
		}
		p := checklistEntry{
			Member:   person.Member,
			Received: person.Received,
			CheckIns: person.CheckIns,
		}
		p.Member.AvatarURL = avatarImageSize(p.Member.AvatarURL, 64)
		if person.HasReceivedAt {
			at := person.ReceivedAt
			p.ReceivedAt = &at
		}
		if person.HasMarker {
			marker := person.Marker
			p.Marker = &marker
		}
		out.People = append(out.People, p)
	}
	writeJSON(w, http.StatusOK, out)
}

// getChecklist returns the checklist. Like the old page and its polling, it first updates the people of events that
// are still running.
func (h *handler) getChecklist(w http.ResponseWriter, r *http.Request) {
	checklist, _, ok := h.loadChecklist(w, r)
	if !ok {
		return
	}
	syncErr := h.syncChecklistPeople(r.Context(), *checklist)
	h.writeChecklist(w, r, *checklist, syncErr)
}

func (h *handler) joinChecklist(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	checklist, err := h.DB.GetChecklistByToken(ctx, strings.TrimSpace(r.PathValue("checklist_id")))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "Checklist not found")
			return
		}
		writeServerError(w, r, "Failed to get checklist", err)
		return
	}
	if err = h.DB.AddChecklistUser(ctx, dbsqlc.AddChecklistUserParams{ID: checklist.ID, UserID: session.UserID}); err != nil {
		writeServerError(w, r, "Failed to open the checklist", err)
		return
	}
	writeJSON(w, http.StatusOK, checklistSummary{ID: checklist.ID, Token: checklist.Token, Title: checklist.Title, CreatedAt: checklist.CreatedAt})
}

// toggleChecklistEntry marks a person as received or not. When someone else marked them first, it answers 409 with who.
func (h *handler) toggleChecklistEntry(w http.ResponseWriter, r *http.Request) {
	checklist, userID, ok := h.loadChecklist(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	var req struct {
		Received bool `json:"received"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	memberID := strings.TrimSpace(r.PathValue("member_id"))

	if !req.Received {
		if err := h.DB.UnmarkChecklistEntryReceived(ctx, dbsqlc.UnmarkChecklistEntryReceivedParams{ID: checklist.ID, EntryMemberID: memberID}); err != nil {
			writeServerError(w, r, "Failed to update the checklist", err)
			return
		}
		h.writeChecklist(w, r, *checklist, "")
		return
	}

	now := time.Now()
	updated, err := h.DB.MarkChecklistEntryReceived(ctx, dbsqlc.MarkChecklistEntryReceivedParams{
		ID:            checklist.ID,
		EntryMemberID: memberID,
		UserID:        userID,
		ReceivedAt:    &now,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "This person is not on the checklist")
			return
		}
		writeServerError(w, r, "Failed to update the checklist", err)
		return
	}
	if updated == 0 {
		message := "This person was already marked"
		if rows, err := h.DB.GetChecklistEntries(ctx, checklist.ID); err == nil {
			for _, row := range rows {
				if row.ID != memberID || !row.ChecklistEntryReceived {
					continue
				}
				person := checklistPersonFromRow(row)
				message = person.Member.DisplayName + " was already marked"
				if person.HasMarker {
					message += " by " + person.Marker.EffectiveName()
				}
			}
		}
		writeError(w, http.StatusConflict, message)
		return
	}
	h.writeChecklist(w, r, *checklist, "")
}

// updateChecklist saves the name and whether only checked-in people count, then imports the people again.
func (h *handler) updateChecklist(w http.ResponseWriter, r *http.Request) {
	checklist, _, ok := h.loadChecklist(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	var req checklistSettingsRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	title, titleErr := cleanChecklistTitle(req.Title)
	if titleErr != "" {
		writeError(w, http.StatusBadRequest, titleErr)
		return
	}
	if err := h.DB.UpdateChecklistSettings(ctx, dbsqlc.UpdateChecklistSettingsParams{Title: title, OnlyCheckedIn: req.OnlyCheckedIn, ID: checklist.ID}); err != nil {
		writeServerError(w, r, "Failed to save the checklist", err)
		return
	}
	h.writeRefreshedChecklist(w, r, checklist.ID)
}

func (h *handler) addChecklistEvents(w http.ResponseWriter, r *http.Request) {
	checklist, _, ok := h.loadChecklist(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	var req eventsChangeRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	_, all := eventInputs(req.Events, req.EventIDs)
	if len(all) == 0 {
		writeError(w, http.StatusBadRequest, "Add at least one event")
		return
	}
	if len(all) > checklistEventLimit {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("Please limit the number of events to %d", checklistEventLimit))
		return
	}
	eventIDs, err := h.resolveChecklistEventIDs(ctx, all)
	if err != nil {
		slog.Log(ctx, logLevelFor(err), "Failed to resolve checklist events", slog.Any("err", err))
		writeError(w, http.StatusBadRequest, "Failed to fetch events: "+err.Error())
		return
	}
	if countUniqueEventIDs(checklist.Events, eventIDs) > checklistEventLimit {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("A checklist can include at most %d events", checklistEventLimit))
		return
	}
	if err = h.DB.AppendChecklistEvents(ctx, dbsqlc.AppendChecklistEventsParams{EventIds: eventIDs, ID: checklist.ID}); err != nil {
		writeServerError(w, r, "Failed to add events", err)
		return
	}
	h.writeRefreshedChecklist(w, r, checklist.ID)
}

func (h *handler) removeChecklistEvents(w http.ResponseWriter, r *http.Request) {
	checklist, _, ok := h.loadChecklist(w, r)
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
	if err := h.DB.RemoveChecklistEvents(r.Context(), dbsqlc.RemoveChecklistEventsParams{EventIds: req.EventIDs, ID: checklist.ID}); err != nil {
		writeServerError(w, r, "Failed to remove events", err)
		return
	}
	updated, err := h.DB.GetChecklistByID(r.Context(), checklist.ID)
	if err != nil {
		writeServerError(w, r, "Failed to load checklist", err)
		return
	}
	h.writeChecklist(w, r, updated, "")
}

// writeRefreshedChecklist reads the checklist after a change and imports the people of its events.
func (h *handler) writeRefreshedChecklist(w http.ResponseWriter, r *http.Request, checklistID int) {
	ctx := r.Context()
	updated, err := h.DB.GetChecklistByID(ctx, checklistID)
	if err != nil {
		writeServerError(w, r, "Failed to load checklist", err)
		return
	}
	syncErr := ""
	if err = h.refreshChecklistEvents(ctx, updated); err != nil {
		slog.ErrorContext(ctx, "Failed to import checklist people", slog.Any("err", err))
		syncErr = "Failed to import people from the events"
	}
	h.writeChecklist(w, r, updated, syncErr)
}
