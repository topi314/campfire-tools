package tracker

import (
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/topi314/campfire-tools/server/database"
	"github.com/topi314/campfire-tools/server/web/models"
)

type toolChecklistSummary struct {
	ID        int       `json:"id"`
	Token     string    `json:"token"`
	Title     string    `json:"title"`
	Received  int       `json:"received"`
	Total     int       `json:"total"`
	CreatedAt time.Time `json:"createdAt"`
}

type toolChecklistPerson struct {
	Member     models.Member       `json:"member"`
	Received   bool                `json:"received"`
	ReceivedAt *time.Time          `json:"receivedAt"`
	Marker     *models.DiscordUser `json:"marker"`
	CheckIns   int                 `json:"checkIns"`
}

type toolChecklist struct {
	ID            int                   `json:"id"`
	Token         string                `json:"token"`
	Title         string                `json:"title"`
	Public        bool                  `json:"public"`
	OnlyCheckedIn bool                  `json:"onlyCheckedIn"`
	CreatedAt     time.Time             `json:"createdAt"`
	Received      int                   `json:"received"`
	Total         int                   `json:"total"`
	People        []toolChecklistPerson `json:"people"`
	Events        []models.Event        `json:"events"`
	Users         []models.DiscordUser  `json:"users"`
	// SyncError is set when the people of the events could not be updated from Campfire; the list is still usable.
	SyncError string `json:"syncError,omitempty"`
}

type toolChecklistCreate struct {
	Title         string   `json:"title"`
	Events        string   `json:"events"`
	EventIDs      []string `json:"eventIds"`
	OnlyCheckedIn bool     `json:"onlyCheckedIn"`
}

type toolChecklistSettings struct {
	Title         string `json:"title"`
	OnlyCheckedIn bool   `json:"onlyCheckedIn"`
}

func (h *handler) WebChecklists(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	rows, err := h.DB.GetChecklistsByUserID(r.Context(), session.UserID)
	if err != nil {
		writeServerError(w, r, "Failed to get checklists", err)
		return
	}
	out := make([]toolChecklistSummary, len(rows))
	for i, row := range rows {
		out[i] = toolChecklistSummary{
			ID:        row.ID,
			Token:     row.Token,
			Title:     row.Title,
			Received:  row.Received,
			Total:     row.Total,
			CreatedAt: row.CreatedAt,
		}
	}
	writeJSON(w, http.StatusOK, out)
}

// WebCreateChecklist creates a checklist, imports the people of its events and gives the creator access.
func (h *handler) WebCreateChecklist(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	var req toolChecklistCreate
	if !decodeJSON(w, r, &req) {
		return
	}
	title, titleErr := cleanChecklistTitle(req.Title)
	if titleErr != "" {
		writeError(w, http.StatusBadRequest, titleErr)
		return
	}
	_, all := toolsEventInputs(req.Events, req.EventIDs)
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

	checklistID, err := h.insertChecklist(ctx, database.Checklist{
		Title:         title,
		CreatedBy:     sql.NullString{String: session.UserID, Valid: true},
		OnlyCheckedIn: req.OnlyCheckedIn,
		Events:        eventIDs,
	})
	if err != nil {
		writeServerError(w, r, "Failed to create checklist", err)
		return
	}
	if err = h.DB.AddChecklistUser(ctx, checklistID, session.UserID); err != nil {
		writeServerError(w, r, "Failed to create checklist", err)
		return
	}
	checklist, err := h.DB.GetChecklistByID(ctx, checklistID)
	if err != nil {
		writeServerError(w, r, "Failed to load the new checklist", err)
		return
	}
	// The page loads the people again, so a failed import only shows up there.
	if err = h.refreshChecklistEvents(ctx, *checklist); err != nil {
		slog.ErrorContext(ctx, "Failed to import checklist people", slog.Any("err", err))
	}
	writeJSON(w, http.StatusCreated, toolChecklistSummary{
		ID:        checklist.ID,
		Token:     checklist.Token,
		Title:     checklist.Title,
		CreatedAt: checklist.CreatedAt,
	})
}

// webChecklist loads the checklist of the path for a user who has access to it. Like before, checklists without
// access answer 404.
func (h *handler) webChecklist(w http.ResponseWriter, r *http.Request) (*database.Checklist, string, bool) {
	session, ok := requireUser(w, r)
	if !ok {
		return nil, "", false
	}
	ctx := r.Context()
	checklist, err := h.checklistByPath(ctx, r)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "Checklist not found")
			return nil, "", false
		}
		writeServerError(w, r, "Failed to get checklist", err)
		return nil, "", false
	}
	member, err := h.DB.IsChecklistUser(ctx, checklist.ID, session.UserID)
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
	users := make([]models.DiscordUser, len(access))
	for i, user := range access {
		users[i] = models.NewDiscordUser(user)
	}

	out := toolChecklist{
		ID:            checklist.ID,
		Token:         checklist.Token,
		Title:         checklist.Title,
		Public:        checklistIsPublic(checklist),
		OnlyCheckedIn: checklist.OnlyCheckedIn,
		CreatedAt:     checklist.CreatedAt,
		People:        make([]toolChecklistPerson, 0, len(rows)),
		Events:        toolsNonNil(h.checklistEventModels(ctx, checklist.Events)),
		Users:         users,
		SyncError:     syncError,
	}
	for _, row := range rows {
		person := checklistPersonFromRow(row)
		out.Total++
		if person.Received {
			out.Received++
		}
		p := toolChecklistPerson{
			Member:   person.Member,
			Received: person.Received,
			CheckIns: person.CheckIns,
		}
		p.Member.AvatarURL = toolsImageSize(p.Member.AvatarURL, 64)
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

// WebChecklist returns the checklist. Like the old page and its polling, it first updates the people of events that
// are still running.
func (h *handler) WebChecklist(w http.ResponseWriter, r *http.Request) {
	checklist, _, ok := h.webChecklist(w, r)
	if !ok {
		return
	}
	syncErr := h.syncChecklistPeople(r.Context(), *checklist)
	h.writeChecklist(w, r, *checklist, syncErr)
}

func (h *handler) WebJoinChecklist(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	checklist, err := h.DB.GetChecklistByToken(ctx, strings.TrimSpace(r.PathValue("checklist_id")))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "Checklist not found")
			return
		}
		writeServerError(w, r, "Failed to get checklist", err)
		return
	}
	if err = h.DB.AddChecklistUser(ctx, checklist.ID, session.UserID); err != nil {
		writeServerError(w, r, "Failed to open the checklist", err)
		return
	}
	writeJSON(w, http.StatusOK, toolChecklistSummary{ID: checklist.ID, Token: checklist.Token, Title: checklist.Title, CreatedAt: checklist.CreatedAt})
}

// WebChecklistToggle marks a person as received or not. When someone else marked them first, it answers 409 with who.
func (h *handler) WebChecklistToggle(w http.ResponseWriter, r *http.Request) {
	checklist, userID, ok := h.webChecklist(w, r)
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
		if err := h.DB.UnmarkChecklistEntryReceived(ctx, checklist.ID, memberID); err != nil && !errors.Is(err, sql.ErrNoRows) {
			writeServerError(w, r, "Failed to update the checklist", err)
			return
		}
		h.writeChecklist(w, r, *checklist, "")
		return
	}

	updated, err := h.DB.MarkChecklistEntryReceived(ctx, checklist.ID, memberID, userID, time.Now())
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "This person is not on the checklist")
			return
		}
		writeServerError(w, r, "Failed to update the checklist", err)
		return
	}
	if !updated {
		message := "This person was already marked"
		if rows, err := h.DB.GetChecklistEntries(ctx, checklist.ID); err == nil {
			for _, row := range rows {
				if row.MemberID != memberID || !row.Received {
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

// WebUpdateChecklist saves the name and whether only checked-in people count, then imports the people again.
func (h *handler) WebUpdateChecklist(w http.ResponseWriter, r *http.Request) {
	checklist, _, ok := h.webChecklist(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	var req toolChecklistSettings
	if !decodeJSON(w, r, &req) {
		return
	}
	title, titleErr := cleanChecklistTitle(req.Title)
	if titleErr != "" {
		writeError(w, http.StatusBadRequest, titleErr)
		return
	}
	if err := h.DB.UpdateChecklistSettings(ctx, checklist.ID, title, req.OnlyCheckedIn); err != nil {
		writeServerError(w, r, "Failed to save the checklist", err)
		return
	}
	h.writeRefreshedChecklist(w, r, checklist.ID)
}

func (h *handler) WebAddChecklistEvents(w http.ResponseWriter, r *http.Request) {
	checklist, _, ok := h.webChecklist(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	var req toolEventsChange
	if !decodeJSON(w, r, &req) {
		return
	}
	_, all := toolsEventInputs(req.Events, req.EventIDs)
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
	if countUniqueEventIDs([]string(checklist.Events), eventIDs) > checklistEventLimit {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("A checklist can include at most %d events", checklistEventLimit))
		return
	}
	if err = h.DB.AppendChecklistEvents(ctx, checklist.ID, eventIDs); err != nil {
		writeServerError(w, r, "Failed to add events", err)
		return
	}
	h.writeRefreshedChecklist(w, r, checklist.ID)
}

func (h *handler) WebRemoveChecklistEvents(w http.ResponseWriter, r *http.Request) {
	checklist, _, ok := h.webChecklist(w, r)
	if !ok {
		return
	}
	var req toolEventsChange
	if !decodeJSON(w, r, &req) {
		return
	}
	if len(req.EventIDs) == 0 {
		writeError(w, http.StatusBadRequest, "Pick at least one event to remove")
		return
	}
	if err := h.DB.RemoveChecklistEvents(r.Context(), checklist.ID, req.EventIDs); err != nil {
		writeServerError(w, r, "Failed to remove events", err)
		return
	}
	updated, err := h.DB.GetChecklistByID(r.Context(), checklist.ID)
	if err != nil {
		writeServerError(w, r, "Failed to load checklist", err)
		return
	}
	h.writeChecklist(w, r, *updated, "")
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
	if err = h.refreshChecklistEvents(ctx, *updated); err != nil {
		slog.ErrorContext(ctx, "Failed to import checklist people", slog.Any("err", err))
		syncErr = "Failed to import people from the events"
	}
	h.writeChecklist(w, r, *updated, syncErr)
}
