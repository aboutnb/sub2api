-- Persistent HD indices keep per-user deposit addresses stable across networks.
-- Existing manually assigned rows remain valid with a NULL index.
ALTER TABLE crypto_deposit_addresses
    ADD COLUMN IF NOT EXISTS derivation_index BIGINT;

ALTER TABLE crypto_deposit_addresses
    DROP CONSTRAINT IF EXISTS crypto_deposit_addresses_derivation_index_check;
ALTER TABLE crypto_deposit_addresses
    ADD CONSTRAINT crypto_deposit_addresses_derivation_index_check
    CHECK (derivation_index IS NULL OR derivation_index BETWEEN 0 AND 2147483647);

CREATE UNIQUE INDEX IF NOT EXISTS crypto_deposit_addresses_chain_derivation_idx
    ON crypto_deposit_addresses (chain, derivation_index)
    WHERE derivation_index IS NOT NULL;
