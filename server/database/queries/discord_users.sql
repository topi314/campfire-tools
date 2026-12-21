-- name: UpsertDiscordUser :exec
INSERT INTO discord_users (discord_user_id, discord_user_username, discord_user_display_name, discord_user_avatar_url)
VALUES ($1, $2, $3, $4)
ON CONFLICT (discord_user_id) DO UPDATE
SET discord_user_username = EXCLUDED.discord_user_username,
    discord_user_display_name = EXCLUDED.discord_user_display_name,
    discord_user_avatar_url = EXCLUDED.discord_user_avatar_url,
    discord_user_imported_at = now();

-- name: AddDiscordUserPinnedClub :exec
-- New pins go to the end.
INSERT INTO discord_user_pinned_clubs (discord_user_pinned_club_user_id, discord_user_pinned_club_club_id, discord_user_pinned_club_position)
VALUES (
    sqlc.arg('user_id')::varchar,
    sqlc.arg('pinned_club_id'),
    (SELECT COALESCE(MAX(discord_user_pinned_club_position), 0) + 1 FROM discord_user_pinned_clubs WHERE discord_user_pinned_club_user_id = sqlc.arg('user_id')::varchar)
)
ON CONFLICT DO NOTHING;

-- name: RemoveDiscordUserPinnedClub :exec
DELETE FROM discord_user_pinned_clubs
WHERE discord_user_pinned_club_user_id = sqlc.arg('user_id') AND discord_user_pinned_club_club_id = sqlc.arg('pinned_club_id');

-- name: GetDiscordUserPinnedClubs :many
SELECT discord_user_pinned_club_club_id
FROM discord_user_pinned_clubs
WHERE discord_user_pinned_club_user_id = $1
ORDER BY discord_user_pinned_club_position, discord_user_pinned_club_pinned_at;

-- name: MovePinnedClubsBehind :exec
-- Moves the pinned clubs of a user that aren't in club_ids behind the ones that are, in their old order.
-- See Database.SetDiscordUserPinnedClubOrder.
UPDATE discord_user_pinned_clubs
SET discord_user_pinned_club_position = cardinality(sqlc.arg('club_ids')::varchar[]) + discord_user_pinned_club_position
WHERE discord_user_pinned_club_user_id = sqlc.arg('user_id')
  AND NOT discord_user_pinned_club_club_id = ANY (sqlc.arg('club_ids')::varchar[]);

-- name: SetPinnedClubPositions :exec
-- Gives the pinned clubs of a user the positions of their club_ids, starting at 1.
UPDATE discord_user_pinned_clubs p
SET discord_user_pinned_club_position = o.position
FROM unnest(sqlc.arg('club_ids')::varchar[]) WITH ORDINALITY AS o(club_id, position)
WHERE p.discord_user_pinned_club_user_id = sqlc.arg('user_id')
  AND p.discord_user_pinned_club_club_id = o.club_id;
