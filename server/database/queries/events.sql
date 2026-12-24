-- name: UpsertEvent :exec
-- Keeps the category an event already has, so one somebody picked isn't lost. Only 'No Event'
-- (eventcategory.NoEvent) is replaced, because the live event may have been linked after the first import.
INSERT INTO events (
    event_id, event_name, event_details, event_address, event_location, event_creator_id, event_cover_photo_url,
    event_time, event_end_time, event_finished, event_discord_interested, event_created_by_community_ambassador,
    event_campfire_live_event_id, event_campfire_live_event_name, event_category, event_club_id, event_imported_at, event_raw_json, event_last_auto_imported_at
)
VALUES (
    $1, $2, $3, $4, $5, $6, $7,
    $8, $9, $10, $11, $12,
    $13, $14, $15, $16, now(), $17, now()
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
    event_category = COALESCE(NULLIF(NULLIF(events.event_category, ''), 'No Event'), EXCLUDED.event_category),
    event_club_id = EXCLUDED.event_club_id,
    event_imported_at = now(),
    event_raw_json = EXCLUDED.event_raw_json,
    event_last_auto_imported_at = now(),
    event_unavailable_at = NULL;

-- name: DeleteEvent :exec
DELETE FROM events
WHERE event_id = $1;

-- name: GetEvent :one
SELECT sqlc.embed(events), sqlc.embed(members)
FROM events
JOIN members ON events.event_creator_id = members.member_id
WHERE events.event_id = $1;

-- name: GetStoredEventIDs :many
-- Which of the given event IDs are already stored.
SELECT event_id FROM events WHERE event_id = ANY(sqlc.arg('event_ids')::text[]);

-- name: MarkEventUnavailable :exec
UPDATE events SET event_unavailable_at = now() WHERE event_id = $1;

-- name: GetEvents :many
-- A zero from/to, an empty creator or category means no filter. With the raw JSON, for the API export; see
-- GetClubEventSummaries for lists.
SELECT sqlc.embed(e),
    COALESCE(r.accepted, 0)::bigint AS accepted,
    COALESCE(r.check_ins, 0)::bigint AS check_ins
FROM events e
LEFT JOIN LATERAL (
    SELECT
        (COUNT(*) FILTER (WHERE event_rsvp_status = 'ACCEPTED' OR event_rsvp_status = 'CHECKED_IN'))::bigint AS accepted,
        (COUNT(*) FILTER (WHERE event_rsvp_status = 'CHECKED_IN'))::bigint AS check_ins
    FROM event_rsvps
    WHERE event_rsvp_event_id = e.event_id
) r ON TRUE
WHERE e.event_club_id = sqlc.arg('event_club_id')
AND (sqlc.arg('from')::timestamp = '0001-01-01 00:00:00'::timestamp OR e.event_time >= sqlc.arg('from')::timestamp)
AND (sqlc.arg('to')::timestamp = '0001-01-01 00:00:00'::timestamp OR e.event_time <= sqlc.arg('to')::timestamp)
AND (NOT sqlc.arg('ca_only')::boolean OR e.event_created_by_community_ambassador = TRUE)
AND (sqlc.arg('event_creator')::text = '' OR e.event_creator_id = sqlc.arg('event_creator')::text)
AND (sqlc.arg('event_category')::text = '' OR e.event_category = sqlc.arg('event_category')::text)
ORDER BY e.event_time DESC, e.event_name DESC;

-- name: GetClubEventSummaries :many
-- The events of a club without their raw JSON, newest first.
SELECT sqlc.embed(e),
    COALESCE(r.accepted, 0)::bigint AS accepted,
    COALESCE(r.check_ins, 0)::bigint AS check_ins
FROM event_summaries e
LEFT JOIN LATERAL (
    SELECT
        (COUNT(*) FILTER (WHERE event_rsvp_status = 'ACCEPTED' OR event_rsvp_status = 'CHECKED_IN'))::bigint AS accepted,
        (COUNT(*) FILTER (WHERE event_rsvp_status = 'CHECKED_IN'))::bigint AS check_ins
    FROM event_rsvps
    WHERE event_rsvp_event_id = e.event_id
) r ON TRUE
WHERE e.event_club_id = $1
ORDER BY e.event_time DESC, e.event_name DESC;

-- name: GetUpcomingClubEvents :many
SELECT sqlc.embed(e),
    COALESCE(r.accepted, 0)::bigint AS accepted,
    COALESCE(r.check_ins, 0)::bigint AS check_ins
FROM events e
LEFT JOIN LATERAL (
    SELECT
        (COUNT(*))::bigint AS accepted,
        (COUNT(*) FILTER (WHERE event_rsvp_status = 'CHECKED_IN'))::bigint AS check_ins
    FROM event_rsvps
    WHERE event_rsvp_event_id = e.event_id
    AND event_rsvp_status IN ('ACCEPTED', 'CHECKED_IN')
) r ON true
WHERE e.event_club_id = $1
AND e.event_end_time >= now()
ORDER BY e.event_time ASC, e.event_name ASC;

-- name: GetBiggestCheckInEvent :one
SELECT sqlc.embed(e),
    COALESCE(r.accepted, 0)::bigint AS accepted,
    COALESCE(r.check_ins, 0)::bigint AS check_ins
FROM event_summaries e
LEFT JOIN LATERAL (
    SELECT
        (COUNT(*) FILTER (WHERE event_rsvp_status = 'ACCEPTED' OR event_rsvp_status = 'CHECKED_IN'))::bigint AS accepted,
        (COUNT(*) FILTER (WHERE event_rsvp_status = 'CHECKED_IN'))::bigint AS check_ins
    FROM event_rsvps
    WHERE event_rsvp_event_id = e.event_id
) r ON TRUE
WHERE e.event_club_id = sqlc.arg('event_club_id')
AND (sqlc.arg('from')::timestamp = '0001-01-01 00:00:00'::timestamp OR e.event_time >= sqlc.arg('from')::timestamp)
AND (sqlc.arg('to')::timestamp = '0001-01-01 00:00:00'::timestamp OR e.event_time <= sqlc.arg('to')::timestamp)
AND (NOT sqlc.arg('ca_only')::boolean OR e.event_created_by_community_ambassador = TRUE)
ORDER BY check_ins DESC, e.event_time DESC, e.event_name DESC, e.event_id
LIMIT 1;

-- name: GetTopEventsByClub :many
-- sort: "check-ins" (default, also for unknown values), "check-ins-asc", "time", "time-asc", "name", "name-desc".
-- A negative row_limit means no limit.
SELECT sqlc.embed(e),
    COALESCE(r.accepted, 0)::bigint AS accepted,
    COALESCE(r.check_ins, 0)::bigint AS check_ins
FROM event_summaries e
LEFT JOIN LATERAL (
    SELECT
        (COUNT(*) FILTER (WHERE event_rsvp_status = 'ACCEPTED' OR event_rsvp_status = 'CHECKED_IN'))::bigint AS accepted,
        (COUNT(*) FILTER (WHERE event_rsvp_status = 'CHECKED_IN'))::bigint AS check_ins
    FROM event_rsvps
    WHERE event_rsvp_event_id = e.event_id
) r ON TRUE
WHERE e.event_club_id = sqlc.arg('event_club_id')
AND (sqlc.arg('from')::timestamp = '0001-01-01 00:00:00'::timestamp OR e.event_time >= sqlc.arg('from')::timestamp)
AND (sqlc.arg('to')::timestamp = '0001-01-01 00:00:00'::timestamp OR e.event_time <= sqlc.arg('to')::timestamp)
AND (NOT sqlc.arg('ca_only')::boolean OR e.event_created_by_community_ambassador = TRUE)
AND (sqlc.arg('event_creator')::text = '' OR e.event_creator_id = sqlc.arg('event_creator')::text)
AND (sqlc.arg('event_category')::text = '' OR e.event_category = sqlc.arg('event_category')::text)
ORDER BY
    -- check-ins: check_ins DESC, accepted DESC, then time DESC, name DESC, id
    CASE WHEN sqlc.arg('sort')::text NOT IN ('check-ins-asc', 'time', 'time-asc', 'name', 'name-desc')
        THEN r.check_ins END DESC,
    CASE WHEN sqlc.arg('sort')::text NOT IN ('check-ins-asc', 'time', 'time-asc', 'name', 'name-desc')
        THEN r.accepted END DESC,
    -- check-ins-asc: check_ins ASC, accepted ASC, then time DESC, name DESC, id
    CASE WHEN sqlc.arg('sort')::text = 'check-ins-asc'
        THEN r.check_ins END ASC,
    CASE WHEN sqlc.arg('sort')::text = 'check-ins-asc'
        THEN r.accepted END ASC,
    -- time-asc: time ASC, name ASC, id
    CASE WHEN sqlc.arg('sort')::text = 'time-asc' THEN e.event_time END ASC,
    CASE WHEN sqlc.arg('sort')::text = 'time-asc' THEN e.event_name END ASC,
    -- name: name ASC, then time DESC, id
    CASE WHEN sqlc.arg('sort')::text = 'name' THEN e.event_name END ASC,
    -- name-desc: name DESC, then time DESC, id
    CASE WHEN sqlc.arg('sort')::text = 'name-desc' THEN e.event_name END DESC,
    -- time: time DESC, name DESC, id
    e.event_time DESC,
    e.event_name DESC,
    e.event_id
LIMIT CASE WHEN sqlc.arg('row_limit')::int < 0 THEN NULL ELSE sqlc.arg('row_limit')::int END;

-- name: GetCheckedInClubEventsByMember :many
-- Starts from the RSVPs of the member, with event_rsvps_member_id_status_idx.
SELECT e.*
FROM event_rsvps re
JOIN event_summaries e ON e.event_id = re.event_rsvp_event_id
WHERE re.event_rsvp_member_id = sqlc.arg('event_rsvp_member_id') AND re.event_rsvp_status = 'CHECKED_IN' AND e.event_club_id = sqlc.arg('event_club_id')
ORDER BY e.event_time DESC, e.event_name, e.event_id;

-- name: GetAcceptedClubEventsByMember :many
-- Starts from the RSVPs of the member, with event_rsvps_member_id_status_idx.
SELECT e.*
FROM event_rsvps re
JOIN event_summaries e ON e.event_id = re.event_rsvp_event_id
WHERE re.event_rsvp_member_id = sqlc.arg('event_rsvp_member_id') AND re.event_rsvp_status = 'ACCEPTED' AND e.event_club_id = sqlc.arg('event_club_id')
ORDER BY e.event_time DESC, e.event_name, e.event_id;

-- name: GetAcceptedEventsByMember :many
SELECT sqlc.embed(e), sqlc.embed(c)
FROM event_rsvps re
JOIN event_summaries e ON e.event_id = re.event_rsvp_event_id
JOIN clubs c ON e.event_club_id = c.club_id
WHERE re.event_rsvp_member_id = $1 AND re.event_rsvp_status = 'ACCEPTED'
ORDER BY c.club_name, e.event_time DESC, e.event_name, e.event_id;

-- name: GetCheckedInEventsByMember :many
SELECT sqlc.embed(e), sqlc.embed(c)
FROM event_rsvps re
JOIN event_summaries e ON e.event_id = re.event_rsvp_event_id
JOIN clubs c ON e.event_club_id = c.club_id
WHERE re.event_rsvp_member_id = $1 AND re.event_rsvp_status = 'CHECKED_IN'
ORDER BY c.club_name, e.event_time DESC, e.event_name, e.event_id;

-- name: UpdateEventLastAutoImported :exec
UPDATE events
SET event_last_auto_imported_at = now()
WHERE event_id = $1;

-- name: UpdateEventCategory :exec
UPDATE events
SET event_category = sqlc.arg('category')
WHERE event_id = sqlc.arg('event_id');

-- name: GetLiveEventCategoryCounts :many
-- How many events of each live event are stored with which category, see Database.FixEventCategories.
SELECT event_category, event_campfire_live_event_name, (COUNT(*))::bigint AS events
FROM events
WHERE event_campfire_live_event_name <> ''
GROUP BY event_category, event_campfire_live_event_name;

-- name: ReplaceEventCategories :execrows
-- Sets the category after[i] on the events of the live event names[i] stored with the category before[i].
UPDATE events
SET event_category = fixed.after
FROM (
    SELECT unnest(sqlc.arg('before')::VARCHAR[]) AS before,
           unnest(sqlc.arg('names')::VARCHAR[]) AS name,
           unnest(sqlc.arg('after')::VARCHAR[]) AS after
) AS fixed
WHERE event_category = fixed.before
AND event_campfire_live_event_name = fixed.name;

-- name: ListClubEventCategories :many
-- Unsorted, see Database.GetClubEventCategories.
SELECT DISTINCT event_category
FROM events
WHERE event_club_id = $1
AND event_category <> '';

-- name: GetNextUpdateEvent :one
-- The first event which has not finished yet of a club that auto imports its events.
-- Uses events_next_update_idx.
SELECT event_summaries.*
FROM event_summaries
JOIN clubs ON event_club_id = club_id
WHERE event_finished = FALSE AND event_unavailable_at IS NULL AND club_unavailable_at IS NULL AND club_auto_event_import = TRUE AND event_last_auto_imported_at < now() - INTERVAL '1 hour'
ORDER BY event_last_auto_imported_at, event_end_time
LIMIT 1;
