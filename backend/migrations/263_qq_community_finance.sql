-- Isolated QQ community account binding, activity rewards and member transfers.
-- Confirmation tokens are stored only as hashes; activity keys make grants idempotent.
CREATE TABLE IF NOT EXISTS qq_community_bindings (
    app_id TEXT NOT NULL,
    member_id TEXT NOT NULL,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    group_id TEXT NOT NULL,
    nickname TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (app_id, member_id),
    UNIQUE (app_id, user_id)
);

CREATE TABLE IF NOT EXISTS qq_community_bind_codes (
    user_id BIGINT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    app_id TEXT NOT NULL,
    code_hash TEXT NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS qq_community_bind_codes_expiry ON qq_community_bind_codes(expires_at);

CREATE TABLE IF NOT EXISTS qq_community_rewards (
    id BIGSERIAL PRIMARY KEY,
    app_id TEXT NOT NULL,
    activity_key TEXT NOT NULL,
    kind TEXT NOT NULL CHECK (kind IN ('checkin', 'invite', 'activity', 'ranking')),
    group_id TEXT NOT NULL,
    member_id TEXT NOT NULL,
    user_id BIGINT NOT NULL REFERENCES users(id),
    amount NUMERIC(20,8) NOT NULL CHECK (amount > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (app_id, activity_key)
);
CREATE INDEX IF NOT EXISTS qq_community_rewards_user_time ON qq_community_rewards(user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS qq_community_rewards_group_time ON qq_community_rewards(app_id, group_id, created_at DESC);

CREATE TABLE IF NOT EXISTS qq_community_transfer_requests (
    token_hash TEXT PRIMARY KEY,
    app_id TEXT NOT NULL,
    from_member_id TEXT NOT NULL,
    from_user_id BIGINT NOT NULL REFERENCES users(id),
    from_email TEXT NOT NULL,
    to_user_id BIGINT NOT NULL REFERENCES users(id),
    to_email TEXT NOT NULL,
    amount NUMERIC(20,8) NOT NULL CHECK (amount > 0),
    fee NUMERIC(20,8) NOT NULL CHECK (fee >= 0),
    net_amount NUMERIC(20,8) NOT NULL CHECK (net_amount > 0),
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (app_id, from_member_id),
    CHECK (amount = fee + net_amount)
);
CREATE INDEX IF NOT EXISTS qq_community_transfer_expiry ON qq_community_transfer_requests(expires_at);

CREATE TABLE IF NOT EXISTS qq_community_transfer_history (
    id BIGSERIAL PRIMARY KEY,
    app_id TEXT NOT NULL,
    from_member_id TEXT NOT NULL,
    from_user_id BIGINT NOT NULL,
    to_user_id BIGINT NOT NULL,
    from_email TEXT NOT NULL,
    to_email TEXT NOT NULL,
    amount NUMERIC(20,8) NOT NULL CHECK (amount > 0),
    fee NUMERIC(20,8) NOT NULL CHECK (fee >= 0),
    net_amount NUMERIC(20,8) NOT NULL CHECK (net_amount > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (amount = fee + net_amount)
);
CREATE INDEX IF NOT EXISTS qq_community_transfer_history_app_time ON qq_community_transfer_history(app_id, created_at DESC, id DESC);
