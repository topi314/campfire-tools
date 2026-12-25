package webapi

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/topi314/campfire-tools/internal/eventcategory"
	"github.com/topi314/campfire-tools/internal/xtime"
	"github.com/topi314/campfire-tools/server"
	"github.com/topi314/campfire-tools/server/database/dbsqlc"
)

const (
	OriginLeagueGoal    = 1
	GreatLeagueGoal     = 61
	UltraLeagueGoal     = 250
	MasterLeagueGoal    = 750
	LegendaryLeagueGoal = 1500
)

const (
	digitalCodeRate        = 0.25
	digitalCodeSpecialRate = 0.35
	// digitalCodeLimit is the most codes a club gets in a month.
	digitalCodeLimit        = 250
	digitalCodeSpecialLimit = 300
)

// After January 2026 use 1 month average.
var oneMonthAverage = time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

// In July 2026 we get 35% of check-ins as digital codes, and up to 300
var digitalCodeRateExceptionMonth = time.Date(2026, time.July, 1, 0, 0, 0, 0, time.UTC)

// Starting November 2026, Friendship Friday check-ins count toward digital codes.
var friendshipFridayCountsFrom = time.Date(2026, time.November, 1, 0, 0, 0, 0, time.UTC)

type LeagueGoals struct {
	Open               bool
	Goals              []LeagueGoal
	Quarter            string
	TotalCheckIns      int
	ProjectedCheckIns  int
	Days               int
	DaysElapsed        int
	DaysRemaining      int
	DaysElapsedPercent float64
	BiggestEvent       *TopEvent
}

type LeagueGoal struct {
	Name       string
	Goal       int
	Progress   float64
	Projection bool
}

type DigitalCodes struct {
	Open   bool
	Months []DigitalCodeMonth
	Notes  []DigitalCodeNote
}

type DigitalCodeMonth struct {
	Date              time.Time
	CheckIns          int
	PredictedCheckIns int
	Codes             int
	PredictedCodes    int
	ShowPredicted     bool
	NoteMark          int
}

type DigitalCodeNote struct {
	Mark int
	Text string
}

func (h *handler) calculateEventCategories(ctx context.Context, clubID string, from time.Time, to time.Time, onlyCAEvents bool, eventCreator string, eventCategory string, sort string, categoriesClosed bool) (*EventCategories, error) {
	total, err := h.DB.GetClubTotalCheckInsAccepted(ctx, dbsqlc.GetClubTotalCheckInsAcceptedParams{
		ClubID:       clubID,
		From:         from,
		To:           to,
		CaOnly:       onlyCAEvents,
		EventCreator: eventCreator,
		Category:     eventCategory,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to fetch total check-ins and accepted members: %w", err)
	}
	totalAccepted, totalCheckIns := total.Accepted, total.CheckIns

	events, err := h.DB.GetEventCheckInAcceptedCounts(ctx, dbsqlc.GetEventCheckInAcceptedCountsParams{
		ClubID:       clubID,
		From:         from,
		To:           to,
		CaOnly:       onlyCAEvents,
		EventCreator: eventCreator,
		Category:     eventCategory,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to fetch event check-in and accepted counts: %w", err)
	}
	eventCategories := make(map[string]EventCategory)
	for _, event := range events {
		category := event.Category
		if category == "" {
			category = h.getEventCategory(event.CampfireLiveEventName)
		}

		cat, ok := eventCategories[category]
		if !ok {
			cat = EventCategory{
				Name:     category,
				Events:   0,
				CheckIns: 0,
				Accepted: 0,
			}
		}

		cat.Events++
		cat.Accepted += event.Accepted
		cat.CheckIns += event.CheckIns
		cat.CheckInRate = CalcCheckInRate(cat.Accepted, cat.CheckIns)
		cat.TotalCheckInRate = CalcCheckInRate(totalCheckIns, cat.CheckIns)
		eventCategories[category] = cat
	}

	categories := slices.Collect(maps.Values(eventCategories))
	slices.SortFunc(categories, func(a, b EventCategory) int {
		switch sort {
		case "check-ins-asc":
			if a.CheckIns == b.CheckIns {
				return a.Accepted - b.Accepted
			}
			return a.CheckIns - b.CheckIns
		case "name":
			return strings.Compare(a.Name, b.Name)
		case "name-desc":
			return strings.Compare(b.Name, a.Name)
		case "events":
			if a.Events == b.Events {
				return b.CheckIns - a.CheckIns
			}
			return b.Events - a.Events
		case "events-asc":
			if a.Events == b.Events {
				return a.CheckIns - b.CheckIns
			}
			return a.Events - b.Events
		default: // check-ins
			if a.CheckIns == b.CheckIns {
				return b.Accepted - a.Accepted
			}
			return b.CheckIns - a.CheckIns
		}
	})
	categories = append(categories, EventCategory{
		Name:             "Total",
		Events:           len(events),
		Accepted:         totalAccepted,
		CheckIns:         totalCheckIns,
		CheckInRate:      CalcCheckInRate(totalAccepted, totalCheckIns),
		TotalCheckInRate: 100,
	})

	return &EventCategories{
		Open:       !categoriesClosed,
		Categories: categories,
	}, nil
}

func (h *handler) calculateDigitalCodes(ctx context.Context, clubID string, digitalCodesClosed bool) (*DigitalCodes, error) {
	now := time.Now().UTC()
	startDate := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).AddDate(0, 1, 0)
	endDate := time.Date(2025, 10, 1, 0, 0, 0, 0, now.Location())

	var digitalCodeMonths []DigitalCodeMonth
	var digitalCodeNotes []DigitalCodeNote
	for date := startDate; !date.Before(endDate); date = date.AddDate(0, -1, 0) {
		months := 3
		if date.After(oneMonthAverage) {
			months = 1
		}
		from := date.AddDate(0, -months, 0)
		to := date.Add(-time.Second)
		excludePatterns := eventcategory.DigitalCodeExcludePatterns()
		if !date.Before(friendshipFridayCountsFrom) {
			excludePatterns = nil
		}
		total, err := h.DB.GetClubTotalCheckInsAcceptedExcludingLiveEventPatterns(ctx, dbsqlc.GetClubTotalCheckInsAcceptedExcludingLiveEventPatternsParams{
			ClubID:                   clubID,
			From:                     from,
			To:                       to,
			CaOnly:                   true,
			ExcludeLiveEventPatterns: excludePatterns,
		})
		if err != nil {
			return nil, fmt.Errorf("failed to fetch total check-ins and accepted members for digital codes: %w", err)
		}
		checkIns := total.CheckIns

		predictedCheckIns, _, daysRemaining := CalcCAProjectedCheckIns(from, to, checkIns)
		codes := digitalCodeCount(date, checkIns/months)
		showPredicted := daysRemaining > 0
		var predictedCodes int
		if showPredicted {
			predictedCodes = digitalCodeCount(date, predictedCheckIns/months)
		}

		var noteMark int
		if change := digitalCodeChange(date); change != "" {
			noteMark = len(digitalCodeNotes) + 1
			digitalCodeNotes = append(digitalCodeNotes, DigitalCodeNote{
				Mark: noteMark,
				Text: change,
			})
		}

		digitalCodeMonths = append(digitalCodeMonths, DigitalCodeMonth{
			Date:              date,
			CheckIns:          checkIns,
			PredictedCheckIns: predictedCheckIns,
			Codes:             codes,
			PredictedCodes:    predictedCodes,
			ShowPredicted:     showPredicted,
			NoteMark:          noteMark,
		})
	}

	return &DigitalCodes{
		Open:   !digitalCodesClosed,
		Months: digitalCodeMonths,
		Notes:  digitalCodeNotes,
	}, nil
}

// digitalCodeCount is how many codes arrive in the month of date for the check-ins of a month.
func digitalCodeCount(date time.Time, checkIns int) int {
	if sameYearMonth(date, digitalCodeRateExceptionMonth) {
		return min(int(float64(checkIns)*digitalCodeSpecialRate), digitalCodeSpecialLimit)
	}
	return min(int(float64(checkIns)*digitalCodeRate), digitalCodeLimit)
}

func digitalCodeChange(date time.Time) string {
	switch {
	case sameYearMonth(date, friendshipFridayCountsFrom):
		return "Friendship Friday check-ins start counting"
	case sameYearMonth(date, digitalCodeRateExceptionMonth):
		return "Rate temporarily ~35% instead of ~25%, and at most 300 codes instead of 250"
	case sameYearMonth(date, oneMonthAverage.AddDate(0, 1, 0)):
		return "Lookback changed from 3-month average to 1 month"
	default:
		return ""
	}
}

func sameYearMonth(a, b time.Time) bool {
	return a.Year() == b.Year() && a.Month() == b.Month()
}

func (h *handler) calculateLeagueGoals(ctx context.Context, clubID string, from time.Time, to time.Time, eventCreator string, eventCategory string, leagueGoalQuarter string, leagueGoalsClosed bool) (*LeagueGoals, error) {
	caTotal, err := h.DB.GetClubTotalCheckInsAccepted(ctx, dbsqlc.GetClubTotalCheckInsAcceptedParams{
		ClubID:       clubID,
		From:         from,
		To:           to,
		CaOnly:       true,
		EventCreator: eventCreator,
		Category:     eventCategory,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to fetch total check-ins and accepted members: %w", err)
	}
	totalCACheckIns := caTotal.CheckIns

	biggestEvent, err := h.DB.GetBiggestCheckInEvent(ctx, dbsqlc.GetBiggestCheckInEventParams{
		ClubID: clubID,
		From:   from,
		To:     to,
		CaOnly: true,
	})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("failed to fetch biggest check-in event: %w", err)
	}
	var trackerBiggestEvent *TopEvent
	if err == nil {
		trackerBiggestEvent = &TopEvent{
			Event: Event{
				ID:            biggestEvent.EventSummary.ID,
				Name:          biggestEvent.EventSummary.Name,
				CoverPhotoURL: server.ImageURL(biggestEvent.EventSummary.CoverPhotoURL, 60),
			},
			Accepted:    biggestEvent.Accepted,
			CheckIns:    biggestEvent.CheckIns,
			CheckInRate: CalcCheckInRate(biggestEvent.Accepted, biggestEvent.CheckIns),
		}
	}

	totalCAProjectedCheckIns, quarterDays, quarterDaysRemaining := CalcCAProjectedCheckIns(from, to, totalCACheckIns)

	leagueGoals := []LeagueGoal{
		{
			Name:       "Origin League",
			Goal:       OriginLeagueGoal,
			Progress:   CalcCheckInProgress(OriginLeagueGoal, totalCACheckIns),
			Projection: OriginLeagueGoal <= totalCAProjectedCheckIns,
		},
		{
			Name:       "Great League",
			Goal:       GreatLeagueGoal,
			Progress:   CalcCheckInProgress(GreatLeagueGoal, totalCACheckIns),
			Projection: GreatLeagueGoal <= totalCAProjectedCheckIns,
		},
		{
			Name:       "Ultra League",
			Goal:       UltraLeagueGoal,
			Progress:   CalcCheckInProgress(UltraLeagueGoal, totalCACheckIns),
			Projection: UltraLeagueGoal <= totalCAProjectedCheckIns,
		},
		{
			Name:       "Master League",
			Goal:       MasterLeagueGoal,
			Progress:   CalcCheckInProgress(MasterLeagueGoal, totalCACheckIns),
			Projection: MasterLeagueGoal <= totalCAProjectedCheckIns,
		},
		{
			Name:       "Legendary League",
			Goal:       LegendaryLeagueGoal,
			Progress:   CalcCheckInProgress(LegendaryLeagueGoal, totalCACheckIns),
			Projection: LegendaryLeagueGoal <= totalCAProjectedCheckIns,
		},
	}

	return &LeagueGoals{
		Open:               !leagueGoalsClosed,
		Goals:              leagueGoals,
		Quarter:            leagueGoalQuarter,
		TotalCheckIns:      totalCACheckIns,
		ProjectedCheckIns:  totalCAProjectedCheckIns,
		Days:               quarterDays,
		DaysElapsed:        quarterDays - quarterDaysRemaining,
		DaysRemaining:      quarterDaysRemaining,
		DaysElapsedPercent: CalcQuarterProgress(quarterDays, quarterDaysRemaining),
		BiggestEvent:       trackerBiggestEvent,
	}, nil
}

type statsMonth struct {
	Month    string `json:"month"` // YYYY-MM
	Events   int    `json:"events"`
	Accepted int    `json:"accepted"`
	CheckIns int    `json:"checkIns"`
}

type clubStats struct {
	Categories []EventCategory `json:"categories"`
	Total      EventCategory   `json:"total"`
	Months     []statsMonth    `json:"months"`
	// EventTimes are the events that are over, to see when the most people come.
	EventTimes []statsEventTime `json:"eventTimes"`
}

type statsEventTime struct {
	Time     time.Time `json:"time"`
	CheckIns int       `json:"checkIns"`
}

// getClubStats has the event categories and the check-ins per month of a club, for the events of the filter.
func (h *handler) getClubStats(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
		return
	}
	club, ok := h.clubFromPath(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	clubID := club.Club.ID
	filter := parseEventsFilter(r.URL.Query())

	categories, err := h.calculateEventCategories(ctx, clubID, filter.From, filter.To, filter.OnlyCA, filter.Creator, filter.Category, "check-ins", false)
	if err != nil {
		writeServerError(w, r, "Failed to load the event categories", err)
		return
	}
	// The last row is the total, which the website shows apart.
	rows := categories.Categories
	total := rows[len(rows)-1]
	rows = rows[:len(rows)-1]

	events, err := h.DB.GetTopEventsByClub(ctx, dbsqlc.GetTopEventsByClubParams{
		ClubID:       clubID,
		From:         filter.From,
		To:           filter.To,
		CaOnly:       filter.OnlyCA,
		EventCreator: filter.Creator,
		Category:     filter.Category,
		Sort:         "time-asc",
		RowLimit:     -1,
	})
	if err != nil {
		writeServerError(w, r, "Failed to load the events", err)
		return
	}
	now := time.Now().UTC()
	months := make([]statsMonth, 0)
	eventTimes := make([]statsEventTime, 0, len(events))
	for _, event := range events {
		month := event.EventSummary.Time.UTC().Format("2006-01")
		if len(months) == 0 || months[len(months)-1].Month != month {
			months = append(months, statsMonth{Month: month})
		}
		last := &months[len(months)-1]
		last.Events++
		last.Accepted += event.Accepted
		last.CheckIns += event.CheckIns
		if event.EventSummary.EndTime.Before(now) {
			eventTimes = append(eventTimes, statsEventTime{Time: event.EventSummary.Time, CheckIns: event.CheckIns})
		}
	}

	writeJSON(w, http.StatusOK, clubStats{
		Categories: rows,
		Total:      total,
		Months:     months,
		EventTimes: eventTimes,
	})
}

type memberMonth struct {
	Month     string `json:"month"` // YYYY-MM
	New       int    `json:"new"`
	Returning int    `json:"returning"`
}

type memberFrequency struct {
	Label   string `json:"label"`
	Members int    `json:"members"`
}

type clubMemberStats struct {
	Months    []memberMonth     `json:"months"`
	Frequency []memberFrequency `json:"frequency"`
}

// getClubMemberStats has the new and returning members per month and how often members come, for the events of the
// filter. Only check-ins count.
func (h *handler) getClubMemberStats(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
		return
	}
	club, ok := h.clubFromPath(w, r)
	if !ok {
		return
	}
	filter := parseEventsFilter(r.URL.Query())

	rows, err := h.DB.GetClubMemberMonths(r.Context(), dbsqlc.GetClubMemberMonthsParams{
		ClubID:       club.Club.ID,
		From:         filter.From,
		To:           filter.To,
		CaOnly:       filter.OnlyCA,
		EventCreator: filter.Creator,
		Category:     filter.Category,
	})
	if err != nil {
		writeServerError(w, r, "Failed to load the members per month", err)
		return
	}
	frequency, err := h.DB.GetClubMemberFrequency(r.Context(), dbsqlc.GetClubMemberFrequencyParams{
		ClubID:       club.Club.ID,
		From:         filter.From,
		To:           filter.To,
		CaOnly:       filter.OnlyCA,
		EventCreator: filter.Creator,
		Category:     filter.Category,
	})
	if err != nil {
		writeServerError(w, r, "Failed to load how often members come", err)
		return
	}

	months := make([]memberMonth, len(rows))
	for i, row := range rows {
		months[i] = memberMonth{Month: row.Month, New: row.NewMembers, Returning: row.Members - row.NewMembers}
	}
	writeJSON(w, http.StatusOK, clubMemberStats{
		Months: months,
		Frequency: []memberFrequency{
			{Label: "Once", Members: frequency.Once},
			{Label: "2–5 times", Members: frequency.UpTo5},
			{Label: "6–10 times", Members: frequency.UpTo10},
			{Label: "11–25 times", Members: frequency.UpTo25},
			{Label: "More than 25 times", Members: frequency.More},
		},
	})
}

type clubMemberCount struct {
	Day     string `json:"day"`
	Members int    `json:"members"`
}

// getClubMemberCounts has how many members the club had on each day it was fetched, oldest first.
func (h *handler) getClubMemberCounts(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
		return
	}
	club, ok := h.clubFromPath(w, r)
	if !ok {
		return
	}

	rows, err := h.DB.GetClubMemberCounts(r.Context(), club.Club.ID)
	if err != nil {
		writeServerError(w, r, "Failed to load the member counts", err)
		return
	}
	counts := make([]clubMemberCount, len(rows))
	for i, row := range rows {
		counts[i] = clubMemberCount{Day: row.Day, Members: row.Members}
	}
	writeJSON(w, http.StatusOK, counts)
}

type digitalCodeMonth struct {
	Date              time.Time `json:"date"`
	CheckIns          int       `json:"checkIns"`
	PredictedCheckIns *int      `json:"predictedCheckIns"`
	Codes             int       `json:"codes"`
	PredictedCodes    *int      `json:"predictedCodes"`
	NoteMark          int       `json:"noteMark"`
}

type digitalCodeNote struct {
	Mark int    `json:"mark"`
	Text string `json:"text"`
}

type digitalCodes struct {
	Months []digitalCodeMonth `json:"months"`
	Notes  []digitalCodeNote  `json:"notes"`
}

// getClubDigitalCodes has the digital codes per month with predictions. They don't depend on the events filter.
func (h *handler) getClubDigitalCodes(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
		return
	}
	club, ok := h.clubFromPath(w, r)
	if !ok {
		return
	}

	codes, err := h.calculateDigitalCodes(r.Context(), club.Club.ID, false)
	if err != nil {
		writeServerError(w, r, "Failed to load the digital codes", err)
		return
	}

	result := digitalCodes{
		Months: make([]digitalCodeMonth, len(codes.Months)),
		Notes:  make([]digitalCodeNote, len(codes.Notes)),
	}
	for i, month := range codes.Months {
		m := digitalCodeMonth{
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
		result.Notes[i] = digitalCodeNote{Mark: note.Mark, Text: note.Text}
	}
	writeJSON(w, http.StatusOK, result)
}

type leagueGoal struct {
	Name       string  `json:"name"`
	Goal       int     `json:"goal"`
	Progress   float64 `json:"progress"`
	Projection bool    `json:"projection"`
}

type biggestEvent struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	CoverPhotoURL string  `json:"coverPhotoUrl"`
	Accepted      int     `json:"accepted"`
	CheckIns      int     `json:"checkIns"`
	CheckInRate   float64 `json:"checkInRate"`
}

type leagueGoals struct {
	Quarter            string        `json:"quarter"`
	Goals              []leagueGoal  `json:"goals"`
	TotalCheckIns      int           `json:"totalCheckIns"`
	ProjectedCheckIns  int           `json:"projectedCheckIns"`
	Days               int           `json:"days"`
	DaysElapsed        int           `json:"daysElapsed"`
	DaysRemaining      int           `json:"daysRemaining"`
	DaysElapsedPercent float64       `json:"daysElapsedPercent"`
	BiggestEvent       *biggestEvent `json:"biggestEvent"`
	// MinBiggestEventCheckIns is what the biggest event needs for Great League and above.
	MinBiggestEventCheckIns int `json:"minBiggestEventCheckIns"`
}

// getClubLeagueGoals has the old league goals of a quarter. Like before, they only count CA events, and follow the
// creator and category of the filter.
func (h *handler) getClubLeagueGoals(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
		return
	}
	club, ok := h.clubFromPath(w, r)
	if !ok {
		return
	}
	query := r.URL.Query()
	filter := parseEventsFilter(query)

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

	result := leagueGoals{
		Quarter:                 quarter,
		Goals:                   make([]leagueGoal, len(goals.Goals)),
		TotalCheckIns:           goals.TotalCheckIns,
		ProjectedCheckIns:       goals.ProjectedCheckIns,
		Days:                    goals.Days,
		DaysElapsed:             goals.DaysElapsed,
		DaysRemaining:           goals.DaysRemaining,
		DaysElapsedPercent:      goals.DaysElapsedPercent,
		MinBiggestEventCheckIns: 20,
	}
	for i, goal := range goals.Goals {
		result.Goals[i] = leagueGoal{Name: goal.Name, Goal: goal.Goal, Progress: goal.Progress, Projection: goal.Projection}
	}
	if event := goals.BiggestEvent; event != nil {
		result.BiggestEvent = &biggestEvent{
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
