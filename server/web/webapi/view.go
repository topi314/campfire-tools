package webapi

import (
	"cmp"
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"slices"
	"strconv"
	"time"

	"github.com/topi314/campfire-tools/server"
	"github.com/topi314/campfire-tools/server/campfire"
	"github.com/topi314/campfire-tools/server/database"
	"github.com/topi314/campfire-tools/server/database/dbsqlc"
)

// NewClub builds the view of a club. creator may be empty when it isn't loaded.
func NewClub(club database.Club, creator database.Member) Club {
	c := Club{
		ID:                           club.ID,
		Name:                         club.Name,
		AvatarURL:                    server.ImageURL(club.AvatarURL, 48),
		Creator:                      NewMember(creator, club.ID, 32),
		CreatedByCommunityAmbassador: campfire.ClubCreatedByCommunityAmbassadorFromRaw(club.CreatedByCommunityAmbassador, club.RawJSON),
		AutoEventImport:              club.AutoEventImport,
		LastAutoEventImportedAt:      club.LastAutoEventImportedAt,
		UnavailableAt:                club.UnavailableAt,
		ImportedAt:                   club.ImportedAt,
	}
	if club.Country != nil {
		c.Country = *club.Country
	}

	if len(club.RawJSON) > 0 {
		var raw campfire.Club
		if err := json.Unmarshal(club.RawJSON, &raw); err == nil {
			c.Address = raw.Address
			c.Location = raw.Location
			c.Members = raw.Members.TotalCount
			c.MapURL = EventMapURL(raw.Location, raw.Address)
			if lat, lng, ok := campfire.ParseLocation(raw.Location); ok {
				c.Lat, c.Lng = &lat, &lng
			}
		}
	}

	return c
}

type Club struct {
	ID                           string    `json:"id"`
	Name                         string    `json:"name"`
	AvatarURL                    string    `json:"avatarUrl"`
	Creator                      Member    `json:"creator"`
	CreatedByCommunityAmbassador bool      `json:"createdByCommunityAmbassador"`
	AutoEventImport              bool      `json:"autoEventImport"`
	LastAutoEventImportedAt      time.Time `json:"lastAutoEventImportedAt"`
	// UnavailableAt is set when Campfire no longer returns the club; auto import skips it.
	UnavailableAt *time.Time `json:"unavailableAt"`
	ImportedAt    time.Time  `json:"importedAt"`
	Address       string     `json:"address"`
	Location      string     `json:"location"`
	MapURL        string     `json:"mapUrl"`
	Lat           *float64   `json:"lat"`
	Lng           *float64   `json:"lng"`
	// Country is the ISO 3166-1 alpha-2 code of the country at the club's location, empty when it has none.
	Country string `json:"country"`
	Members int    `json:"members"`
}

// NewClubWithEvents builds a club of the list. Its raw JSON only has the parts the list shows, see GetClubs.
func NewClubWithEvents(club dbsqlc.GetClubsRow) ClubWithEvents {
	return ClubWithEvents{
		Club: NewClub(database.Club{
			ID:                           club.ID,
			Name:                         club.Name,
			AvatarURL:                    club.AvatarURL,
			CreatorID:                    club.CreatorID,
			CreatedByCommunityAmbassador: club.CreatedByCommunityAmbassador,
			ImportedAt:                   club.ImportedAt,
			RawJSON:                      club.RawJSON,
			AutoEventImport:              club.AutoEventImport,
			LastAutoEventImportedAt:      club.LastAutoEventImportedAt,
			ClubVerificationChannelID:    club.ClubVerificationChannelID,
			UnavailableAt:                club.UnavailableAt,
			Country:                      club.Country,
		}, database.Member{}),
		Events: club.Events,
	}
}

func NewPinnedClubWithEvents(club dbsqlc.GetClubsRow) ClubWithEvents {
	c := NewClubWithEvents(club)
	c.Pinned = true
	return c
}

type ClubWithEvents struct {
	Club
	Events int  `json:"events"`
	Pinned bool `json:"pinned"`
}

func NewEvent(event database.EventSummary, iconSize int, clubAvatarURL string) Event {
	return Event{
		ID:            event.ID,
		Name:          event.Name,
		CoverPhotoURL: server.ImageURL(event.CoverPhotoURL, iconSize),
		ClubAvatarURL: clubAvatarURL,
		Creator: Member{
			ID: event.CreatorID,
		},
		Details:                      event.Details,
		Address:                      event.Address,
		Location:                     event.Location,
		MapURL:                       EventMapURL(event.Location, event.Address),
		Time:                         event.Time,
		EndTime:                      event.EndTime,
		Finished:                     event.Finished,
		DiscordInterested:            event.DiscordInterested,
		CampfireLiveEventID:          event.CampfireLiveEventID,
		CampfireLiveEventName:        event.CampfireLiveEventName,
		Category:                     event.Category,
		CreatedByCommunityAmbassador: event.CreatedByCommunityAmbassador,
		ImportedAt:                   event.ImportedAt,
	}
}

func NewEventWithCheckIns(event database.EventSummary, accepted int, checkIns int, iconSize int, clubAvatarURL string) Event {
	e := NewEvent(event, iconSize, clubAvatarURL)
	e.Accepted = accepted
	e.CheckIns = checkIns
	return e
}

func NewEventWithCreator(event database.EventSummary, creator database.Member, clubAvatarURL string) Event {
	e := NewEvent(event, 48, clubAvatarURL)
	e.Creator = NewMember(creator, event.ClubID, 32)
	return e
}

type Event struct {
	ID                           string    `json:"id"`
	Name                         string    `json:"name"`
	CoverPhotoURL                string    `json:"coverPhotoUrl"`
	ClubAvatarURL                string    `json:"clubAvatarUrl"`
	Details                      string    `json:"details"`
	Address                      string    `json:"address"`
	Location                     string    `json:"location"`
	MapURL                       string    `json:"mapUrl"`
	Time                         time.Time `json:"time"`
	EndTime                      time.Time `json:"endTime"`
	Finished                     bool      `json:"finished"`
	DiscordInterested            int       `json:"discordInterested"`
	CampfireLiveEventID          string    `json:"campfireLiveEventId"`
	CampfireLiveEventName        string    `json:"campfireLiveEventName"`
	Category                     string    `json:"category"`
	Creator                      Member    `json:"creator"`
	CreatedByCommunityAmbassador bool      `json:"createdByCommunityAmbassador"`
	ImportedAt                   time.Time `json:"importedAt"`
	Accepted                     int       `json:"accepted"`
	CheckIns                     int       `json:"checkIns"`
}

func (e Event) Status() string {
	now := time.Now()
	if e.Finished || (!e.EndTime.IsZero() && !e.EndTime.After(now)) {
		return "Finished"
	}
	if !e.Time.IsZero() && e.Time.After(now) {
		return "Upcoming"
	}
	return "Running"
}

func (e Event) StatusClass() string {
	switch e.Status() {
	case "Upcoming":
		return "upcoming"
	case "Running":
		return "running"
	default:
		return "finished"
	}
}

type EventCategories struct {
	Open       bool            `json:"open"`
	Categories []EventCategory `json:"categories"`
}

type EventCategory struct {
	Name             string  `json:"name"`
	Events           int     `json:"events"`
	Accepted         int     `json:"accepted"`
	CheckIns         int     `json:"checkIns"`
	CheckInRate      float64 `json:"checkInRate"`
	TotalCheckInRate float64 `json:"totalCheckInRate"`
}

func GetDisplayName(displayName string, username string) string {
	if displayName == "" {
		displayName = username
	}
	if displayName == "" {
		displayName = "<unknown>"
	}
	return displayName
}

func NewMemberWithCheckIns(member dbsqlc.GetEventMembersWithClubCheckInsRow, clubID string, iconSize int) MemberWithCheckIns {
	return MemberWithCheckIns{
		Member:   NewMember(member.Member, clubID, iconSize),
		CheckIns: member.CheckIns,
	}
}

type MemberWithCheckIns struct {
	Member
	CheckIns int `json:"checkIns"`
}

func NewMember(member database.Member, clubID string, iconSize int) Member {
	if member.ID == "" {
		return Member{}
	}

	if len(member.RawJSON) > 0 && string(member.RawJSON) != "{}" {
		var campfireMember campfire.Member
		if err := json.Unmarshal(member.RawJSON, &campfireMember); err != nil {
			panic(fmt.Errorf("failed to unmarshal member: %w", err))
		}
		if campfireMember.ID != "" {
			return NewMemberFromCampfire(campfireMember, clubID, iconSize)
		}
	}

	// Stub members (RSVP-only imports) have no RawJSON profile yet.
	displayName := GetDisplayName(member.DisplayName, member.Username)
	if displayName == "<unknown>" {
		displayName = member.ID
	}
	return Member{
		ID:          member.ID,
		Username:    member.Username,
		DisplayName: displayName,
		AvatarURL:   server.ImageURL(member.AvatarURL, iconSize),
	}
}

func NewMemberFromCampfire(member campfire.Member, clubID string, iconSize int) Member {
	return Member{
		ID:          member.ID,
		Username:    member.Username,
		DisplayName: GetDisplayName(member.DisplayName, member.Username),
		AvatarURL:   server.ImageURL(member.AvatarURL, iconSize),
		IsCommunityAmbassador: slices.ContainsFunc(member.Badges, func(badge campfire.Badge) bool {
			return badge.Alias == "PGO_COMMUNITY_AMBASSADOR"
		}),
	}
}

func NewImportedMember(member database.Member, iconSize int) Member {
	if member.ID == "" {
		return Member{}
	}

	displayName := GetDisplayName(member.DisplayName, member.Username)
	if displayName == "<unknown>" {
		displayName = member.ID
	}

	m := Member{
		ID:          member.ID,
		Username:    member.Username,
		DisplayName: displayName,
		AvatarURL:   server.ImageURL(member.AvatarURL, iconSize),
	}

	if len(member.RawJSON) > 0 && string(member.RawJSON) != "{}" {
		var campfireMember campfire.Member
		if err := json.Unmarshal(member.RawJSON, &campfireMember); err == nil {
			m.IsCommunityAmbassador = slices.ContainsFunc(campfireMember.Badges, func(badge campfire.Badge) bool {
				return badge.Alias == "PGO_COMMUNITY_AMBASSADOR"
			})
		}
	}

	return m
}

type ImportedMember struct {
	Member
	ImportedAt time.Time `json:"importedAt"`
}

type Member struct {
	ID                    string `json:"id"`
	Username              string `json:"username"`
	DisplayName           string `json:"displayName"`
	AvatarURL             string `json:"avatarUrl"`
	IsCommunityAmbassador bool   `json:"isCommunityAmbassador"`
}

type Badge struct {
	Alias     string `json:"alias"`
	BadgeType string `json:"badgeType"`
}

type ClubMemberEvents struct {
	Club   Club    `json:"club"`
	Events []Event `json:"events"`
}

// GroupEventsByClub groups events by their club, in the order they come. clubs[i] is the club of events[i].
func GroupEventsByClub(events []database.EventSummary, clubs []database.Club, iconSize int) []ClubMemberEvents {
	groups := make([]ClubMemberEvents, 0)
	index := make(map[string]int)

	for i, event := range events {
		club := clubs[i]
		clubAvatarURL := server.ImageURL(club.AvatarURL, iconSize)

		if g, ok := index[club.ID]; ok {
			groups[g].Events = append(groups[g].Events, NewEvent(event, iconSize, clubAvatarURL))
			continue
		}

		index[club.ID] = len(groups)
		groups = append(groups, ClubMemberEvents{
			Club:   NewClub(club, database.Member{}),
			Events: []Event{NewEvent(event, iconSize, clubAvatarURL)},
		})
	}

	return groups
}

func NewTopMember(member dbsqlc.GetClubMembersPageRow, clubID string, size int) TopMember {
	return TopMember{
		Member:      NewMember(member.Member, clubID, size),
		Rank:        member.MemberRank,
		Accepted:    member.Accepted,
		CheckIns:    member.CheckIns,
		CheckInRate: CalcCheckInRate(member.Accepted, member.CheckIns),
	}
}

type TopMember struct {
	Member
	// Rank is the place by check-ins, whatever the list is sorted by.
	Rank        int     `json:"rank"`
	Accepted    int     `json:"accepted"`
	CheckIns    int     `json:"checkIns"`
	CheckInRate float64 `json:"checkInRate"`
}

func NewTopEvent(event dbsqlc.GetTopEventsByClubRow, iconSize int, clubAvatarURL string) TopEvent {
	return TopEvent{
		Event:       NewEvent(event.EventSummary, iconSize, clubAvatarURL),
		Accepted:    event.Accepted,
		CheckIns:    event.CheckIns,
		CheckInRate: CalcCheckInRate(event.Accepted, event.CheckIns),
	}
}

type TopEvent struct {
	Event
	Accepted    int     `json:"accepted"`
	CheckIns    int     `json:"checkIns"`
	CheckInRate float64 `json:"checkInRate"`
}

func EventMapURL(location string, address string) string {
	if lat, lng, ok := campfire.ParseLocation(location); ok {
		return fmt.Sprintf("https://www.google.com/maps?q=%s,%s",
			strconv.FormatFloat(lat, 'f', -1, 64),
			strconv.FormatFloat(lng, 'f', -1, 64),
		)
	}
	if address != "" {
		return "https://www.google.com/maps/search/?api=1&query=" + url.QueryEscape(address)
	}
	return ""
}

// CalcCheckInRate is a share in percent with two decimals, so a small one isn't 0.
func CalcCheckInRate(accepted int, checkIns int) float64 {
	if checkIns == 0 {
		return 0
	}
	return math.Round(float64(checkIns)/float64(accepted)*10_000) / 100
}

func CalcQuarterProgress(days int, daysRemaining int) float64 {
	if days == 0 {
		return 0
	}
	if daysRemaining <= 0 {
		return 100
	}
	return math.RoundToEven(float64(days-daysRemaining) / float64(days) * 100)
}

func CalcCheckInProgress(goal int, checkIns int) float64 {
	if goal == 0 {
		return 0
	}
	if checkIns >= goal {
		return 100
	}
	return math.RoundToEven(float64(checkIns) / float64(goal) * 100)
}

// CalcCAProjectedCheckIns projects the check-ins of from to to from the ones so far. It returns the projection, the days
// of the range and the days left after today; today counts as a day so far.
func CalcCAProjectedCheckIns(from time.Time, to time.Time, totalCheckIns int) (int, int, int) {
	return calcCAProjectedCheckIns(from, to, totalCheckIns, time.Now())
}

func calcCAProjectedCheckIns(from time.Time, to time.Time, totalCheckIns int, now time.Time) (int, int, int) {
	duration := to.Sub(from)
	if duration <= 0 {
		return 0, 0, 0 // No projection if the duration is zero or negative
	}

	// to is the last second of the range, so a partial day is a whole one.
	days := int(math.Ceil(duration.Hours() / 24))

	// The end of today, so today counts as elapsed: on the first day this is 1, not 0.
	nowDuration := time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 0, now.Location()).Sub(from)
	daysElapsed := int(math.Ceil(nowDuration.Hours() / 24))
	if daysElapsed <= 0 {
		return totalCheckIns, days, days // The range hasn't started, so there is nothing to project from
	}

	daysRemaining := max(days-daysElapsed, 0)

	// project for the remaining days in the range
	projectedCheckIns := totalCheckIns
	if daysRemaining > 0 {
		projectedCheckIns = int(math.Round(float64(totalCheckIns) / float64(daysElapsed) * float64(days)))
	}

	return projectedCheckIns, days, daysRemaining
}

func NewDiscordUser(user database.DiscordUser) DiscordUser {
	return DiscordUser{
		ID:          user.ID,
		Username:    user.Username,
		DisplayName: cmp.Or(user.DisplayName, user.Username),
		AvatarURL:   user.AvatarURL,
		ImportedAt:  user.ImportedAt,
	}
}

type DiscordUser struct {
	ID          string    `json:"id"`
	Username    string    `json:"username"`
	DisplayName string    `json:"displayName"`
	AvatarURL   string    `json:"avatarUrl"`
	ImportedAt  time.Time `json:"importedAt"`
}

func (u DiscordUser) EffectiveName() string {
	if u.DisplayName == "" {
		return u.Username
	}
	return u.DisplayName
}

type totals struct {
	Events      int     `json:"events"`
	CheckIns    int     `json:"checkIns"`
	Accepted    int     `json:"accepted"`
	CheckInRate float64 `json:"checkInRate"`
}

func newTotals(events int, accepted int, checkIns int) totals {
	return totals{
		Events:      events,
		CheckIns:    checkIns,
		Accepted:    accepted,
		CheckInRate: CalcCheckInRate(accepted, checkIns),
	}
}
