package webapi

import (
	"fmt"
	"net/http"
	"sort"

	"github.com/topi314/campfire-tools/server/database/dbsqlc"
)

// buildEventStats fills the combined, per-club and "who checked in where"
// sections of vars from the aggregated (club, live event, member) RSVP rows.
func buildEventStats(vars *EventStats, event ConfiguredEvent, selectedClubs []ClubOption, rsvps []dbsqlc.GetLiveEventRSVPsRow) {
	// Member view models are built once and shared across all sections. The
	// combined/where sections use a club-agnostic member URL.
	memberModels := make(map[string]Member)
	for _, rsvp := range rsvps {
		if _, ok := memberModels[rsvp.Member.ID]; !ok {
			memberModels[rsvp.Member.ID] = NewMember(rsvp.Member, "", 32)
		}
	}

	vars.EventName = event.Name
	vars.MultiClub = len(selectedClubs) > 1
	vars.Combined = buildClubStats("combined", "Combined", event, rsvps, memberModels)

	if vars.MultiClub {
		for i, club := range selectedClubs {
			var clubRows []dbsqlc.GetLiveEventRSVPsRow
			for _, rsvp := range rsvps {
				if rsvp.ClubID == club.ID {
					clubRows = append(clubRows, rsvp)
				}
			}
			stats := buildClubStats(fmt.Sprintf("club-%d", i+1), club.Name, event, clubRows, memberModels)
			stats.ClubID = club.ID
			vars.PerClub = append(vars.PerClub, stats)
		}

		vars.Where = buildWhereRows(selectedClubs, rsvps, memberModels)
	}

	vars.HasResults = true
}

// buildClubStats computes the per-day, overall and attended-all metrics for a
// single scope (a club subset or the whole combined set). anchorPrefix keeps
// the collapsible list anchor IDs unique across scopes.
func buildClubStats(anchorPrefix string, name string, event ConfiguredEvent, rsvps []dbsqlc.GetLiveEventRSVPsRow, memberModels map[string]Member) EventStatsClub {
	// byLiveEvent: live event ID -> member ID -> best status rank.
	byLiveEvent := make(map[string]map[string]int)
	for _, rsvp := range rsvps {
		set, ok := byLiveEvent[rsvp.LiveEventID]
		if !ok {
			set = make(map[string]int)
			byLiveEvent[rsvp.LiveEventID] = set
		}
		if rsvp.StatusRank > set[rsvp.Member.ID] {
			set[rsvp.Member.ID] = rsvp.StatusRank
		}
	}

	stats := EventStatsClub{Name: name}

	overallCheckIn := make(map[string]bool)
	overallAccepted := make(map[string]bool)
	checkedInDays := make(map[string]int)
	daysWithID := 0

	for i, day := range event.Days {
		if day.LiveEventID == "" {
			continue
		}
		daysWithID++

		var checkInIDs, acceptedIDs []string
		for memberID, rank := range byLiveEvent[day.LiveEventID] {
			if rank >= 1 {
				acceptedIDs = append(acceptedIDs, memberID)
				overallAccepted[memberID] = true
			}
			if rank >= 2 {
				checkInIDs = append(checkInIDs, memberID)
				overallCheckIn[memberID] = true
				checkedInDays[memberID]++
			}
		}

		stats.Days = append(stats.Days, DayStat{
			Label:    day.Label,
			CheckIns: metricGroup(fmt.Sprintf("%s-day-%d-checkins", anchorPrefix, i+1), day.Label+" - Check-Ins", checkInIDs, memberModels),
			Accepted: metricGroup(fmt.Sprintf("%s-day-%d-accepted", anchorPrefix, i+1), day.Label+" - Accepted", acceptedIDs, memberModels),
		})
	}

	stats.Overall = DayStat{
		Label:    "Overall (unique)",
		CheckIns: metricGroup(anchorPrefix+"-overall-checkins", "Overall Unique Check-Ins", keys(overallCheckIn), memberModels),
		Accepted: metricGroup(anchorPrefix+"-overall-accepted", "Overall Unique Accepted", keys(overallAccepted), memberModels),
	}

	var attendedAllIDs []string
	if daysWithID > 0 {
		for memberID, days := range checkedInDays {
			if days == daysWithID {
				attendedAllIDs = append(attendedAllIDs, memberID)
			}
		}
	}
	stats.AttendedAll = metricGroup(anchorPrefix+"-attended-all", "Checked In On All Days", attendedAllIDs, memberModels)

	return stats
}

// buildWhereRows produces one row per member that checked in at any of the
// selected clubs, marking which clubs they checked in at (any day).
func buildWhereRows(selectedClubs []ClubOption, rsvps []dbsqlc.GetLiveEventRSVPsRow, memberModels map[string]Member) []WhereRow {
	clubIndex := make(map[string]int, len(selectedClubs))
	for i, club := range selectedClubs {
		clubIndex[club.ID] = i
	}

	checkedIn := make(map[string][]bool)
	for _, rsvp := range rsvps {
		if rsvp.StatusRank < 2 {
			continue
		}
		idx, ok := clubIndex[rsvp.ClubID]
		if !ok {
			continue
		}
		row, ok := checkedIn[rsvp.Member.ID]
		if !ok {
			row = make([]bool, len(selectedClubs))
			checkedIn[rsvp.Member.ID] = row
		}
		row[idx] = true
	}

	rows := make([]WhereRow, 0, len(checkedIn))
	for memberID, marks := range checkedIn {
		count := 0
		for _, m := range marks {
			if m {
				count++
			}
		}
		rows = append(rows, WhereRow{
			Member:    memberModels[memberID],
			CheckedIn: marks,
			ClubCount: count,
			MultiClub: count > 1,
		})
	}

	sort.Slice(rows, func(i, j int) bool {
		if rows[i].ClubCount != rows[j].ClubCount {
			return rows[i].ClubCount > rows[j].ClubCount
		}
		if rows[i].Member.DisplayName != rows[j].Member.DisplayName {
			return rows[i].Member.DisplayName < rows[j].Member.DisplayName
		}
		return rows[i].Member.ID < rows[j].Member.ID
	})

	return rows
}

func metricGroup(anchorID, title string, memberIDs []string, memberModels map[string]Member) MetricGroup {
	members := make([]Member, 0, len(memberIDs))
	for _, id := range memberIDs {
		members = append(members, memberModels[id])
	}
	sort.Slice(members, func(i, j int) bool {
		if members[i].DisplayName != members[j].DisplayName {
			return members[i].DisplayName < members[j].DisplayName
		}
		return members[i].ID < members[j].ID
	})

	return MetricGroup{
		AnchorID: anchorID,
		Title:    title,
		Count:    len(members),
		Members:  members,
	}
}

func keys(m map[string]bool) []string {
	s := make([]string, 0, len(m))
	for k := range m {
		s = append(s, k)
	}
	return s
}

// EventStats is the view model for the /tracker/event-stats page.
type EventStats struct {
	User             DiscordUser      `json:"user"`
	Clubs            []ClubOption     `json:"clubs"`
	SelectedClubIDs  []string         `json:"selectedClubIds"`
	Events           []EventOption    `json:"events"`
	SelectedEventKey string           `json:"selectedEventKey"`
	EventName        string           `json:"eventName"`
	HasResults       bool             `json:"hasResults"`
	MultiClub        bool             `json:"multiClub"`
	ClubNames        []string         `json:"clubNames"`
	Combined         EventStatsClub   `json:"combined"`
	PerClub          []EventStatsClub `json:"perClub"`
	Where            []WhereRow       `json:"where"`
	Errors           []string         `json:"errors"`
}

// ClubOption is one selectable club in the club checkbox list.
type ClubOption struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Selected bool   `json:"selected"`
}

// EventOption is one selectable event in the event dropdown.
type EventOption struct {
	Key      string `json:"key"`
	Name     string `json:"name"`
	Selected bool   `json:"selected"`
}

// EventStatsClub holds the full per-day / overall / attended-all breakdown for one
// scope (either a single club or the combined union across clubs).
type EventStatsClub struct {
	ClubID      string      `json:"clubId"`
	Name        string      `json:"name"`
	Days        []DayStat   `json:"days"`
	Overall     DayStat     `json:"overall"`
	AttendedAll MetricGroup `json:"attendedAll"`
}

// DayStat holds the check-in and accepted breakdown for a single day (one
// Campfire live event) of the selected event.
type DayStat struct {
	Label    string      `json:"label"`
	CheckIns MetricGroup `json:"checkIns"`
	Accepted MetricGroup `json:"accepted"`
}

// MetricGroup is a single stat: a count plus the members behind it and an
// anchor ID linking to the rendered member list.
type MetricGroup struct {
	AnchorID string   `json:"anchorId"`
	Title    string   `json:"title"`
	Count    int      `json:"count"`
	Members  []Member `json:"members"`
}

// WhereRow is one member's cross-club check-in row for the "who checked in
// where" matrix. CheckedIn is aligned with EventStats.ClubNames order.
type WhereRow struct {
	Member    Member `json:"member"`
	CheckedIn []bool `json:"checkedIn"`
	ClubCount int    `json:"clubCount"`
	MultiClub bool   `json:"multiClub"`
}

type eventStatsEvent struct {
	Key  string   `json:"key"`
	Name string   `json:"name"`
	Days []string `json:"days"`
}

type eventStatsResult struct {
	EventName string           `json:"eventName"`
	MultiClub bool             `json:"multiClub"`
	ClubNames []string         `json:"clubNames"`
	Combined  EventStatsClub   `json:"combined"`
	PerClub   []EventStatsClub `json:"perClub"`
	Where     []WhereRow       `json:"where"`
}

type eventStatsResponse struct {
	Events []eventStatsEvent `json:"events"`
	Clubs  []clubSummary     `json:"clubs"`
	Result *eventStatsResult `json:"result"`
	Errors []string          `json:"errors"`
}

// getEventStats compares the check-ins of clubs at a big multi-day event (see event_stats_config.go). The query has
// the event key (event) and the club IDs (club, repeated).
func (h *handler) getEventStats(w http.ResponseWriter, r *http.Request) {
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

	result := eventStatsResponse{
		Events: make([]eventStatsEvent, len(ConfiguredEvents)),
		Clubs:  make([]clubSummary, len(clubRefs)),
		Errors: []string{},
	}
	for i, event := range ConfiguredEvents {
		days := make([]string, len(event.Days))
		for j, day := range event.Days {
			days[j] = day.Label
		}
		result.Events[i] = eventStatsEvent{Key: event.Key, Name: event.Name, Days: days}
	}
	for i, club := range clubRefs {
		result.Clubs[i] = clubSummary{ID: club.ID, Name: club.Name}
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
	vars := EventStats{SelectedEventKey: eventKey}
	var selectedClubs []ClubOption
	for _, club := range clubRefs {
		if seen[club.ID] {
			selectedClubs = append(selectedClubs, ClubOption{ID: club.ID, Name: club.Name, Selected: true})
			vars.ClubNames = append(vars.ClubNames, club.Name)
		}
	}
	if len(selectedClubs) == 0 {
		writeJSON(w, http.StatusOK, result)
		return
	}

	rsvps, err := h.DB.GetLiveEventRSVPs(ctx, dbsqlc.GetLiveEventRSVPsParams{ClubIds: clubIDs, LiveEventIds: liveEventIDs})
	if err != nil {
		writeServerError(w, r, "Failed to load the event stats", err)
		return
	}
	buildEventStats(&vars, event, selectedClubs, rsvps)

	result.Result = &eventStatsResult{
		EventName: vars.EventName,
		MultiClub: vars.MultiClub,
		ClubNames: vars.ClubNames,
		Combined:  vars.Combined,
		PerClub:   vars.PerClub,
		Where:     vars.Where,
	}
	writeJSON(w, http.StatusOK, result)
}
