package webapi

// EventStatsVars is the view model for the /tracker/event-stats page.
type EventStatsVars struct {
	User             DiscordUser   `json:"user"`
	Clubs            []ClubOption  `json:"clubs"`
	SelectedClubIDs  []string      `json:"selectedClubIds"`
	Events           []EventOption `json:"events"`
	SelectedEventKey string        `json:"selectedEventKey"`
	EventName        string        `json:"eventName"`
	HasResults       bool          `json:"hasResults"`
	MultiClub        bool          `json:"multiClub"`
	ClubNames        []string      `json:"clubNames"`
	Combined         ClubStats     `json:"combined"`
	PerClub          []ClubStats   `json:"perClub"`
	Where            []WhereRow    `json:"where"`
	Errors           []string      `json:"errors"`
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

// ClubStats holds the full per-day / overall / attended-all breakdown for one
// scope (either a single club or the combined union across clubs).
type ClubStats struct {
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
// where" matrix. CheckedIn is aligned with EventStatsVars.ClubNames order.
type WhereRow struct {
	Member    Member `json:"member"`
	CheckedIn []bool `json:"checkedIn"`
	ClubCount int    `json:"clubCount"`
	MultiClub bool   `json:"multiClub"`
}
