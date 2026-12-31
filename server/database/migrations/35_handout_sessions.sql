-- Digital codes expire, so a reward can say until when its codes work. Hand-out sessions skip expired rewards.
ALTER TABLE rewards
    ADD COLUMN reward_expires_at TIMESTAMPTZ;

-- A hand-out session hands out codes of some rewards to everyone who scans its QR code, a set number of codes of each
-- reward per person, until they run out.
CREATE TABLE handout_sessions
(
    handout_session_id               BIGSERIAL PRIMARY KEY,
    -- handout_session_token is the public ID in the claim links.
    handout_session_token            VARCHAR     NOT NULL UNIQUE,
    -- handout_session_secret signs the links of the changing QR code.
    handout_session_secret           VARCHAR     NOT NULL,
    handout_session_name             VARCHAR     NOT NULL,
    -- handout_session_club_id is the club the session is for, its picture is in the middle of the QR code.
    handout_session_club_id          VARCHAR     REFERENCES clubs (club_id) ON DELETE SET NULL,
    handout_session_created_by       VARCHAR     NOT NULL REFERENCES discord_users (discord_user_id) ON DELETE CASCADE,
    handout_session_created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    handout_session_starts_at        TIMESTAMPTZ NOT NULL,
    -- handout_session_ends_at is the end of the session, set to now when it is stopped early.
    handout_session_ends_at          TIMESTAMPTZ NOT NULL,
    -- handout_session_paused_at is when the session was paused, nobody can claim codes until it goes on.
    handout_session_paused_at        TIMESTAMPTZ,
    -- With handout_session_static_qr, the QR code never changes and can be printed. Otherwise its link changes every
    -- handout_session_qr_interval seconds and works for handout_session_qr_valid seconds.
    handout_session_static_qr        BOOLEAN     NOT NULL,
    handout_session_qr_interval      INT         NOT NULL,
    handout_session_qr_valid         INT         NOT NULL,
    -- handout_session_ask_name is whether the claim page asks for a trainer name: no, optional or required.
    handout_session_ask_name         VARCHAR     NOT NULL DEFAULT 'optional',
    -- handout_session_max_per_address is how many people behind one network address can claim codes, 0 for any.
    handout_session_max_per_address  INT         NOT NULL DEFAULT 20,
    -- handout_session_event_id is the Campfire event the session is for. With handout_session_follow_event, the session
    -- starts and ends with it, also when its times change later.
    handout_session_event_id         VARCHAR     REFERENCES events (event_id) ON DELETE SET NULL,
    handout_session_follow_event     BOOLEAN     NOT NULL DEFAULT false,
    -- handout_session_recognize is how people who got codes already are told apart: device (the tag of the device, the
    -- fingerprint only for devices without one), both (either) or fingerprint (only the fingerprint).
    handout_session_recognize        VARCHAR     NOT NULL DEFAULT 'both'
);

CREATE INDEX handout_sessions_created_by_idx ON handout_sessions (handout_session_created_by);
CREATE INDEX handout_sessions_event_id_idx ON handout_sessions (handout_session_event_id);

-- Sessions that follow their event move with it when the times of the event change, whichever import changes them.
-- Event times are stored in UTC.
CREATE FUNCTION handout_sessions_follow_event() RETURNS trigger AS
$$
BEGIN
    UPDATE handout_sessions
    SET handout_session_starts_at = NEW.event_time AT TIME ZONE 'UTC',
        handout_session_ends_at   = NEW.event_end_time AT TIME ZONE 'UTC'
    WHERE handout_session_event_id = NEW.event_id
      AND handout_session_follow_event;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER handout_sessions_follow_event
    AFTER UPDATE OF event_time, event_end_time
    ON events
    FOR EACH ROW
    WHEN (OLD.event_time IS DISTINCT FROM NEW.event_time OR OLD.event_end_time IS DISTINCT FROM NEW.event_end_time)
EXECUTE FUNCTION handout_sessions_follow_event();

CREATE TABLE handout_session_rewards
(
    handout_session_reward_session_id BIGINT NOT NULL REFERENCES handout_sessions (handout_session_id) ON DELETE CASCADE,
    handout_session_reward_reward_id  BIGINT NOT NULL REFERENCES rewards (reward_id) ON DELETE CASCADE,
    -- handout_session_reward_codes_per_person is how many codes of the reward one person gets.
    handout_session_reward_codes_per_person INT NOT NULL,
    PRIMARY KEY (handout_session_reward_session_id, handout_session_reward_reward_id)
);

-- A claim is one person who got codes in a hand-out session. They are known by a tag kept in a cookie and in local
-- storage, or by the fingerprint of their browser when both are gone, like in a private window.
CREATE TABLE handout_claims
(
    handout_claim_id          BIGSERIAL PRIMARY KEY,
    handout_claim_session_id  BIGINT      NOT NULL REFERENCES handout_sessions (handout_session_id) ON DELETE CASCADE,
    handout_claim_tag         VARCHAR     NOT NULL,
    handout_claim_fingerprint VARCHAR     NOT NULL,
    -- handout_claim_address is the network address the claim came from, hashed with the secret of the session.
    handout_claim_address     VARCHAR     NOT NULL DEFAULT '',
    handout_claim_username    VARCHAR     NOT NULL DEFAULT '',
    handout_claim_created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (handout_claim_session_id, handout_claim_tag)
);

CREATE INDEX handout_claims_fingerprint_idx ON handout_claims (handout_claim_session_id, handout_claim_fingerprint);
CREATE INDEX handout_claims_address_idx ON handout_claims (handout_claim_session_id, handout_claim_address);

ALTER TABLE reward_codes
    ADD COLUMN reward_code_handout_claim_id BIGINT REFERENCES handout_claims (handout_claim_id) ON DELETE SET NULL;

CREATE INDEX reward_codes_handout_claim_id_idx ON reward_codes (reward_code_handout_claim_id);
