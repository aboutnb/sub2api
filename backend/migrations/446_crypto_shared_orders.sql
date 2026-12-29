CREATE TABLE IF NOT EXISTS crypto_shared_orders (
 id bigserial PRIMARY KEY,
 user_id bigint NOT NULL REFERENCES users(id),
 chain text NOT NULL CHECK (chain IN ('bsc','ethereum','polygon','plasma')),
 address text NOT NULL CHECK(address ~ '^0x[0-9a-f]{40}$'),
 asset text NOT NULL CHECK(asset IN ('USDT','USDC')),
 contract text NOT NULL,
 raw_amount numeric(78,0) NOT NULL CHECK(raw_amount>0),
 payable numeric(16,2) NOT NULL CHECK(payable>0),
 rate numeric(38,12) NOT NULL CHECK(rate>0),
 start_block bigint NOT NULL,
 next_block bigint NOT NULL,
 scan_done boolean NOT NULL DEFAULT false,
 created_at timestamptz NOT NULL DEFAULT now(),
 expires_at timestamptz NOT NULL,
 cooldown_until timestamptz NOT NULL,
 closed_at timestamptz,
 state text NOT NULL DEFAULT 'pending' CHECK(state IN ('pending','expired','cancelled','matched')),
 UNIQUE(id,user_id,chain,address,contract,raw_amount)
);
CREATE INDEX IF NOT EXISTS crypto_shared_scan ON crypto_shared_orders(chain,address,next_block) WHERE NOT scan_done AND state IN ('pending','expired');
CREATE INDEX IF NOT EXISTS crypto_shared_slots ON crypto_shared_orders(chain,address,contract,cooldown_until,raw_amount);
CREATE INDEX IF NOT EXISTS crypto_shared_owner ON crypto_shared_orders(user_id,id DESC);
CREATE UNIQUE INDEX IF NOT EXISTS crypto_shared_pending ON crypto_shared_orders(user_id) WHERE state='pending';

-- Preserve the exact dedicated-address FK. A shared ledger event instead
-- references its order's owner, contract, chain, address and integer amount.
ALTER TABLE crypto_deposits ADD COLUMN shared_order_id bigint;
ALTER TABLE crypto_deposits ADD COLUMN dedicated_to text GENERATED ALWAYS AS
  (CASE WHEN shared_order_id IS NULL THEN to_address ELSE NULL END) STORED;
ALTER TABLE crypto_deposits
 DROP CONSTRAINT crypto_deposit_owner_address_fkey,
 ADD CONSTRAINT crypto_deposit_owner_address_fkey FOREIGN KEY(user_id,chain,dedicated_to)
 REFERENCES crypto_deposit_addresses(user_id,chain,address),
 ADD CONSTRAINT crypto_shared_event_order FOREIGN KEY(shared_order_id,user_id,chain,to_address,asset_contract,raw_amount)
 REFERENCES crypto_shared_orders(id,user_id,chain,address,contract,raw_amount),
 ADD CONSTRAINT crypto_shared_final_only CHECK(shared_order_id IS NULL OR (NOT provisional AND asset_contract<>'' AND log_index>=0));
CREATE UNIQUE INDEX crypto_shared_order_once ON crypto_deposits(shared_order_id) WHERE shared_order_id IS NOT NULL;
