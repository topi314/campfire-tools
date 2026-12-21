-- name: GetRafflesByUserID :many
SELECT DISTINCT raffles.*
FROM raffles
LEFT JOIN raffle_users ON raffle_users.raffle_user_raffle_id = raffles.raffle_id
    AND raffle_users.raffle_user_user_id = sqlc.arg(user_id)
WHERE raffles.raffle_user_id = sqlc.arg(user_id)
    OR raffle_users.raffle_user_user_id IS NOT NULL
ORDER BY raffles.raffle_created_at DESC, raffles.raffle_id DESC;

-- name: GetRaffleByToken :one
SELECT * FROM raffles WHERE raffle_token = $1;

-- name: AppendRaffleEvents :exec
UPDATE raffles
SET raffle_events = (
    SELECT ARRAY(SELECT DISTINCT unnest(raffle_events || sqlc.arg(event_ids)::varchar[]))
)
WHERE raffle_id = sqlc.arg(raffle_id);

-- name: RemoveRaffleEvents :exec
UPDATE raffles
SET raffle_events = (
    SELECT ARRAY(
        SELECT e FROM unnest(raffle_events) AS e
        WHERE e <> ALL(sqlc.arg(event_ids)::varchar[])
    )
)
WHERE raffle_id = sqlc.arg(raffle_id);

-- name: UpdateRaffleSettings :exec
UPDATE raffles
SET raffle_title = sqlc.arg(title),
    raffle_winner_count = sqlc.arg(winner_count),
    raffle_only_checked_in = sqlc.arg(only_checked_in),
    raffle_single_entry = sqlc.arg(single_entry)
WHERE raffle_id = sqlc.arg(raffle_id);

-- name: InsertRaffle :one
INSERT INTO raffles (raffle_token, raffle_user_id, raffle_title, raffle_events, raffle_winner_count, raffle_only_checked_in, raffle_single_entry)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING raffle_id;

-- name: GetRaffleWinners :many
SELECT
    sqlc.embed(raffle_winners),
    sqlc.embed(members),
    (
        SELECT COUNT(*)
        FROM event_rsvps
        WHERE event_rsvp_event_id = ANY(raffle_events)
        AND event_rsvp_member_id = raffle_winner_member_id
        AND event_rsvp_status = 'CHECKED_IN'
    ) AS check_ins,
    (
        SELECT COUNT(*)
        FROM event_rsvps
        WHERE event_rsvp_event_id = ANY(raffle_events)
        AND event_rsvp_member_id = raffle_winner_member_id
        AND event_rsvp_status IN ('CHECKED_IN', 'ACCEPTED')
    ) AS accepted,
    discord_users.discord_user_id AS marker_id,
    discord_users.discord_user_username AS marker_username,
    discord_users.discord_user_display_name AS marker_display_name,
    discord_users.discord_user_avatar_url AS marker_avatar_url
FROM raffle_winners
JOIN members ON raffle_winner_member_id = member_id
JOIN raffles ON raffle_winner_raffle_id = raffle_id
LEFT JOIN discord_users ON discord_users.discord_user_id = raffle_winners.raffle_winner_confirmed_by
WHERE raffle_winner_raffle_id = $1
ORDER BY raffle_winner_created_at DESC;

-- name: DeleteCurrentRaffleWinner :exec
DELETE FROM raffle_winners
WHERE raffle_winner_raffle_id = sqlc.arg(raffle_id)
  AND raffle_winner_member_id = sqlc.arg(winner_member_id)
  AND raffle_winner_confirmed = FALSE
  AND raffle_winner_past = FALSE;

-- name: DeleteNotConfirmedRaffleWinners :exec
DELETE FROM raffle_winners
WHERE raffle_winner_raffle_id = $1 AND raffle_winner_confirmed = FALSE;

-- name: InsertRaffleWinners :exec
INSERT INTO raffle_winners (raffle_winner_raffle_id, raffle_winner_member_id)
SELECT sqlc.arg(raffle_id), unnest(sqlc.arg(winner_member_ids)::varchar[]);

-- name: ConfirmRaffleWinner :execrows
UPDATE raffle_winners
SET raffle_winner_confirmed = TRUE,
    raffle_winner_confirmed_by = NULLIF(sqlc.arg(user_id)::varchar, ''),
    raffle_winner_confirmed_at = now()
WHERE raffle_winner_raffle_id = sqlc.arg(raffle_id)
    AND raffle_winner_member_id = sqlc.arg(winner_member_id)
    AND raffle_winner_confirmed = FALSE
    AND raffle_winner_past = FALSE;

-- name: UnconfirmRaffleWinner :execrows
UPDATE raffle_winners
SET raffle_winner_confirmed = FALSE,
    raffle_winner_confirmed_by = NULL,
    raffle_winner_confirmed_at = NULL,
    raffle_winner_past = FALSE
WHERE raffle_winner_raffle_id = sqlc.arg(raffle_id)
    AND raffle_winner_member_id = sqlc.arg(winner_member_id)
    AND raffle_winner_confirmed = TRUE;

-- name: GetRaffleConfirmState :one
SELECT
    members.member_display_name,
    raffle_winners.raffle_winner_confirmed,
    raffle_winners.raffle_winner_past,
    raffle_winners.raffle_winner_confirmed_at,
    discord_users.discord_user_display_name AS marker_display_name,
    discord_users.discord_user_username AS marker_username
FROM members
LEFT JOIN raffle_winners ON raffle_winners.raffle_winner_member_id = members.member_id
    AND raffle_winners.raffle_winner_raffle_id = sqlc.arg(raffle_id)
LEFT JOIN discord_users ON discord_users.discord_user_id = raffle_winners.raffle_winner_confirmed_by
WHERE members.member_id = sqlc.arg(winner_member_id);

-- name: AddRaffleUser :exec
INSERT INTO raffle_users (raffle_user_raffle_id, raffle_user_user_id)
VALUES (sqlc.arg(raffle_id), sqlc.arg(user_id))
ON CONFLICT DO NOTHING;

-- name: IsRaffleUser :one
SELECT EXISTS(
    SELECT 1
    FROM raffle_users
    WHERE raffle_user_raffle_id = sqlc.arg(raffle_id)
    AND raffle_user_user_id = sqlc.arg(user_id)
);

-- name: GetRaffleUsers :many
SELECT discord_users.*
FROM raffle_users
JOIN discord_users ON discord_users.discord_user_id = raffle_users.raffle_user_user_id
WHERE raffle_users.raffle_user_raffle_id = $1
ORDER BY discord_users.discord_user_display_name ASC, discord_users.discord_user_username ASC;

-- name: MarkRaffleWinnersAsPast :exec
UPDATE raffle_winners
SET raffle_winner_past = TRUE
WHERE raffle_winner_raffle_id = $1;

-- The queries of a draw, see Database.RunRaffleDraw.

-- name: LockRaffle :exec
SELECT raffle_id FROM raffles WHERE raffle_id = $1 FOR UPDATE;

-- name: GetRaffleWinnersForDraw :many
SELECT *
FROM raffle_winners
WHERE raffle_winner_raffle_id = $1;

-- name: DeleteCurrentRaffleWinners :exec
DELETE FROM raffle_winners
WHERE raffle_winner_raffle_id = $1
    AND raffle_winner_confirmed = FALSE
    AND raffle_winner_past = FALSE;

-- name: MarkCurrentRaffleWinnersAsPast :exec
UPDATE raffle_winners
SET raffle_winner_past = TRUE
WHERE raffle_winner_raffle_id = $1
    AND raffle_winner_past = FALSE;

-- name: AddRaffleWinner :exec
INSERT INTO raffle_winners (raffle_winner_raffle_id, raffle_winner_member_id)
VALUES (sqlc.arg(raffle_id), sqlc.arg(winner_member_id))
ON CONFLICT DO NOTHING;
