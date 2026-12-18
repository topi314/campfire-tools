package database

import (
	"database/sql"
	"time"

	"github.com/lib/pq"
	"github.com/topi314/campfire-tools/internal/xpgtype"
	"github.com/topi314/campfire-tools/server/database/dbsqlc"
)

type Club = dbsqlc.Club

type Event = dbsqlc.Event

type Member = dbsqlc.Member

type ClubWithEvents struct {
	Club
	Events int `db:"events"`
}

type ClubWithCreator struct {
	Club
	Member
}

type EventWithCreator struct {
	Event
	Member
}

type EventWithCheckIns struct {
	Event
	Accepted int `db:"accepted"`
	CheckIns int `db:"check_ins"`
}

type EventWithClub struct {
	Event
	Club
}

type TopMember struct {
	Member
	Accepted int `db:"accepted"`
	CheckIns int `db:"check_ins"`
}

// MemberWithCheckIns is a member plus their all-time CHECKED_IN count at one club.
type MemberWithCheckIns struct {
	Member
	CheckIns int `db:"check_ins"`
}

type EventMember struct {
	Member
	EventRSVP
}

type EventNumbers struct {
	CampfireLiveEventID   string `db:"event_campfire_live_event_id"`
	CampfireLiveEventName string `db:"event_campfire_live_event_name"`
	Category              string `db:"event_category"`
	Events                int    `db:"events"`
	CheckIns              int    `db:"check_ins"`
	Accepted              int    `db:"accepted"`
}

type ClubStatsTotals struct {
	Events             int       `db:"events"`
	UniqueParticipants int       `db:"unique_participants"`
	TotalRSVPs         int       `db:"total_rsvps"`
	TotalCheckIns      int       `db:"total_check_ins"`
	TotalAccepted      int       `db:"total_accepted"`
	TotalDeclined      int       `db:"total_declined"`
	FirstEventDate     time.Time `db:"first_event_date"`
	LastEventDate      time.Time `db:"last_event_date"`
}

type ClubStatsEventRow struct {
	Event
	Accepted int `db:"accepted"`
	CheckIns int `db:"check_ins"`
	Declined int `db:"declined"`
	RSVPs    int `db:"rsvps"`
}

type ClubStatsMonthRow struct {
	Month     string `db:"month"`
	Events    int    `db:"events"`
	CheckIns  int    `db:"check_ins"`
	RSVPs     int    `db:"rsvps"`
	NewPeople int    `db:"new_participants"`
}

type ClubMemberCheckInCount struct {
	MemberID string `db:"member_id"`
	CheckIns int    `db:"check_ins"`
}

type EventRSVP = dbsqlc.EventRsvp

// LiveEventMemberRSVP is one member's aggregated RSVP status within a single
// Campfire live event (across all of that live event's meetups for a club).
// StatusRank is 2 for CHECKED_IN, 1 for ACCEPTED only, 0 otherwise.
type LiveEventMemberRSVP struct {
	Member
	ClubID      string `db:"club_id"`
	LiveEventID string `db:"live_event_id"`
	StatusRank  int    `db:"status_rank"`
}

type Raffle struct {
	ID            int            `db:"raffle_id"`
	Token         string         `db:"raffle_token"`
	Title         string         `db:"raffle_title"`
	UserID        string         `db:"raffle_user_id"`
	Events        pq.StringArray `db:"raffle_events"`
	WinnerCount   int            `db:"raffle_winner_count"`
	OnlyCheckedIn bool           `db:"raffle_only_checked_in"`
	SingleEntry   bool           `db:"raffle_single_entry"`
	CreatedAt     time.Time      `db:"raffle_created_at"`
}

type RaffleWinner struct {
	RaffleID    int            `db:"raffle_winner_raffle_id"`
	MemberID    string         `db:"raffle_winner_member_id"`
	Confirmed   bool           `db:"raffle_winner_confirmed"`
	Past        bool           `db:"raffle_winner_past"`
	CreatedAt   time.Time      `db:"raffle_winner_created_at"`
	ConfirmedBy sql.NullString `db:"raffle_winner_confirmed_by"`
	ConfirmedAt sql.NullTime   `db:"raffle_winner_confirmed_at"`
}

type RaffleWinnerWithMember struct {
	RaffleWinner
	Member
	Accepted          int            `db:"accepted"`
	CheckIns          int            `db:"check_ins"`
	MarkerID          sql.NullString `db:"marker_id"`
	MarkerUsername    sql.NullString `db:"marker_username"`
	MarkerDisplayName sql.NullString `db:"marker_display_name"`
	MarkerAvatarURL   sql.NullString `db:"marker_avatar_url"`
}

type Checklist struct {
	ID            int            `db:"checklist_id"`
	Token         string         `db:"checklist_token"`
	Title         string         `db:"checklist_title"`
	CreatedBy     sql.NullString `db:"checklist_created_by"`
	OnlyCheckedIn bool           `db:"checklist_only_checked_in"`
	Events        pq.StringArray `db:"checklist_events"`
	CreatedAt     time.Time      `db:"checklist_created_at"`
}

type DiscordUser = dbsqlc.DiscordUser

type Session struct {
	ID        string    `db:"session_id"`
	CreatedAt time.Time `db:"session_created_at"`
	ExpiresAt time.Time `db:"session_expires_at"`
	UserID    string    `db:"session_user_id"`
	Admin     bool      `db:"session_admin"`
}

type SessionWithUser struct {
	Session
	DiscordUser
}

type ClubImportJobStatus string

const (
	ClubImportJobStatusPending   ClubImportJobStatus = "pending"
	ClubImportJobStatusCompleted ClubImportJobStatus = "completed"
	ClubImportJobStatusFailed    ClubImportJobStatus = "failed"
)

type ClubImportJob struct {
	ID          int                              `db:"club_import_job_id"`
	ClubID      string                           `db:"club_import_job_club_id"`
	CreatedAt   time.Time                        `db:"club_import_job_created_at"`
	CompletedAt time.Time                        `db:"club_import_job_completed_at"`
	LastTriedAt time.Time                        `db:"club_import_job_last_tried_at"`
	Status      ClubImportJobStatus              `db:"club_import_job_status"`
	State       xpgtype.JSON[ClubImportJobState] `db:"club_import_job_state"`
	Error       string                           `db:"club_import_job_error"`
}

type ClubImportJobWithClub struct {
	ClubImportJob
	Club
}

type ClubImportJobState struct {
	Events       []EventState `json:"events"`
	EventCursor  *string      `json:"event_cursor"`
	Members      []Member     `json:"members"`
	MemberCursor *string      `json:"member_cursor"`
}

type EventState struct {
	Event   Event       `json:"event"`
	Creator Member      `json:"creator"`
	RSVPs   []EventRSVP `json:"rsvps"`
}

type RewardUser = dbsqlc.RewardUser

type RewardSession = dbsqlc.RewardSession

type WhitelistedUser = dbsqlc.WhitelistedUser

type WhitelistedUserWithDiscordUser struct {
	WhitelistedUser
	Username    string `db:"whitelisted_user_username"`
	DisplayName string `db:"whitelisted_user_display_name"`
	AvatarURL   string `db:"whitelisted_user_avatar_url"`
	AddedByName string `db:"whitelisted_user_added_by_name"`
}
