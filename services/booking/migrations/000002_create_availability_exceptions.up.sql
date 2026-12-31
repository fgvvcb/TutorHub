CREATE TABLE availability_exceptions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    tutor_id UUID NOT NULL,

    starts_at TIMESTAMPTZ NOT NULL,
    ends_at TIMESTAMPTZ NOT NULL,

    kind VARCHAR(20) NOT NULL,

    CONSTRAINT availability_exceptions_time_check
        CHECK (starts_at < ends_at),

    CONSTRAINT availability_exceptions_kind_check
        CHECK (kind IN ('AVAILABLE', 'UNAVAILABLE')),

    CONSTRAINT availability_exceptions_unique
        UNIQUE (tutor_id, starts_at, ends_at, kind)
);