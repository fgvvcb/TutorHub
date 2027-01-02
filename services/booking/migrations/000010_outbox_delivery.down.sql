BEGIN;
DROP INDEX idx_outbox_booking_order;
DROP INDEX idx_outbox_due;
ALTER TABLE outbox_events DROP COLUMN delivery_order, DROP COLUMN available_at;
COMMIT;
