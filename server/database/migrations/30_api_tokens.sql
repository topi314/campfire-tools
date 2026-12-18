CREATE TABLE api_tokens
(
    api_token_id         BIGSERIAL PRIMARY KEY,
    -- SHA-256 of the token, the token itself is only shown once when it is created.
    api_token_hash       VARCHAR     NOT NULL UNIQUE,
    api_token_prefix     VARCHAR     NOT NULL,
    api_token_comment    VARCHAR     NOT NULL,
    api_token_created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    api_token_revoked_at TIMESTAMPTZ
);

-- One counter per token and route, e.g. "GET /api/clubs/{club_id}/stats".
CREATE TABLE api_token_usage
(
    api_token_usage_token_id     BIGINT      NOT NULL REFERENCES api_tokens (api_token_id) ON DELETE CASCADE,
    api_token_usage_path         VARCHAR     NOT NULL,
    api_token_usage_count        BIGINT      NOT NULL DEFAULT 0,
    api_token_usage_last_used_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (api_token_usage_token_id, api_token_usage_path)
);
