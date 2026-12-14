CREATE TABLE whitelisted_users
(
    whitelisted_user_id       VARCHAR PRIMARY KEY,
    whitelisted_user_note     VARCHAR   NOT NULL DEFAULT '',
    whitelisted_user_added_by VARCHAR   REFERENCES discord_users (discord_user_id) ON DELETE SET NULL,
    whitelisted_user_added_at TIMESTAMP NOT NULL DEFAULT now()
);
