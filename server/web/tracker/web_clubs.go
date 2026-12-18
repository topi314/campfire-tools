package tracker

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/topi314/campfire-tools/internal/eventcategory"
	"github.com/topi314/campfire-tools/internal/xquery"
	"github.com/topi314/campfire-tools/internal/xtime"
	"github.com/topi314/campfire-tools/server/database"
	"github.com/topi314/campfire-tools/server/web/models"
)

// The tracker pages were all behind the login, so every route of this area needs a logged-in user.
func (h *handler) clubWebRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/web/clubs", h.WebClubs)
	mux.HandleFunc("GET /api/web/clubs/pinned", h.WebPinnedClubs)
	mux.HandleFunc("GET /api/web/clubs/{club_id}", h.WebClub)
	mux.HandleFunc("PATCH /api/web/clubs/{club_id}", h.WebUpdateClub)
	mux.HandleFunc("POST /api/web/clubs/{club_id}/refresh", h.WebRefreshClub)
	mux.HandleFunc("GET /api/web/clubs/{club_id}/overview", h.WebClubOverview)
	mux.HandleFunc("GET /api/web/clubs/{club_id}/filters", h.WebClubFilters)
	mux.HandleFunc("GET /api/web/clubs/{club_id}/stats", h.WebClubStats)
	mux.HandleFunc("GET /api/web/clubs/{club_id}/stats/digital-codes", h.WebClubDigitalCodes)
	mux.HandleFunc("GET /api/web/clubs/{club_id}/stats/league-goals", h.WebClubLeagueGoals)
	mux.HandleFunc("GET /api/web/clubs/{club_id}/events", h.WebClubEvents)
	mux.HandleFunc("GET /api/web/clubs/{club_id}/members", h.WebClubMembers)
	mux.HandleFunc("GET /api/web/clubs/{club_id}/members/{member_id}", h.WebClubMember)

	mux.HandleFunc("GET /api/web/club-imports", h.WebClubImports)
	mux.HandleFunc("POST /api/web/club-imports", h.WebImportClub)

	mux.HandleFunc("POST /api/web/events/import", h.WebImportEvents)
	mux.HandleFunc("GET /api/web/events/{event_id}", h.WebEvent)
	mux.HandleFunc("PUT /api/web/events/{event_id}/category", h.WebEventCategory)
	mux.HandleFunc("POST /api/web/events/{event_id}/share-link", h.WebEventShareLink)
	mux.HandleFunc("POST /api/web/events/{event_id}/refresh", h.WebRefreshEvent)

	mux.HandleFunc("GET /api/web/members", h.WebMembers)
	mux.HandleFunc("GET /api/web/members/{member_id}", h.WebMember)

	mux.HandleFunc("GET /api/web/event-stats", h.WebEventStats)
}

type webClubSummary struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	AvatarURL string `json:"avatarUrl"`
}

type webClubDetail struct {
	models.Club
	Pinned bool `json:"pinned"`
}

type webTotals struct {
	Events      int     `json:"events"`
	CheckIns    int     `json:"checkIns"`
	Accepted    int     `json:"accepted"`
	CheckInRate float64 `json:"checkInRate"`
}

func newWebTotals(events int, accepted int, checkIns int) webTotals {
	return webTotals{
		Events:      events,
		CheckIns:    checkIns,
		Accepted:    accepted,
		CheckInRate: models.CalcCheckInRate(accepted, checkIns),
	}
}

// webEventsFilter is the filter above the stats, events and members of a club.
type webEventsFilter struct {
	From     time.Time
	To       time.Time
	OnlyCA   bool
	Creator  string
	Category string
}

func parseWebEventsFilter(query url.Values) webEventsFilter {
	to := xquery.ParseTime(query, "to", time.Time{})
	if !to.IsZero() {
		to = to.Add(time.Hour*23 + time.Minute*59 + time.Second*59) // End of the day
	}
	return webEventsFilter{
		From:     xquery.ParseTime(query, "from", time.Time{}),
		To:       to,
		OnlyCA:   xquery.ParseBool(query, "ca", false),
		Creator:  query.Get("creator"),
		Category: query.Get("category"),
	}
}

// webClubFromPath loads the club of the path, or answers 404/500 and returns false.
func (h *handler) webClubFromPath(w http.ResponseWriter, r *http.Request) (*database.ClubWithCreator, bool) {
	club, err := h.DB.GetClub(r.Context(), r.PathValue("club_id"))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "Club not found")
			return nil, false
		}
		writeServerError(w, r, "Failed to load the club", err)
		return nil, false
	}
	return club, true
}

func (h *handler) WebPinnedClubs(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	ctx := r.Context()

	pinned, err := h.DB.GetDiscordUserPinnedClubs(ctx, session.UserID)
	if err != nil {
		writeServerError(w, r, "Failed to load pinned clubs", err)
		return
	}

	// People pin a handful of clubs, so loading them one by one is cheaper than loading all clubs.
	clubs := make([]webClubSummary, 0, len(pinned))
	for _, clubID := range pinned {
		club, err := h.DB.GetClub(ctx, clubID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				continue
			}
			writeServerError(w, r, "Failed to load pinned clubs", err)
			return
		}
		clubs = append(clubs, webClubSummary{
			ID:        club.Club.ID,
			Name:      club.Club.Name,
			AvatarURL: models.ImageURL(club.Club.AvatarURL, 48),
		})
	}
	slices.SortFunc(clubs, func(a, b webClubSummary) int {
		return compareFold(a.Name, b.Name)
	})
	writeJSON(w, http.StatusOK, clubs)
}

// WebClubs lists all clubs, the pinned ones of the user first.
func (h *handler) WebClubs(w http.ResponseWriter, r *http.Request) {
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
		clubs = []models.ClubWithEvents{}
	}
	writeJSON(w, http.StatusOK, clubs)
}

func (h *handler) webClubDetail(ctx context.Context, userID string, club database.ClubWithCreator) (webClubDetail, error) {
	pinned, err := h.DB.GetDiscordUserPinnedClubs(ctx, userID)
	if err != nil {
		return webClubDetail{}, err
	}
	return webClubDetail{
		Club:   models.NewClub(club),
		Pinned: slices.Contains(pinned, club.Club.ID),
	}, nil
}

func (h *handler) WebClub(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	club, ok := h.webClubFromPath(w, r)
	if !ok {
		return
	}

	detail, err := h.webClubDetail(r.Context(), session.UserID, *club)
	if err != nil {
		writeServerError(w, r, "Failed to load the club", err)
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

type webClubUpdate struct {
	Pinned          *bool `json:"pinned"`
	AutoEventImport *bool `json:"autoEventImport"`
}

// WebUpdateClub changes the pin of the user and the auto event import of a club. Fields left out stay as they are.
func (h *handler) WebUpdateClub(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	var body webClubUpdate
	if !decodeJSON(w, r, &body) {
		return
	}
	club, ok := h.webClubFromPath(w, r)
	if !ok {
		return
	}
	ctx := r.Context()

	if body.Pinned != nil {
		var err error
		if *body.Pinned {
			err = h.DB.AddDiscordUserPinnedClub(ctx, session.UserID, club.Club.ID)
		} else {
			err = h.DB.RemoveDiscordUserPinnedClub(ctx, session.UserID, club.Club.ID)
		}
		if err != nil {
			writeServerError(w, r, "Failed to pin the club", err)
			return
		}
	}

	if body.AutoEventImport != nil {
		// The verification channel is set elsewhere, so it is kept.
		if err := h.DB.UpdateClub(ctx, club.Club.ID, *body.AutoEventImport, club.Club.ClubVerificationChannelID); err != nil {
			writeServerError(w, r, "Failed to save the club settings", err)
			return
		}
	}

	h.writeWebClubDetail(w, r, session.UserID)
}

func (h *handler) writeWebClubDetail(w http.ResponseWriter, r *http.Request, userID string) {
	club, ok := h.webClubFromPath(w, r)
	if !ok {
		return
	}
	detail, err := h.webClubDetail(r.Context(), userID, *club)
	if err != nil {
		writeServerError(w, r, "Failed to load the club", err)
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

// WebRefreshClub imports the club and its active events from Campfire again.
func (h *handler) WebRefreshClub(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	club, ok := h.webClubFromPath(w, r)
	if !ok {
		return
	}

	// The import goes on when the browser stops waiting, so it isn't left half done.
	if err := h.ImportActiveClubEvents(context.WithoutCancel(r.Context()), club.Club.ID); err != nil {
		writeServerError(w, r, "Failed to refresh the club", err)
		return
	}
	h.writeWebClubDetail(w, r, session.UserID)
}

type webClubOverview struct {
	Totals webTotals      `json:"totals"`
	Events []models.Event `json:"events"`
}

// WebClubOverview has the totals and all events of a club, newest first.
func (h *handler) WebClubOverview(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
		return
	}
	club, ok := h.webClubFromPath(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	clubID := club.Club.ID

	events, err := h.DB.GetTopEventsByClub(ctx, clubID, time.Time{}, time.Time{}, false, "", "", "time", -1)
	if err != nil {
		writeServerError(w, r, "Failed to load the events", err)
		return
	}
	totalAccepted, totalCheckIns, err := h.DB.GetClubTotalCheckInsAccepted(ctx, clubID, time.Time{}, time.Time{}, false, "", "")
	if err != nil {
		writeServerError(w, r, "Failed to load the club totals", err)
		return
	}

	clubAvatarURL := models.ImageURL(club.Club.AvatarURL, 32)
	trackerEvents := make([]models.Event, len(events))
	for i, event := range events {
		trackerEvents[i] = models.NewEventWithCheckIns(event, 64, clubAvatarURL)
		// Lists don't show the description, and it makes up most of the size.
		trackerEvents[i].Details = ""
	}

	writeJSON(w, http.StatusOK, webClubOverview{
		Totals: newWebTotals(len(events), totalAccepted, totalCheckIns),
		Events: trackerEvents,
	})
}

type webQuarter struct {
	Name  string `json:"name"`
	Value string `json:"value"`
	From  string `json:"from"`
	To    string `json:"to"`
}

type webCategoryOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type webEventsFilterOptions struct {
	Quarters   []webQuarter        `json:"quarters"`
	Creators   []models.Member     `json:"creators"`
	Categories []webCategoryOption `json:"categories"`
}

func webQuarters() []webQuarter {
	quarters := xtime.GetQuarters()
	result := make([]webQuarter, len(quarters))
	for i, quarter := range quarters {
		from, to := xtime.GetRangeFromQuarter(quarter.Value)
		result[i] = webQuarter{
			Name:  quarter.Name,
			Value: quarter.Value,
			From:  from.Format(time.DateOnly),
			To:    to.Format(time.DateOnly),
		}
	}
	return result
}

func newWebCategoryOptions(categories []string) []webCategoryOption {
	options := make([]webCategoryOption, len(categories))
	for i, category := range categories {
		options[i] = webCategoryOption{Value: category, Label: eventcategory.Format(category)}
	}
	return options
}

// WebClubFilters has the choices of the events filter of a club.
func (h *handler) WebClubFilters(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
		return
	}
	club, ok := h.webClubFromPath(w, r)
	if !ok {
		return
	}
	ctx := r.Context()

	creators, err := h.getEventCreators(ctx, club.Club.ID)
	if err != nil {
		writeServerError(w, r, "Failed to load the event creators", err)
		return
	}
	categories, err := h.DB.GetClubEventCategories(ctx, club.Club.ID)
	if err != nil {
		writeServerError(w, r, "Failed to load the event categories", err)
		return
	}
	if creators == nil {
		creators = []models.Member{}
	}

	writeJSON(w, http.StatusOK, webEventsFilterOptions{
		Quarters:   webQuarters(),
		Creators:   creators,
		Categories: newWebCategoryOptions(categories),
	})
}
