-- Temporary: keeps sqlc generating the types of these tables until their real queries are here. Remove once every
-- table has queries of its own.

-- name: ScaffoldTableApiTokens :many
SELECT * FROM api_tokens WHERE false;

-- name: ScaffoldTableApiTokenUsage :many
SELECT * FROM api_token_usage WHERE false;

-- name: ScaffoldTableCampfireTokens :many
SELECT * FROM campfire_tokens WHERE false;

-- name: ScaffoldTableChecklists :many
SELECT * FROM checklists WHERE false;

-- name: ScaffoldTableClubs :many
SELECT * FROM clubs WHERE false;

-- name: ScaffoldTableClubImportJobs :many
SELECT * FROM club_import_jobs WHERE false;

-- name: ScaffoldTableDiscordUsers :many
SELECT * FROM discord_users WHERE false;

-- name: ScaffoldTableEvents :many
SELECT * FROM events WHERE false;

-- name: ScaffoldTableEventRsvps :many
SELECT * FROM event_rsvps WHERE false;

-- name: ScaffoldTableMembers :many
SELECT * FROM members WHERE false;

-- name: ScaffoldTableRaffles :many
SELECT * FROM raffles WHERE false;

-- name: ScaffoldTableRaffleWinners :many
SELECT * FROM raffle_winners WHERE false;

-- name: ScaffoldTableRewards :many
SELECT * FROM rewards WHERE false;

-- name: ScaffoldTableRewardCodes :many
SELECT * FROM reward_codes WHERE false;

-- name: ScaffoldTableRewardSessions :many
SELECT * FROM reward_sessions WHERE false;

-- name: ScaffoldTableRewardUsers :many
SELECT * FROM reward_users WHERE false;

-- name: ScaffoldTableSessions :many
SELECT * FROM sessions WHERE false;

-- name: ScaffoldTableUserSettings :many
SELECT * FROM user_settings WHERE false;

-- name: ScaffoldTableWhitelistedUsers :many
SELECT * FROM whitelisted_users WHERE false;

