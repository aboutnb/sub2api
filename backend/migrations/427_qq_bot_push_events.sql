CREATE TABLE IF NOT EXISTS qq_bot_push_events (
    app_id VARCHAR(128) NOT NULL,
    event_id VARCHAR(1024) NOT NULL,
    group_id VARCHAR(128) NOT NULL DEFAULT '',
    event_type VARCHAR(64) NOT NULL,
    occurred_at TIMESTAMPTZ,
    received_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (app_id, event_id)
);
CREATE INDEX IF NOT EXISTS qq_bot_push_events_group_time
    ON qq_bot_push_events(app_id, group_id, occurred_at DESC);
CREATE INDEX IF NOT EXISTS qq_bot_push_events_recent
    ON qq_bot_push_events(app_id, received_at DESC);
