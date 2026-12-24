-- name: UpsertEventRSVPs :exec
-- Inserts or updates the RSVPs given as parallel arrays. See Database.InsertEventRSVPs.
INSERT INTO event_rsvps (event_rsvp_event_id, event_rsvp_member_id, event_rsvp_status, event_rsvp_imported_at)
SELECT unnest(sqlc.arg('event_ids')::varchar[]),
       unnest(sqlc.arg('member_ids')::varchar[]),
       unnest(sqlc.arg('statuses')::varchar[]),
       now()
ON CONFLICT (event_rsvp_event_id, event_rsvp_member_id) DO UPDATE SET
    event_rsvp_status = EXCLUDED.event_rsvp_status,
    event_rsvp_imported_at = now();

-- name: GetLiveEventRSVPs :many
-- One row per (club, live event, member) for the given clubs and Campfire live event IDs. StatusRank is the member's
-- best status within that live event at that club (2 = checked in, 1 = accepted only, 0 otherwise). Members who
-- attended several meetups of the same live event at a club are counted once.
SELECT e.event_club_id,
       e.event_campfire_live_event_id AS live_event_id,
       sqlc.embed(m),
       MAX(CASE WHEN er.event_rsvp_status = 'CHECKED_IN' THEN 2
                WHEN er.event_rsvp_status = 'ACCEPTED'   THEN 1 ELSE 0 END)::int AS status_rank
FROM events e
JOIN event_rsvps er ON e.event_id = er.event_rsvp_event_id
JOIN members m ON er.event_rsvp_member_id = m.member_id
WHERE e.event_club_id = ANY(sqlc.arg('club_ids')::text[]) AND e.event_campfire_live_event_id = ANY(sqlc.arg('live_event_ids')::text[])
GROUP BY e.event_club_id, e.event_campfire_live_event_id, m.member_id;

-- name: GetEventRSVPCounts :one
-- accepted counts the members who checked in as well.
SELECT COUNT(*)::bigint AS accepted,
    (COUNT(*) FILTER (WHERE event_rsvp_status = 'CHECKED_IN'))::bigint AS check_ins
FROM event_rsvps
WHERE event_rsvp_event_id = $1
AND event_rsvp_status IN ('ACCEPTED', 'CHECKED_IN');
