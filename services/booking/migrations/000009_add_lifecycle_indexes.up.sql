CREATE INDEX idx_bookings_confirmed_ends_at
    ON bookings (ends_at, id)
    WHERE status = 'CONFIRMED';
