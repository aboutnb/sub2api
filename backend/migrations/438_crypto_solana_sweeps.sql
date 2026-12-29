ALTER TABLE crypto_sweep_jobs
  DROP CONSTRAINT crypto_sweep_jobs_chain_check;

ALTER TABLE crypto_sweep_jobs
  ADD CONSTRAINT crypto_sweep_jobs_chain_check CHECK (chain IN ('bsc','ethereum','polygon','plasma','solana')),
  ADD COLUMN sweep_recent_blockhash TEXT NOT NULL DEFAULT '',
  ADD COLUMN sweep_last_valid_block_height BIGINT NOT NULL DEFAULT 0 CHECK (sweep_last_valid_block_height >= 0),
  ADD COLUMN sweep_fee_lamports NUMERIC(20,0) NOT NULL DEFAULT 0 CHECK (sweep_fee_lamports >= 0),
  ADD COLUMN sweep_account_rent_lamports NUMERIC(20,0) NOT NULL DEFAULT 0 CHECK (sweep_account_rent_lamports >= 0);

ALTER TABLE crypto_sweep_daily_limits
  DROP CONSTRAINT crypto_sweep_daily_limits_chain_check;

ALTER TABLE crypto_sweep_daily_limits
  ADD CONSTRAINT crypto_sweep_daily_limits_chain_check CHECK (chain IN ('bsc','ethereum','polygon','plasma','solana')),
  ADD COLUMN fee_lamports NUMERIC(20,0) NOT NULL DEFAULT 0 CHECK (fee_lamports >= 0),
  ADD COLUMN account_rent_lamports NUMERIC(20,0) NOT NULL DEFAULT 0 CHECK (account_rent_lamports >= 0);
