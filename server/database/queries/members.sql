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
-- club the members go to as well. See GetClubMembersPage for the ANY(ARRAY(...)).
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

-- name: GetClubMembersPage :many
-- One page of the members who accepted or checked in to the events of a club.
-- sort: "name", "accepted", "check-ins", "rate"; anything else is the rank. Members that are equal keep the rank order.
-- The rank and the club_ totals count all members of the events filter, matches only the ones the search finds.
-- A zero from/to, an empty creator, category or search means no filter.
-- Counts first and looks up only the members with a count: grouping the joined member rows was several times slower.
-- The ANY(ARRAY(...)) makes Postgres look the members up by their id; it can't guess how many members are counted
-- and would otherwise read all members.
WITH counts AS (
    SELECT er.event_rsvp_member_id AS member_id,
        COUNT(*) AS accepted,
        COUNT(*) FILTER (WHERE er.event_rsvp_status = 'CHECKED_IN') AS check_ins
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
),
ranked AS MATERIALIZED (
    SELECT counts.member_id, counts.accepted, counts.check_ins,
        n.member_username AS username,
        COALESCE(NULLIF(n.member_display_name, ''), NULLIF(n.member_username, ''), n.member_id) AS shown_name,
        ROW_NUMBER() OVER (
            ORDER BY counts.check_ins DESC, counts.accepted DESC, n.member_display_name, n.member_username, n.member_id
        ) AS member_rank
    FROM counts
    JOIN members n ON n.member_id = counts.member_id
    WHERE n.member_id = ANY(ARRAY(SELECT counts.member_id FROM counts))
),
page AS (
    SELECT ranked.*,
        COUNT(*) OVER () AS matches,
        ROW_NUMBER() OVER (
            ORDER BY
                CASE WHEN sqlc.arg('sort')::text = 'name' AND NOT sqlc.arg('sort_desc')::boolean THEN lower(shown_name) END ASC,
                CASE WHEN sqlc.arg('sort')::text = 'name' AND sqlc.arg('sort_desc')::boolean THEN lower(shown_name) END DESC,
                CASE sqlc.arg('sort')::text
                    WHEN 'accepted' THEN accepted::float8
                    WHEN 'check-ins' THEN check_ins::float8
                    WHEN 'rate' THEN check_ins::float8 / accepted
                    ELSE 0
                END * CASE WHEN sqlc.arg('sort_desc')::boolean THEN -1 ELSE 1 END,
                member_rank
        ) AS place
    FROM ranked
    WHERE sqlc.arg('search')::text = ''
        OR strpos(lower(shown_name), lower(sqlc.arg('search')::text)) > 0
        OR strpos(lower(username), lower(sqlc.arg('search')::text)) > 0
        OR ranked.member_id = sqlc.arg('search')::text
)
SELECT sqlc.embed(m),
    page.member_rank::bigint AS member_rank,
    page.accepted::bigint AS accepted,
    page.check_ins::bigint AS check_ins,
    page.matches::bigint AS matches,
    (SELECT COUNT(*) FROM ranked)::bigint AS club_members,
    (SELECT SUM(ranked.accepted) FROM ranked)::bigint AS club_accepted,
    (SELECT SUM(ranked.check_ins) FROM ranked)::bigint AS club_check_ins
FROM page
JOIN members m ON m.member_id = page.member_id
WHERE page.place > sqlc.arg('row_offset')::int
AND page.place <= sqlc.arg('row_offset')::int + sqlc.arg('row_limit')::int
ORDER BY page.place;

-- name: GetClubMemberTotals :one
-- The totals of GetClubMembersPage, for when its search finds nobody.
WITH counts AS (
    SELECT COUNT(*) AS accepted,
        COUNT(*) FILTER (WHERE er.event_rsvp_status = 'CHECKED_IN') AS check_ins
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
SELECT COUNT(*)::bigint AS members,
    COALESCE(SUM(accepted), 0)::bigint AS accepted,
    COALESCE(SUM(check_ins), 0)::bigint AS check_ins
FROM counts;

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
