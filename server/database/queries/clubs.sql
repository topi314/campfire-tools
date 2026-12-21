-- name: GetClubs :many
-- sort "events" orders by the number of events first, anything else by name.
SELECT sqlc.embed(clubs), (COUNT(events.event_id))::bigint AS events
FROM clubs
LEFT JOIN events ON clubs.club_id = events.event_club_id
GROUP BY clubs.club_id, clubs.club_name
ORDER BY
    CASE WHEN sqlc.arg('sort')::text = 'events' THEN COUNT(events.event_id) END DESC,
    clubs.club_name ASC;

-- name: GetClubOptions :many
-- Just the id and name of every club, without the events join and the jsonb columns of GetClubs, which matters with
-- hundreds of clubs.
SELECT club_id, club_name
FROM clubs
ORDER BY club_name ASC;

-- name: GetClub :one
SELECT sqlc.embed(clubs), sqlc.embed(members)
FROM clubs
JOIN members ON clubs.club_creator_id = members.member_id
WHERE clubs.club_id = $1;

-- name: UpsertClub :exec
INSERT INTO clubs (club_id, club_name, club_avatar_url, club_creator_id, club_created_by_community_ambassador, club_raw_json, club_last_auto_event_imported_at)
VALUES ($1, $2, $3, $4, $5, $6, now())
ON CONFLICT (club_id) DO UPDATE SET
    club_name = EXCLUDED.club_name,
    club_avatar_url = EXCLUDED.club_avatar_url,
    club_creator_id = EXCLUDED.club_creator_id,
    club_created_by_community_ambassador = EXCLUDED.club_created_by_community_ambassador,
    club_imported_at = now(),
    club_raw_json = EXCLUDED.club_raw_json,
    club_last_auto_event_imported_at = now(),
    club_unavailable_at = NULL;

-- name: InsertClubIfMissing :exec
-- Stores a club only if it isn't stored yet. Unlike UpsertClub it leaves an existing club (and its auto import
-- schedule) untouched.
INSERT INTO clubs (club_id, club_name, club_avatar_url, club_creator_id, club_created_by_community_ambassador, club_raw_json, club_last_auto_event_imported_at)
VALUES ($1, $2, $3, $4, $5, $6, now())
ON CONFLICT (club_id) DO NOTHING;

-- name: UpdateClub :exec
UPDATE clubs
SET club_auto_event_import = sqlc.arg('auto_event_import'),
    club_verification_channel_id = sqlc.narg('verification_channel_id')
WHERE club_id = sqlc.arg('club_id');

-- name: UpdateClubLastAutoEventImported :exec
UPDATE clubs
SET club_last_auto_event_imported_at = now()
WHERE club_id = $1;

-- name: GetNextClubImport :one
SELECT *
FROM clubs
WHERE club_auto_event_import = TRUE AND club_unavailable_at IS NULL AND (club_last_auto_event_imported_at < now() - INTERVAL '1 hour')
ORDER BY club_last_auto_event_imported_at
LIMIT 1;

-- name: GetAutoImportClubRefs :many
-- The id and name of every club with auto import on that Campfire still knows, ordered by name.
SELECT club_id, club_name
FROM clubs
WHERE club_auto_event_import = TRUE AND club_unavailable_at IS NULL
ORDER BY club_name ASC;

-- name: GetClubEventCreators :many
SELECT DISTINCT members.*
FROM events
JOIN members ON events.event_creator_id = members.member_id
WHERE events.event_club_id = $1
ORDER BY members.member_username ASC;

-- name: MarkClubUnavailable :exec
UPDATE clubs SET club_unavailable_at = now() WHERE club_id = $1;
