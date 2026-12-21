package webapi

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/topi314/campfire-tools/server"
	"github.com/topi314/campfire-tools/server/auth"
	"github.com/topi314/campfire-tools/server/database"
	"github.com/topi314/campfire-tools/server/database/dbsqlc"
)

func TestGrowthPercent(t *testing.T) {
	tests := []struct {
		cur, prev int
		want      *float64
	}{
		{cur: 113, prev: 82, want: ptr(38)},
		{cur: 50, prev: 100, want: ptr(-50)},
		{cur: 10, prev: 10, want: ptr(0)},
		{cur: 10, prev: 0, want: nil},
	}
	for _, tt := range tests {
		got := growthPercent(tt.cur, tt.prev)
		if (got == nil) != (tt.want == nil) || (got != nil && *got != *tt.want) {
			t.Errorf("growthPercent(%d, %d) = %v, want %v", tt.cur, tt.prev, deref(got), deref(tt.want))
		}
	}
}

func TestNoShowRate(t *testing.T) {
	if got := noShowRate(3, 10); got != 30 {
		t.Errorf("noShowRate(3, 10) = %v, want 30", got)
	}
	if got := noShowRate(2, 3); got != 67 {
		t.Errorf("noShowRate(2, 3) = %v, want 67", got)
	}
	if got := noShowRate(0, 0); got != 0 {
		t.Errorf("noShowRate(0, 0) = %v, want 0", got)
	}
}

func TestBuildWrapped(t *testing.T) {
	from := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	to := from.AddDate(1, 0, 0)
	at := func(month time.Month, day int) time.Time { return time.Date(2026, month, day, 14, 0, 0, 0, time.UTC) }
	event := func(id, name, liveEvent, category string, when time.Time, checkIns int) dbsqlc.GetClubWrappedEventsRow {
		return dbsqlc.GetClubWrappedEventsRow{
			ID: id, Name: name, CampfireLiveEventName: liveEvent, Category: category,
			CoverPhotoURL: "https://example.com/" + id,
			Time:          when, EndTime: when.Add(2 * time.Hour), CheckIns: checkIns,
		}
	}

	events := []dbsqlc.GetClubWrappedEventsRow{
		event("cd1", "Frigibax Community Day", "Community Day: Frigibax", "", at(time.January, 10), 59),
		event("cd2", "Zorua Community Day", "Community Day: Zorua", "", at(time.February, 7), 70),
		event("fest", "GO Fest Global", "Pokémon GO Fest 2026", "", at(time.July, 5), 193),
		event("fest2", "GO Fest Sunday", "Pokémon GO Fest 2026", "", at(time.July, 6), 120),
		event("finale", "GO Fest Max Finale", "GO Fest 2026: Mega Finale - Day 1", "GO Fest Finale", at(time.August, 2), 150),
		event("walk1", "Park walk", "", "", at(time.March, 1), 10),
		event("walk2", "Park Walk", "", "", at(time.April, 1), 20),
		event("empty", "Rainy raid hour", "Raid Hour", "", at(time.May, 6), 0),
		event("oneoff", "Special one-off meetup", "", "", at(time.June, 6), 90),
	}
	first2026 := at(time.March, 1)
	first2025 := time.Date(2025, time.June, 1, 0, 0, 0, 0, time.UTC)
	members := []dbsqlc.GetClubWrappedMembersRow{
		{ID: "a", Username: "Ash", CheckIns: 7, PastRsvps: 8, NoShows: 1, FirstCheckIn: &first2025},
		{ID: "b", Username: "Brock", CheckIns: 2, PastRsvps: 6, NoShows: 4, FirstCheckIn: &first2026},
		{ID: "c", Username: "Misty", CheckIns: 0, PastRsvps: 3, NoShows: 3},
		{ID: "d", Username: "", DisplayName: "Dawn", CheckIns: 4, PastRsvps: 4, FirstCheckIn: &first2026},
	}

	data := buildWrapped(2026, from, to, events, members)

	// Only the GO Fest Finale is a big event, other meets with that word in their name stay normal ones.
	for _, tt := range []struct {
		name, liveEvent, want string
	}{
		{"Community Days 2026 Finale", "Community Day - Day 2", ""},
		{"Community Days 2026 Finale", "", ""},
		{"Road to Mega Finale", "Mega Ascension - Wednesday", ""},
		{"Our big meet", "GO Fest 2026: Mega Finale - Day 1", "GO Fest Finale"},
		{"Raids before the Finale", "Max Finale Leadup - Day 3", ""},
	} {
		if got := wrappedBigEvent(newWrappedEvent(event("x", tt.name, tt.liveEvent, "", at(time.September, 5), 1))); got != tt.want {
			t.Errorf("wrappedBigEvent(%q, %q) = %q, want %q", tt.name, tt.liveEvent, got, tt.want)
		}
	}

	// The stored category counts, the button on the admin page corrects it.
	if got := wrappedBigEvent(newWrappedEvent(event("x", "Our big meet", "GO Fest 2026: Mega Finale - Day 1", "Raid Day", at(time.September, 5), 1))); got != "" {
		t.Errorf("wrappedBigEvent of a Raid Day = %q, want none", got)
	}

	if data.Totals.Events != 9 || data.Totals.CheckIns != 712 {
		t.Errorf("totals = %+v, want 9 events and 712 check-ins", data.Totals)
	}
	if data.Totals.UniqueTrainers != 3 || data.Totals.NewTrainers != 2 {
		t.Errorf("totals = %+v, want 3 trainers and 2 new trainers", data.Totals)
	}
	if data.Totals.Hours != 18 {
		t.Errorf("hours = %v, want 18", data.Totals.Hours)
	}

	// The big events are summed up on their own and don't take places from the other meets.
	// The Finale is the meets of its category.
	if top := data.CategoryTop["GO Fest Finale"]; len(top) != 1 || top[0].ID != "finale" {
		t.Errorf("GO Fest Finale = %+v, want the finale", top)
	}
	if len(data.BigEvents) != 2 || data.BigEvents[0].Name != "GO Fest" || data.BigEvents[0].CheckIns != 313 || data.BigEvents[0].Meets != 2 {
		t.Fatalf("big events = %+v, want GO Fest with 313 check-ins at 2 meets first", data.BigEvents)
	}
	if list := data.BigEvents[0].List; len(list) != 2 || list[0].ID != "fest" || list[1].ID != "fest2" {
		t.Errorf("GO Fest meets = %+v, want both days in order", list)
	}
	if data.BigEvents[0].CoverURL != "/images/fest?size=640" {
		t.Errorf("GO Fest picture = %q, want the one of its biggest meet", data.BigEvents[0].CoverURL)
	}
	if data.BigEvents[1].Name != "GO Fest Finale" || data.BigEvents[1].CheckIns != 150 {
		t.Errorf("second big event = %+v, want the Finale with 150 check-ins", data.BigEvents[1])
	}
	if len(data.TopEvents) != 5 || data.TopEvents[0].ID != "oneoff" || data.TopEvents[1].ID != "cd2" {
		t.Errorf("top events = %+v, want oneoff and cd2 first", data.TopEvents)
	}
	for _, e := range data.TopEvents {
		if e.ID == "empty" {
			t.Errorf("top events include an event without check-ins")
		}
	}

	cd := data.CategoryTop["Community Day"]
	if len(cd) != 2 || cd[0].ID != "cd2" {
		t.Errorf("Community Day top = %+v, want cd2 first", cd)
	}

	// GO Fest and the finale are left out, the two park walks are grouped by name,
	// and the one-off meetup has too few meets to count.
	if len(data.BestMeets) != 2 {
		t.Fatalf("best meets = %+v, want 2", data.BestMeets)
	}
	if data.BestMeets[0].Name != "Community Day" || data.BestMeets[0].AvgCheckIns != 64.5 || data.BestMeets[0].Meets != 2 {
		t.Errorf("best meet = %+v, want Community Day with 64.5 average over 2 meets", data.BestMeets[0])
	}
	if data.BestMeets[1].Name != "Park walk" || data.BestMeets[1].AvgCheckIns != 15 {
		t.Errorf("second best meet = %+v, want Park walk with 15 average", data.BestMeets[1])
	}

	if len(data.TopTrainers) != 3 || data.TopTrainers[0].ID != "a" || data.TopTrainers[1].DisplayName != "Dawn" {
		t.Errorf("top trainers = %+v, want Ash, Dawn, Brock", data.TopTrainers)
	}
	if data.Newbies.Count != 2 || data.Newbies.Top[0].ID != "d" {
		t.Errorf("newbies = %+v, want 2 with Dawn first", data.Newbies)
	}

	// Misty has too few RSVPs to count as flaky, but has the most no-shows after Brock.
	if len(data.Flaky) != 2 || data.Flaky[0].ID != "b" || data.Flaky[0].NoShowRate != 67 {
		t.Errorf("flaky = %+v, want Brock (67%%) first and Ash", data.Flaky)
	}
	if len(data.NoShows) != 3 || data.NoShows[0].ID != "b" || data.NoShows[1].ID != "c" {
		t.Errorf("no-shows = %+v, want Brock, Misty, Ash", data.NoShows)
	}

	if data.TopTrainers[1].AvatarURL != "/default_avatar.png" {
		t.Errorf("trainer without avatar got %q, want the default avatar", data.TopTrainers[1].AvatarURL)
	}

	if data.Months[0].CheckIns != 59 || data.Months[6].CheckIns != 313 || data.Months[11].Events != 0 {
		t.Errorf("months = %+v", data.Months)
	}
}

func TestBuildWrappedEmpty(t *testing.T) {
	from := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	data := buildWrapped(2026, from, from.AddDate(1, 0, 0), nil, nil)
	if data.BigEvents == nil || data.TopEvents == nil || data.TopTrainers == nil || data.Categories == nil || data.BestMeets == nil || data.Candidates == nil || len(data.Months) != 12 {
		t.Errorf("empty data should still have empty lists for the slides: %+v", data)
	}
}

func ptr(v float64) *float64 { return &v }

func deref(v *float64) any {
	if v == nil {
		return nil
	}
	return *v
}

func TestWrappedDefaultTracksExist(t *testing.T) {
	for _, track := range wrappedDefaultTracks {
		if _, err := os.Stat("../../../frontend/public/" + strings.TrimPrefix(track.URL, "/")); err != nil {
			t.Errorf("default track %q: %v", track.Name, err)
		}
	}
}

func TestWrappedMusicFolder(t *testing.T) {
	parent := t.TempDir()
	dir := filepath.Join(parent, "music")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for path, content := range map[string]string{
		filepath.Join(dir, "Route #1 & more.mp3"): "audio",
		filepath.Join(dir, "notes.txt"):           "private",
		filepath.Join(parent, "secret.mp3"):       "private",
	} {
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	h := &handler{Server: &server.Server{}}
	h.Cfg.Wrapped.MusicDir = dir

	tracks := h.wrappedMusicTracks()
	if len(tracks) != len(wrappedDefaultTracks)+1 {
		t.Fatalf("tracks = %+v, want the default tracks and one from the folder", tracks)
	}
	track := tracks[len(tracks)-1]
	if track.Name != "Route #1 & more" {
		t.Errorf("track name = %q", track.Name)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/web/wrapped/music/{name}", h.getWrappedMusic)
	get := func(url string) (int, string) {
		rec := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodGet, url, nil)
		r = r.WithContext(auth.SetSession(r.Context(), database.SessionWithUser{UserID: "1"}))
		mux.ServeHTTP(rec, r)
		return rec.Code, rec.Body.String()
	}
	if status, got := get(track.URL); status != http.StatusOK || got != "audio" {
		t.Errorf("GET %s = %d %q, want the audio file", track.URL, status, got)
	}
	for _, name := range []string{"notes.txt", "..%2Fsecret.mp3", "..%5Csecret.mp3"} {
		if status, _ := get("/api/web/wrapped/music/" + name); status != http.StatusNotFound {
			t.Errorf("GET %s = %d, want 404", name, status)
		}
	}
}

func TestWrappedCovers(t *testing.T) {
	const raidHour = "https://social.nianticlabs.com/images/live_event/Raid%20Hour%402x.png"
	for _, tt := range []struct {
		cover, live, want string
	}{
		{"https://example.com/images/abc", raidHour, "/images/abc?size=640"},
		{"", raidHour, "/images/live/live_event/Raid%20Hour%402x.png"},
		{"", "https://example.com/images/live_event/other.png", wrappedNoCover},
		{"", "", wrappedNoCover},
	} {
		if got := wrappedCoverURL(dbsqlc.GetClubWrappedEventsRow{CoverPhotoURL: tt.cover, LivePhotoUrl: tt.live}); got != tt.want {
			t.Errorf("wrappedCoverURL(%q, %q) = %q, want %q", tt.cover, tt.live, got, tt.want)
		}
	}

	// A general picture only stays when no meet has its own.
	big := wrappedBigEvents([]WrappedEvent{
		{Category: "GO Tour", CheckIns: 90, CoverURL: "general"},
		{Category: "GO Tour", CheckIns: 20, CoverURL: "small", ownCover: true},
		{Category: "GO Tour", CheckIns: 50, CoverURL: "large", ownCover: true},
		{Category: "GO Fest", CheckIns: 50, CoverURL: "general"},
	})
	if len(big) != 2 || big[0].CoverURL != "large" || big[1].CoverURL != "general" {
		t.Errorf("big events = %+v, want the cover of the largest GO Tour meet with one and the general one for GO Fest", big)
	}
}

func TestBuildWrappedMember(t *testing.T) {
	from := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	now := time.Date(2026, time.December, 15, 0, 0, 0, 0, time.UTC)
	rsvp := func(year int, month time.Month, day int, live, status string) dbsqlc.GetClubWrappedMemberRSVPsRow {
		start := time.Date(year, month, day, 14, 0, 0, 0, time.UTC)
		return dbsqlc.GetClubWrappedMemberRSVPsRow{Time: start, EndTime: start.Add(time.Hour), CampfireLiveEventName: live, Status: status}
	}

	stats := buildWrappedMember(database.Member{ID: "a", Username: "ash", DisplayName: "Ash"}, []dbsqlc.GetClubWrappedMemberRSVPsRow{
		rsvp(2024, time.May, 1, "Raid Hour", "ACCEPTED"),
		rsvp(2024, time.June, 1, "Raid Hour", "CHECKED_IN"),
		rsvp(2026, time.January, 3, "Community Day: Zorua", "CHECKED_IN"),
		rsvp(2026, time.January, 7, "Raid Hour", "CHECKED_IN"),
		rsvp(2026, time.March, 4, "Raid Hour", "CHECKED_IN"),
		rsvp(2026, time.March, 5, "", "CHECKED_IN"),
		rsvp(2026, time.April, 1, "Raid Hour", "ACCEPTED"),
		rsvp(2026, time.April, 8, "Raid Hour", "DECLINED"),
		rsvp(2026, time.December, 20, "Raid Hour", "ACCEPTED"), // Not over yet, so not a no-show.
	}, from, now, false)

	want := WrappedMemberStats{
		ID: "a", DisplayName: "Ash", AvatarURL: "/default_avatar.png",
		CheckIns: 4, ShowUpRate: 80, MonthsActive: 2, Favorite: "Raid Hour",
		FirstCheckIn: time.Date(2024, time.June, 1, 14, 0, 0, 0, time.UTC),
	}
	if stats != want {
		t.Errorf("stats = %+v, want %+v", stats, want)
	}
}

func TestWrappedCandidatesIncludeEveryoneInTheNumbers(t *testing.T) {
	got := wrappedCandidates([]dbsqlc.GetClubWrappedMembersRow{
		{ID: "a", DisplayName: "Only RSVPs", NoShows: 3},
		{ID: "b", DisplayName: "Regular", CheckIns: 5},
		{ID: "c", DisplayName: "Declined everything"},
	})
	if len(got) != 2 || got[0].ID != "b" || got[1].ID != "a" {
		t.Errorf("candidates = %+v, want b and a", got)
	}
}

func TestWrappedOnlyCA(t *testing.T) {
	events := []dbsqlc.GetClubWrappedEventsRow{{ID: "a", CreatedByCommunityAmbassador: true}, {ID: "b"}, {ID: "c", CreatedByCommunityAmbassador: true}}
	if got := wrappedCAEvents(events); len(got) != 2 || got[0].ID != "a" || got[1].ID != "c" {
		t.Errorf("CA events = %+v, want a and c", got)
	}

	from := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	day := func(n int) time.Time { return from.AddDate(0, 0, n) }
	rsvps := []dbsqlc.GetClubWrappedMemberRSVPsRow{
		{Time: day(-20), EndTime: day(-20), Status: "CHECKED_IN"},
		{Time: day(5), EndTime: day(5), Status: "CHECKED_IN", CreatedByCommunityAmbassador: true},
		{Time: day(6), EndTime: day(6), Status: "CHECKED_IN"},
		{Time: day(7), EndTime: day(7), Status: "ACCEPTED"},
	}
	stats := buildWrappedMember(database.Member{}, rsvps, from, day(30), true)
	if stats.CheckIns != 1 || stats.ShowUpRate != 100 {
		t.Errorf("stats = %+v, want 1 check-in and a show-up rate of 100", stats)
	}
	if !stats.FirstCheckIn.Equal(day(-20)) {
		t.Errorf("first check-in = %v, want the one at any event", stats.FirstCheckIn)
	}
}
