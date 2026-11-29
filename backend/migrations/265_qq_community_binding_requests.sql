-- Verified QQ member binding handshake: a website-issued code is claimed only
-- by a signed message from an allowed QQ group, then confirmed by its owner.
CREATE TABLE IF NOT EXISTS qq_community_bind_requests (
    user_id BIGINT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    app_id TEXT NOT NULL REFERENCES qq_community_apps(app_id) ON DELETE CASCADE,
    code_hash CHAR(64) NOT NULL UNIQUE,
    requested_member_id TEXT NOT NULL DEFAULT '',
    requested_group_id TEXT NOT NULL DEFAULT '',
    requested_nickname TEXT NOT NULL DEFAULT '',
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS qq_community_bind_requests_expiry
    ON qq_community_bind_requests(expires_at);
