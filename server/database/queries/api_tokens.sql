-- name: CreateAPIToken :exec
INSERT INTO api_tokens (api_token_hash, api_token_prefix, api_token_comment)
VALUES ($1, $2, $3);

-- name: ListAPITokens :many
SELECT * FROM api_tokens ORDER BY api_token_revoked_at IS NOT NULL, api_token_created_at DESC;

-- name: ListAPITokenUsage :many
SELECT * FROM api_token_usage ORDER BY api_token_usage_count DESC, api_token_usage_path;

-- name: RevokeAPIToken :exec
UPDATE api_tokens
SET api_token_revoked_at = now()
WHERE api_token_id = $1 AND api_token_revoked_at IS NULL;

-- RegenerateAPIToken gives an active token a new secret, so the old one stops working. The comment and usage stay.
-- No row is changed when the token doesn't exist or was revoked.
-- name: RegenerateAPIToken :execrows
UPDATE api_tokens
SET api_token_hash = sqlc.arg(api_token_hash), api_token_prefix = sqlc.arg(api_token_prefix)
WHERE api_token_id = sqlc.arg(api_token_id) AND api_token_revoked_at IS NULL;

-- GetActiveAPIToken returns the token with the given hash, or no row when it doesn't exist or was revoked.
-- name: GetActiveAPIToken :one
SELECT *
FROM api_tokens
WHERE api_token_hash = $1 AND api_token_revoked_at IS NULL;

-- name: IncrementAPITokenUsage :exec
INSERT INTO api_token_usage (api_token_usage_token_id, api_token_usage_path, api_token_usage_count)
VALUES ($1, $2, 1)
ON CONFLICT (api_token_usage_token_id, api_token_usage_path) DO UPDATE
SET api_token_usage_count = api_token_usage.api_token_usage_count + 1,
    api_token_usage_last_used_at = now();
