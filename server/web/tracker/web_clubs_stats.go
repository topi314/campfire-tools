package tracker

import (
	"cmp"
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/topi314/campfire-tools/internal/xtime"
	"github.com/topi314/campfire-tools/server/web/models"
)

func compareFold(a, b string) int {
	return cmp.Compare(strings.ToLower(a), strings.ToLower(b))
}

type webMonth struct {
	Month    string `json:"month"` // YYYY-MM
	Events   int    `json:"events"`
	Accepted int    `json:"accepted"`
	CheckIns int    `json:"checkIns"`
}

type webClubStats struct {
	Categories []models.EventCategory `json:"categories"`
	Total      models.EventCategory   `json:"total"`
	Months     []webMonth             `json:"months"`
}

// WebClubStats has the event categories and the check-ins per month of a club, for the events of the filter.
func (h *handler) WebClubStats(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
		return
	}
	club, ok := h.webClubFromPath(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	clubID := club.Club.ID
	filter := parseWebEventsFilter(r.URL.Query())

	categories, err := h.calculateEventCategories(ctx, clubID, filter.From, filter.To, filter.OnlyCA, filter.Creator, filter.Category, "check-ins", false)
	if err != nil {
		writeServerError(w, r, "Failed to load the event categories", err)
		return
	}
	// The last row is the total, which the website shows apart.
	rows := categories.Categories
	total := rows[len(rows)-1]
	rows = rows[:len(rows)-1]

	events, err := h.DB.GetTopEventsByClub(ctx, clubID, filter.From, filter.To, filter.OnlyCA, filter.Creator, filter.Category, "time-asc", -1)
	if err != nil {
		writeServerError(w, r, "Failed to load the events", err)
		return
	}
	months := make([]webMonth, 0)
	for _, event := range events {
		month := event.Time.UTC().Format("2006-01")
		if len(months) == 0 || months[len(months)-1].Month != month {
			months = append(months, webMonth{Month: month})
		}
		last := &months[len(months)-1]
		last.Events++
		last.Accepted += event.Accepted
		last.CheckIns += event.CheckIns
	}

	writeJSON(w, http.StatusOK, webClubStats{
		Categories: rows,
		Total:      total,
		Months:     months,
	})
}

type webDigitalCodeMonth struct {
	Date              time.Time `json:"date"`
	CheckIns          int       `json:"checkIns"`
	PredictedCheckIns *int      `json:"predictedCheckIns"`
	Codes             int       `json:"codes"`
	PredictedCodes    *int      `json:"predictedCodes"`
	NoteMark          int       `json:"noteMark"`
}

type webDigitalCodeNote struct {
	Mark int    `json:"mark"`
	Text string `json:"text"`
}

type webDigitalCodes struct {
	Months []webDigitalCodeMonth `json:"months"`
	Notes  []webDigitalCodeNote  `json:"notes"`
}

// WebClubDigitalCodes has the digital codes per month with predictions. They don't depend on the events filter.
func (h *handler) WebClubDigitalCodes(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
		return
	}
	club, ok := h.webClubFromPath(w, r)
	if !ok {
		return
	}

	codes, err := h.calculateDigitalCodes(r.Context(), club.Club.ID, false)
	if err != nil {
		writeServerError(w, r, "Failed to load the digital codes", err)
		return
	}

	result := webDigitalCodes{
		Months: make([]webDigitalCodeMonth, len(codes.Months)),
		Notes:  make([]webDigitalCodeNote, len(codes.Notes)),
	}
	for i, month := range codes.Months {
		m := webDigitalCodeMonth{
			Date:     month.Date,
			CheckIns: month.CheckIns,
			Codes:    month.Codes,
			NoteMark: month.NoteMark,
		}
		if month.ShowPredicted {
			m.PredictedCheckIns = &month.PredictedCheckIns
			m.PredictedCodes = &month.PredictedCodes
		}
		result.Months[i] = m
	}
	for i, note := range codes.Notes {
		result.Notes[i] = webDigitalCodeNote{Mark: note.Mark, Text: note.Text}
	}
	writeJSON(w, http.StatusOK, result)
}

type webLeagueGoal struct {
	Name       string  `json:"name"`
	Goal       int     `json:"goal"`
	Progress   float64 `json:"progress"`
	Projection bool    `json:"projection"`
}

type webBiggestEvent struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	CoverPhotoURL string  `json:"coverPhotoUrl"`
	Accepted      int     `json:"accepted"`
	CheckIns      int     `json:"checkIns"`
	CheckInRate   float64 `json:"checkInRate"`
}

type webLeagueGoals struct {
	Quarter            string           `json:"quarter"`
	Goals              []webLeagueGoal  `json:"goals"`
	TotalCheckIns      int              `json:"totalCheckIns"`
	ProjectedCheckIns  int              `json:"projectedCheckIns"`
	Days               int              `json:"days"`
	DaysElapsed        int              `json:"daysElapsed"`
	DaysRemaining      int              `json:"daysRemaining"`
	DaysElapsedPercent float64          `json:"daysElapsedPercent"`
	BiggestEvent       *webBiggestEvent `json:"biggestEvent"`
	// MinBiggestEventCheckIns is what the biggest event needs for Great League and above.
	MinBiggestEventCheckIns int `json:"minBiggestEventCheckIns"`
}

// WebClubLeagueGoals has the old league goals of a quarter. Like before, they only count CA events, and follow the
// creator and category of the filter.
func (h *handler) WebClubLeagueGoals(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
		return
	}
	club, ok := h.webClubFromPath(w, r)
	if !ok {
		return
	}
	query := r.URL.Query()
	filter := parseWebEventsFilter(query)

	quarter := query.Get("quarter")
	if quarter == "" {
		// Without a quarter the current one counts, which is the first in the list.
		if quarters := xtime.GetQuarters(); len(quarters) > 0 {
			quarter = quarters[0].Value
		}
	}
	from, to := xtime.GetRangeFromQuarter(quarter)

	goals, err := h.calculateLeagueGoals(r.Context(), club.Club.ID, from, to, filter.Creator, filter.Category, quarter, false)
	if err != nil {
		writeServerError(w, r, "Failed to load the league goals", err)
		return
	}

	result := webLeagueGoals{
		Quarter:                 quarter,
		Goals:                   make([]webLeagueGoal, len(goals.Goals)),
		TotalCheckIns:           goals.TotalCheckIns,
		ProjectedCheckIns:       goals.ProjectedCheckIns,
		Days:                    goals.Days,
		DaysElapsed:             goals.DaysElapsed,
		DaysRemaining:           goals.DaysRemaining,
		DaysElapsedPercent:      goals.DaysElapsedPercent,
		MinBiggestEventCheckIns: 20,
	}
	for i, goal := range goals.Goals {
		result.Goals[i] = webLeagueGoal{Name: goal.Name, Goal: goal.Goal, Progress: goal.Progress, Projection: goal.Projection}
	}
	if event := goals.BiggestEvent; event != nil {
		result.BiggestEvent = &webBiggestEvent{
			ID:            event.ID,
			Name:          event.Name,
			CoverPhotoURL: event.CoverPhotoURL,
			Accepted:      event.Accepted,
			CheckIns:      event.CheckIns,
			CheckInRate:   event.CheckInRate,
		}
	}
	writeJSON(w, http.StatusOK, result)
}

type webClubEvents struct {
	Events []models.TopEvent `json:"events"`
	Totals webTotals         `json:"totals"`
}

// WebClubEvents lists the events of the filter, most check-ins first.
func (h *handler) WebClubEvents(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
		return
	}
	club, ok := h.webClubFromPath(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	clubID := club.Club.ID
	filter := parseWebEventsFilter(r.URL.Query())

	events, err := h.DB.GetTopEventsByClub(ctx, clubID, filter.From, filter.To, filter.OnlyCA, filter.Creator, filter.Category, "check-ins", -1)
	if err != nil {
		writeServerError(w, r, "Failed to load the events", err)
		return
	}
	totalAccepted, totalCheckIns, err := h.DB.GetClubTotalCheckInsAccepted(ctx, clubID, filter.From, filter.To, filter.OnlyCA, filter.Creator, filter.Category)
	if err != nil {
		writeServerError(w, r, "Failed to load the totals", err)
		return
	}

	clubAvatarURL := models.ImageURL(club.Club.AvatarURL, 32)
	result := webClubEvents{
		Events: make([]models.TopEvent, len(events)),
		Totals: newWebTotals(len(events), totalAccepted, totalCheckIns),
	}
	for i, event := range events {
		result.Events[i] = models.NewTopEvent(event, 64, clubAvatarURL)
		result.Events[i].Details = ""
	}
	writeJSON(w, http.StatusOK, result)
}

type webClubMembers struct {
	Members []models.TopMember `json:"members"`
	Totals  webTotals          `json:"totals"`
}

// WebClubMembers lists the members who went to the events of the filter, most check-ins first.
func (h *handler) WebClubMembers(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
		return
	}
	club, ok := h.webClubFromPath(w, r)
	if !ok {
		return
	}
	clubID := club.Club.ID
	filter := parseWebEventsFilter(r.URL.Query())

	members, err := h.DB.GetTopMembersByClub(r.Context(), clubID, filter.From, filter.To, filter.OnlyCA, filter.Creator, filter.Category, "check-ins", -1)
	if err != nil {
		writeServerError(w, r, "Failed to load the members", err)
		return
	}

	result := webClubMembers{Members: make([]models.TopMember, len(members))}
	var totalAccepted, totalCheckIns int
	for i, member := range members {
		result.Members[i] = models.NewTopMember(member, clubID, 32)
		totalAccepted += member.Accepted
		totalCheckIns += member.CheckIns
	}
	result.Totals = newWebTotals(0, totalAccepted, totalCheckIns)
	writeJSON(w, http.StatusOK, result)
}

type webMemberTotals struct {
	CheckIns int `json:"checkIns"`
	// Missed are the events the member accepted but didn't check in to.
	Missed      int     `json:"missed"`
	Clubs       int     `json:"clubs,omitempty"`
	CheckInRate float64 `json:"checkInRate"`
}

type webClubMember struct {
	Member     models.Member   `json:"member"`
	ImportedAt time.Time       `json:"importedAt"`
	Club       models.Club     `json:"club"`
	CheckedIn  []models.Event  `json:"checkedIn"`
	Missed     []models.Event  `json:"missed"`
	Totals     webMemberTotals `json:"totals"`
}

// WebClubMember has the events of one club a member checked in to, and the ones they accepted but missed.
func (h *handler) WebClubMember(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
		return
	}
	club, ok := h.webClubFromPath(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	clubID := club.Club.ID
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

	checkedIn, err := h.DB.GetCheckedInClubEventsByMember(ctx, clubID, memberID)
	if err != nil {
		writeServerError(w, r, "Failed to load the events of the member", err)
		return
	}
	missed, err := h.DB.GetAcceptedClubEventsByMember(ctx, clubID, memberID)
	if err != nil {
		writeServerError(w, r, "Failed to load the events of the member", err)
		return
	}

	clubAvatarURL := models.ImageURL(club.Club.AvatarURL, 32)
	result := webClubMember{
		Member:     models.NewMember(*member, clubID, 96),
		ImportedAt: member.ImportedAt,
		Club:       models.NewClub(*club),
		CheckedIn:  make([]models.Event, len(checkedIn)),
		Missed:     make([]models.Event, len(missed)),
		Totals: webMemberTotals{
			CheckIns:    len(checkedIn),
			Missed:      len(missed),
			CheckInRate: models.CalcCheckInRate(len(checkedIn)+len(missed), len(checkedIn)),
		},
	}
	for i, event := range checkedIn {
		result.CheckedIn[i] = models.NewEvent(event, 64, clubAvatarURL)
		result.CheckedIn[i].Details = ""
	}
	for i, event := range missed {
		result.Missed[i] = models.NewEvent(event, 64, clubAvatarURL)
		result.Missed[i].Details = ""
	}
	writeJSON(w, http.StatusOK, result)
}
