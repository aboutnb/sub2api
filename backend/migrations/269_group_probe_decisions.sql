CREATE TABLE IF NOT EXISTS group_probe_decisions (
    group_id BIGINT NOT NULL,
    user_id BIGINT NOT NULL,
    api_key_id BIGINT NOT NULL,
    request_digest BYTEA NOT NULL,
    reason TEXT NOT NULL CHECK (reason IN ('low_token','zero_cache')),
    policy JSONB NOT NULL,
    pause_until TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (group_id,user_id,request_digest,reason)
);
CREATE INDEX IF NOT EXISTS idx_group_probe_decisions_recent
    ON group_probe_decisions(group_id,created_at DESC);
