-- name: InsertCampfireToken :exec
INSERT INTO campfire_tokens (campfire_token_token, campfire_token_expires_at, campfire_token_email)
VALUES ($1, $2, $3);

-- name: GetCampfireTokens :many
SELECT * FROM campfire_tokens ORDER BY campfire_token_expires_at DESC;

-- GetNextCampfireToken returns the token that expires first after the given time.
-- name: GetNextCampfireToken :one
SELECT * FROM campfire_tokens WHERE campfire_token_expires_at > sqlc.arg(after) ORDER BY campfire_token_expires_at LIMIT 1;

-- DeleteExpiredCampfireTokens removes the expired tokens and returns them.
-- name: DeleteExpiredCampfireTokens :many
DELETE FROM campfire_tokens WHERE campfire_token_expires_at < now() RETURNING *;
