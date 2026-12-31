-- GetReward returns a reward the user created or that is shared with them, with its code counts.
-- name: GetReward :one
SELECT sqlc.embed(rewards),
       COUNT(reward_codes.reward_code_id)::bigint          AS total_codes,
       COUNT(reward_codes.reward_code_redeemed_at)::bigint AS redeemed_codes
FROM rewards
LEFT JOIN reward_codes ON reward_code_reward_id = reward_id
LEFT JOIN reward_members ON reward_member_reward_id = reward_id
WHERE reward_id = sqlc.arg(reward_id) AND (reward_created_by = sqlc.arg(user_id)::text OR reward_member_discord_user_id = sqlc.arg(user_id)::text)
GROUP BY reward_id;

-- GetRewards returns the rewards the user created or that are shared with them, with their code counts. Archived
-- rewards are only included with include_archived.
-- name: GetRewards :many
SELECT sqlc.embed(rewards),
       COUNT(reward_codes.reward_code_id)::bigint          AS total_codes,
       COUNT(reward_codes.reward_code_redeemed_at)::bigint AS redeemed_codes
FROM rewards
LEFT JOIN reward_codes ON reward_code_reward_id = reward_id
LEFT JOIN reward_members ON reward_member_reward_id = reward_id
WHERE (reward_created_by = sqlc.arg(user_id)::text OR reward_member_discord_user_id = sqlc.arg(user_id)::text)
  AND (sqlc.arg(include_archived)::bool OR reward_archived_at IS NULL)
GROUP BY reward_id
ORDER BY (reward_archived_at IS NOT NULL), reward_created_at DESC;

-- name: InsertReward :one
INSERT INTO rewards (reward_name, reward_description, reward_expires_at, reward_created_by)
VALUES (sqlc.arg(reward_name), sqlc.arg(reward_description), sqlc.narg(reward_expires_at), sqlc.arg(reward_created_by)::text)
RETURNING reward_id;

-- name: UpdateReward :exec
UPDATE rewards
SET reward_name = sqlc.arg(reward_name),
    reward_description = sqlc.arg(reward_description),
    reward_expires_at = sqlc.narg(reward_expires_at)
WHERE reward_id = sqlc.arg(reward_id);

-- SetRewardArchived archives or unarchives a reward the user created or that is shared with them. No row is changed
-- when there is no such reward.
-- name: SetRewardArchived :execrows
UPDATE rewards
SET reward_archived_at = CASE WHEN sqlc.arg(archived)::bool THEN now() ELSE NULL END
WHERE reward_id = sqlc.arg(reward_id)
  AND (
    reward_created_by = sqlc.arg(user_id)::text
    OR EXISTS (
      SELECT 1
      FROM reward_members
      WHERE reward_member_reward_id = reward_id
        AND reward_member_discord_user_id = sqlc.arg(user_id)::text
    )
  );

-- name: DeleteReward :exec
DELETE FROM rewards
WHERE reward_id = $1;

-- InsertRewardCodeBatch adds the codes with their redeem codes (same order, same length) to a reward. Codes that exist
-- already are skipped.
-- name: InsertRewardCodeBatch :exec
INSERT INTO reward_codes (reward_code_code, reward_code_reward_id, reward_code_imported_by, reward_code_redeem_code)
SELECT unnest(sqlc.arg(codes)::VARCHAR[]), sqlc.arg(reward_id)::bigint, sqlc.arg(imported_by)::text, unnest(sqlc.arg(redeem_codes)::VARCHAR[])
ON CONFLICT (reward_code_code) DO NOTHING;

-- UpdateRewardCodeRedeemed marks a code as handed out or not. A code that isn't handed out anymore leaves the
-- hand-out session claim it was in, so the next claim can't take it over while the first person still sees it.
-- name: UpdateRewardCodeRedeemed :exec
UPDATE reward_codes
SET reward_code_redeemed_at      = sqlc.narg(reward_code_redeemed_at),
    reward_code_redeemed_by      = sqlc.narg(reward_code_redeemed_by),
    reward_code_handout_claim_id = CASE WHEN sqlc.narg(reward_code_redeemed_at)::timestamp IS NULL THEN NULL ELSE reward_code_handout_claim_id END
WHERE reward_code_id = sqlc.arg(reward_code_id);

-- name: DeleteRewardCode :exec
DELETE FROM reward_codes
WHERE reward_code_id = $1;

-- name: GetRewardCode :one
SELECT reward_code_id,
       reward_code_code,
       reward_code_reward_id::bigint     AS reward_code_reward_id,
       reward_code_imported_at::timestamp AS reward_code_imported_at,
       reward_code_imported_by::text     AS reward_code_imported_by,
       reward_code_redeem_code,
       reward_code_redeemed_at,
       reward_code_redeemed_by,
       reward_code_visited_count,
       importer.discord_user_id::text           AS importer_id,
       importer.discord_user_username::text     AS importer_username,
       importer.discord_user_display_name::text AS importer_display_name,
       importer.discord_user_avatar_url::text   AS importer_avatar_url,
       redeemer.discord_user_id           AS redeemer_id,
       redeemer.discord_user_username     AS redeemer_username,
       redeemer.discord_user_display_name AS redeemer_display_name,
       redeemer.discord_user_avatar_url   AS redeemer_avatar_url
FROM reward_codes
LEFT JOIN discord_users AS importer ON reward_code_imported_by = importer.discord_user_id
LEFT JOIN discord_users AS redeemer ON reward_code_redeemed_by = redeemer.discord_user_id
WHERE reward_code_id = $1;

-- name: GetRewardCodeByRedeemCode :one
SELECT reward_code_id,
       reward_code_code,
       reward_code_reward_id::bigint     AS reward_code_reward_id,
       reward_code_imported_at::timestamp AS reward_code_imported_at,
       reward_code_imported_by::text     AS reward_code_imported_by,
       reward_code_redeem_code,
       reward_code_redeemed_at,
       reward_code_redeemed_by,
       reward_code_visited_count,
       importer.discord_user_id::text           AS importer_id,
       importer.discord_user_username::text     AS importer_username,
       importer.discord_user_display_name::text AS importer_display_name,
       importer.discord_user_avatar_url::text   AS importer_avatar_url,
       redeemer.discord_user_id           AS redeemer_id,
       redeemer.discord_user_username     AS redeemer_username,
       redeemer.discord_user_display_name AS redeemer_display_name,
       redeemer.discord_user_avatar_url   AS redeemer_avatar_url
FROM reward_codes
LEFT JOIN discord_users AS importer ON reward_code_imported_by = importer.discord_user_id
LEFT JOIN discord_users AS redeemer ON reward_code_redeemed_by = redeemer.discord_user_id
WHERE reward_code_redeem_code = $1;

-- GetRewardCodes returns the codes of a reward, the newest first. filter is all, redeemed or unredeemed.
-- name: GetRewardCodes :many
SELECT reward_code_id,
       reward_code_code,
       reward_code_reward_id::bigint     AS reward_code_reward_id,
       reward_code_imported_at::timestamp AS reward_code_imported_at,
       reward_code_imported_by::text     AS reward_code_imported_by,
       reward_code_redeem_code,
       reward_code_redeemed_at,
       reward_code_redeemed_by,
       reward_code_visited_count,
       importer.discord_user_id::text           AS importer_id,
       importer.discord_user_username::text     AS importer_username,
       importer.discord_user_display_name::text AS importer_display_name,
       importer.discord_user_avatar_url::text   AS importer_avatar_url,
       redeemer.discord_user_id           AS redeemer_id,
       redeemer.discord_user_username     AS redeemer_username,
       redeemer.discord_user_display_name AS redeemer_display_name,
       redeemer.discord_user_avatar_url   AS redeemer_avatar_url
FROM reward_codes
LEFT JOIN discord_users AS importer ON reward_code_imported_by = importer.discord_user_id
LEFT JOIN discord_users AS redeemer ON reward_code_redeemed_by = redeemer.discord_user_id
WHERE reward_code_reward_id = sqlc.arg(reward_id)::bigint
  AND (sqlc.arg(filter)::text <> 'redeemed' OR reward_code_redeemed_at IS NOT NULL)
  AND (sqlc.arg(filter)::text <> 'unredeemed' OR reward_code_redeemed_at IS NULL)
ORDER BY reward_code_imported_at DESC, reward_code_id DESC;

-- name: IncreaseRewardCodeVisitedCount :exec
UPDATE reward_codes
SET reward_code_visited_count = reward_code_visited_count + 1
WHERE reward_code_id = $1;
