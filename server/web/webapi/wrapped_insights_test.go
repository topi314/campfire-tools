package webapi

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/topi314/campfire-tools/server/database/dbsqlc"
)

func TestWrappedInsights(t *testing.T) {
	from := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	day := func(n int) time.Time { return from.AddDate(0, 0, n).Add(18 * time.Hour) }

	// who is at each meet, by the first letter of their name. Two meets are on day 3.
	meets := []struct {
		id, category, address, host, who string
		day                              int
		other                            bool
	}{
		{"old1", "Raid Hour", "Park", "h", "abd", -400, false},
		{"old2", "Raid Hour", "Park", "h", "ab", -10, false},
		{"m1", "Raid Hour", "Park, Offenbach", "h", "abc", 1, false},
		{"m2", "Raid Hour", "park, Offenbach", "h", "abc", 2, false},
		{"m3", "Community Day", "Market", "h", "ab", 3, false},
		{"m4", "Community Day", "Market", "i", "c", 3, false},
		{"m5", "Raid Hour", "Park", "h", "ad", 4, false},
		{"m6", "Raid Hour", "", "x", "b", 5, true},
	}
	var events []dbsqlc.GetClubWrappedEventsRow
	var checkIns []dbsqlc.GetClubWrappedCheckInsRow
	counts := map[string]int{}
	for _, m := range meets {
		for _, id := range strings.Split(m.who, "") {
			checkIns = append(checkIns, dbsqlc.GetClubWrappedCheckInsRow{MemberID: id, EventID: m.id, Time: day(m.day), CreatedByCommunityAmbassador: !m.other})
			if m.day >= 0 && !m.other {
				counts[id]++
			}
		}
		if m.day >= 0 && !m.other {
			events = append(events, dbsqlc.GetClubWrappedEventsRow{
				ID: m.id, Name: m.id, Category: m.category, Address: m.address, CreatorID: m.host, CreatorUsername: m.host,
				Time: day(m.day), EndTime: day(m.day).Add(2 * time.Hour), CheckIns: len(m.who), CreatedByCommunityAmbassador: true,
			})
		}
	}
	var members []dbsqlc.GetClubWrappedMembersRow
	for _, id := range []string{"a", "b", "c", "d"} {
		members = append(members, dbsqlc.GetClubWrappedMembersRow{ID: id, Username: id, CheckIns: counts[id], PastRsvps: counts[id] + 1, NoShows: 1})
	}

	got := wrappedInsights(from, true, events, members, nil, checkIns, []string{"i"})

	// a was there on all four days. c was at the second meet of day 3, which counts as well.
	if s := got.Streaks; len(s) != 3 || s[0].DisplayName != "a" || s[0].Count != 4 || s[1].Count != 3 || s[2].DisplayName != "c" || s[2].Count != 3 {
		t.Errorf("streaks = %+v, want a 4, b 3, c 3", s)
	}
	if got.Loyalty[0].Trainers != 1 || got.Loyalty[1].Trainers != 3 || got.Loyalty[1].Max != 4 || got.Loyalty[4].Max != 0 {
		t.Errorf("loyalty = %+v, want d once and the others 2 to 4 times", got.Loyalty)
	}
	if len(got.Comebacks) != 1 || got.ComebackCount != 1 || got.Comebacks[0].DisplayName != "d" || got.Comebacks[0].Count != 404 {
		t.Errorf("comebacks = %+v, want d after 404 days", got.Comebacks)
	}
	if len(got.DreamTeams) != 1 || got.DreamTeams[0].First.DisplayName != "a" || got.DreamTeams[0].Second.DisplayName != "b" || got.DreamTeams[0].Meets != 3 {
		t.Errorf("dream teams = %+v, want a and b with 3 meets", got.DreamTeams)
	}
	if len(got.Specialists) != 1 || got.Specialists[0].Category != "Raid Hour" || got.Specialists[0].DisplayName != "a" || got.Specialists[0].CheckIns != 3 {
		t.Errorf("specialists = %+v, want a for raid hours", got.Specialists)
	}
	if len(got.Hosts) != 1 || got.Hosts[0].DisplayName != "h" || got.Hosts[0].Meets != 4 {
		t.Errorf("hosts = %+v, want only h, because i is excluded and x is no ambassador", got.Hosts)
	}
	if len(got.Spots) != 2 || got.Spots[0].Name != "Park" || got.Spots[0].Meets != 3 {
		t.Errorf("spots = %+v, want Park with 3 meets first", got.Spots)
	}
	if got.PersonHours != 22 {
		t.Errorf("person hours = %d, want 22", got.PersonHours)
	}
	if got.ShowUpRate == nil || *got.ShowUpRate != 73 || got.PrevShowUpRate != nil {
		t.Errorf("show-up rate = %v, want 73", got.ShowUpRate)
	}
	if len(got.Times) != 5 || len(got.Milestones) != 0 || got.ClubMilestone != nil {
		t.Errorf("times = %+v, milestones = %+v", got.Times, got.Milestones)
	}
}

func TestWrappedReachedMilestones(t *testing.T) {
	from := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	var checkIns []dbsqlc.GetClubWrappedCheckInsRow
	for i := range 120 {
		// b reached 50 last year already.
		id, when := "a", from.AddDate(0, 0, i)
		if i < 55 {
			id, when = "b", from.AddDate(0, 0, i-60)
		}
		checkIns = append(checkIns, dbsqlc.GetClubWrappedCheckInsRow{MemberID: id, EventID: "e", Time: when})
	}
	people := map[string]WrappedPerson{"a": {DisplayName: "a"}, "b": {DisplayName: "b"}}
	got, club := wrappedReachedMilestones(from, people, map[string]dbsqlc.GetClubWrappedEventsRow{"e": {Name: "Meet"}}, checkIns)
	if len(got) != 1 || got[0].DisplayName != "a" || got[0].CheckIns != 50 || got[0].Event != "Meet" {
		t.Errorf("milestones = %+v, want a with 50", got)
	}
	if club == nil || club.CheckIns != 100 {
		t.Errorf("club milestone = %+v, want 100", club)
	}
}

func TestWrappedInsightsWithoutData(t *testing.T) {
	got := wrappedInsights(time.Now(), false, nil, nil, nil, nil, nil)
	if got.Streaks == nil || got.Comebacks == nil || got.DreamTeams == nil || got.Specialists == nil || got.Milestones == nil || got.Hosts == nil || got.Spots == nil || got.Times == nil {
		t.Errorf("lists must not be null in JSON: %+v", got)
	}
	if slices.ContainsFunc(got.Loyalty, func(l WrappedLoyalty) bool { return l.Trainers > 0 }) {
		t.Errorf("loyalty = %+v, want nobody", got.Loyalty)
	}
}
