-- Never log or persist the TOTP itself. Expired fingerprints may be reused.
CREATE TABLE IF NOT EXISTS crypto_admin_stepups (
 actor_id bigint NOT NULL,
 fingerprint bytea NOT NULL,
 expires_at timestamptz NOT NULL,
 PRIMARY KEY(actor_id,fingerprint)
);
CREATE INDEX IF NOT EXISTS crypto_admin_stepup_expiry ON crypto_admin_stepups(expires_at);
CREATE TABLE IF NOT EXISTS crypto_treasury_changes (
 id bigserial PRIMARY KEY,
 actor_id bigint NOT NULL,
 chain text NOT NULL,
 previous_target text NOT NULL,
 new_target text NOT NULL,
 changed_at timestamptz NOT NULL DEFAULT now()
);
ALTER TABLE crypto_sweep_jobs ADD COLUMN IF NOT EXISTS reconcile_after timestamptz;
CREATE INDEX IF NOT EXISTS crypto_sweep_reconcile_due ON crypto_sweep_jobs(chain,reconcile_after,id) WHERE status='review';
-- All networks in one planning round must see the same pre-reservation total.
CREATE TABLE IF NOT EXISTS crypto_sweep_round (
 chain text PRIMARY KEY,
 cutoff timestamptz NOT NULL,
 threshold numeric NOT NULL,
 valid_until timestamptz NOT NULL
);
-- A single higher-fee sibling has the exact same sender and nonce. The
-- original hash stays on the job until a canonical winner is established.
CREATE TABLE IF NOT EXISTS crypto_sweep_reprices (
 job_id bigint NOT NULL REFERENCES crypto_sweep_jobs(id),
 is_gas boolean NOT NULL,
 original_hash text NOT NULL,
 sibling_hash text NOT NULL,
 raw_ciphertext text NOT NULL,
 created_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(job_id,is_gas)
);
CREATE FUNCTION crypto_clear_sweep_sibling() RETURNS trigger LANGUAGE plpgsql AS $clear_sibling$
BEGIN
 UPDATE crypto_sweep_reprices SET raw_ciphertext='' WHERE job_id=NEW.id AND
 ((is_gas AND NEW.gas_confirmed) OR (NOT is_gas AND NEW.sweep_confirmed));
 RETURN NEW;
END;
$clear_sibling$;
CREATE TRIGGER crypto_clear_sweep_sibling AFTER UPDATE OF gas_confirmed,sweep_confirmed ON crypto_sweep_jobs
 FOR EACH ROW WHEN (NEW.gas_confirmed OR NEW.sweep_confirmed) EXECUTE FUNCTION crypto_clear_sweep_sibling();
