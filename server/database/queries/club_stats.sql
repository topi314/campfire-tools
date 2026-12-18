-- name: GetClubStatsTotals :one
SELECT
    (SELECT COUNT(*) FROM events ev WHERE ev.event_club_id = sqlc.arg('event_club_id'))::bigint AS events,
    (SELECT COUNT(DISTINCT er.event_rsvp_member_id)
     FROM event_rsvps er
     JOIN events e ON er.event_rsvp_event_id = e.event_id
     WHERE e.event_club_id = sqlc.arg('event_club_id'))::bigint AS unique_participants,
    (SELECT COUNT(*)
     FROM event_rsvps er
     JOIN events e ON er.event_rsvp_event_id = e.event_id
     WHERE e.event_club_id = sqlc.arg('event_club_id'))::bigint AS total_rsvps,
    (SELECT COUNT(*)
     FROM event_rsvps er
     JOIN events e ON er.event_rsvp_event_id = e.event_id
     WHERE e.event_club_id = sqlc.arg('event_club_id') AND er.event_rsvp_status = 'CHECKED_IN')::bigint AS total_check_ins,
    (SELECT COUNT(*)
     FROM event_rsvps er
     JOIN events e ON er.event_rsvp_event_id = e.event_id
     WHERE e.event_club_id = sqlc.arg('event_club_id') AND er.event_rsvp_status = 'ACCEPTED')::bigint AS total_accepted,
    (SELECT COUNT(*)
     FROM event_rsvps er
     JOIN events e ON er.event_rsvp_event_id = e.event_id
     WHERE e.event_club_id = sqlc.arg('event_club_id') AND er.event_rsvp_status = 'DECLINED')::bigint AS total_declined,
    COALESCE((SELECT MIN(ev.event_time) FROM events ev WHERE ev.event_club_id = sqlc.arg('event_club_id')), '0001-01-01'::timestamp)::timestamp AS first_event_date,
    COALESCE((SELECT MAX(ev.event_time) FROM events ev WHERE ev.event_club_id = sqlc.arg('event_club_id')), '0001-01-01'::timestamp)::timestamp AS last_event_date;

-- name: GetClubStatsEvents :many
SELECT
    sqlc.embed(e),
    (COUNT(er.event_rsvp_member_id) FILTER (WHERE er.event_rsvp_status = 'ACCEPTED'))::bigint AS accepted,
    (COUNT(er.event_rsvp_member_id) FILTER (WHERE er.event_rsvp_status = 'CHECKED_IN'))::bigint AS check_ins,
    (COUNT(er.event_rsvp_member_id) FILTER (WHERE er.event_rsvp_status = 'DECLINED'))::bigint AS declined,
    (COUNT(er.event_rsvp_member_id))::bigint AS rsvps
FROM events e
LEFT JOIN event_rsvps er ON e.event_id = er.event_rsvp_event_id
WHERE e.event_club_id = $1
GROUP BY e.event_id
ORDER BY e.event_time ASC, e.event_name ASC, e.event_id ASC;

-- name: GetClubStatsMonthly :many
WITH monthly AS (
    SELECT
        to_char(date_trunc('month', e.event_time), 'YYYY-MM') AS month,
        (COUNT(DISTINCT e.event_id))::bigint AS events,
        (COUNT(er.event_rsvp_member_id) FILTER (WHERE er.event_rsvp_status = 'CHECKED_IN'))::bigint AS check_ins,
        (COUNT(er.event_rsvp_member_id))::bigint AS rsvps
    FROM events e
    LEFT JOIN event_rsvps er ON e.event_id = er.event_rsvp_event_id
    WHERE e.event_club_id = $1
    GROUP BY date_trunc('month', e.event_time)
),
new_participants AS (
    SELECT
        to_char(date_trunc('month', first_seen), 'YYYY-MM') AS month,
        (COUNT(*))::bigint AS new_participants
    FROM (
        SELECT er.event_rsvp_member_id, MIN(e.event_time) AS first_seen
        FROM event_rsvps er
        JOIN events e ON er.event_rsvp_event_id = e.event_id
        WHERE e.event_club_id = $1
        GROUP BY er.event_rsvp_member_id
    ) member_first
    GROUP BY date_trunc('month', first_seen)
)
SELECT
    m.month::text AS month,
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
