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
)

func NewClub(club database.ClubWithCreator) Club {
	c := Club{
		ID:                           club.Club.ID,
		Name:                         club.Club.Name,
		AvatarURL:                    server.ImageURL(club.Club.AvatarURL, 48),
		Creator:                      NewMember(club.Member, club.Club.ID, 32),
		CreatedByCommunityAmbassador: campfire.ClubCreatedByCommunityAmbassadorFromRaw(club.Club.CreatedByCommunityAmbassador, club.Club.RawJSON),
		AutoEventImport:              club.Club.AutoEventImport,
		LastAutoEventImportedAt:      club.Club.LastAutoEventImportedAt,
		UnavailableAt:                club.Club.UnavailableAt,
		ImportedAt:                   club.Club.ImportedAt,
	}

	if len(club.Club.RawJSON) > 0 {
		var raw campfire.Club
		if err := json.Unmarshal(club.Club.RawJSON, &raw); err == nil {
			c.Address = raw.Address
			c.Location = raw.Location
			c.Members = raw.Members.TotalCount
			c.MapURL = EventMapURL(raw.Location, raw.Address)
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
	Members       int        `json:"members"`
}

func NewClubWithEvents(club database.ClubWithEvents) ClubWithEvents {
	return ClubWithEvents{
		Club: NewClub(database.ClubWithCreator{
			Club: club.Club,
		}),
		Events: club.Events,
	}
}

func NewPinnedClubWithEvents(club database.ClubWithEvents) ClubWithEvents {
	c := NewClubWithEvents(club)
	c.Pinned = true
	return c
}

type ClubWithEvents struct {
	Club
	Events int  `json:"events"`
	Pinned bool `json:"pinned"`
}

func NewEvent(event database.Event, iconSize int, clubAvatarURL string) Event {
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

func NewEventWithCheckIns(event database.EventWithCheckIns, iconSize int, clubAvatarURL string) Event {
	e := NewEvent(event.Event, iconSize, clubAvatarURL)
	e.Accepted = event.Accepted
	e.CheckIns = event.CheckIns
	return e
}

func NewEventWithCreator(event database.EventWithCreator, clubAvatarURL string) Event {
	e := NewEvent(event.Event, 48, clubAvatarURL)
	e.Creator = NewMember(event.Member, event.Event.ClubID, 32)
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

func NewMemberWithCheckIns(member database.MemberWithCheckIns, clubID string, iconSize int) MemberWithCheckIns {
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

func GroupEventsByClub(rows []database.EventWithClub, iconSize int) []ClubMemberEvents {
	groups := make([]ClubMemberEvents, 0)
	index := make(map[string]int)

	for _, row := range rows {
		clubAvatarURL := server.ImageURL(row.Club.AvatarURL, iconSize)

		if i, ok := index[row.Club.ID]; ok {
			groups[i].Events = append(groups[i].Events, NewEvent(row.Event, iconSize, clubAvatarURL))
			continue
		}

		index[row.Club.ID] = len(groups)
		groups = append(groups, ClubMemberEvents{
			Club:   NewClub(database.ClubWithCreator{Club: row.Club}),
			Events: []Event{NewEvent(row.Event, iconSize, clubAvatarURL)},
		})
	}

	return groups
}

func NewTopMember(member database.TopMember, clubID string, size int) TopMember {
	return TopMember{
		Member:      NewMember(member.Member, clubID, size),
		Accepted:    member.Accepted,
		CheckIns:    member.CheckIns,
		CheckInRate: CalcCheckInRate(member.Accepted, member.CheckIns),
	}
}

type TopMember struct {
	Member
	Accepted    int     `json:"accepted"`
	CheckIns    int     `json:"checkIns"`
	CheckInRate float64 `json:"checkInRate"`
}

func NewTopEvent(event database.EventWithCheckIns, iconSize int, clubAvatarURL string) TopEvent {
	return TopEvent{
		Event:       NewEvent(event.Event, iconSize, clubAvatarURL),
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

func CalcCheckInRate(accepted int, checkIns int) float64 {
	if checkIns == 0 {
		return 0
	}
	return math.RoundToEven(float64(checkIns) / float64(accepted) * 100)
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

func CalcCAProjectedCheckIns(from time.Time, to time.Time, totalCheckIns int) (int, int, int) {
	duration := to.Sub(from)
	if duration <= 0 {
		return 0, 0, 0 // No projection if the duration is zero or negative
	}

	days := int(duration.Hours() / 24)
	if days == 0 {
		return totalCheckIns, 0, 0 // No projection if the duration is less than a day
	}

	now := time.Now()
	nowDuration := time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 0, now.Location()).Sub(from)

	daysElapsed := int(nowDuration.Hours() / 24)

	daysRemaining := int(max(float64(days-daysElapsed), 0))

	// project for the remaining days in the quarter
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
