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
-- The members with the given RSVP status at an event, each with their all-time check-ins at the club of the event.
SELECT sqlc.embed(m),
    (COUNT(club_e.event_id))::bigint AS check_ins
FROM members m
JOIN event_rsvps er ON m.member_id = er.event_rsvp_member_id
JOIN events e ON e.event_id = er.event_rsvp_event_id
LEFT JOIN event_rsvps club_er
    ON club_er.event_rsvp_member_id = m.member_id
    AND club_er.event_rsvp_status = 'CHECKED_IN'
LEFT JOIN events club_e
    ON club_e.event_id = club_er.event_rsvp_event_id
    AND club_e.event_club_id = e.event_club_id
WHERE er.event_rsvp_event_id = sqlc.arg('event_id')
    AND er.event_rsvp_status = sqlc.arg('status')
GROUP BY m.member_id
ORDER BY m.member_display_name, m.member_username, m.member_id;

-- name: GetTopMembersByClub :many
-- sort: "check-ins" (default, also for unknown values), "check-ins-asc", "name", "name-desc".
-- A zero from/to, an empty creator or category means no filter. A negative row_limit means no limit.
SELECT sqlc.embed(m),
    (COUNT(CASE WHEN er.event_rsvp_status = 'ACCEPTED' or er.event_rsvp_status = 'CHECKED_IN' THEN 1 END))::bigint AS accepted,
    (COUNT(CASE WHEN er.event_rsvp_status = 'CHECKED_IN' THEN 1 END))::bigint AS check_ins
FROM event_rsvps er
JOIN events e ON er.event_rsvp_event_id = e.event_id
JOIN members m ON er.event_rsvp_member_id = m.member_id
WHERE e.event_club_id = sqlc.arg('event_club_id')
AND (sqlc.arg('from')::timestamp = '0001-01-01 00:00:00'::timestamp OR e.event_time >= sqlc.arg('from')::timestamp)
AND (sqlc.arg('to')::timestamp = '0001-01-01 00:00:00'::timestamp OR e.event_time <= sqlc.arg('to')::timestamp)
AND (NOT sqlc.arg('ca_only')::boolean OR e.event_created_by_community_ambassador = TRUE)
AND (sqlc.arg('event_creator')::text = '' OR e.event_creator_id = sqlc.arg('event_creator')::text)
AND (sqlc.arg('event_category')::text = '' OR e.event_category = sqlc.arg('event_category')::text)
GROUP BY m.member_id, m.member_username, m.member_display_name, m.member_avatar_url
HAVING COUNT(CASE WHEN er.event_rsvp_status = 'ACCEPTED' OR er.event_rsvp_status = 'CHECKED_IN' THEN 1 END) > 0
ORDER BY
    -- check-ins: check_ins DESC, accepted DESC, then display name, username, id
    CASE WHEN sqlc.arg('sort')::text NOT IN ('check-ins-asc', 'name', 'name-desc')
        THEN COUNT(CASE WHEN er.event_rsvp_status = 'CHECKED_IN' THEN 1 END) END DESC,
    CASE WHEN sqlc.arg('sort')::text NOT IN ('check-ins-asc', 'name', 'name-desc')
        THEN COUNT(CASE WHEN er.event_rsvp_status = 'ACCEPTED' or er.event_rsvp_status = 'CHECKED_IN' THEN 1 END) END DESC,
    -- check-ins-asc: check_ins ASC, accepted ASC, then display name, username, id
    CASE WHEN sqlc.arg('sort')::text = 'check-ins-asc'
        THEN COUNT(CASE WHEN er.event_rsvp_status = 'CHECKED_IN' THEN 1 END) END ASC,
    CASE WHEN sqlc.arg('sort')::text = 'check-ins-asc'
        THEN COUNT(CASE WHEN er.event_rsvp_status = 'ACCEPTED' or er.event_rsvp_status = 'CHECKED_IN' THEN 1 END) END ASC,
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
