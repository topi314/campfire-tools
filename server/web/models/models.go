package models

import (
	"encoding/json"
	"fmt"
	"net/url"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/topi314/campfire-tools/server/campfire"
	"github.com/topi314/campfire-tools/server/database"
)

func NewClub(club database.ClubWithCreator) Club {
	c := Club{
		ID:                           club.Club.ID,
		Name:                         club.Club.Name,
		AvatarURL:                    ImageURL(club.Club.AvatarURL, 48),
		Creator:                      NewMember(club.Member, club.Club.ID, 32),
		CreatedByCommunityAmbassador: campfire.ClubCreatedByCommunityAmbassadorFromRaw(club.Club.CreatedByCommunityAmbassador, club.Club.RawJSON),
		AutoEventImport:              club.Club.AutoEventImport,
		LastAutoEventImportedAt:      club.Club.LastAutoEventImportedAt,
		UnavailableAt:                club.Club.UnavailableAt,
		ImportedAt:                   club.Club.ImportedAt,
		URL:                          fmt.Sprintf("/tracker/club/%s", club.Club.ID),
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
	URL           string     `json:"-"`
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
		URL:           fmt.Sprintf("/tracker/event/%s", event.ID),
		CoverPhotoURL: ImageURL(event.CoverPhotoURL, iconSize),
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
	URL                          string    `json:"-"`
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
		AvatarURL:   ImageURL(member.AvatarURL, iconSize),
		URL:         clubMemberURL(clubID, member.ID),
		ProfileURL:  memberProfileURL(member.ID),
	}
}

func memberProfileURL(memberID string) string {
	return fmt.Sprintf("/tracker/members/%s", memberID)
}

func clubMemberURL(clubID, memberID string) string {
	if clubID != "" {
		return fmt.Sprintf("/tracker/club/%s/member/%s", clubID, memberID)
	}
	return memberProfileURL(memberID)
}

func NewMemberFromCampfire(member campfire.Member, clubID string, iconSize int) Member {
	return Member{
		ID:          member.ID,
		Username:    member.Username,
		DisplayName: GetDisplayName(member.DisplayName, member.Username),
		AvatarURL:   ImageURL(member.AvatarURL, iconSize),
		IsCommunityAmbassador: slices.ContainsFunc(member.Badges, func(badge campfire.Badge) bool {
			return badge.Alias == "PGO_COMMUNITY_AMBASSADOR"
		}),
		URL:        clubMemberURL(clubID, member.ID),
		ProfileURL: memberProfileURL(member.ID),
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
		AvatarURL:   ImageURL(member.AvatarURL, iconSize),
		URL:         memberProfileURL(member.ID),
		ProfileURL:  memberProfileURL(member.ID),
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
	URL                   string `json:"-"`
	ProfileURL            string `json:"-"`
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
		clubAvatarURL := ImageURL(row.Club.AvatarURL, iconSize)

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

func NewRaffle(raffle database.Raffle) Raffle {
	return Raffle{
		ID:            raffle.ID,
		Title:         raffle.Title,
		UserID:        raffle.UserID,
		Events:        raffle.Events,
		WinnerCount:   raffle.WinnerCount,
		OnlyCheckedIn: raffle.OnlyCheckedIn,
		SingleEntry:   raffle.SingleEntry,
		CreatedAt:     raffle.CreatedAt,
		URL:           "/raffle/" + raffle.Token,
	}
}

type Raffle struct {
	ID            int       `json:"id"`
	Title         string    `json:"title"`
	UserID        string    `json:"userId"`
	Events        []string  `json:"events"`
	WinnerCount   int       `json:"winnerCount"`
	OnlyCheckedIn bool      `json:"onlyCheckedIn"`
	SingleEntry   bool      `json:"singleEntry"`
	CreatedAt     time.Time `json:"createdAt"`
	URL           string    `json:"-"`
}

func NewWinner(winner database.RaffleWinnerWithMember, clubID, raffleToken string) Winner {
	var confirmURL string
	var unconfirmURL string
	if clubID != "" {
		confirmURL = fmt.Sprintf("/tracker/club/%s/raffle/%s/confirm/%s", clubID, raffleToken, winner.Member.ID)
		unconfirmURL = fmt.Sprintf("/tracker/club/%s/raffle/%s/unconfirm/%s", clubID, raffleToken, winner.Member.ID)
	} else {
		confirmURL = fmt.Sprintf("/raffle/%s/confirm/%s", raffleToken, winner.Member.ID)
		unconfirmURL = fmt.Sprintf("/raffle/%s/unconfirm/%s", raffleToken, winner.Member.ID)
	}

	view := Winner{
		Member:       NewMember(winner.Member, clubID, 32),
		Accepted:     winner.Accepted,
		CheckIns:     winner.CheckIns,
		Confirmed:    winner.Confirmed,
		Previous:     winner.Past,
		ConfirmURL:   confirmURL,
		UnconfirmURL: unconfirmURL,
	}
	if winner.ConfirmedAt.Valid {
		view.HasConfirmedAt = true
		view.ConfirmedAt = winner.ConfirmedAt.Time
	}
	if winner.MarkerID.Valid {
		view.HasMarker = true
		view.Marker = NewDiscordUser(database.DiscordUser{
			ID:          winner.MarkerID.String,
			Username:    winner.MarkerUsername.String,
			DisplayName: winner.MarkerDisplayName.String,
			AvatarURL:   winner.MarkerAvatarURL.String,
		})
	}
	return view
}

type Winner struct {
	Member
	Accepted       int         `json:"accepted"`
	CheckIns       int         `json:"checkIns"`
	Confirmed      bool        `json:"confirmed"`
	ConfirmedAt    time.Time   `json:"confirmedAt"`
	HasConfirmedAt bool        `json:"hasConfirmedAt"`
	Marker         DiscordUser `json:"marker"`
	HasMarker      bool        `json:"hasMarker"`
	Previous       bool        `json:"previous"`
	ConfirmURL     string      `json:"-"`
	UnconfirmURL   string      `json:"-"`
}

func NewToken(token database.CampfireToken) Token {
	return Token{
		ID:        token.ID,
		Token:     token.Token,
		ExpiresAt: token.ExpiresAt,
		Email:     token.Email,
	}
}

type Token struct {
	ID        int       `json:"id"`
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expiresAt"`
	Email     string    `json:"email"`
}

func NewClubImportJob(job database.ClubImportJobWithClub) ClubImportJob {
	return ClubImportJob{
		ID: job.ClubImportJob.ID,
		Club: NewClub(database.ClubWithCreator{
			Club: job.Club,
			Member: database.Member{
				ID:      job.Club.CreatorID,
				RawJSON: []byte("{}"),
			},
		}),
		CreatedAt:   job.CreatedAt,
		CompletedAt: job.CompletedAt,
		LastTriedAt: job.LastTriedAt,
		Status:      string(job.Status),
		State:       job.State.V,
		Error:       job.Error,
	}
}

type ClubImportJob struct {
	ID          int                         `json:"id"`
	Club        Club                        `json:"club"`
	CreatedAt   time.Time                   `json:"createdAt"`
	CompletedAt time.Time                   `json:"completedAt"`
	LastTriedAt time.Time                   `json:"lastTriedAt"`
	Status      string                      `json:"status"`
	State       database.ClubImportJobState `json:"state"`
	Error       string                      `json:"error"`
}

func EventMapURL(location string, address string) string {
	if lat, lng, ok := ParseLocationCoords(location); ok {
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

// ParseLocationCoords parses Campfire's location string as [longitude, latitude].
func ParseLocationCoords(location string) (lat float64, lng float64, ok bool) {
	location = strings.TrimSpace(location)
	if location == "" {
		return 0, 0, false
	}

	// Campfire stores location as [longitude, latitude].
	var coords []float64
	if err := json.Unmarshal([]byte(location), &coords); err == nil && len(coords) >= 2 {
		return coords[1], coords[0], true
	}

	trimmed := strings.Trim(location, "[]() ")
	parts := strings.Split(trimmed, ",")
	if len(parts) < 2 {
		return 0, 0, false
	}

	lng, errLng := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
	lat, errLat := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
	if errLat != nil || errLng != nil {
		return 0, 0, false
	}
	return lat, lng, true
}

func ImageURL(imageURL string, size int) string {
	if imageURL == "" {
		return ""
	}

	imageURL = path.Join("/images", path.Base(imageURL))
	if size > 0 {
		imageURL = fmt.Sprintf("%s?size=%d", imageURL, size)
	}

	return imageURL
}

// liveImageHost has the pictures of Campfire's live events.
const liveImageHost = "social.nianticlabs.com"

// LiveImageURL returns where our server has a picture of a Campfire live event, or an empty string for any other picture.
func LiveImageURL(imageURL string) string {
	u, err := url.Parse(imageURL)
	if err != nil || u.Host != liveImageHost {
		return ""
	}
	name, ok := strings.CutPrefix(u.EscapedPath(), "/images/")
	if !ok {
		return ""
	}
	return "/images/live/" + name
}

func NewReward(reward database.Reward) Reward {
	return Reward{
		ID:            reward.ID,
		URL:           fmt.Sprintf("/tracker/rewards/%d", reward.ID),
		CodesURL:      fmt.Sprintf("/tracker/rewards/%d/codes", reward.ID),
		EditURL:       fmt.Sprintf("/tracker/rewards/%d/edit", reward.ID),
		Name:          reward.Name,
		Description:   reward.Description,
		Archived:      reward.ArchivedAt != nil,
		RedeemedCodes: reward.RedeemedCodes,
		TotalCodes:    reward.TotalCodes,
	}
}

type Reward struct {
	ID            int    `json:"id"`
	URL           string `json:"-"`
	CodesURL      string `json:"-"`
	EditURL       string `json:"-"`
	Name          string `json:"name"`
	Description   string `json:"description"`
	Archived      bool   `json:"archived"`
	RedeemedCodes int    `json:"redeemedCodes"`
	TotalCodes    int    `json:"totalCodes"`
}
