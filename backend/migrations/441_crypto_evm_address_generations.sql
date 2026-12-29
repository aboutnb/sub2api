-- Keep each receive address (including its scan cursor) for life. The old
-- (user_id,chain) key is still unique for current assignments.
ALTER TABLE crypto_deposits DROP CONSTRAINT crypto_deposits_user_id_chain_fkey;
ALTER TABLE crypto_deposit_addresses
    DROP CONSTRAINT crypto_deposit_addresses_pkey,
    ADD COLUMN retired_at TIMESTAMPTZ,
    ADD COLUMN forwarder_hub TEXT NOT NULL DEFAULT '',
    ADD COLUMN forwarder_init_hash TEXT NOT NULL DEFAULT '',
    ADD PRIMARY KEY (user_id,chain,address),
    ADD CONSTRAINT crypto_address_forwarder_check CHECK (
        (forwarder_hub='' AND forwarder_init_hash='') OR
        (chain<>'solana' AND derivation_index IS NOT NULL AND derivation_index>0
         AND address ~ '^0x[0-9a-f]{40}$'
         AND forwarder_hub ~ '^0x[0-9a-f]{40}$'
         AND forwarder_init_hash ~ '^0x[0-9a-f]{64}$')
    ),
    ADD CONSTRAINT crypto_address_no_solana_rotation CHECK (chain<>'solana' OR retired_at IS NULL);
CREATE UNIQUE INDEX crypto_address_current ON crypto_deposit_addresses(user_id,chain) WHERE retired_at IS NULL;
CREATE UNIQUE INDEX crypto_address_evm_normalized ON crypto_deposit_addresses(chain,lower(address)) WHERE chain<>'solana';

-- Older manually assigned EVM rows can use checksum casing. Match exactly
-- without rewriting addresses, changing Solana casing or guessing an owner.
UPDATE crypto_deposits d SET to_address=a.address FROM crypto_deposit_addresses a
WHERE d.chain=a.chain AND d.user_id=a.user_id AND d.chain<>'solana'
  AND lower(a.address)=lower(d.to_address) AND d.to_address<>a.address;
ALTER TABLE crypto_deposits ADD CONSTRAINT crypto_deposit_owner_address_fkey
    FOREIGN KEY (user_id,chain,to_address) REFERENCES crypto_deposit_addresses(user_id,chain,address);

-- The hub flushes the entire asset balance. Only the leader persists a
-- signed transaction; every constituent deposit keeps its own reservation.
ALTER TABLE crypto_sweep_jobs ADD COLUMN forwarder_batch BIGINT REFERENCES crypto_sweep_jobs(id);
CREATE INDEX crypto_sweep_forwarder_batch ON crypto_sweep_jobs(forwarder_batch)
    WHERE forwarder_batch IS NOT NULL;
