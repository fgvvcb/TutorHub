CREATE TABLE refresh_sessions (
    id UUID PRIMARY KEY,

    user_id UUID NOT NULL
        REFERENCES users(id) ON DELETE CASCADE,

    family_id UUID NOT NULL,

    token_hash BYTEA NOT NULL UNIQUE,

    expires_at TIMESTAMPTZ NOT NULL,

    used_at TIMESTAMPTZ,

    revoked_at TIMESTAMPTZ,

    replaced_by UUID
        REFERENCES refresh_sessions(id),

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CHECK (expires_at > created_at)
);

CREATE INDEX idx_refresh_sessions_user_expires
    ON refresh_sessions (user_id, expires_at);

CREATE INDEX idx_refresh_sessions_family
    ON refresh_sessions (family_id);