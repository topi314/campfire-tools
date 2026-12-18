package tracker

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/topi314/campfire-tools/internal/eventcategory"
	"github.com/topi314/campfire-tools/internal/xerrors"
	"github.com/topi314/campfire-tools/internal/xpgtype"
	"github.com/topi314/campfire-tools/server/campfire"
	"github.com/topi314/campfire-tools/server/database"
	"github.com/topi314/campfire-tools/server/web/models"
)

type webEventDetail struct {
	Event models.Event `json:"event"`
	// Status is upcoming, running or finished.
	Status     string                      `json:"status"`
	Club       models.Club                 `json:"club"`
	Categories []webCategoryOption         `json:"categories"`
	CheckedIn  []models.MemberWithCheckIns `json:"checkedIn"`
	// Missed are the members who accepted but didn't check in.
	Missed []models.MemberWithCheckIns `json:"missed"`
	Totals webTotals                   `json:"totals"`
}

// WebEvent has a tracked event with its members. The check-ins of the members count all meets of the club.
func (h *handler) WebEvent(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
		return
	}
	ctx := r.Context()
	eventID := r.PathValue("event_id")

	event, err := h.DB.GetEvent(ctx, eventID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "Event not found")
			return
		}
		writeServerError(w, r, "Failed to load the event", err)
		return
	}

	club, err := h.DB.GetClub(ctx, event.ClubID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "Club of the event not found")
			return
		}
		writeServerError(w, r, "Failed to load the club", err)
		return
	}

	categories, err := h.DB.GetClubEventCategories(ctx, event.ClubID)
	if err != nil {
		writeServerError(w, r, "Failed to load the event categories", err)
		return
	}
	// Every preset can be picked, also one no meet of the club has yet.
	categories = append(categories, eventcategory.Presets()...)
	if event.Category != "" {
		categories = append(categories, event.Category)
	}
	slices.Sort(categories)
	categories = eventcategory.Sort(slices.Compact(categories))

	checkedIn, err := h.DB.GetCheckedInMembersByEvent(ctx, eventID)
	if err != nil {
		writeServerError(w, r, "Failed to load the members", err)
		return
	}
	missed, err := h.DB.GetAcceptedMembersByEvent(ctx, eventID)
	if err != nil {
		writeServerError(w, r, "Failed to load the members", err)
		return
	}

	clubModel := models.NewClub(*club)
	eventModel := models.NewEventWithCreator(*event, clubModel.AvatarURL)
	// The page shows the cover photo large.
	eventModel.CoverPhotoURL = models.ImageURL(event.CoverPhotoURL, 512)

	result := webEventDetail{
		Event:      eventModel,
		Status:     strings.ToLower(eventModel.Status()),
		Club:       clubModel,
		Categories: newWebCategoryOptions(categories),
		CheckedIn:  make([]models.MemberWithCheckIns, len(checkedIn)),
		Missed:     make([]models.MemberWithCheckIns, len(missed)),
	}
	for i, member := range checkedIn {
		result.CheckedIn[i] = models.NewMemberWithCheckIns(member, event.ClubID, 32)
	}
	sortEventMembersWithCheckIns(result.CheckedIn, "name")
	for i, member := range missed {
		result.Missed[i] = models.NewMemberWithCheckIns(member, event.ClubID, 32)
	}
	sortEventMembersWithCheckIns(result.Missed, "name")

	totalCheckIns := len(checkedIn)
	totalAccepted := totalCheckIns + len(missed)
	result.Totals = newWebTotals(1, totalAccepted, totalCheckIns)
	writeJSON(w, http.StatusOK, result)
}

type webEventCategory struct {
	Category string `json:"category"`
}

func (h *handler) WebEventCategory(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
		return
	}
	var body webEventCategory
	if !decodeJSON(w, r, &body) {
		return
	}
	ctx := r.Context()
	eventID := r.PathValue("event_id")

	category := strings.TrimSpace(body.Category)
	if category == "" {
		writeError(w, http.StatusBadRequest, "Choose a category.")
		return
	}
	if len(category) > 100 {
		writeError(w, http.StatusBadRequest, "The category name is too long.")
		return
	}

	if _, err := h.DB.GetEvent(ctx, eventID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "Event not found")
			return
		}
		writeServerError(w, r, "Failed to load the event", err)
		return
	}

	if err := h.DB.UpdateEventCategory(ctx, eventID, category); err != nil {
		writeServerError(w, r, "Failed to save the category", err)
		return
	}
	writeJSON(w, http.StatusOK, webCategoryOption{Value: category, Label: eventcategory.Format(category)})
}

type webShareLink struct {
	URL string `json:"url"`
}

// WebEventShareLink asks Campfire for a link to the event that people can open in the app.
func (h *handler) WebEventShareLink(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
		return
	}
	ctx := r.Context()
	eventID := r.PathValue("event_id")

	link, err := h.Campfire.CreateEventLink(ctx, eventID)
	if err != nil {
		slog.ErrorContext(ctx, "Failed to create event share link", slog.String("event_id", eventID), slog.Any("err", err))
		writeError(w, http.StatusBadGateway, "Campfire didn't make a share link, please try again later")
		return
	}
	writeJSON(w, http.StatusOK, webShareLink{URL: link})
}

type webRefreshedEvent struct {
	// Deleted is true when Campfire doesn't have the event anymore, so it was deleted here too.
	Deleted bool   `json:"deleted"`
	ClubID  string `json:"clubId"`
}

// WebRefreshEvent imports an event from Campfire again. Events Campfire no longer has are deleted, like before.
func (h *handler) WebRefreshEvent(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
		return
	}
	ctx := r.Context()
	eventID := r.PathValue("event_id")

	dbEvent, err := h.DB.GetEvent(ctx, eventID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "Event not found")
			return
		}
		writeServerError(w, r, "Failed to load the event", err)
		return
	}

	event, err := h.Campfire.GetEvent(ctx, eventID)
	if err != nil {
		if errors.Is(err, campfire.ErrEventNotFound) {
			if err = h.DB.DeleteEvent(ctx, eventID); err != nil {
				writeServerError(w, r, "Failed to delete the event", err)
				return
			}
			writeJSON(w, http.StatusOK, webRefreshedEvent{Deleted: true, ClubID: dbEvent.ClubID})
			return
		}
		slog.ErrorContext(ctx, "Failed to fetch event", slog.String("event_id", eventID), slog.Any("err", err))
		writeError(w, http.StatusBadGateway, "Campfire didn't send the event, please try again later")
		return
	}

	if err = h.bulkProcessEvents(context.WithoutCancel(ctx), []campfire.Event{*event}); err != nil {
		writeServerError(w, r, "Failed to save the event", err)
		return
	}
	writeJSON(w, http.StatusOK, webRefreshedEvent{ClubID: dbEvent.ClubID})
}

const maxImportEvents = 50

type webEventImport struct {
	Events string `json:"events"`
}

type webEventImportResult struct {
	Imported int      `json:"imported"`
	Warnings []string `json:"warnings"`
}

// WebImportEvents imports events by their links or IDs, separated by spaces, commas or lines.
func (h *handler) WebImportEvents(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
		return
	}
	var body webEventImport
	if !decodeJSON(w, r, &body) {
		return
	}
	ctx := context.WithoutCancel(r.Context())

	events := strings.FieldsFunc(body.Events, func(r rune) bool {
		return r == ',' || r == '\n' || r == ' ' || r == '\r' || r == ';' || r == '\t'
	})
	if len(events) == 0 {
		writeError(w, http.StatusBadRequest, "Paste at least one event link or ID.")
		return
	}

	warnings := []string{}
	if len(events) > maxImportEvents {
		warnings = append(warnings, fmt.Sprintf("Only the first %d of %d events were imported.", maxImportEvents, len(events)))
		events = events[:maxImportEvents]
	}

	if err := h.importAllEvents(ctx, events); err != nil {
		var messages []string
		for _, err := range xerrors.Unwrap(err) {
			if err != nil {
				messages = append(messages, err.Error())
				slog.ErrorContext(ctx, "Failed to import event", slog.Any("err", err))
			}
		}
		writeError(w, http.StatusBadRequest, strings.Join(messages, "\n"))
		return
	}

	writeJSON(w, http.StatusOK, webEventImportResult{Imported: len(events), Warnings: warnings})
}

type webClubImportJob struct {
	ID          int            `json:"id"`
	Club        webClubSummary `json:"club"`
	CreatedAt   time.Time      `json:"createdAt"`
	CompletedAt time.Time      `json:"completedAt"`
	LastTriedAt time.Time      `json:"lastTriedAt"`
	Status      string         `json:"status"`
	// Error is only sent to admins, since it can hold internals.
	Error string `json:"error,omitempty"`
}

// WebClubImports lists the club import jobs, newest first.
func (h *handler) WebClubImports(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}

	jobs, err := h.DB.GetClubImportJobs(r.Context())
	if err != nil {
		writeServerError(w, r, "Failed to load the import jobs", err)
		return
	}

	result := make([]webClubImportJob, len(jobs))
	for i, job := range jobs {
		result[i] = webClubImportJob{
			ID: job.ClubImportJob.ID,
			Club: webClubSummary{
				ID:        job.Club.ID,
				Name:      job.Club.Name,
				AvatarURL: models.ImageURL(job.Club.AvatarURL, 32),
			},
			CreatedAt:   job.CreatedAt,
			CompletedAt: job.CompletedAt,
			LastTriedAt: job.LastTriedAt,
			Status:      string(job.Status),
		}
		if session.Admin {
			result[i].Error = job.Error
		}
	}
	writeJSON(w, http.StatusOK, result)
}

type webClubImport struct {
	Club string `json:"club"`
}

// WebImportClub stores a club from its invite link or ID, and starts a job that imports its events and members.
func (h *handler) WebImportClub(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	var body webClubImport
	if !decodeJSON(w, r, &body) {
		return
	}
	ctx := context.WithoutCancel(r.Context())

	var clubURL, possibleID string
	for _, line := range strings.Fields(body.Club) {
		if match := clubURLRegex.FindString(line); match != "" {
			if clubURL != "" || possibleID != "" {
				writeError(w, http.StatusBadRequest, "Paste only one club link or ID.")
				return
			}
			clubURL = match
			continue
		}
		if strings.Count(line, "-") == 4 {
			if clubURL != "" || possibleID != "" {
				writeError(w, http.StatusBadRequest, "Paste only one club link or ID.")
				return
			}
			possibleID = line
		}
	}

	clubID := possibleID
	if clubURL != "" {
		resolved, err := campfire.ResolveClubID(clubURL)
		if err != nil {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("Could not read the club link: %s", err))
			return
		}
		clubID = resolved
	}
	if clubID == "" {
		writeError(w, http.StatusBadRequest, "That doesn't look like a club link or ID.")
		return
	}

	club, err := h.Campfire.GetClub(ctx, clubID)
	if err != nil {
		slog.ErrorContext(ctx, "Failed to get club", slog.String("club_id", clubID), slog.Any("err", err))
		writeError(w, http.StatusBadGateway, fmt.Sprintf("Campfire didn't send the club: %s", err))
		return
	}
	if club.ID == "" {
		writeError(w, http.StatusNotFound, "Campfire doesn't know this club.")
		return
	}

	if err = h.DB.InsertMembers(ctx, []database.Member{{
		ID:          club.Creator.ID,
		Username:    club.Creator.Username,
		DisplayName: club.Creator.DisplayName,
		AvatarURL:   club.Creator.AvatarURL,
		RawJSON:     club.Creator.Raw,
	}}); err != nil {
		writeServerError(w, r, "Failed to save the club creator", err)
		return
	}
	if err = h.DB.InsertClubs(ctx, []database.Club{{
		ID:                           club.ID,
		Name:                         club.Name,
		AvatarURL:                    club.AvatarURL,
		CreatorID:                    club.Creator.ID,
		CreatedByCommunityAmbassador: club.CreatedByCommunityAmbassador,
		RawJSON:                      club.Raw,
	}}); err != nil {
		writeServerError(w, r, "Failed to save the club", err)
		return
	}
	jobID, err := h.DB.InsertClubImportJob(ctx, database.ClubImportJob{
		ClubID: club.ID,
		Status: database.ClubImportJobStatusPending,
		State:  xpgtype.NewJSON(database.ClubImportJobState{}),
	})
	if err != nil {
		writeServerError(w, r, "Failed to start the import", err)
		return
	}
	slog.InfoContext(ctx, "Club import started", slog.String("club_id", club.ID), slog.String("user_id", session.UserID))

	writeJSON(w, http.StatusOK, webClubImportJob{
		ID:        jobID,
		Club:      webClubSummary{ID: club.ID, Name: club.Name, AvatarURL: models.ImageURL(club.AvatarURL, 32)},
		CreatedAt: time.Now(),
		Status:    string(database.ClubImportJobStatusPending),
	})
}

type webMemberSearch struct {
	Members []models.ImportedMember `json:"members"`
	// Limit is the most results a search returns.
	Limit int `json:"limit"`
}

// WebMembers searches members by username, display name or ID. Searches need at least 2 characters.
func (h *handler) WebMembers(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
		return
	}
	query := strings.TrimSpace(r.URL.Query().Get("q"))

	result := webMemberSearch{Members: []models.ImportedMember{}, Limit: searchMembersLimit}
	if len([]rune(query)) < 2 {
		writeJSON(w, http.StatusOK, result)
		return
	}

	members, err := h.DB.SearchMembers(r.Context(), query, searchMembersLimit)
	if err != nil {
		writeServerError(w, r, "Failed to search members", err)
		return
	}
	for _, member := range members {
		result.Members = append(result.Members, models.ImportedMember{
			Member:     models.NewImportedMember(member, 32),
			ImportedAt: member.ImportedAt,
		})
	}
	writeJSON(w, http.StatusOK, result)
}

type webMemberDetail struct {
	Member    models.ImportedMember     `json:"member"`
	CheckedIn []models.ClubMemberEvents `json:"checkedIn"`
	Missed    []models.ClubMemberEvents `json:"missed"`
	Totals    webMemberTotals           `json:"totals"`
}

// WebMember has the events of all clubs a member checked in to or missed, grouped by club.
func (h *handler) WebMember(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
		return
	}
	ctx := r.Context()
	memberID := r.PathValue("member_id")

	member, err := h.DB.GetMember(ctx, memberID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "Member not found")
			return
		}
		writeServerError(w, r, "Failed to load the member", err)
		return
	}

	checkedIn, err := h.DB.GetCheckedInEventsByMember(ctx, memberID)
	if err != nil {
		writeServerError(w, r, "Failed to load the events of the member", err)
		return
	}
	missed, err := h.DB.GetAcceptedEventsByMember(ctx, memberID)
	if err != nil {
		writeServerError(w, r, "Failed to load the events of the member", err)
		return
	}

	checkedInByClub := withoutEventDetails(models.GroupEventsByClub(checkedIn, 64))
	missedByClub := withoutEventDetails(models.GroupEventsByClub(missed, 64))
	writeJSON(w, http.StatusOK, webMemberDetail{
		Member: models.ImportedMember{
			Member:     models.NewImportedMember(*member, 96),
			ImportedAt: member.ImportedAt,
		},
		CheckedIn: checkedInByClub,
		Missed:    missedByClub,
		Totals: webMemberTotals{
			CheckIns:    len(checkedIn),
			Missed:      len(missed),
			Clubs:       countUniqueClubs(checkedInByClub, missedByClub),
			CheckInRate: models.CalcCheckInRate(len(checkedIn)+len(missed), len(checkedIn)),
		},
	})
}

type webEventStatsEvent struct {
	Key  string   `json:"key"`
	Name string   `json:"name"`
	Days []string `json:"days"`
}

type webEventStatsResult struct {
	EventName string             `json:"eventName"`
	MultiClub bool               `json:"multiClub"`
	ClubNames []string           `json:"clubNames"`
	Combined  models.ClubStats   `json:"combined"`
	PerClub   []models.ClubStats `json:"perClub"`
	Where     []models.WhereRow  `json:"where"`
}

type webEventStats struct {
	Events []webEventStatsEvent `json:"events"`
	Clubs  []webClubSummary     `json:"clubs"`
	Result *webEventStatsResult `json:"result"`
	Errors []string             `json:"errors"`
}

// WebEventStats compares the check-ins of clubs at a big multi-day event (see event_stats_config.go). The query has
// the event key (event) and the club IDs (club, repeated).
func (h *handler) WebEventStats(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
		return
	}
	ctx := r.Context()
	query := r.URL.Query()

	eventKey := query.Get("event")
	seen := make(map[string]bool)
	var clubIDs []string
	for _, id := range query["club"] {
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		clubIDs = append(clubIDs, id)
	}

	clubRefs, err := h.DB.GetClubOptions(ctx)
	if err != nil {
		writeServerError(w, r, "Failed to load the clubs", err)
		return
	}

	result := webEventStats{
		Events: make([]webEventStatsEvent, len(ConfiguredEvents)),
		Clubs:  make([]webClubSummary, len(clubRefs)),
		Errors: []string{},
	}
	for i, event := range ConfiguredEvents {
		days := make([]string, len(event.Days))
		for j, day := range event.Days {
			days[j] = day.Label
		}
		result.Events[i] = webEventStatsEvent{Key: event.Key, Name: event.Name, Days: days}
	}
	for i, club := range clubRefs {
		result.Clubs[i] = webClubSummary{ID: club.ID, Name: club.Name}
	}

	if eventKey == "" || len(clubIDs) == 0 {
		writeJSON(w, http.StatusOK, result)
		return
	}

	event, found := findConfiguredEvent(eventKey)
	if !found {
		result.Errors = append(result.Errors, "Unknown event selected.")
		writeJSON(w, http.StatusOK, result)
		return
	}
	liveEventIDs := event.LiveEventIDs()
	if len(liveEventIDs) == 0 {
		result.Errors = append(result.Errors, "This event has no live event IDs configured yet.")
		writeJSON(w, http.StatusOK, result)
		return
	}

	// Selected clubs in the order of the club list, so the tables keep their order.
	vars := models.EventStatsVars{SelectedEventKey: eventKey}
	var selectedClubs []models.ClubOption
	for _, club := range clubRefs {
		if seen[club.ID] {
			selectedClubs = append(selectedClubs, models.ClubOption{ID: club.ID, Name: club.Name, Selected: true})
			vars.ClubNames = append(vars.ClubNames, club.Name)
		}
	}
	if len(selectedClubs) == 0 {
		writeJSON(w, http.StatusOK, result)
		return
	}

	rsvps, err := h.DB.GetLiveEventRSVPs(ctx, clubIDs, liveEventIDs)
	if err != nil {
		writeServerError(w, r, "Failed to load the event stats", err)
		return
	}
	buildEventStats(&vars, event, selectedClubs, rsvps)

	result.Result = &webEventStatsResult{
		EventName: vars.EventName,
		MultiClub: vars.MultiClub,
		ClubNames: vars.ClubNames,
		Combined:  vars.Combined,
		PerClub:   vars.PerClub,
		Where:     vars.Where,
	}
	writeJSON(w, http.StatusOK, result)
}

// withoutEventDetails drops the descriptions of the events, which lists don't show and which make up most of the size.
func withoutEventDetails(groups []models.ClubMemberEvents) []models.ClubMemberEvents {
	for _, group := range groups {
		for i := range group.Events {
			group.Events[i].Details = ""
		}
	}
	return groups
}
