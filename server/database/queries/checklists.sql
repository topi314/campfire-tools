-- name: GetChecklistsByUserID :many
SELECT
    sqlc.embed(checklists),
    COUNT(visible.member_id) AS total,
    COUNT(visible.member_id) FILTER (WHERE checklist_entries.checklist_entry_received) AS received
FROM checklists
JOIN checklist_users ON checklist_users.checklist_user_checklist_id = checklists.checklist_id
LEFT JOIN LATERAL (
    SELECT event_rsvps.event_rsvp_member_id AS member_id
    FROM event_rsvps
    WHERE event_rsvps.event_rsvp_event_id = ANY (checklists.checklist_events)
    AND event_rsvps.event_rsvp_status = ANY (
        CASE WHEN checklists.checklist_only_checked_in
            THEN ARRAY['CHECKED_IN']::varchar[]
            ELSE ARRAY['CHECKED_IN', 'ACCEPTED']::varchar[]
        END
    )
    GROUP BY event_rsvps.event_rsvp_member_id
) AS visible ON TRUE
LEFT JOIN checklist_entries ON checklist_entries.checklist_entry_checklist_id = checklists.checklist_id
    AND checklist_entries.checklist_entry_member_id = visible.member_id
WHERE checklist_users.checklist_user_user_id = $1
GROUP BY checklists.checklist_id
ORDER BY checklists.checklist_created_at DESC, checklists.checklist_id DESC;

-- name: GetChecklistByID :one
SELECT * FROM checklists WHERE checklist_id = $1;

-- name: GetChecklistByToken :one
SELECT * FROM checklists WHERE checklist_token = $1;

-- name: InsertChecklist :one
INSERT INTO checklists (checklist_token, checklist_title, checklist_created_by, checklist_only_checked_in, checklist_events)
VALUES (sqlc.arg(token), sqlc.arg(title), sqlc.narg(created_by), sqlc.arg(only_checked_in), COALESCE(sqlc.narg(events)::varchar[], '{}'))
RETURNING checklist_id;

-- name: UpdateChecklistSettings :exec
UPDATE checklists
SET checklist_title = sqlc.arg(title),
    checklist_only_checked_in = sqlc.arg(only_checked_in)
WHERE checklist_id = sqlc.arg(checklist_id);

-- name: AppendChecklistEvents :exec
UPDATE checklists
SET checklist_events = (
    SELECT ARRAY(SELECT DISTINCT unnest(checklist_events || sqlc.arg(event_ids)::varchar[]))
)
WHERE checklist_id = sqlc.arg(checklist_id);

-- name: RemoveChecklistEvents :exec
UPDATE checklists
SET checklist_events = COALESCE((
    SELECT ARRAY(
        SELECT e FROM unnest(checklist_events) AS e
        WHERE e <> ALL(sqlc.arg(event_ids)::varchar[])
    )
), '{}')
WHERE checklist_id = sqlc.arg(checklist_id);

-- name: AddChecklistUser :exec
INSERT INTO checklist_users (checklist_user_checklist_id, checklist_user_user_id)
VALUES (sqlc.arg(checklist_id), sqlc.arg(user_id))
ON CONFLICT DO NOTHING;

-- name: GetChecklistUsers :many
SELECT discord_users.*
FROM checklist_users
JOIN discord_users ON discord_users.discord_user_id = checklist_users.checklist_user_user_id
WHERE checklist_users.checklist_user_checklist_id = $1
ORDER BY discord_users.discord_user_display_name ASC, discord_users.discord_user_username ASC;

-- name: IsChecklistUser :one
SELECT EXISTS(
    SELECT 1
    FROM checklist_users
    WHERE checklist_user_checklist_id = sqlc.arg(checklist_id)
    AND checklist_user_user_id = sqlc.arg(user_id)
);

-- name: GetChecklistEntries :many
WITH checklist AS (
    SELECT checklist_events, checklist_only_checked_in
    FROM checklists
    WHERE checklist_id = sqlc.arg(checklist_id)
),
visible AS (
    SELECT
        event_rsvps.event_rsvp_member_id AS member_id,
        COUNT(*) FILTER (WHERE event_rsvps.event_rsvp_status = 'CHECKED_IN') AS check_ins
    FROM event_rsvps
    JOIN checklist ON event_rsvps.event_rsvp_event_id = ANY (checklist.checklist_events)
    WHERE event_rsvps.event_rsvp_status = ANY (
        CASE WHEN checklist.checklist_only_checked_in
            THEN ARRAY['CHECKED_IN']::varchar[]
            ELSE ARRAY['CHECKED_IN', 'ACCEPTED']::varchar[]
        END
    )
    GROUP BY event_rsvps.event_rsvp_member_id
)
SELECT
    members.member_id,
    members.member_username,
    members.member_display_name,
    members.member_avatar_url,
    COALESCE(checklist_entries.checklist_entry_received, FALSE)::boolean AS checklist_entry_received,
    checklist_entries.checklist_entry_received_by,
    checklist_entries.checklist_entry_received_at,
    discord_users.discord_user_id AS marker_id,
    discord_users.discord_user_username AS marker_username,
    discord_users.discord_user_display_name AS marker_display_name,
    discord_users.discord_user_avatar_url AS marker_avatar_url,
    visible.check_ins
FROM visible
JOIN members ON members.member_id = visible.member_id
LEFT JOIN checklist_entries ON checklist_entries.checklist_entry_checklist_id = sqlc.arg(checklist_id)
    AND checklist_entries.checklist_entry_member_id = visible.member_id
LEFT JOIN discord_users ON discord_users.discord_user_id = checklist_entries.checklist_entry_received_by
ORDER BY checklist_entry_received ASC, members.member_display_name ASC, members.member_username ASC;

-- name: MarkChecklistEntryReceived :execrows
-- Marks a waiting person as received. No row is changed when they were already received.
INSERT INTO checklist_entries (
    checklist_entry_checklist_id,
    checklist_entry_member_id,
    checklist_entry_received,
    checklist_entry_received_by,
    checklist_entry_received_at
)
VALUES (sqlc.arg(checklist_id), sqlc.arg(entry_member_id), TRUE, NULLIF(sqlc.arg(user_id)::varchar, ''), sqlc.arg(received_at))
ON CONFLICT (checklist_entry_checklist_id, checklist_entry_member_id)
DO UPDATE SET
    checklist_entry_received = TRUE,
    checklist_entry_received_by = NULLIF(sqlc.arg(user_id)::varchar, ''),
    checklist_entry_received_at = sqlc.arg(received_at)
WHERE NOT checklist_entries.checklist_entry_received;

-- name: UnmarkChecklistEntryReceived :exec
DELETE FROM checklist_entries
WHERE checklist_entry_checklist_id = sqlc.arg(checklist_id)
AND checklist_entry_member_id = sqlc.arg(entry_member_id);
