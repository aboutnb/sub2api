-- Durable EVM sweep state. Signed transactions are encrypted with the same
-- fixed TOTP_ENCRYPTION_KEY as the wallet vault and cleared after finality.
CREATE TABLE crypto_sweep_jobs (
    id BIGSERIAL PRIMARY KEY,
    chain TEXT NOT NULL CHECK (chain IN ('bsc','ethereum','polygon','plasma')),
    deposit_tx_hash TEXT NOT NULL,
    deposit_log_index BIGINT NOT NULL,
    user_id BIGINT NOT NULL,
    source_address TEXT NOT NULL,
    derivation_index BIGINT NOT NULL CHECK (derivation_index BETWEEN 0 AND 2147483647),
    destination_address TEXT NOT NULL,
    asset_symbol TEXT NOT NULL,
    asset_contract TEXT NOT NULL DEFAULT '',
    asset_decimals INTEGER NOT NULL CHECK (asset_decimals BETWEEN 0 AND 30),
    raw_amount NUMERIC(78,0) NOT NULL CHECK (raw_amount > 0),
    amount_cny NUMERIC(30,8) NOT NULL CHECK (amount_cny >= 0),
    status TEXT NOT NULL DEFAULT 'queued'
      CHECK (status IN ('queued','gas_pending','sweep_pending','swept','review')),
    gas_amount_wei NUMERIC(78,0) NOT NULL DEFAULT 0 CHECK (gas_amount_wei >= 0),
    gas_tx_hash TEXT NOT NULL DEFAULT '',
    gas_raw_tx_ciphertext TEXT NOT NULL DEFAULT '',
    gas_nonce BIGINT,
    gas_attempts INTEGER NOT NULL DEFAULT 0 CHECK (gas_attempts >= 0),
    gas_confirmed BOOLEAN NOT NULL DEFAULT FALSE,
    gas_block_number BIGINT,
    gas_block_hash TEXT NOT NULL DEFAULT '',
    gas_canonical_checked_at TIMESTAMPTZ,
    sweep_tx_hash TEXT NOT NULL DEFAULT '',
    sweep_raw_tx_ciphertext TEXT NOT NULL DEFAULT '',
    sweep_nonce BIGINT,
    sweep_attempts INTEGER NOT NULL DEFAULT 0 CHECK (sweep_attempts >= 0),
    sweep_confirmed BOOLEAN NOT NULL DEFAULT FALSE,
    sweep_block_number BIGINT,
    sweep_block_hash TEXT NOT NULL DEFAULT '',
    sweep_canonical_checked_at TIMESTAMPTZ,
    review_reason TEXT NOT NULL DEFAULT '',
    last_error TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (chain, deposit_tx_hash, deposit_log_index),
    FOREIGN KEY (chain, deposit_tx_hash, deposit_log_index)
      REFERENCES crypto_deposits(chain, tx_hash, log_index)
);

CREATE INDEX crypto_sweep_jobs_ready
  ON crypto_sweep_jobs(chain, status, updated_at, id)
  WHERE status IN ('queued','gas_pending','sweep_pending');

CREATE TABLE crypto_sweep_daily_limits (
    chain TEXT NOT NULL CHECK (chain IN ('bsc','ethereum','polygon','plasma')),
    limit_day DATE NOT NULL,
    gas_topup_count BIGINT NOT NULL DEFAULT 0 CHECK (gas_topup_count >= 0),
    gas_topup_wei NUMERIC(78,0) NOT NULL DEFAULT 0 CHECK (gas_topup_wei >= 0),
    sweep_count BIGINT NOT NULL DEFAULT 0 CHECK (sweep_count >= 0),
    sweep_amount_cny NUMERIC(30,8) NOT NULL DEFAULT 0 CHECK (sweep_amount_cny >= 0),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY(chain, limit_day)
);
