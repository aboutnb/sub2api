-- Multi-chain receive addresses and durable scan state. BSC migration 434 is
-- intentionally untouched; old rows/cursors/events continue through bsc_* code.
CREATE TABLE IF NOT EXISTS crypto_deposit_addresses (
    user_id BIGINT NOT NULL,
    chain TEXT NOT NULL CHECK (chain IN ('bsc','ethereum','polygon','plasma','solana')),
    address TEXT NOT NULL,
    next_block BIGINT NOT NULL CHECK (next_block > 0),
    assigned_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    scanned_at TIMESTAMPTZ,
    PRIMARY KEY (user_id, chain),
    UNIQUE (chain, address)
);
CREATE INDEX IF NOT EXISTS crypto_deposit_address_scan_queue
    ON crypto_deposit_addresses (chain, next_block, user_id);

CREATE TABLE IF NOT EXISTS crypto_deposits (
    chain TEXT NOT NULL,
    tx_hash TEXT NOT NULL,
    log_index BIGINT NOT NULL,
    block_number BIGINT NOT NULL,
    block_hash TEXT NOT NULL,
    user_id BIGINT NOT NULL,
    to_address TEXT NOT NULL,
    asset_symbol TEXT NOT NULL,
    asset_contract TEXT NOT NULL DEFAULT '',
    asset_decimals INTEGER NOT NULL CHECK (asset_decimals BETWEEN 0 AND 30),
    raw_amount NUMERIC(78,0) NOT NULL CHECK (raw_amount > 0),
    token_amount NUMERIC(78,30) NOT NULL CHECK (token_amount > 0),
    rate NUMERIC NOT NULL,
    confirmations BIGINT NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','credited','ignored','reverted','review')),
    provisional BOOLEAN NOT NULL DEFAULT FALSE,
    provisional_revoked_at TIMESTAMPTZ,
    provisional_revoke_reason TEXT NOT NULL DEFAULT '',
    review_reason TEXT NOT NULL DEFAULT '',
    canonical_checked_at TIMESTAMPTZ,
    order_id BIGINT UNIQUE REFERENCES payment_orders(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (chain, tx_hash, log_index),
    FOREIGN KEY (user_id, chain) REFERENCES crypto_deposit_addresses(user_id, chain)
);
CREATE INDEX IF NOT EXISTS crypto_deposits_history ON crypto_deposits (user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS crypto_deposits_pending ON crypto_deposits (chain, status, block_number);

CREATE TABLE IF NOT EXISTS crypto_scan_cursors (
    chain TEXT PRIMARY KEY,
    next_block BIGINT NOT NULL CHECK (next_block > 0),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
