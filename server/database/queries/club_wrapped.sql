-- GetClubWrappedEvents returns the club's events in [start_time, end_time) with their check-in and accepted counts.
-- The RSVPs of the excluded members are not counted. live_photo_url is the picture Campfire has for the live event,
-- the same for all events of a type.
-- name: GetClubWrappedEvents :many
SELECT
    e.event_id,
    e.event_name,
    e.event_cover_photo_url,
    COALESCE(e.event_raw_json->'campfireLiveEvent'->>'modalHeadingImageUrl', '')::text AS live_photo_url,
    e.event_time,
    e.event_end_time,
    e.event_campfire_live_event_name,
    e.event_category,
    e.event_created_by_community_ambassador,
    e.event_address,
    e.event_creator_id,
    COALESCE(c.member_username, '')::text AS creator_username,
    COALESCE(c.member_display_name, '')::text AS creator_display_name,
    COALESCE(c.member_avatar_url, '')::text AS creator_avatar_url,
    COUNT(er.event_rsvp_member_id) FILTER (WHERE er.event_rsvp_status = 'CHECKED_IN')::bigint AS check_ins,
    COUNT(er.event_rsvp_member_id) FILTER (WHERE er.event_rsvp_status IN ('ACCEPTED', 'CHECKED_IN'))::bigint AS accepted
FROM events e
-- A NULL list would leave out everyone, so it counts as empty.
LEFT JOIN event_rsvps er ON e.event_id = er.event_rsvp_event_id AND er.event_rsvp_member_id <> ALL (COALESCE(sqlc.arg(excluded)::VARCHAR[], '{}'))
LEFT JOIN members c ON c.member_id = e.event_creator_id
WHERE e.event_club_id = sqlc.arg(club)
  AND e.event_time >= sqlc.arg(start_time)
  AND e.event_time < sqlc.arg(end_time)
GROUP BY e.event_id, c.member_id
ORDER BY e.event_time ASC, e.event_id ASC;

-- GetClubWrappedMembers returns every member with an RSVP to a club event in [start_time, end_time), except for the
-- excluded ones. only_ca leaves out events that weren't created by a Community Ambassador. now_time decides which
-- events have ended, so past RSVPs and no-shows only count events that are over. first_check_in is the member's first
-- check-in at this club in any year, NULL without one.
-- name: GetClubWrappedMembers :many
WITH first_check_ins AS (
    -- The cast only gives MIN a type sqlc knows; event_time is a timestamp already.
    SELECT er.event_rsvp_member_id AS member_id, MIN(e.event_time)::timestamp AS first_check_in
    FROM event_rsvps er
    JOIN events e ON er.event_rsvp_event_id = e.event_id
    WHERE e.event_club_id = sqlc.arg(club)
      AND er.event_rsvp_status = 'CHECKED_IN'
    GROUP BY er.event_rsvp_member_id
)
SELECT
    m.member_id,
    m.member_username,
    m.member_display_name,
    m.member_avatar_url,
    COUNT(*) FILTER (WHERE er.event_rsvp_status = 'CHECKED_IN')::bigint AS check_ins,
    COUNT(*) FILTER (WHERE er.event_rsvp_status IN ('ACCEPTED', 'CHECKED_IN') AND e.event_end_time < sqlc.arg(now_time))::bigint AS past_rsvps,
    COUNT(*) FILTER (WHERE er.event_rsvp_status = 'ACCEPTED' AND e.event_end_time < sqlc.arg(now_time))::bigint AS no_shows,
    f.first_check_in
FROM event_rsvps er
JOIN events e ON er.event_rsvp_event_id = e.event_id
JOIN members m ON er.event_rsvp_member_id = m.member_id
LEFT JOIN first_check_ins f ON f.member_id = m.member_id
WHERE e.event_club_id = sqlc.arg(club)
  AND e.event_time >= sqlc.arg(start_time)
  AND e.event_time < sqlc.arg(end_time)
  AND m.member_id <> ALL (COALESCE(sqlc.arg(excluded)::VARCHAR[], '{}'))
  AND (NOT sqlc.arg(only_ca)::bool OR e.event_created_by_community_ambassador)
GROUP BY m.member_id, f.first_check_in;

-- GetClubWrappedCheckIns returns all check-ins at the club's events before end_time, the oldest first, without the
-- ones of the excluded members.
-- name: GetClubWrappedCheckIns :many
SELECT er.event_rsvp_member_id, er.event_rsvp_event_id, e.event_time, e.event_created_by_community_ambassador
FROM event_rsvps er
JOIN events e ON er.event_rsvp_event_id = e.event_id
WHERE e.event_club_id = sqlc.arg(club)
  AND e.event_time < sqlc.arg(end_time)
  AND er.event_rsvp_status = 'CHECKED_IN'
  AND er.event_rsvp_member_id <> ALL (COALESCE(sqlc.arg(excluded)::VARCHAR[], '{}'))
ORDER BY e.event_time ASC, e.event_id ASC, er.event_rsvp_member_id ASC;

-- GetClubEventYears returns the years the club has events in, newest first.
-- name: GetClubEventYears :many
SELECT DISTINCT EXTRACT(YEAR FROM event_time)::INT AS year
FROM events
WHERE event_club_id = $1
ORDER BY year DESC;

-- GetClubWrappedMemberRSVPs returns all of a member's RSVPs to the club's events before end_time, oldest first.
-- It starts with their first event, so the caller can tell since when they are around.
-- name: GetClubWrappedMemberRSVPs :many
SELECT e.event_time, e.event_end_time, e.event_campfire_live_event_name, e.event_category,
       e.event_created_by_community_ambassador, er.event_rsvp_status
FROM event_rsvps er
JOIN events e ON er.event_rsvp_event_id = e.event_id
WHERE er.event_rsvp_member_id = sqlc.arg(member)
  AND e.event_club_id = sqlc.arg(club)
  AND e.event_time < sqlc.arg(end_time)
ORDER BY e.event_time ASC, e.event_id ASC;
