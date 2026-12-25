-- name: GetClubStatsTotals :one
-- Reads the RSVPs of the club once for all counts.
WITH club_events AS (
    SELECT event_id, event_time
    FROM events
    WHERE event_club_id = sqlc.arg('event_club_id')
),
rsvps AS (
    SELECT
        COUNT(DISTINCT er.event_rsvp_member_id) AS unique_participants,
        COUNT(*) AS total_rsvps,
        COUNT(*) FILTER (WHERE er.event_rsvp_status = 'CHECKED_IN') AS total_check_ins,
        COUNT(*) FILTER (WHERE er.event_rsvp_status = 'ACCEPTED') AS total_accepted,
        COUNT(*) FILTER (WHERE er.event_rsvp_status = 'DECLINED') AS total_declined
    FROM event_rsvps er
    JOIN club_events ce ON er.event_rsvp_event_id = ce.event_id
)
SELECT
    (SELECT COUNT(*) FROM club_events)::bigint AS events,
    rsvps.unique_participants::bigint AS unique_participants,
    rsvps.total_rsvps::bigint AS total_rsvps,
    rsvps.total_check_ins::bigint AS total_check_ins,
    rsvps.total_accepted::bigint AS total_accepted,
    rsvps.total_declined::bigint AS total_declined,
    COALESCE((SELECT MIN(event_time) FROM club_events), '0001-01-01'::timestamp)::timestamp AS first_event_date,
    COALESCE((SELECT MAX(event_time) FROM club_events), '0001-01-01'::timestamp)::timestamp AS last_event_date
FROM rsvps;

-- name: GetClubStatsEvents :many
SELECT
    sqlc.embed(e),
    COALESCE(r.accepted, 0)::bigint AS accepted,
    COALESCE(r.check_ins, 0)::bigint AS check_ins,
    COALESCE(r.declined, 0)::bigint AS declined,
    COALESCE(r.rsvps, 0)::bigint AS rsvps
FROM event_summaries e
LEFT JOIN LATERAL (
    SELECT
        COUNT(*) FILTER (WHERE event_rsvp_status = 'ACCEPTED') AS accepted,
        COUNT(*) FILTER (WHERE event_rsvp_status = 'CHECKED_IN') AS check_ins,
        COUNT(*) FILTER (WHERE event_rsvp_status = 'DECLINED') AS declined,
        COUNT(*) AS rsvps
    FROM event_rsvps
    WHERE event_rsvp_event_id = e.event_id
) r ON TRUE
WHERE e.event_club_id = $1
ORDER BY e.event_time ASC, e.event_name ASC, e.event_id ASC;

-- name: GetClubStatsMonthly :many
-- Reads the RSVPs of the club once, for the monthly counts and for the month each member came first.
WITH club_rsvps AS (
    SELECT e.event_id, date_trunc('month', e.event_time) AS month, e.event_time, er.event_rsvp_member_id, er.event_rsvp_status
    FROM events e
    LEFT JOIN event_rsvps er ON e.event_id = er.event_rsvp_event_id
    WHERE e.event_club_id = $1
),
monthly AS (
    SELECT
        month,
        (COUNT(DISTINCT event_id))::bigint AS events,
        (COUNT(event_rsvp_member_id) FILTER (WHERE event_rsvp_status = 'CHECKED_IN'))::bigint AS check_ins,
        (COUNT(event_rsvp_member_id))::bigint AS rsvps
    FROM club_rsvps
    GROUP BY month
),
new_participants AS (
    SELECT first_month AS month, (COUNT(*))::bigint AS new_participants
    FROM (
        SELECT event_rsvp_member_id, date_trunc('month', MIN(event_time)) AS first_month
        FROM club_rsvps
        WHERE event_rsvp_member_id IS NOT NULL
        GROUP BY event_rsvp_member_id
    ) member_first
    GROUP BY first_month
)
SELECT
    (to_char(m.month, 'YYYY-MM'))::text AS month,
    m.events,
    m.check_ins,
    m.rsvps,
    COALESCE(np.new_participants, 0)::bigint AS new_participants
FROM monthly m
LEFT JOIN new_participants np ON m.month = np.month
ORDER BY m.month ASC;

-- name: GetClubMemberCheckInCounts :many
SELECT
    er.event_rsvp_member_id,
    (COUNT(*) FILTER (WHERE er.event_rsvp_status = 'CHECKED_IN'))::bigint AS check_ins
FROM event_rsvps er
JOIN events e ON er.event_rsvp_event_id = e.event_id
WHERE e.event_club_id = $1
GROUP BY er.event_rsvp_member_id
HAVING COUNT(*) FILTER (WHERE er.event_rsvp_status = 'CHECKED_IN') > 0;

-- name: GetClubMemberMonths :many
-- How many members checked in per month, and how many of them for the first time ever at the club. The events filter
-- only decides who is counted: somebody who came to another kind of event before isn't new.
-- A zero from/to, an empty creator or category means no filter.
WITH member_months AS (
    SELECT er.event_rsvp_member_id,
        date_trunc('month', e.event_time) AS month,
        MIN(date_trunc('month', e.event_time)) OVER (PARTITION BY er.event_rsvp_member_id) AS first_month,
        BOOL_OR(
            (sqlc.arg('from')::timestamp = '0001-01-01 00:00:00'::timestamp OR e.event_time >= sqlc.arg('from')::timestamp)
            AND (sqlc.arg('to')::timestamp = '0001-01-01 00:00:00'::timestamp OR e.event_time <= sqlc.arg('to')::timestamp)
            AND (NOT sqlc.arg('ca_only')::boolean OR e.event_created_by_community_ambassador = TRUE)
            AND (sqlc.arg('event_creator')::text = '' OR e.event_creator_id = sqlc.arg('event_creator')::text)
            AND (sqlc.arg('event_category')::text = '' OR e.event_category = sqlc.arg('event_category')::text)
        ) AS counted
    FROM event_rsvps er
    JOIN events e ON er.event_rsvp_event_id = e.event_id
    WHERE e.event_club_id = sqlc.arg('event_club_id')
    AND er.event_rsvp_status = 'CHECKED_IN'
    GROUP BY er.event_rsvp_member_id, date_trunc('month', e.event_time)
)
SELECT to_char(month, 'YYYY-MM')::text AS month,
    COUNT(*)::bigint AS members,
    (COUNT(*) FILTER (WHERE month = first_month))::bigint AS new_members
FROM member_months
WHERE counted
GROUP BY member_months.month
ORDER BY member_months.month;

-- name: GetClubMemberFrequency :one
-- How many members checked in how often. A zero from/to, an empty creator or category means no filter.
WITH counts AS (
    SELECT COUNT(*) AS check_ins
    FROM event_rsvps er
    JOIN events e ON er.event_rsvp_event_id = e.event_id
    WHERE e.event_club_id = sqlc.arg('event_club_id')
    AND er.event_rsvp_status = 'CHECKED_IN'
    AND (sqlc.arg('from')::timestamp = '0001-01-01 00:00:00'::timestamp OR e.event_time >= sqlc.arg('from')::timestamp)
    AND (sqlc.arg('to')::timestamp = '0001-01-01 00:00:00'::timestamp OR e.event_time <= sqlc.arg('to')::timestamp)
    AND (NOT sqlc.arg('ca_only')::boolean OR e.event_created_by_community_ambassador = TRUE)
    AND (sqlc.arg('event_creator')::text = '' OR e.event_creator_id = sqlc.arg('event_creator')::text)
    AND (sqlc.arg('event_category')::text = '' OR e.event_category = sqlc.arg('event_category')::text)
    GROUP BY er.event_rsvp_member_id
)
SELECT (COUNT(*) FILTER (WHERE check_ins = 1))::bigint AS once,
    (COUNT(*) FILTER (WHERE check_ins BETWEEN 2 AND 5))::bigint AS up_to_5,
    (COUNT(*) FILTER (WHERE check_ins BETWEEN 6 AND 10))::bigint AS up_to_10,
    (COUNT(*) FILTER (WHERE check_ins BETWEEN 11 AND 25))::bigint AS up_to_25,
    (COUNT(*) FILTER (WHERE check_ins > 25))::bigint AS more
FROM counts;
