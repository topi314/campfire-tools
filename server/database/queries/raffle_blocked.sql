-- name: AddDiscordUserRaffleBlockedMember :exec
INSERT INTO discord_user_raffle_blocked_members (
    discord_user_raffle_blocked_member_user_id,
    discord_user_raffle_blocked_member_member_id
)
VALUES (sqlc.arg(user_id), sqlc.arg(blocked_member_id))
ON CONFLICT DO NOTHING;

-- name: RemoveDiscordUserRaffleBlockedMember :exec
DELETE FROM discord_user_raffle_blocked_members
WHERE discord_user_raffle_blocked_member_user_id = sqlc.arg(user_id)
  AND discord_user_raffle_blocked_member_member_id = sqlc.arg(blocked_member_id);

-- name: GetDiscordUserRaffleBlockedMemberIDs :many
SELECT discord_user_raffle_blocked_member_member_id
FROM discord_user_raffle_blocked_members
WHERE discord_user_raffle_blocked_member_user_id = $1
ORDER BY discord_user_raffle_blocked_member_blocked_at;

-- name: GetDiscordUserRaffleBlockedMembers :many
SELECT members.*
FROM discord_user_raffle_blocked_members
JOIN members ON discord_user_raffle_blocked_member_member_id = member_id
WHERE discord_user_raffle_blocked_member_user_id = $1
ORDER BY discord_user_raffle_blocked_member_blocked_at;
