CREATE INDEX idx_availability_exceptions_tutor_end
    ON availability_exceptions (tutor_id, ends_at);