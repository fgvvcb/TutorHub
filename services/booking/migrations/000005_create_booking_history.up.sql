CREATE TABLE booking_history (
    id BIGSERIAL PRIMARY KEY,

    booking_id UUID NOT NULL,

    from_status VARCHAR(20),
    to_status VARCHAR(20) NOT NULL,

    actor_id UUID,
    reason TEXT,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT booking_history_booking_fk
        FOREIGN KEY (booking_id)
        REFERENCES bookings (id)
        ON DELETE RESTRICT
);

CREATE INDEX idx_booking_history_booking_id
    ON booking_history (booking_id, id);

CREATE FUNCTION prevent_booking_history_change()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    RAISE EXCEPTION 'booking history is immutable';
END;
$$;

CREATE TRIGGER booking_history_immutable
BEFORE UPDATE OR DELETE ON booking_history
FOR EACH ROW
EXECUTE FUNCTION prevent_booking_history_change();