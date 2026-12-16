package database

import (
	"context"
	"fmt"
	"time"

	"github.com/lib/pq"
)

// WrappedEvent is one club event in a Wrapped year with its RSVP counts.
type WrappedEvent struct {
	ID            string `db:"event_id"`
	Name          string `db:"event_name"`
	CoverPhotoURL string `db:"event_cover_photo_url"`
	// LivePhotoURL is the picture Campfire has for the live event, the same for all events of a type.
	LivePhotoURL          string    `db:"live_photo_url"`
	Time                  time.Time `db:"event_time"`
	EndTime               time.Time `db:"event_end_time"`
	CampfireLiveEventName string    `db:"event_campfire_live_event_name"`
	Category              string    `db:"event_category"`
	ByCA                  bool      `db:"event_created_by_community_ambassador"`
	CheckIns              int       `db:"check_ins"`
	Accepted              int       `db:"accepted"`
	Address               string    `db:"event_address"`
	CreatorID             string    `db:"event_creator_id"`
	CreatorUsername       string    `db:"creator_username"`
	CreatorDisplayName    string    `db:"creator_display_name"`
	CreatorAvatarURL      string    `db:"creator_avatar_url"`
}

// WrappedMember is one member's RSVP numbers for a club in a Wrapped year.
type WrappedMember struct {
	ID          string `db:"member_id"`
	Username    string `db:"member_username"`
	DisplayName string `db:"member_display_name"`
	AvatarURL   string `db:"member_avatar_url"`
	CheckIns    int    `db:"check_ins"`
	// PastRSVPs counts accepted or checked-in RSVPs for events that ended before the query ran.
	PastRSVPs int `db:"past_rsvps"`
	// NoShows counts accepted RSVPs without a check-in for events that ended before the query ran.
	NoShows int `db:"no_shows"`
	// FirstCheckIn is the member's first check-in at this club in any year, nil without one.
	FirstCheckIn *time.Time `db:"first_check_in"`
}

// GetClubWrappedEvents returns the club's events in [from, to) with their check-in and accepted counts.
// The RSVPs of the excluded members are not counted.
func (d *Database) GetClubWrappedEvents(ctx context.Context, clubID string, from time.Time, to time.Time, excluded []string) ([]WrappedEvent, error) {
	query := `
		SELECT
			e.event_id,
			e.event_name,
			e.event_cover_photo_url,
			COALESCE(e.event_raw_json->'campfireLiveEvent'->>'modalHeadingImageUrl', '') AS live_photo_url,
			e.event_time,
			e.event_end_time,
			e.event_campfire_live_event_name,
			e.event_category,
			e.event_created_by_community_ambassador,
			e.event_address,
			e.event_creator_id,
			COALESCE(c.member_username, '') AS creator_username,
			COALESCE(c.member_display_name, '') AS creator_display_name,
			COALESCE(c.member_avatar_url, '') AS creator_avatar_url,
			COUNT(er.event_rsvp_member_id) FILTER (WHERE er.event_rsvp_status = 'CHECKED_IN') AS check_ins,
			COUNT(er.event_rsvp_member_id) FILTER (WHERE er.event_rsvp_status IN ('ACCEPTED', 'CHECKED_IN')) AS accepted
		FROM events e
		LEFT JOIN event_rsvps er ON e.event_id = er.event_rsvp_event_id AND er.event_rsvp_member_id <> ALL ($4::VARCHAR[])
		LEFT JOIN members c ON c.member_id = e.event_creator_id
		WHERE e.event_club_id = $1
		  AND e.event_time >= $2
		  AND e.event_time < $3
		GROUP BY e.event_id, c.member_id
		ORDER BY e.event_time ASC, e.event_id ASC
	`

	var events []WrappedEvent
	if err := d.db.SelectContext(ctx, &events, query, clubID, from, to, wrappedExcluded(excluded)); err != nil {
		return nil, fmt.Errorf("failed to get club wrapped events: %w", err)
	}
	return events, nil
}

// wrappedExcluded never returns NULL, because comparing with it would leave out everyone.
func wrappedExcluded(excluded []string) any {
	return pq.Array(append([]string{}, excluded...))
}

// GetClubWrappedMembers returns every member with an RSVP to a club event in [from, to), except for the excluded ones.
// onlyCA leaves out events that weren't created by a Community Ambassador.
// now decides which events have ended, so no-shows only count events that are over.
func (d *Database) GetClubWrappedMembers(ctx context.Context, clubID string, from time.Time, to time.Time, now time.Time, onlyCA bool, excluded []string) ([]WrappedMember, error) {
	query := `
		WITH first_check_ins AS (
			SELECT er.event_rsvp_member_id AS member_id, MIN(e.event_time) AS first_check_in
			FROM event_rsvps er
			JOIN events e ON er.event_rsvp_event_id = e.event_id
			WHERE e.event_club_id = $1
			  AND er.event_rsvp_status = 'CHECKED_IN'
			GROUP BY er.event_rsvp_member_id
		)
		SELECT
			m.member_id,
			m.member_username,
			m.member_display_name,
			m.member_avatar_url,
			COUNT(*) FILTER (WHERE er.event_rsvp_status = 'CHECKED_IN') AS check_ins,
			COUNT(*) FILTER (WHERE er.event_rsvp_status IN ('ACCEPTED', 'CHECKED_IN') AND e.event_end_time < $4) AS past_rsvps,
			COUNT(*) FILTER (WHERE er.event_rsvp_status = 'ACCEPTED' AND e.event_end_time < $4) AS no_shows,
			f.first_check_in
		FROM event_rsvps er
		JOIN events e ON er.event_rsvp_event_id = e.event_id
		JOIN members m ON er.event_rsvp_member_id = m.member_id
		LEFT JOIN first_check_ins f ON f.member_id = m.member_id
		WHERE e.event_club_id = $1
		  AND e.event_time >= $2
		  AND e.event_time < $3
		  AND m.member_id <> ALL ($5::VARCHAR[])
		  AND (NOT $6 OR e.event_created_by_community_ambassador)
		GROUP BY m.member_id, f.first_check_in
	`

	var members []WrappedMember
	if err := d.db.SelectContext(ctx, &members, query, clubID, from, to, now, wrappedExcluded(excluded), onlyCA); err != nil {
		return nil, fmt.Errorf("failed to get club wrapped members: %w", err)
	}
	return members, nil
}

// WrappedCheckIn is one check-in at a club event.
type WrappedCheckIn struct {
	MemberID string    `db:"event_rsvp_member_id"`
	EventID  string    `db:"event_rsvp_event_id"`
	Time     time.Time `db:"event_time"`
	ByCA     bool      `db:"event_created_by_community_ambassador"`
}

// GetClubWrappedCheckIns returns all check-ins at the club's events before to, the oldest first, without the ones of
// the excluded members.
func (d *Database) GetClubWrappedCheckIns(ctx context.Context, clubID string, to time.Time, excluded []string) ([]WrappedCheckIn, error) {
	query := `
		SELECT er.event_rsvp_member_id, er.event_rsvp_event_id, e.event_time, e.event_created_by_community_ambassador
		FROM event_rsvps er
		JOIN events e ON er.event_rsvp_event_id = e.event_id
		WHERE e.event_club_id = $1
		  AND e.event_time < $2
		  AND er.event_rsvp_status = 'CHECKED_IN'
		  AND er.event_rsvp_member_id <> ALL ($3::VARCHAR[])
		ORDER BY e.event_time ASC, e.event_id ASC, er.event_rsvp_member_id ASC
	`

	var checkIns []WrappedCheckIn
	if err := d.db.SelectContext(ctx, &checkIns, query, clubID, to, wrappedExcluded(excluded)); err != nil {
		return nil, fmt.Errorf("failed to get club wrapped check-ins: %w", err)
	}
	return checkIns, nil
}

// GetClubEventYears returns the years the club has events in, newest first.
func (d *Database) GetClubEventYears(ctx context.Context, clubID string) ([]int, error) {
	query := `
		SELECT DISTINCT EXTRACT(YEAR FROM event_time)::INT AS year
		FROM events
		WHERE event_club_id = $1
		ORDER BY year DESC
	`

	var years []int
	if err := d.db.SelectContext(ctx, &years, query, clubID); err != nil {
		return nil, fmt.Errorf("failed to get club event years: %w", err)
	}
	return years, nil
}

// WrappedMemberRSVP is one member's RSVP to a club event.
type WrappedMemberRSVP struct {
	Time                  time.Time `db:"event_time"`
	EndTime               time.Time `db:"event_end_time"`
	CampfireLiveEventName string    `db:"event_campfire_live_event_name"`
	Category              string    `db:"event_category"`
	ByCA                  bool      `db:"event_created_by_community_ambassador"`
	Status                string    `db:"event_rsvp_status"`
}

// GetClubWrappedMemberRSVPs returns all of a member's RSVPs to the club's events before to, oldest first.
// It starts with their first event, so the caller can tell since when they are around.
func (d *Database) GetClubWrappedMemberRSVPs(ctx context.Context, clubID string, memberID string, to time.Time) ([]WrappedMemberRSVP, error) {
	query := `
		SELECT e.event_time, e.event_end_time, e.event_campfire_live_event_name, e.event_category,
			e.event_created_by_community_ambassador, er.event_rsvp_status
		FROM event_rsvps er
		JOIN events e ON er.event_rsvp_event_id = e.event_id
		WHERE er.event_rsvp_member_id = $1
		  AND e.event_club_id = $2
		  AND e.event_time < $3
		ORDER BY e.event_time ASC, e.event_id ASC
	`

	var rsvps []WrappedMemberRSVP
	if err := d.db.SelectContext(ctx, &rsvps, query, memberID, clubID, to); err != nil {
		return nil, fmt.Errorf("failed to get club wrapped member rsvps: %w", err)
	}
	return rsvps, nil
}
