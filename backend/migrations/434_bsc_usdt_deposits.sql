-- Never recycle a receive address, even after account deletion.
CREATE TABLE IF NOT EXISTS bsc_usdt_addresses (
    user_id BIGINT PRIMARY KEY,
    address TEXT NOT NULL UNIQUE CHECK (address ~ '^0x[0-9a-f]{40}$'),
    next_block BIGINT NOT NULL CHECK (next_block > 0),
    assigned_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    scanned_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS bsc_usdt_scan_queue ON bsc_usdt_addresses (next_block);

CREATE TABLE IF NOT EXISTS bsc_usdt_deposits (
    tx_hash TEXT NOT NULL,
    log_index BIGINT NOT NULL,
    block_number BIGINT NOT NULL,
    block_hash TEXT NOT NULL,
    user_id BIGINT NOT NULL REFERENCES bsc_usdt_addresses(user_id),
    token_amount NUMERIC(78,18) NOT NULL CHECK (token_amount > 0),
    rate NUMERIC NOT NULL,
    review_reason TEXT NOT NULL DEFAULT '',
    order_id BIGINT UNIQUE REFERENCES payment_orders(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (tx_hash, log_index)
);
CREATE INDEX IF NOT EXISTS bsc_usdt_deposits_history ON bsc_usdt_deposits (user_id, created_at DESC);
