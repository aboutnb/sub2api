-- Keep the identity of a sweep when a canonical EVM receipt moves its log.
DO $$
DECLARE fk name;
BEGIN
    SELECT conname INTO STRICT fk FROM pg_constraint
    WHERE conrelid='crypto_sweep_jobs'::regclass AND contype='f'
      AND confrelid='crypto_deposits'::regclass;
    EXECUTE format('ALTER TABLE crypto_sweep_jobs DROP CONSTRAINT %I', fk);
    ALTER TABLE crypto_sweep_jobs ADD CONSTRAINT crypto_sweep_deposit_fk
        FOREIGN KEY (chain,deposit_tx_hash,deposit_log_index)
        REFERENCES crypto_deposits(chain,tx_hash,log_index) ON UPDATE CASCADE;
END $$;

ALTER TABLE crypto_deposits ADD COLUMN rpc_evidence JSONB;
ALTER TABLE crypto_sweep_jobs ADD COLUMN sweep_rpc_evidence JSONB,
    ADD COLUMN gas_rpc_evidence JSONB;

CREATE TABLE crypto_rpc_conflicts (
    chain TEXT NOT NULL, method TEXT NOT NULL,
    evidence JSONB NOT NULL, occurrences BIGINT NOT NULL DEFAULT 1,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (chain,method)
);

-- Historical Solana owners without a certified origin can only replay future scans.
UPDATE crypto_deposit_addresses SET replay_from=next_block
WHERE chain='solana' AND first_block IS NULL AND replay_from IS NULL;
CREATE TABLE crypto_solana_backfills (
    address TEXT NOT NULL,
    chain TEXT NOT NULL DEFAULT 'solana' CHECK(chain='solana'),
    from_slot BIGINT NOT NULL CHECK(from_slot>0),
    through_slot BIGINT NOT NULL CHECK(through_slot>=from_slot),
    cold BOOLEAN NOT NULL,
    PRIMARY KEY(address,cold),
    progress JSONB NOT NULL DEFAULT '{}',
    last_error TEXT NOT NULL DEFAULT '',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    FOREIGN KEY (chain,address) REFERENCES crypto_deposit_addresses(chain,address)
);
ALTER TABLE crypto_deposit_addresses ADD COLUMN replayed_at TIMESTAMPTZ;
CREATE INDEX crypto_solana_replay_due ON crypto_deposit_addresses (replayed_at NULLS FIRST, address)
    WHERE chain='solana';
