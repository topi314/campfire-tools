package webapi

import (
	"cmp"
	"slices"
	"strings"
	"time"

	"github.com/topi314/campfire-tools/internal/eventcategory"
	"github.com/topi314/campfire-tools/server/database/dbsqlc"
)

const (
	wrappedTopInsights = 5
	// wrappedMinStreak is the shortest streak worth to show, wrappedMinTogether the same for pairs and specialists.
	wrappedMinStreak   = 3
	wrappedMinTogether = 3
	// wrappedComebackBreak is how long somebody has to be away for a comeback.
	wrappedComebackBreak = 180 * 24 * time.Hour
	// wrappedMaxPairs is how many of the most active trainers are compared with each other.
	wrappedMaxPairs = 200
	// wrappedMaxMeet caps the length of a meet, because some are entered as several days.
	wrappedMaxMeet = 12 * time.Hour
)

// wrappedMilestones are the check-ins of a trainer worth to celebrate, wrappedClubMilestones those of a club.
var (
	wrappedMilestones     = []int{50, 100, 200, 300, 400, 500, 750, 1000, 1500, 2000}
	wrappedClubMilestones = []int{100, 250, 500, 1000, 2500, 5000, 7500, 10000, 15000, 20000, 25000, 50000, 75000, 100000}
	// wrappedLoyalty are the lowest check-ins of every group of trainers.
	wrappedLoyalty = []int{1, 2, 5, 10, 25}
)

// WrappedInsights are the numbers that need every single check-in.
type WrappedInsights struct {
	// Streaks are the most days with a meet in a row a trainer came to.
	Streaks []WrappedCount `json:"streaks"`
	// Loyalty is how many trainers came how often.
	Loyalty []WrappedLoyalty `json:"loyalty"`
	// Comebacks are trainers who came back after a long break. Their count is the days they were away.
	Comebacks     []WrappedCount      `json:"comebacks"`
	ComebackCount int                 `json:"comebackCount"`
	DreamTeams    []WrappedTeam       `json:"dreamTeams"`
	Specialists   []WrappedSpecialist `json:"specialists"`
	Milestones    []WrappedMilestone  `json:"milestones"`
	// ClubMilestone is the largest one the whole club reached, nil without one.
	ClubMilestone *WrappedMilestone `json:"clubMilestone"`
	Hosts         []WrappedHost     `json:"hosts"`
	Spots         []WrappedSpot     `json:"spots"`
	// Times has every meet with check-ins. The page turns them into weekdays and hours of its time zone.
	Times []WrappedTime `json:"times"`
	// ShowUpRate is the share of RSVPs that became a check-in, nil without RSVPs.
	ShowUpRate     *float64 `json:"showUpRate"`
	PrevShowUpRate *float64 `json:"prevShowUpRate"`
	// PersonHours is the time of everybody at every meet added up.
	PersonHours int `json:"personHours"`
}

type WrappedPerson struct {
	DisplayName string `json:"displayName"`
	AvatarURL   string `json:"avatarURL"`
}

type WrappedCount struct {
	WrappedPerson
	Count int `json:"count"`
}

// WrappedLoyalty is a group of trainers with at least Min check-ins. Max is 0 for the last one.
type WrappedLoyalty struct {
	Min      int `json:"min"`
	Max      int `json:"max"`
	Trainers int `json:"trainers"`
}

type WrappedTeam struct {
	First  WrappedPerson `json:"first"`
	Second WrappedPerson `json:"second"`
	Meets  int           `json:"meets"`
}

type WrappedSpecialist struct {
	WrappedPerson
	Category string `json:"category"`
	CheckIns int    `json:"checkIns"`
}

type WrappedMilestone struct {
	WrappedPerson
	CheckIns int       `json:"checkIns"`
	Event    string    `json:"event"`
	Time     time.Time `json:"time"`
}

type WrappedHost struct {
	WrappedPerson
	Meets    int `json:"meets"`
	CheckIns int `json:"checkIns"`
}

type WrappedSpot struct {
	Name     string `json:"name"`
	Meets    int    `json:"meets"`
	CheckIns int    `json:"checkIns"`
}

type WrappedTime struct {
	Time     time.Time `json:"time"`
	CheckIns int       `json:"checkIns"`
}

// wrappedInsights calculates everything that needs the single check-ins. checkIns are all of the club up to the end
// of the year, the oldest first. With onlyCA the ones at other events only count to see who was away.
func wrappedInsights(from time.Time, onlyCA bool, events []dbsqlc.GetClubWrappedEventsRow, members []dbsqlc.GetClubWrappedMembersRow, prevMembers []dbsqlc.GetClubWrappedMembersRow, checkIns []dbsqlc.GetClubWrappedCheckInsRow, excluded []string) WrappedInsights {
	people := make(map[string]WrappedPerson, len(members))
	for _, m := range members {
		people[m.ID] = newWrappedPerson(m.DisplayName, m.Username, m.AvatarURL)
	}
	byEvent := make(map[string]dbsqlc.GetClubWrappedEventsRow, len(events))
	for _, e := range events {
		byEvent[e.ID] = e
	}

	insights := WrappedInsights{
		Loyalty:        wrappedLoyaltyGroups(members),
		Hosts:          wrappedHosts(events, excluded),
		Spots:          wrappedSpots(events),
		Times:          []WrappedTime{},
		ShowUpRate:     wrappedShowUpRate(members),
		PrevShowUpRate: wrappedShowUpRate(prevMembers),
	}
	var together time.Duration
	for _, e := range events {
		if e.CheckIns == 0 {
			continue
		}
		insights.Times = append(insights.Times, WrappedTime{Time: e.Time, CheckIns: e.CheckIns})
		together += min(max(e.EndTime.Sub(e.Time), 0), wrappedMaxMeet) * time.Duration(e.CheckIns)
	}
	insights.PersonHours = int(together.Hours() + 0.5)
	insights.Comebacks, insights.ComebackCount = wrappedComebacks(from, people, checkIns)

	counted := checkIns
	if onlyCA {
		counted = slices.DeleteFunc(slices.Clone(checkIns), func(c dbsqlc.GetClubWrappedCheckInsRow) bool { return !c.CreatedByCommunityAmbassador })
	}
	insights.Milestones, insights.ClubMilestone = wrappedReachedMilestones(from, people, byEvent, counted)

	thisYear := slices.DeleteFunc(slices.Clone(counted), func(c dbsqlc.GetClubWrappedCheckInsRow) bool { return c.Time.Before(from) })
	insights.Streaks = wrappedStreaks(people, thisYear)
	insights.DreamTeams = wrappedDreamTeams(people, thisYear)
	insights.Specialists = wrappedSpecialists(people, byEvent, thisYear)
	return insights
}

func newWrappedPerson(displayName, username, avatarURL string) WrappedPerson {
	return WrappedPerson{
		DisplayName: GetDisplayName(displayName, username),
		AvatarURL:   wrappedAvatarURL(avatarURL),
	}
}

// topWrappedCounts returns the people with the highest numbers.
func topWrappedCounts(people map[string]WrappedPerson, counts map[string]int, least int) []WrappedCount {
	top := []WrappedCount{}
	for id, count := range counts {
		if person, ok := people[id]; ok && count >= least {
			top = append(top, WrappedCount{WrappedPerson: person, Count: count})
		}
	}
	slices.SortFunc(top, func(a, b WrappedCount) int {
		return cmp.Or(cmp.Compare(b.Count, a.Count), strings.Compare(a.DisplayName, b.DisplayName))
	})
	return top[:min(len(top), wrappedTopInsights)]
}

// wrappedStreaks counts days instead of meets, so nobody loses a streak because two meets took place at once.
func wrappedStreaks(people map[string]WrappedPerson, checkIns []dbsqlc.GetClubWrappedCheckInsRow) []WrappedCount {
	days := -1
	var day time.Time
	last := map[string]int{}
	current := map[string]int{}
	longest := map[string]int{}
	for _, c := range checkIns {
		if date := c.Time.Truncate(24 * time.Hour); days < 0 || !date.Equal(day) {
			days++
			day = date
		}
		before, came := last[c.MemberID]
		switch {
		case came && before == days:
			continue
		case came && before == days-1:
			current[c.MemberID]++
		default:
			current[c.MemberID] = 1
		}
		last[c.MemberID] = days
		longest[c.MemberID] = max(longest[c.MemberID], current[c.MemberID])
	}
	return topWrappedCounts(people, longest, wrappedMinStreak)
}

func wrappedLoyaltyGroups(members []dbsqlc.GetClubWrappedMembersRow) []WrappedLoyalty {
	groups := make([]WrappedLoyalty, len(wrappedLoyalty))
	for i, least := range wrappedLoyalty {
		groups[i].Min = least
		if i+1 < len(wrappedLoyalty) {
			groups[i].Max = wrappedLoyalty[i+1] - 1
		}
	}
	for _, m := range members {
		for i := len(groups) - 1; i >= 0; i-- {
			if m.CheckIns >= groups[i].Min {
				groups[i].Trainers++
				break
			}
		}
	}
	return groups
}

// wrappedComebacks returns the trainers with the longest breaks that ended this year, and how many there are in total.
func wrappedComebacks(from time.Time, people map[string]WrappedPerson, checkIns []dbsqlc.GetClubWrappedCheckInsRow) ([]WrappedCount, int) {
	last := map[string]time.Time{}
	away := map[string]int{}
	for _, c := range checkIns {
		if before, ok := last[c.MemberID]; ok && !c.Time.Before(from) {
			if pause := c.Time.Sub(before); pause >= wrappedComebackBreak {
				away[c.MemberID] = max(away[c.MemberID], int(pause.Hours()/24))
			}
		}
		last[c.MemberID] = c.Time
	}
	count := 0
	for id := range away {
		if _, ok := people[id]; ok {
			count++
		}
	}
	return topWrappedCounts(people, away, 1), count
}

// wrappedDreamTeams returns the pairs that were at the most meets together. Everybody is only in one of them.
func wrappedDreamTeams(people map[string]WrappedPerson, checkIns []dbsqlc.GetClubWrappedCheckInsRow) []WrappedTeam {
	counts := map[string]int{}
	for _, c := range checkIns {
		if _, ok := people[c.MemberID]; ok {
			counts[c.MemberID]++
		}
	}
	ids := make([]string, 0, len(counts))
	for id := range counts {
		ids = append(ids, id)
	}
	slices.SortFunc(ids, func(a, b string) int { return cmp.Or(cmp.Compare(counts[b], counts[a]), strings.Compare(a, b)) })
	ids = ids[:min(len(ids), wrappedMaxPairs)]
	index := make(map[string]int, len(ids))
	for i, id := range ids {
		index[id] = i
	}

	atEvent := map[string][]int{}
	for _, c := range checkIns {
		if i, ok := index[c.MemberID]; ok {
			atEvent[c.EventID] = append(atEvent[c.EventID], i)
		}
	}
	shared := make([]int, len(ids)*len(ids))
	for _, attendees := range atEvent {
		slices.Sort(attendees)
		for i, a := range attendees {
			for _, b := range attendees[i+1:] {
				shared[a*len(ids)+b]++
			}
		}
	}

	type pair struct{ a, b, meets int }
	var pairs []pair
	for a := range ids {
		for b := a + 1; b < len(ids); b++ {
			if meets := shared[a*len(ids)+b]; meets >= wrappedMinTogether {
				pairs = append(pairs, pair{a, b, meets})
			}
		}
	}
	slices.SortFunc(pairs, func(x, y pair) int {
		return cmp.Or(cmp.Compare(y.meets, x.meets), cmp.Compare(x.a, y.a), cmp.Compare(x.b, y.b))
	})
	teams := []WrappedTeam{}
	taken := map[int]bool{}
	for _, p := range pairs {
		if len(teams) == wrappedTopInsights {
			break
		}
		if taken[p.a] || taken[p.b] {
			continue
		}
		taken[p.a], taken[p.b] = true, true
		teams = append(teams, WrappedTeam{First: people[ids[p.a]], Second: people[ids[p.b]], Meets: p.meets})
	}
	return teams
}

// wrappedSpecialists returns who came most often to every type of event, the most popular types first.
func wrappedSpecialists(people map[string]WrappedPerson, events map[string]dbsqlc.GetClubWrappedEventsRow, checkIns []dbsqlc.GetClubWrappedCheckInsRow) []WrappedSpecialist {
	counts := map[string]map[string]int{}
	totals := map[string]int{}
	for _, c := range checkIns {
		event, ok := events[c.EventID]
		if !ok {
			continue
		}
		category := wrappedEventCategory(event)
		if category == eventcategory.Other || category == eventcategory.NoEvent {
			continue
		}
		if counts[category] == nil {
			counts[category] = map[string]int{}
		}
		counts[category][c.MemberID]++
		totals[category]++
	}
	specialists := []WrappedSpecialist{}
	for category, members := range counts {
		if top := topWrappedCounts(people, members, wrappedMinTogether); len(top) > 0 {
			specialists = append(specialists, WrappedSpecialist{WrappedPerson: top[0].WrappedPerson, Category: category, CheckIns: top[0].Count})
		}
	}
	slices.SortFunc(specialists, func(a, b WrappedSpecialist) int {
		return cmp.Or(cmp.Compare(totals[b.Category], totals[a.Category]), strings.Compare(a.Category, b.Category))
	})
	return specialists[:min(len(specialists), wrappedTopInsights+1)]
}

// wrappedReachedMilestones returns the trainers who reached a round number of check-ins this year, each with their
// largest one, and the largest one of the whole club.
func wrappedReachedMilestones(from time.Time, people map[string]WrappedPerson, events map[string]dbsqlc.GetClubWrappedEventsRow, checkIns []dbsqlc.GetClubWrappedCheckInsRow) ([]WrappedMilestone, *WrappedMilestone) {
	counts := map[string]int{}
	reached := map[string]WrappedMilestone{}
	var club *WrappedMilestone
	for i, c := range checkIns {
		counts[c.MemberID]++
		if c.Time.Before(from) {
			continue
		}
		if slices.Contains(wrappedClubMilestones, i+1) {
			club = &WrappedMilestone{CheckIns: i + 1, Event: events[c.EventID].Name, Time: c.Time}
		}
		if person, ok := people[c.MemberID]; ok && slices.Contains(wrappedMilestones, counts[c.MemberID]) {
			reached[c.MemberID] = WrappedMilestone{WrappedPerson: person, CheckIns: counts[c.MemberID], Event: events[c.EventID].Name, Time: c.Time}
		}
	}
	milestones := []WrappedMilestone{}
	for _, m := range reached {
		milestones = append(milestones, m)
	}
	slices.SortFunc(milestones, func(a, b WrappedMilestone) int {
		return cmp.Or(cmp.Compare(b.CheckIns, a.CheckIns), a.Time.Compare(b.Time), strings.Compare(a.DisplayName, b.DisplayName))
	})
	return milestones[:min(len(milestones), wrappedTopInsights)], club
}

func wrappedHosts(events []dbsqlc.GetClubWrappedEventsRow, excluded []string) []WrappedHost {
	byID := map[string]*WrappedHost{}
	for _, e := range events {
		if e.CheckIns == 0 || e.CreatorID == "" || slices.Contains(excluded, e.CreatorID) {
			continue
		}
		host, ok := byID[e.CreatorID]
		if !ok {
			host = &WrappedHost{WrappedPerson: newWrappedPerson(e.CreatorDisplayName, e.CreatorUsername, e.CreatorAvatarUrl)}
			byID[e.CreatorID] = host
		}
		host.Meets++
		host.CheckIns += e.CheckIns
	}
	hosts := []WrappedHost{}
	for _, h := range byID {
		hosts = append(hosts, *h)
	}
	slices.SortFunc(hosts, func(a, b WrappedHost) int {
		return cmp.Or(cmp.Compare(b.Meets, a.Meets), cmp.Compare(b.CheckIns, a.CheckIns), strings.Compare(a.DisplayName, b.DisplayName))
	})
	return hosts[:min(len(hosts), wrappedTopInsights)]
}

// wrappedSpots groups meets by the first part of their address, which is the place or the street.
func wrappedSpots(events []dbsqlc.GetClubWrappedEventsRow) []WrappedSpot {
	byName := map[string]*WrappedSpot{}
	for _, e := range events {
		name, _, _ := strings.Cut(e.Address, ",")
		name = strings.TrimSpace(name)
		if e.CheckIns == 0 || name == "" {
			continue
		}
		key := strings.ToLower(name)
		spot, ok := byName[key]
		if !ok {
			spot = &WrappedSpot{Name: name}
			byName[key] = spot
		}
		spot.Meets++
		spot.CheckIns += e.CheckIns
	}
	spots := []WrappedSpot{}
	for _, s := range byName {
		spots = append(spots, *s)
	}
	slices.SortFunc(spots, func(a, b WrappedSpot) int {
		return cmp.Or(cmp.Compare(b.Meets, a.Meets), cmp.Compare(b.CheckIns, a.CheckIns), strings.Compare(a.Name, b.Name))
	})
	return spots[:min(len(spots), wrappedTopInsights)]
}

func wrappedShowUpRate(members []dbsqlc.GetClubWrappedMembersRow) *float64 {
	var rsvps, noShows int
	for _, m := range members {
		rsvps += m.PastRsvps
		noShows += m.NoShows
	}
	if rsvps == 0 {
		return nil
	}
	rate := 100 - noShowRate(noShows, rsvps)
	return &rate
}
