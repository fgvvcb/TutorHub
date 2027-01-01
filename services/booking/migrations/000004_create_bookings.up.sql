CREATE EXTENSION IF NOT EXISTS btree_gist;

CREATE TABLE bookings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    student_id UUID NOT NULL,
    tutor_id UUID NOT NULL,
    subject_id UUID NOT NULL,

    status VARCHAR(20) NOT NULL DEFAULT 'PENDING',

    starts_at TIMESTAMPTZ NOT NULL,
    ends_at TIMESTAMPTZ NOT NULL,

    price_minor BIGINT NOT NULL,
    currency CHAR(3) NOT NULL,

    subject_name_snapshot VARCHAR(200) NOT NULL,
    tutor_name_snapshot VARCHAR(120) NOT NULL,

    pending_expires_at TIMESTAMPTZ,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    cancelled_by UUID,
    cancellation_reason TEXT,

    CONSTRAINT bookings_status_check
        CHECK (
            status IN (
                'PENDING',
                'CONFIRMED',
                'REJECTED',
                'CANCELLED',
                'EXPIRED',
                'COMPLETED'
            )
        ),

    CONSTRAINT bookings_interval_check
        CHECK (starts_at < ends_at),

    CONSTRAINT bookings_price_check
        CHECK (price_minor >= 0),

    CONSTRAINT bookings_pending_expiry_check
        CHECK (
            status <> 'PENDING'
            OR pending_expires_at IS NOT NULL
        )
);

ALTER TABLE bookings
ADD CONSTRAINT bookings_no_tutor_overlap
EXCLUDE USING gist (
    tutor_id WITH =,
    tstzrange(starts_at, ends_at, '[)') WITH &&
)
WHERE (status IN ('PENDING', 'CONFIRMED'));

CREATE INDEX idx_bookings_student_starts_at
    ON bookings (student_id, starts_at DESC);

CREATE INDEX idx_bookings_tutor_starts_at
    ON bookings (tutor_id, starts_at DESC);

CREATE INDEX idx_bookings_pending_expiry
    ON bookings (status, pending_expires_at)
    WHERE status = 'PENDING';