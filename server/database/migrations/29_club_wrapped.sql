CREATE TABLE club_wrapped
(
    club_wrapped_club_id  VARCHAR     NOT NULL REFERENCES clubs (club_id) ON DELETE CASCADE,
    club_wrapped_year     INT         NOT NULL,
    -- Every save gets a new version, so nobody overwrites a version they haven't seen.
    club_wrapped_version  BIGSERIAL   NOT NULL,
    club_wrapped_project  TEXT        NOT NULL,
    club_wrapped_poster   BYTEA,
    club_wrapped_saved_by VARCHAR     REFERENCES discord_users (discord_user_id) ON DELETE SET NULL,
    club_wrapped_saved_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (club_wrapped_club_id, club_wrapped_year)
);
