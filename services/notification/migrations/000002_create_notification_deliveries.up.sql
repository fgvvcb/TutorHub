CREATE TABLE notification_deliveries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id UUID NOT NULL,
    recipient_user_id UUID NOT NULL,
    channel VARCHAR(32) NOT NULL,
    template_key VARCHAR(100) NOT NULL,
    status VARCHAR(24) NOT NULL DEFAULT 'PENDING',
    attempts INTEGER NOT NULL DEFAULT 0,
    last_error_code VARCHAR(100),
    sent_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT notification_deliveries_unique
        UNIQUE (event_id, recipient_user_id, channel, template_key),
    CONSTRAINT notification_deliveries_attempts_check CHECK (attempts >= 0),
    CONSTRAINT notification_deliveries_status_check
        CHECK (status IN ('PENDING', 'PROCESSING', 'SENT', 'FAILED', 'SKIPPED')),
    CONSTRAINT notification_deliveries_sent_at_check
        CHECK ((status = 'SENT') = (sent_at IS NOT NULL))
);

CREATE INDEX idx_notification_deliveries_recipient_created
    ON notification_deliveries (recipient_user_id, created_at DESC, id DESC);
