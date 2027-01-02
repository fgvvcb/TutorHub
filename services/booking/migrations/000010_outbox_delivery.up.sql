BEGIN;

ALTER TABLE outbox_events
    ADD COLUMN delivery_order bigint,
    ADD COLUMN available_at timestamptz NOT NULL DEFAULT now();

WITH ranked AS (
    SELECT id, row_number() OVER (
        ORDER BY CASE event_type
            WHEN 'booking.created' THEN 0
            WHEN 'booking.confirmed' THEN 1
            ELSE 2 END, occurred_at, id
    ) AS position
    FROM outbox_events
)
UPDATE outbox_events e
SET delivery_order = ranked.position
FROM ranked WHERE ranked.id = e.id;

ALTER TABLE outbox_events ALTER COLUMN delivery_order SET NOT NULL;
ALTER TABLE outbox_events ALTER COLUMN delivery_order ADD GENERATED ALWAYS AS IDENTITY;
SELECT setval(pg_get_serial_sequence('outbox_events', 'delivery_order'),
              COALESCE(max(delivery_order), 0) + 1, false)
FROM outbox_events;

CREATE INDEX idx_outbox_due ON outbox_events (available_at, delivery_order)
    WHERE published_at IS NULL AND aggregate_type = 'booking';

CREATE INDEX idx_outbox_booking_order ON outbox_events (aggregate_id, delivery_order)
    WHERE published_at IS NULL AND aggregate_type = 'booking';

COMMIT;
