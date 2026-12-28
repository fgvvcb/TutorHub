CREATE TABLE tutor_subjects (
    tutor_id UUID NOT NULL,
    subject_id UUID NOT NULL,

    price_minor BIGINT NOT NULL,
    currency CHAR(3) NOT NULL DEFAULT 'RUB',

    default_duration_minutes SMALLINT NOT NULL,

    PRIMARY KEY (tutor_id, subject_id),

    CONSTRAINT tutor_subjects_tutor_fk
        FOREIGN KEY (tutor_id)
        REFERENCES tutor_profiles (id)
        ON DELETE CASCADE,

    CONSTRAINT tutor_subjects_subject_fk
        FOREIGN KEY (subject_id)
        REFERENCES subjects (id)
        ON DELETE RESTRICT,

    CONSTRAINT tutor_subjects_price_check
        CHECK (price_minor >= 0),

    CONSTRAINT tutor_subjects_currency_check
        CHECK (currency = 'RUB'),

    CONSTRAINT tutor_subjects_duration_check
        CHECK (default_duration_minutes BETWEEN 15 AND 240)
);

CREATE INDEX idx_tutor_subjects_subject_price
    ON tutor_subjects (subject_id, price_minor, tutor_id);