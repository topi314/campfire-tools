-- name: SearchMembersByText :many
-- ILIKE '%…%' uses the pg_trgm GIN indexes. Keep each predicate in its own UNION branch so Postgres can bitmap-scan
-- instead of seq-scanning members. Skip member_raw_json, search results only need display fields.
-- See Database.SearchMembers.
WITH hits AS (
    SELECT member_id, member_username, member_display_name, member_avatar_url, member_imported_at
    FROM members
    WHERE member_username <> ''
      AND member_username ILIKE sqlc.arg('like_pattern')::text ESCAPE '\'

    UNION

    SELECT member_id, member_username, member_display_name, member_avatar_url, member_imported_at
    FROM members
    WHERE member_display_name <> ''
      AND member_display_name ILIKE sqlc.arg('like_pattern')::text ESCAPE '\'

    UNION

    SELECT member_id, member_username, member_display_name, member_avatar_url, member_imported_at
    FROM members
    WHERE member_id = sqlc.arg('query')::text
)
SELECT
    member_id,
    member_username,
    member_display_name,
    member_avatar_url,
    member_imported_at,
    '{}'::jsonb AS member_raw_json
FROM hits
ORDER BY
    CASE
        WHEN lower(member_username) = lower(sqlc.arg('query')::text)
            OR lower(member_display_name) = lower(sqlc.arg('query')::text) THEN 0
        WHEN member_id = sqlc.arg('query')::text THEN 1
        WHEN starts_with(lower(member_username), lower(sqlc.arg('query')::text))
            OR starts_with(lower(member_display_name), lower(sqlc.arg('query')::text)) THEN 2
        WHEN starts_with(member_id, sqlc.arg('query')::text) THEN 3
        ELSE 4
    END,
    GREATEST(
        COALESCE(similarity(NULLIF(member_username, ''), sqlc.arg('query')::text), 0),
        COALESCE(similarity(NULLIF(member_display_name, ''), sqlc.arg('query')::text), 0)
    ) DESC,
    length(COALESCE(NULLIF(member_display_name, ''), NULLIF(member_username, ''), member_id)),
    COALESCE(NULLIF(member_display_name, ''), NULLIF(member_username, ''), member_id),
    member_id
LIMIT sqlc.arg('row_limit')::int;

-- name: GetMember :one
SELECT *
FROM members
WHERE member_id = $1;

-- name: UpsertMembers :exec
-- Inserts or updates the members given as parallel arrays. Empty strings (and '{}' raw JSON) don't overwrite stored
-- values. See Database.InsertMembers.
INSERT INTO members (member_id, member_username, member_display_name, member_avatar_url, member_imported_at, member_raw_json)
SELECT unnest(sqlc.arg('ids')::varchar[]),
       unnest(sqlc.arg('usernames')::varchar[]),
       unnest(sqlc.arg('display_names')::varchar[]),
       unnest(sqlc.arg('avatar_urls')::varchar[]),
       now(),
       unnest(sqlc.arg('raw_jsons')::jsonb[])
ON CONFLICT (member_id) DO UPDATE SET
    member_username = COALESCE(NULLIF(EXCLUDED.member_username, ''), members.member_username),
    member_display_name = COALESCE(NULLIF(EXCLUDED.member_display_name, ''), members.member_display_name),
    member_avatar_url = COALESCE(NULLIF(EXCLUDED.member_avatar_url, ''), members.member_avatar_url),
    member_imported_at = now(),
    member_raw_json = COALESCE(NULLIF(EXCLUDED.member_raw_json, '{}'), members.member_raw_json);

-- name: GetEventMembers :many
SELECT sqlc.embed(event_rsvps), sqlc.embed(members)
FROM event_rsvps
JOIN members ON event_rsvp_member_id = member_id
WHERE event_rsvp_event_id = $1
ORDER BY member_display_name, member_username, member_id;

-- name: GetEventMembersWithClubCheckIns :many
-- The members who accepted or checked in to an event, with their RSVP status and their all-time check-ins at the club
-- of the event. Counts the check-ins of the whole club once: looking them up per member reads the events of every other
-- club the members go to as well. See GetTopMembersByClub for the ANY(ARRAY(...)).
WITH event_members AS (
    SELECT event_er.event_rsvp_member_id AS member_id, event_er.event_rsvp_status
    FROM event_rsvps event_er
    WHERE event_er.event_rsvp_event_id = sqlc.arg('event_id')
    AND event_er.event_rsvp_status IN ('ACCEPTED', 'CHECKED_IN')
),
club_check_ins AS (
    SELECT er.event_rsvp_member_id AS member_id, COUNT(*) AS check_ins
    FROM events e
    JOIN event_rsvps er ON er.event_rsvp_event_id = e.event_id
    WHERE e.event_club_id = (SELECT this_e.event_club_id FROM events this_e WHERE this_e.event_id = sqlc.arg('event_id'))
    AND er.event_rsvp_status = 'CHECKED_IN'
    GROUP BY er.event_rsvp_member_id
)
SELECT sqlc.embed(m),
    em.event_rsvp_status,
    COALESCE(c.check_ins, 0)::bigint AS check_ins
FROM event_members em
JOIN members m ON m.member_id = em.member_id
LEFT JOIN club_check_ins c ON c.member_id = em.member_id
WHERE m.member_id = ANY(ARRAY(SELECT event_members.member_id FROM event_members))
ORDER BY m.member_display_name, m.member_username, m.member_id;

-- name: GetTopMembersByClub :many
-- sort: "check-ins" (default, also for unknown values), "check-ins-asc", "name", "name-desc".
-- A zero from/to, an empty creator or category means no filter. A negative row_limit means no limit.
-- Counts first and looks up only the members with a count: grouping the joined member rows was several times slower.
-- The ANY(ARRAY(...)) makes Postgres look the members up by their id; it can't guess how many members are counted
-- and would otherwise read all members.
WITH counts AS (
    SELECT er.event_rsvp_member_id AS member_id,
        (COUNT(*))::bigint AS accepted,
        (COUNT(*) FILTER (WHERE er.event_rsvp_status = 'CHECKED_IN'))::bigint AS check_ins
    FROM event_rsvps er
    JOIN events e ON er.event_rsvp_event_id = e.event_id
    WHERE e.event_club_id = sqlc.arg('event_club_id')
    AND er.event_rsvp_status IN ('ACCEPTED', 'CHECKED_IN')
    AND (sqlc.arg('from')::timestamp = '0001-01-01 00:00:00'::timestamp OR e.event_time >= sqlc.arg('from')::timestamp)
    AND (sqlc.arg('to')::timestamp = '0001-01-01 00:00:00'::timestamp OR e.event_time <= sqlc.arg('to')::timestamp)
    AND (NOT sqlc.arg('ca_only')::boolean OR e.event_created_by_community_ambassador = TRUE)
    AND (sqlc.arg('event_creator')::text = '' OR e.event_creator_id = sqlc.arg('event_creator')::text)
    AND (sqlc.arg('event_category')::text = '' OR e.event_category = sqlc.arg('event_category')::text)
    GROUP BY er.event_rsvp_member_id
)
SELECT sqlc.embed(m), counts.accepted, counts.check_ins
FROM counts
JOIN members m ON m.member_id = counts.member_id
WHERE m.member_id = ANY(ARRAY(SELECT counts.member_id FROM counts))
ORDER BY
    -- check-ins: check_ins DESC, accepted DESC, then display name, username, id
    CASE WHEN sqlc.arg('sort')::text NOT IN ('check-ins-asc', 'name', 'name-desc') THEN counts.check_ins END DESC,
    CASE WHEN sqlc.arg('sort')::text NOT IN ('check-ins-asc', 'name', 'name-desc') THEN counts.accepted END DESC,
    -- check-ins-asc: check_ins ASC, accepted ASC, then display name, username, id
    CASE WHEN sqlc.arg('sort')::text = 'check-ins-asc' THEN counts.check_ins END ASC,
    CASE WHEN sqlc.arg('sort')::text = 'check-ins-asc' THEN counts.accepted END ASC,
    -- name-desc: display name DESC, username DESC, id
    CASE WHEN sqlc.arg('sort')::text = 'name-desc' THEN m.member_display_name END DESC,
    CASE WHEN sqlc.arg('sort')::text = 'name-desc' THEN m.member_username END DESC,
    -- name: display name ASC, username ASC, id
    m.member_display_name ASC,
    m.member_username ASC,
    m.member_id
LIMIT CASE WHEN sqlc.arg('row_limit')::int < 0 THEN NULL ELSE sqlc.arg('row_limit')::int END;

-- name: GetClubTotalCheckInsAccepted :one
-- A zero from/to, an empty creator or category means no filter.
SELECT
    (COUNT(CASE WHEN er.event_rsvp_status = 'ACCEPTED' OR er.event_rsvp_status = 'CHECKED_IN' THEN 1 END))::bigint AS accepted,
    (COUNT(CASE WHEN er.event_rsvp_status = 'CHECKED_IN' THEN 1 END))::bigint AS check_ins
FROM event_rsvps er
JOIN events e ON er.event_rsvp_event_id = e.event_id
WHERE e.event_club_id = sqlc.arg('event_club_id')
AND (sqlc.arg('from')::timestamp = '0001-01-01 00:00:00'::timestamp OR e.event_time >= sqlc.arg('from')::timestamp)
AND (sqlc.arg('to')::timestamp = '0001-01-01 00:00:00'::timestamp OR e.event_time <= sqlc.arg('to')::timestamp)
AND (NOT sqlc.arg('ca_only')::boolean OR e.event_created_by_community_ambassador = TRUE)
AND (sqlc.arg('event_creator')::text = '' OR e.event_creator_id = sqlc.arg('event_creator')::text)
AND (sqlc.arg('event_category')::text = '' OR e.event_category = sqlc.arg('event_category')::text);

-- name: GetClubTotalCheckInsAcceptedExcludingLiveEventPatterns :one
-- Like GetClubTotalCheckInsAccepted, without the events whose live event name matches one of the ILIKE patterns.
-- No (or nil) patterns exclude nothing.
SELECT
    (COUNT(CASE WHEN er.event_rsvp_status = 'ACCEPTED' OR er.event_rsvp_status = 'CHECKED_IN' THEN 1 END))::bigint AS accepted,
    (COUNT(CASE WHEN er.event_rsvp_status = 'CHECKED_IN' THEN 1 END))::bigint AS check_ins
FROM event_rsvps er
JOIN events e ON er.event_rsvp_event_id = e.event_id
WHERE e.event_club_id = sqlc.arg('event_club_id')
AND (sqlc.arg('from')::timestamp = '0001-01-01 00:00:00'::timestamp OR e.event_time >= sqlc.arg('from')::timestamp)
AND (sqlc.arg('to')::timestamp = '0001-01-01 00:00:00'::timestamp OR e.event_time <= sqlc.arg('to')::timestamp)
AND (NOT sqlc.arg('ca_only')::boolean OR e.event_created_by_community_ambassador = TRUE)
AND (sqlc.arg('event_creator')::text = '' OR e.event_creator_id = sqlc.arg('event_creator')::text)
AND (sqlc.arg('event_category')::text = '' OR e.event_category = sqlc.arg('event_category')::text)
AND (COALESCE(cardinality(sqlc.arg('exclude_live_event_patterns')::text[]), 0) = 0
    OR NOT (e.event_campfire_live_event_name ILIKE ANY(sqlc.arg('exclude_live_event_patterns')::text[])));

-- name: GetEventCheckInAcceptedCounts :many
-- A zero from/to, an empty creator or category means no filter.
SELECT e.event_campfire_live_event_id, e.event_campfire_live_event_name, e.event_category,
    (COUNT(e.event_id))::bigint AS events,
    (COUNT(CASE WHEN er.event_rsvp_status = 'ACCEPTED' OR er.event_rsvp_status = 'CHECKED_IN' THEN 1 END))::bigint AS accepted,
    (COUNT(CASE WHEN er.event_rsvp_status = 'CHECKED_IN' THEN 1 END))::bigint AS check_ins
FROM events e
JOIN event_rsvps er ON e.event_id = er.event_rsvp_event_id
WHERE e.event_club_id = sqlc.arg('event_club_id')
AND (sqlc.arg('from')::timestamp = '0001-01-01 00:00:00'::timestamp OR e.event_time >= sqlc.arg('from')::timestamp)
AND (sqlc.arg('to')::timestamp = '0001-01-01 00:00:00'::timestamp OR e.event_time <= sqlc.arg('to')::timestamp)
AND (NOT sqlc.arg('ca_only')::boolean OR e.event_created_by_community_ambassador = TRUE)
AND (sqlc.arg('event_creator')::text = '' OR e.event_creator_id = sqlc.arg('event_creator')::text)
AND (sqlc.arg('event_category')::text = '' OR e.event_category = sqlc.arg('event_category')::text)
GROUP BY e.event_id;
