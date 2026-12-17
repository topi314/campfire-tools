package database

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"

	"github.com/topi314/campfire-tools/internal/eventcategory"
)

func (d *Database) InsertEvents(ctx context.Context, events []Event) error {
	return d.inTx(ctx, func(tx *sqlx.Tx) error {
		return insertEvents(ctx, tx, events)
	})
}

// ImportEvent writes an event with its members and RSVPs in one transaction,
// so an event is never stored as finished without the RSVPs that came with it.
func (d *Database) ImportEvent(ctx context.Context, event Event, members []Member, rsvps []EventRSVP) error {
	return d.inTx(ctx, func(tx *sqlx.Tx) error {
		if err := insertMembers(ctx, tx, members); err != nil {
			return err
		}
		if err := insertEvents(ctx, tx, []Event{event}); err != nil {
			return err
		}
		return insertEventRSVPs(ctx, tx, rsvps)
	})
}

// insertEvents keeps the category an event already has, so one somebody picked isn't lost. Only NoEvent is replaced,
// because the live event may have been linked after the first import.
func insertEvents(ctx context.Context, tx *sqlx.Tx, events []Event) error {
	query := `
		INSERT INTO events (
            event_id, event_name, event_details, event_address, event_location, event_creator_id, event_cover_photo_url, 
			event_time, event_end_time, event_finished, event_discord_interested, event_created_by_community_ambassador, 
			event_campfire_live_event_id, event_campfire_live_event_name, event_category, event_club_id, event_imported_at, event_raw_json, event_last_auto_imported_at
    	)
		VALUES (
	        :event_id, :event_name, :event_details, :event_address, :event_location, :event_creator_id, :event_cover_photo_url, 
			:event_time, :event_end_time, :event_finished, :event_discord_interested, :event_created_by_community_ambassador, 
			:event_campfire_live_event_id, :event_campfire_live_event_name, :event_category, :event_club_id, now(), :event_raw_json, now()
        )
		ON CONFLICT (event_id) DO UPDATE SET
			event_name = EXCLUDED.event_name,
			event_details = EXCLUDED.event_details,
			event_address = EXCLUDED.event_address,
			event_location = EXCLUDED.event_location,
			event_creator_id = EXCLUDED.event_creator_id,
			event_cover_photo_url = EXCLUDED.event_cover_photo_url,
			event_time = EXCLUDED.event_time,
			event_end_time = EXCLUDED.event_end_time,
			event_finished = EXCLUDED.event_finished,
			event_discord_interested = EXCLUDED.event_discord_interested,
			event_created_by_community_ambassador = EXCLUDED.event_created_by_community_ambassador,
			event_campfire_live_event_id = EXCLUDED.event_campfire_live_event_id,
			event_campfire_live_event_name = EXCLUDED.event_campfire_live_event_name,
			event_category = COALESCE(NULLIF(NULLIF(events.event_category, ''), '` + eventcategory.NoEvent + `'), EXCLUDED.event_category),
			event_club_id = EXCLUDED.event_club_id,
			event_imported_at = now(),
			event_raw_json = EXCLUDED.event_raw_json,
			event_last_auto_imported_at = now(),
			event_unavailable_at = NULL
	`

	if _, err := tx.NamedExecContext(ctx, query, events); err != nil {
		return fmt.Errorf("failed to update event: %w", err)
	}

	return nil
}

func (d *Database) DeleteEvent(ctx context.Context, eventID string) error {
	query := `
		DELETE FROM events
		WHERE event_id = $1
	`

	if _, err := d.db.ExecContext(ctx, query, eventID); err != nil {
		return fmt.Errorf("failed to delete event: %w", err)
	}

	return nil
}

func (d *Database) GetEvent(ctx context.Context, eventID string) (*EventWithCreator, error) {
	query := `
		SELECT events.*, members.*
		FROM events
		JOIN members ON events.event_creator_id = members.member_id
		WHERE events.event_id = $1
	`

	var event EventWithCreator
	if err := d.db.GetContext(ctx, &event, query, eventID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("event not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get event: %w", err)
	}

	return &event, nil
}

// GetStoredEventIDs returns which of the given event IDs are already stored.
func (d *Database) GetStoredEventIDs(ctx context.Context, eventIDs []string) ([]string, error) {
	var ids []string
	if err := d.db.SelectContext(ctx, &ids, `SELECT event_id FROM events WHERE event_id = ANY($1)`, pq.Array(eventIDs)); err != nil {
		return nil, fmt.Errorf("failed to get stored event ids: %w", err)
	}
	return ids, nil
}

func (d *Database) MarkEventUnavailable(ctx context.Context, eventID string) error {
	if _, err := d.db.ExecContext(ctx, `UPDATE events SET event_unavailable_at = now() WHERE event_id = $1`, eventID); err != nil {
		return fmt.Errorf("failed to mark event unavailable: %w", err)
	}
	return nil
}

func (d *Database) GetEvents(ctx context.Context, clubID string, from time.Time, to time.Time, caOnly bool, eventCreator string, eventCategory string) ([]EventWithCheckIns, error) {
	query := `
		SELECT events.*, 
			COUNT(event_rsvp_member_id) FILTER (WHERE event_rsvp_status = 'ACCEPTED' OR event_rsvp_status = 'CHECKED_IN') AS accepted,
			COUNT(event_rsvp_member_id) FILTER (WHERE event_rsvp_status = 'CHECKED_IN') AS check_ins
		FROM events
		LEFT JOIN event_rsvps ON event_id = event_rsvp_event_id WHERE event_club_id = $1
		AND ($2 = '0001-01-01 00:00:00'::timestamp OR event_time >= $2)
		AND ($3 = '0001-01-01 00:00:00'::timestamp OR event_time <= $3)
		AND (NOT $4 OR event_created_by_community_ambassador = TRUE)
		AND ($5 = '' OR event_creator_id = $5)
		AND ($6 = '' OR event_category = $6)
		GROUP BY event_id, event_time, event_name
		ORDER BY event_time DESC, event_name DESC
	`

	var events []EventWithCheckIns
	if err := d.db.SelectContext(ctx, &events, query, clubID, from, to, caOnly, eventCreator, eventCategory); err != nil {
		return nil, fmt.Errorf("failed to get events in range: %w", err)
	}

	return events, nil
}

func (d *Database) GetUpcomingClubEvents(ctx context.Context, clubID string) ([]EventWithCheckIns, error) {
	query := `
		SELECT e.*,
			COALESCE(r.accepted, 0) AS accepted,
			COALESCE(r.check_ins, 0) AS check_ins
		FROM events e
		LEFT JOIN LATERAL (
			SELECT
				COUNT(*) AS accepted,
				COUNT(*) FILTER (WHERE event_rsvp_status = 'CHECKED_IN') AS check_ins
			FROM event_rsvps
			WHERE event_rsvp_event_id = e.event_id
			AND event_rsvp_status IN ('ACCEPTED', 'CHECKED_IN')
		) r ON true
		WHERE e.event_club_id = $1
		AND e.event_end_time >= now()
		ORDER BY e.event_time ASC, e.event_name ASC
	`

	var events []EventWithCheckIns
	if err := d.db.SelectContext(ctx, &events, query, clubID); err != nil {
		return nil, fmt.Errorf("failed to get upcoming club events: %w", err)
	}

	return events, nil
}

func (d *Database) GetAllEvents(ctx context.Context) ([]Event, error) {
	query := `
		SELECT * FROM events
		ORDER BY event_time DESC, event_name DESC
	`

	var events []Event
	if err := d.db.SelectContext(ctx, &events, query); err != nil {
		return nil, fmt.Errorf("failed to get all events: %w", err)
	}

	return events, nil
}

func (d *Database) GetBiggestCheckInEvent(ctx context.Context, clubID string, from time.Time, to time.Time, caOnly bool) (*EventWithCheckIns, error) {
	query := `
		SELECT e.*, 
			COUNT(er.event_rsvp_member_id) FILTER (WHERE er.event_rsvp_status = 'ACCEPTED' OR er.event_rsvp_status = 'CHECKED_IN') AS accepted,
			COUNT(er.event_rsvp_member_id) FILTER (WHERE er.event_rsvp_status = 'CHECKED_IN') AS check_ins
		FROM events e
		LEFT JOIN event_rsvps er ON e.event_id = er.event_rsvp_event_id
		WHERE e.event_club_id = $1
		AND ($2 = '0001-01-01 00:00:00'::timestamp OR e.event_time >= $2)
		AND ($3 = '0001-01-01 00:00:00'::timestamp OR e.event_time <= $3)
		AND (NOT $4 OR e.event_created_by_community_ambassador = TRUE)
		GROUP BY e.event_id, e.event_time, e.event_name
		ORDER BY check_ins DESC, e.event_time DESC, e.event_name DESC, e.event_id
		LIMIT 1
	`

	var event EventWithCheckIns
	if err := d.db.GetContext(ctx, &event, query, clubID, from, to, caOnly); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("no events found in range: %w", err)
		}
		return nil, fmt.Errorf("failed to get biggest check-in event: %w", err)
	}

	return &event, nil
}

func (d *Database) GetTopEventsByClub(ctx context.Context, clubID string, from time.Time, to time.Time, caOnly bool, eventCreator string, eventCategory string, sort string, limit int) ([]EventWithCheckIns, error) {
	orderBy := `check_ins DESC, accepted DESC, e.event_time DESC, e.event_name DESC, e.event_id`
	switch sort {
	case "check-ins-asc":
		orderBy = `check_ins ASC, accepted ASC, e.event_time DESC, e.event_name DESC, e.event_id`
	case "time":
		orderBy = `e.event_time DESC, e.event_name DESC, e.event_id`
	case "time-asc":
		orderBy = `e.event_time ASC, e.event_name ASC, e.event_id`
	case "name":
		orderBy = `e.event_name ASC, e.event_time DESC, e.event_id`
	case "name-desc":
		orderBy = `e.event_name DESC, e.event_time DESC, e.event_id`
	case "check-ins":
		// default
	}

	query := `
        SELECT
            e.*, 
            COUNT(er.event_rsvp_member_id) FILTER (WHERE er.event_rsvp_status = 'ACCEPTED' OR er.event_rsvp_status = 'CHECKED_IN') AS accepted,
            COUNT(er.event_rsvp_member_id) FILTER (WHERE er.event_rsvp_status = 'CHECKED_IN') AS check_ins
        FROM events e
        LEFT JOIN event_rsvps er ON e.event_id = er.event_rsvp_event_id
        WHERE e.event_club_id = $1
        AND ($2 = '0001-01-01 00:00:00'::timestamp OR e.event_time >= $2)
		AND ($3 = '0001-01-01 00:00:00'::timestamp OR e.event_time <= $3)
        AND (NOT $4 OR e.event_created_by_community_ambassador = TRUE)
        AND ($5 = '' OR e.event_creator_id = $5)
        AND ($6 = '' OR e.event_category = $6)
        GROUP BY e.event_id, e.event_time, e.event_name
        ORDER BY ` + orderBy + `
        LIMIT CASE WHEN $7 < 0 THEN NULL ELSE $7 END
	`

	var events []EventWithCheckIns
	if err := d.db.SelectContext(ctx, &events, query, clubID, from, to, caOnly, eventCreator, eventCategory, limit); err != nil {
		return nil, fmt.Errorf("failed to get top club events in range: %w", err)
	}

	return events, nil
}

func (d *Database) GetCheckedInClubEventsByMember(ctx context.Context, clubID string, memberID string) ([]Event, error) {
	query := `
		SELECT e.*
		FROM events e
		JOIN event_rsvps re ON e.event_id = re.event_rsvp_event_id
		WHERE e.event_club_id = $1 AND re.event_rsvp_member_id = $2 AND re.event_rsvp_status = 'CHECKED_IN'
		ORDER BY e.event_time DESC, e.event_name, e.event_id
    `

	var events []Event
	if err := d.db.SelectContext(ctx, &events, query, clubID, memberID); err != nil {
		return nil, fmt.Errorf("failed to get checked-in club events by user: %w", err)
	}

	return events, nil
}

func (d *Database) GetAcceptedClubEventsByMember(ctx context.Context, clubID string, memberID string) ([]Event, error) {
	query := `
		SELECT e.*
		FROM events e
		JOIN event_rsvps re ON e.event_id = re.event_rsvp_event_id
		WHERE e.event_club_id = $1 AND re.event_rsvp_member_id = $2 AND re.event_rsvp_status = 'ACCEPTED'
		ORDER BY e.event_time DESC, e.event_name, e.event_id
	`

	var events []Event
	if err := d.db.SelectContext(ctx, &events, query, clubID, memberID); err != nil {
		return nil, fmt.Errorf("failed to get accepted club events by user: %w", err)
	}

	return events, nil
}

func (d *Database) GetAcceptedEventsByMember(ctx context.Context, memberID string) ([]EventWithClub, error) {
	query := `
		SELECT e.*, c.*
		FROM events e
		JOIN event_rsvps re ON e.event_id = re.event_rsvp_event_id
		JOIN clubs c ON e.event_club_id = c.club_id
		WHERE re.event_rsvp_member_id = $1 AND re.event_rsvp_status = 'ACCEPTED'
		ORDER BY c.club_name, e.event_time DESC, e.event_name, e.event_id
	`

	var events []EventWithClub
	if err := d.db.SelectContext(ctx, &events, query, memberID); err != nil {
		return nil, fmt.Errorf("failed to get accepted events by member: %w", err)
	}

	return events, nil
}

func (d *Database) GetCheckedInEventsByMember(ctx context.Context, memberID string) ([]EventWithClub, error) {
	query := `
		SELECT e.*, c.*
		FROM events e
		JOIN event_rsvps re ON e.event_id = re.event_rsvp_event_id
		JOIN clubs c ON e.event_club_id = c.club_id
		WHERE re.event_rsvp_member_id = $1 AND re.event_rsvp_status = 'CHECKED_IN'
		ORDER BY c.club_name, e.event_time DESC, e.event_name, e.event_id
	`

	var events []EventWithClub
	if err := d.db.SelectContext(ctx, &events, query, memberID); err != nil {
		return nil, fmt.Errorf("failed to get checked-in events by member: %w", err)
	}

	return events, nil
}

func (d *Database) UpdateEventLastAutoImported(ctx context.Context, eventID string) error {
	query := `
		UPDATE events
		SET event_last_auto_imported_at = now()
		WHERE event_id = $1
	`

	if _, err := d.db.ExecContext(ctx, query, eventID); err != nil {
		return fmt.Errorf("failed to update event last auto imported: %w", err)
	}

	return nil
}

func (d *Database) UpdateEventCategory(ctx context.Context, eventID string, category string) error {
	query := `
		UPDATE events
		SET event_category = $2
		WHERE event_id = $1
	`

	if _, err := d.db.ExecContext(ctx, query, eventID, category); err != nil {
		return fmt.Errorf("failed to update event category: %w", err)
	}

	return nil
}

// outdatedEventCategory is a live event whose events are stored with a category that isn't right anymore.
type outdatedEventCategory struct {
	Category  string `db:"event_category"`
	EventName string `db:"event_campfire_live_event_name"`
	Events    int    `db:"events"`
}

func (d *Database) getOutdatedEventCategories(ctx context.Context) ([]outdatedEventCategory, error) {
	query := `
		SELECT event_category, event_campfire_live_event_name, COUNT(*) AS events
		FROM events
		WHERE event_category IN ($1, $2)
		AND event_campfire_live_event_name <> ''
		GROUP BY event_category, event_campfire_live_event_name
	`

	var stored []outdatedEventCategory
	if err := d.db.SelectContext(ctx, &stored, query, eventcategory.NoEvent, eventcategory.Other); err != nil {
		return nil, fmt.Errorf("failed to get outdated event categories: %w", err)
	}
	return slices.DeleteFunc(stored, func(o outdatedEventCategory) bool {
		return eventcategory.Correct(o.Category, o.EventName) == o.Category
	}), nil
}

// CountOutdatedEventCategories returns how many events FixEventCategories would change.
func (d *Database) CountOutdatedEventCategories(ctx context.Context) (int, error) {
	outdated, err := d.getOutdatedEventCategories(ctx)
	if err != nil {
		return 0, err
	}

	count := 0
	for _, o := range outdated {
		count += o.Events
	}
	return count, nil
}

// FixEventCategories corrects the stored categories, see eventcategory.Correct, and returns how many events it changed.
func (d *Database) FixEventCategories(ctx context.Context) (int, error) {
	outdated, err := d.getOutdatedEventCategories(ctx)
	if err != nil {
		return 0, err
	}
	if len(outdated) == 0 {
		return 0, nil
	}

	var before, names, after []string
	for _, o := range outdated {
		before = append(before, o.Category)
		names = append(names, o.EventName)
		after = append(after, eventcategory.Correct(o.Category, o.EventName))
	}

	res, err := d.db.ExecContext(ctx, `
		UPDATE events
		SET event_category = fixed.after
		FROM unnest($1::VARCHAR[], $2::VARCHAR[], $3::VARCHAR[]) AS fixed (before, name, after)
		WHERE event_category = fixed.before
		AND event_campfire_live_event_name = fixed.name
	`, pq.Array(before), pq.Array(names), pq.Array(after))
	if err != nil {
		return 0, fmt.Errorf("failed to fix event categories: %w", err)
	}
	updated, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("failed to count fixed event categories: %w", err)
	}

	return int(updated), nil
}

func (d *Database) GetClubEventCategories(ctx context.Context, clubID string) ([]string, error) {
	query := `
		SELECT DISTINCT event_category
		FROM events
		WHERE event_club_id = $1
		AND event_category <> ''
	`

	var categories []string
	if err := d.db.SelectContext(ctx, &categories, query, clubID); err != nil {
		return nil, fmt.Errorf("failed to get club event categories: %w", err)
	}

	return eventcategory.Sort(categories), nil
}

func (d *Database) GetNextUpdateEvent(ctx context.Context) (*Event, error) {
	// get the first event which has not finished yet and the club is set to auto import events
	query := `
			SELECT events.*
			FROM events
			JOIN clubs ON event_club_id = club_id
			WHERE event_finished = FALSE AND event_unavailable_at IS NULL AND club_unavailable_at IS NULL AND club_auto_event_import = TRUE AND event_last_auto_imported_at < now() - INTERVAL '1 hour'
			ORDER BY event_last_auto_imported_at, event_end_time
			LIMIT 1
		`

	var event Event
	if err := d.db.GetContext(ctx, &event, query); err != nil {
		return nil, fmt.Errorf("failed to get next event to update: %w", err)
	}

	return &event, nil
}
