package webapi

import (
	"fmt"
	"sort"

	"github.com/topi314/campfire-tools/server/database"
)

// buildEventStats fills the combined, per-club and "who checked in where"
// sections of vars from the aggregated (club, live event, member) RSVP rows.
func buildEventStats(vars *EventStatsVars, event ConfiguredEvent, selectedClubs []ClubOption, rsvps []database.LiveEventMemberRSVP) {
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
			var clubRows []database.LiveEventMemberRSVP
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
func buildClubStats(anchorPrefix string, name string, event ConfiguredEvent, rsvps []database.LiveEventMemberRSVP, memberModels map[string]Member) ClubStats {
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

	stats := ClubStats{Name: name}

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
func buildWhereRows(selectedClubs []ClubOption, rsvps []database.LiveEventMemberRSVP, memberModels map[string]Member) []WhereRow {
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
