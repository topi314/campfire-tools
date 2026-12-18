-- name: AddWhitelistedUser :exec
INSERT INTO whitelisted_users (whitelisted_user_id, whitelisted_user_note, whitelisted_user_added_by)
VALUES ($1, $2, $3)
ON CONFLICT (whitelisted_user_id) DO UPDATE
SET whitelisted_user_note = EXCLUDED.whitelisted_user_note;

-- SeedWhitelistedUsers inserts the given user IDs without overwriting existing entries.
-- name: SeedWhitelistedUsers :execrows
INSERT INTO whitelisted_users (whitelisted_user_id)
SELECT unnest(sqlc.arg(user_ids)::VARCHAR[])
ON CONFLICT DO NOTHING;

-- name: RemoveWhitelistedUser :exec
DELETE FROM whitelisted_users
WHERE whitelisted_user_id = $1;

-- name: IsUserWhitelisted :one
SELECT EXISTS (
    SELECT 1
    FROM whitelisted_users
    WHERE whitelisted_user_id = $1
);

-- name: GetWhitelistedUsers :many
SELECT sqlc.embed(whitelisted_users),
       COALESCE(u.discord_user_username, '')::text     AS discord_user_username,
       COALESCE(u.discord_user_display_name, '')::text AS discord_user_display_name,
       COALESCE(u.discord_user_avatar_url, '')::text   AS discord_user_avatar_url,
       COALESCE(a.discord_user_display_name, '')::text AS added_by_name
FROM whitelisted_users
LEFT JOIN discord_users u ON u.discord_user_id = whitelisted_user_id
LEFT JOIN discord_users a ON a.discord_user_id = whitelisted_user_added_by
ORDER BY whitelisted_user_added_at;
