-- name: GetUserSettings :one
SELECT user_setting_user_id,
       COALESCE(user_setting_timezone, '')::text   AS user_setting_timezone,
       COALESCE(user_setting_hour_cycle, '')::text AS user_setting_hour_cycle,
       COALESCE(user_setting_theme, '')::text      AS user_setting_theme
FROM user_settings
WHERE user_setting_user_id = $1;

-- name: SaveUserSettings :exec
INSERT INTO user_settings (user_setting_user_id, user_setting_timezone, user_setting_hour_cycle, user_setting_theme)
VALUES (sqlc.arg(user_setting_user_id),
        NULLIF(sqlc.arg(user_setting_timezone)::text, ''),
        NULLIF(sqlc.arg(user_setting_hour_cycle)::text, ''),
        NULLIF(sqlc.arg(user_setting_theme)::text, ''))
ON CONFLICT (user_setting_user_id) DO UPDATE
SET user_setting_timezone = EXCLUDED.user_setting_timezone,
    user_setting_hour_cycle = EXCLUDED.user_setting_hour_cycle,
    user_setting_theme = EXCLUDED.user_setting_theme;
