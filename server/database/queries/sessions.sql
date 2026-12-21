-- name: GetSessionWithUser :one
SELECT s.session_id,
       s.session_created_at::timestamp AS session_created_at,
       s.session_expires_at,
       s.session_user_id::text         AS session_user_id,
       s.session_admin::bool           AS session_admin,
       sqlc.embed(u)
FROM sessions s
LEFT JOIN discord_users u ON s.session_user_id = u.discord_user_id
WHERE s.session_id = $1;

-- name: CreateSession :exec
INSERT INTO sessions (session_id, session_created_at, session_expires_at, session_user_id, session_admin)
VALUES (sqlc.arg(session_id), sqlc.arg(session_created_at)::timestamp, sqlc.arg(session_expires_at), sqlc.arg(session_user_id)::text, sqlc.arg(session_admin)::bool);

-- name: DeleteSession :exec
DELETE FROM sessions WHERE session_id = $1;

-- name: DeleteExpiredSessions :exec
DELETE FROM sessions WHERE session_expires_at < now();
