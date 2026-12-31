CREATE TABLE availability_rules (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    tutor_id UUID NOT NULL,

    weekday SMALLINT NOT NULL,

    local_start TIME NOT NULL,
    local_end TIME NOT NULL,

    timezone VARCHAR(64) NOT NULL,

    valid_from DATE NOT NULL,
    valid_until DATE,

    CONSTRAINT availability_rules_weekday_check
        CHECK (weekday BETWEEN 1 AND 7),

    CONSTRAINT availability_rules_time_check
        CHECK (local_start < local_end),

    CONSTRAINT availability_rules_dates_check
        CHECK (
            valid_until IS NULL
            OR valid_from <= valid_until
        ),

    CONSTRAINT availability_rules_timezone_check
        CHECK (BTRIM(timezone) <> '')
);

CREATE INDEX idx_availability_rules_tutor_weekday
    ON availability_rules (tutor_id, weekday, valid_from);