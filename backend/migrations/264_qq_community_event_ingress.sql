-- Encrypted QQ application credentials and replay-safe authenticated event ingress.
CREATE TABLE IF NOT EXISTS qq_community_apps (
    app_id TEXT PRIMARY KEY,
    encrypted_app_secret TEXT NOT NULL,
    enabled BOOLEAN NOT NULL DEFAULT FALSE,
    allowed_group_ids TEXT[] NOT NULL DEFAULT '{}',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS qq_community_event_receipts (
    id BIGSERIAL PRIMARY KEY,
    app_id TEXT NOT NULL REFERENCES qq_community_apps(app_id) ON DELETE CASCADE,
    event_id TEXT NOT NULL,
    event_type TEXT NOT NULL,
    group_id TEXT NOT NULL DEFAULT '',
    member_id TEXT NOT NULL DEFAULT '',
    payload_sha256 CHAR(64) NOT NULL,
    received_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (app_id, event_id)
);
CREATE INDEX IF NOT EXISTS qq_community_event_receipts_time
    ON qq_community_event_receipts(app_id, received_at DESC, id DESC);

CREATE TABLE IF NOT EXISTS qq_community_members (
    app_id TEXT NOT NULL REFERENCES qq_community_apps(app_id) ON DELETE CASCADE,
    group_id TEXT NOT NULL,
    member_id TEXT NOT NULL,
    nickname TEXT NOT NULL DEFAULT '',
    active BOOLEAN NOT NULL DEFAULT TRUE,
    first_seen_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_seen_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_membership_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (app_id, group_id, member_id)
);
CREATE INDEX IF NOT EXISTS qq_community_members_active_group
    ON qq_community_members(app_id, group_id, last_seen_at DESC) WHERE active;
