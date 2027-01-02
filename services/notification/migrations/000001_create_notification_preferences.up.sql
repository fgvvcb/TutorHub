CREATE TABLE notification_preferences (
    user_id UUID NOT NULL,
    category VARCHAR(64) NOT NULL,
    channel VARCHAR(32) NOT NULL,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,

    PRIMARY KEY (user_id, category, channel),
    CONSTRAINT notification_preferences_category_check CHECK (btrim(category) <> ''),
    CONSTRAINT notification_preferences_channel_check CHECK (btrim(channel) <> ''),
    CONSTRAINT notification_preferences_security_check
        CHECK (lower(btrim(category)) <> 'security' OR enabled)
);
