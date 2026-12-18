-- name: DeleteSession :exec
DELETE FROM sessions WHERE session_id = $1;
