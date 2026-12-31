-- name: InsertHandoutSession :one
INSERT INTO handout_sessions (handout_session_token, handout_session_secret, handout_session_name, handout_session_club_id, handout_session_created_by,
                              handout_session_starts_at, handout_session_ends_at, handout_session_static_qr,
                              handout_session_qr_interval, handout_session_qr_valid, handout_session_ask_name,
                              handout_session_max_per_address, handout_session_event_id, handout_session_follow_event,
                              handout_session_recognize)
VALUES (sqlc.arg(token), sqlc.arg(secret), sqlc.arg(name), sqlc.narg(club), sqlc.arg(created_by), sqlc.arg(starts_at), sqlc.arg(ends_at),
        sqlc.arg(static_qr), sqlc.arg(qr_interval), sqlc.arg(qr_valid), sqlc.arg(ask_name), sqlc.arg(max_per_address),
        sqlc.narg(event), sqlc.arg(follow_event), sqlc.arg(recognize))
RETURNING handout_session_id;

-- InsertHandoutSessionRewards adds the rewards to a session, each with how many codes one person gets (same order,
-- same length).
-- name: InsertHandoutSessionRewards :exec
INSERT INTO handout_session_rewards (handout_session_reward_session_id, handout_session_reward_reward_id, handout_session_reward_codes_per_person)
SELECT sqlc.arg(session_id)::bigint, unnest(sqlc.arg(reward_ids)::bigint[]), unnest(sqlc.arg(codes_per_person)::int[])
ON CONFLICT DO NOTHING;

-- GetHandoutSession returns a session of the user with the number of people who claimed codes.
-- name: GetHandoutSession :one
SELECT sqlc.embed(handout_sessions),
       (SELECT COUNT(*) FROM handout_claims WHERE handout_claim_session_id = handout_session_id)::bigint AS claims
FROM handout_sessions
WHERE handout_session_id = sqlc.arg(id) AND handout_session_created_by = sqlc.arg(user_id);

-- name: GetHandoutSessions :many
SELECT sqlc.embed(handout_sessions),
       (SELECT COUNT(*) FROM handout_claims WHERE handout_claim_session_id = handout_session_id)::bigint AS claims
FROM handout_sessions
WHERE handout_session_created_by = sqlc.arg(user_id)
ORDER BY handout_session_ends_at > now() DESC, handout_session_starts_at DESC, handout_session_id DESC;

-- name: GetHandoutSessionByToken :one
SELECT *
FROM handout_sessions
WHERE handout_session_token = $1;

-- LockHandoutSession holds the session row, so one person can't claim twice with requests at the same time.
-- name: LockHandoutSession :exec
SELECT handout_session_id
FROM handout_sessions
WHERE handout_session_id = $1
FOR UPDATE;

-- The queries that change the times of a session take now from the server, so the times they write and the status the
-- server works out come from the same clock, even when the database's runs a bit ahead.

-- StopHandoutSession ends a session of the user now, paused or not, and unties it from the times of its event. A session that hasn't started yet starts now too, so
-- it never ends before it starts. No row is changed when it has ended already.
-- name: StopHandoutSession :execrows
UPDATE handout_sessions
SET handout_session_ends_at   = sqlc.arg(now)::timestamptz,
    handout_session_follow_event = false,
    handout_session_paused_at = NULL,
    handout_session_starts_at = LEAST(handout_session_starts_at, sqlc.arg(now)::timestamptz)
WHERE handout_session_id = sqlc.arg(id) AND handout_session_created_by = sqlc.arg(user_id) AND handout_session_ends_at > sqlc.arg(now)::timestamptz;

-- SetHandoutSessionPaused pauses a session of the user or lets it go on. No row is changed when it has ended, or is
-- paused or going on already.
-- name: SetHandoutSessionPaused :execrows
UPDATE handout_sessions
SET handout_session_paused_at = CASE WHEN sqlc.arg(paused)::bool THEN sqlc.arg(now)::timestamptz END
WHERE handout_session_id = sqlc.arg(id) AND handout_session_created_by = sqlc.arg(user_id) AND handout_session_ends_at > sqlc.arg(now)::timestamptz
  AND (handout_session_paused_at IS NULL) = sqlc.arg(paused)::bool;

-- ExtendHandoutSession unties a session of the user from the times of its event and moves the end of a session of the user minutes later, counted from now when it has ended
-- already, which opens it again. No row is changed when the end would be more than 7 days from now.
-- name: ExtendHandoutSession :execrows
UPDATE handout_sessions
SET handout_session_follow_event = false,
    handout_session_ends_at = GREATEST(handout_session_ends_at, sqlc.arg(now)::timestamptz) + make_interval(mins => sqlc.arg(minutes)::int)
WHERE handout_session_id = sqlc.arg(id) AND handout_session_created_by = sqlc.arg(user_id)
  AND GREATEST(handout_session_ends_at, sqlc.arg(now)::timestamptz) + make_interval(mins => sqlc.arg(minutes)::int) <= sqlc.arg(now)::timestamptz + interval '7 days';

-- UpdateHandoutSession saves the settings of a session. Its rewards are saved with DeleteHandoutSessionRewards and
-- InsertHandoutSessionRewards.
-- name: UpdateHandoutSession :exec
UPDATE handout_sessions
SET handout_session_name        = sqlc.arg(name),
    handout_session_club_id     = sqlc.narg(club),
    handout_session_ask_name    = sqlc.arg(ask_name),
    handout_session_max_per_address = sqlc.arg(max_per_address),
    handout_session_event_id    = sqlc.narg(event),
    handout_session_follow_event = sqlc.arg(follow_event),
    handout_session_recognize   = sqlc.arg(recognize),
    handout_session_static_qr   = sqlc.arg(static_qr),
    handout_session_qr_interval = sqlc.arg(qr_interval),
    handout_session_qr_valid    = sqlc.arg(qr_valid),
    handout_session_starts_at   = sqlc.arg(starts_at),
    handout_session_ends_at     = sqlc.arg(ends_at)
WHERE handout_session_id = sqlc.arg(id);

-- name: DeleteHandoutSessionRewards :exec
DELETE FROM handout_session_rewards
WHERE handout_session_reward_session_id = $1;

-- name: DeleteHandoutSession :execrows
DELETE FROM handout_sessions
WHERE handout_session_id = sqlc.arg(id) AND handout_session_created_by = sqlc.arg(user_id);

-- GetHandoutSessionRewards returns the rewards of a session with the number of codes left. claimable is false for a
-- reward that was archived, or that the creator of the session can't reach anymore, like one that isn't shared with them
-- now: people don't get its codes then.
-- name: GetHandoutSessionRewards :many
SELECT reward_id,
       reward_name,
       reward_description,
       reward_expires_at,
       handout_session_reward_codes_per_person,
       (reward_archived_at IS NULL AND (
           reward_created_by = handout_session_created_by
           OR EXISTS (SELECT 1 FROM reward_members
                      WHERE reward_member_reward_id = reward_id AND reward_member_discord_user_id = handout_session_created_by)
       ))::bool AS claimable,
       (SELECT COUNT(*) FROM reward_codes WHERE reward_code_reward_id = reward_id AND reward_code_redeemed_at IS NULL)::bigint AS codes_left,
       (SELECT COUNT(*) FROM reward_codes
        JOIN handout_claims ON handout_claim_id = reward_code_handout_claim_id
        WHERE reward_code_reward_id = reward_id AND handout_claim_session_id = sqlc.arg(session_id))::bigint AS codes_claimed
FROM handout_session_rewards
JOIN rewards ON reward_id = handout_session_reward_reward_id
JOIN handout_sessions ON handout_session_id = handout_session_reward_session_id
WHERE handout_session_reward_session_id = sqlc.arg(session_id)
ORDER BY reward_name, reward_id;

-- name: GetHandoutClaimByTags :one
SELECT *
FROM handout_claims
WHERE handout_claim_session_id = sqlc.arg(session_id) AND handout_claim_tag = ANY(sqlc.arg(tags)::text[])
ORDER BY handout_claim_created_at
LIMIT 1;

-- GetLastHandoutClaimName returns the Trainername a device gave last, in any session, so it isn't asked again.
-- name: GetLastHandoutClaimName :one
SELECT handout_claim_username
FROM handout_claims
WHERE handout_claim_tag = ANY(sqlc.arg(tags)::text[]) AND handout_claim_username <> ''
ORDER BY handout_claim_created_at DESC
LIMIT 1;

-- name: GetHandoutClaimByFingerprint :one
SELECT *
FROM handout_claims
WHERE handout_claim_session_id = sqlc.arg(session_id) AND handout_claim_fingerprint = sqlc.arg(fingerprint)
ORDER BY handout_claim_created_at
LIMIT 1;

-- name: InsertHandoutClaim :one
INSERT INTO handout_claims (handout_claim_session_id, handout_claim_tag, handout_claim_fingerprint, handout_claim_address, handout_claim_username)
VALUES (sqlc.arg(session_id), sqlc.arg(tag), sqlc.arg(fingerprint), sqlc.arg(address), sqlc.arg(username))
RETURNING *;

-- CountHandoutClaimsByAddress counts the claims of a session from one network address.
-- name: CountHandoutClaimsByAddress :one
SELECT COUNT(*)::int
FROM handout_claims
WHERE handout_claim_session_id = sqlc.arg(session_id) AND handout_claim_address = sqlc.arg(address);

-- name: GetHandoutClaims :many
SELECT *
FROM handout_claims
WHERE handout_claim_session_id = $1
ORDER BY handout_claim_created_at DESC, handout_claim_id DESC;

-- ClaimRewardCodes hands out up to count codes of a reward nobody got yet to a claim, the newest first like the
-- hand-out page.
-- name: ClaimRewardCodes :execrows
UPDATE reward_codes
SET reward_code_redeemed_at       = now(),
    reward_code_handout_claim_id = sqlc.arg(claim_id)
WHERE reward_code_id IN (
    SELECT free.reward_code_id
    FROM reward_codes AS free
    WHERE free.reward_code_reward_id = sqlc.arg(reward_id) AND free.reward_code_redeemed_at IS NULL
    ORDER BY free.reward_code_imported_at DESC, free.reward_code_id DESC
    LIMIT sqlc.arg(count)::int
    FOR UPDATE SKIP LOCKED
);

-- GetHandoutClaimCodes returns the codes the claims got, with their rewards.
-- name: GetHandoutClaimCodes :many
SELECT reward_code_handout_claim_id::bigint AS claim_id,
       reward_code_id,
       reward_code_code,
       reward_id AS code_reward_id,
       reward_name,
       reward_description,
       reward_expires_at
FROM reward_codes
JOIN rewards ON reward_id = reward_code_reward_id
WHERE reward_code_handout_claim_id = ANY(sqlc.arg(claim_ids)::bigint[])
ORDER BY reward_name, reward_id, reward_code_id;
