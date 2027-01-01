CREATE TABLE idempotency_keys (
    user_id UUID NOT NULL,
    key VARCHAR(128) NOT NULL,

    request_hash BYTEA NOT NULL,

    response_status INTEGER NOT NULL,
    response_body JSONB NOT NULL,

    expires_at TIMESTAMPTZ NOT NULL,

    PRIMARY KEY (user_id, key),

    CONSTRAINT idempotency_keys_status_check
        CHECK (response_status BETWEEN 100 AND 599)
);

CREATE INDEX idx_idempotency_keys_expires_at
    ON idempotency_keys (expires_at);

CREATE TABLE booking_rate_limits (
    user_id UUID PRIMARY KEY,

    window_start TIMESTAMPTZ NOT NULL,

    request_count INTEGER NOT NULL
        CHECK (request_count > 0)
);