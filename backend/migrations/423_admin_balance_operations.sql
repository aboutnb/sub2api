CREATE TABLE IF NOT EXISTS admin_balance_operations (
    operation_key TEXT PRIMARY KEY,
    request_fingerprint TEXT NOT NULL,
    user_id BIGINT NOT NULL REFERENCES users(id),
    redeem_code_id BIGINT NOT NULL REFERENCES redeem_codes(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
