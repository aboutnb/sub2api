-- Only recent-replay:<chain> cursors use this checkpoint; forward cursors stay unchanged.
ALTER TABLE crypto_scan_cursors ADD COLUMN replay_state JSONB;

-- Legacy EVM addresses lack an assignment height. Cover future forward
-- scans without inventing an origin or restricting historical manual checks.
ALTER TABLE crypto_deposit_addresses ADD COLUMN replay_from BIGINT CHECK (replay_from > 0);
UPDATE crypto_deposit_addresses SET replay_from = next_block
WHERE first_block IS NULL AND chain <> 'solana';
