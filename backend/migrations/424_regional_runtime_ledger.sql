-- Consolidated additive schema for the optional regional runtime.
-- Primary lease authority. Grants are removed from spendable users.balance at
-- issuance. Expiry never refunds them: closure requires regional drain/outbox
-- acknowledgement. Lease IDs and event IDs remain permanent deduplication keys.
CREATE TABLE IF NOT EXISTS regional_quota_leases (
 lease_id VARCHAR(63) PRIMARY KEY,
 region_id VARCHAR(63) NOT NULL,
 user_id BIGINT NOT NULL REFERENCES users(id),
 granted BIGINT NOT NULL CHECK (granted > 0 AND granted % 10 = 0),
 spent BIGINT NOT NULL DEFAULT 0 CHECK (spent >= 0 AND spent % 10 = 0),
 issued_at TIMESTAMPTZ NOT NULL,
 expires_at TIMESTAMPTZ NOT NULL,
 state TEXT NOT NULL DEFAULT 'open' CHECK (state IN ('open','closed')),
 CHECK (spent <= granted), CHECK (expires_at > issued_at)
);
CREATE INDEX IF NOT EXISTS regional_quota_leases_user_idx ON regional_quota_leases(user_id, region_id);
CREATE TABLE IF NOT EXISTS regional_settled_events (
 event_id VARCHAR(63) PRIMARY KEY,
 lease_id VARCHAR(63) NOT NULL REFERENCES regional_quota_leases(lease_id),
 event JSONB NOT NULL,
 settled_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
-- Local data plane tables. Region checks in the ledger prevent reuse across
-- regions. Deploy these in the LOCAL database, never point the request ledger
-- at the authority database. No foreign keys to replicated users/accounts.
CREATE TABLE IF NOT EXISTS regional_local_leases (
 lease_id VARCHAR(63) PRIMARY KEY,
 lease JSONB NOT NULL,
 region_id VARCHAR(63) NOT NULL,
 user_id BIGINT NOT NULL,
 granted BIGINT NOT NULL CHECK (granted > 0 AND granted % 10 = 0),
 spent BIGINT NOT NULL DEFAULT 0 CHECK (spent >= 0 AND spent % 10 = 0),
 reserved BIGINT NOT NULL DEFAULT 0 CHECK (reserved >= 0 AND reserved % 10 = 0),
 state TEXT NOT NULL DEFAULT 'open' CHECK (state IN ('open','draining','closed')),
 CHECK (spent <= granted AND reserved <= granted - spent)
);
CREATE TABLE IF NOT EXISTS regional_local_requests (
 request_id VARCHAR(63) PRIMARY KEY,
 lease_id VARCHAR(63) NOT NULL REFERENCES regional_local_leases(lease_id),
 request JSONB NOT NULL,
 maximum BIGINT NOT NULL CHECK (maximum > 0 AND maximum % 10 = 0),
 state TEXT NOT NULL CHECK (state IN ('reserved','started','completed','canceled'))
);
CREATE TABLE IF NOT EXISTS regional_usage_outbox (
 event_id VARCHAR(63) PRIMARY KEY REFERENCES regional_local_requests(request_id),
 event JSONB NOT NULL,
 acknowledged BOOLEAN NOT NULL DEFAULT false
);
-- Shared upstream pool: reserve regional capacity without moving accounts.
-- Primary requests and regional grants must use this same budget authority;
-- legacy Redis-only acquisition cannot run while grants are active.
CREATE TABLE IF NOT EXISTS regional_slot_budgets (
 kind TEXT NOT NULL CHECK (kind IN ('account','user','api_key')),
 resource_id BIGINT NOT NULL CHECK (resource_id > 0),
 primary_used BIGINT NOT NULL DEFAULT 0 CHECK (primary_used >= 0),
 granted BIGINT NOT NULL DEFAULT 0 CHECK (granted >= 0),
 PRIMARY KEY(kind,resource_id)
);
CREATE TABLE IF NOT EXISTS regional_slot_grants (
 lease_id VARCHAR(63) PRIMARY KEY,
 kind TEXT NOT NULL,
 resource_id BIGINT NOT NULL,
 region_id VARCHAR(63) NOT NULL,
 slots INTEGER NOT NULL CHECK (slots > 0),
 revision BIGINT NOT NULL CHECK (revision > 0),
 issued_at TIMESTAMPTZ NOT NULL,
 expires_at TIMESTAMPTZ NOT NULL CHECK (expires_at > issued_at),
 state TEXT NOT NULL CHECK (state IN ('open','draining','closed')),
 FOREIGN KEY(kind,resource_id) REFERENCES regional_slot_budgets(kind,resource_id)
);
CREATE TABLE IF NOT EXISTS regional_primary_slots (
 kind TEXT NOT NULL,
 resource_id BIGINT NOT NULL,
 request_id VARCHAR(128) NOT NULL,
 released BOOLEAN NOT NULL DEFAULT false,
 PRIMARY KEY(kind,resource_id,request_id),
 FOREIGN KEY(kind,resource_id) REFERENCES regional_slot_budgets(kind,resource_id)
);
CREATE TABLE IF NOT EXISTS regional_local_slot_grants (
 lease_id VARCHAR(63) PRIMARY KEY,
 grant_payload JSONB NOT NULL,
 region_id VARCHAR(63) NOT NULL,
 kind TEXT NOT NULL,
 resource_id BIGINT NOT NULL CHECK (resource_id > 0),
 slots INTEGER NOT NULL CHECK (slots > 0),
 used INTEGER NOT NULL DEFAULT 0 CHECK (used >= 0),
 state TEXT NOT NULL CHECK (state IN ('open','draining','closed')),
 CHECK (used <= slots)
);
CREATE TABLE IF NOT EXISTS regional_local_slots (
 lease_id VARCHAR(63) NOT NULL REFERENCES regional_local_slot_grants(lease_id),
 request_id VARCHAR(128) NOT NULL,
 kind TEXT NOT NULL,
 resource_id BIGINT NOT NULL,
 released BOOLEAN NOT NULL DEFAULT false,
 PRIMARY KEY(lease_id,request_id),
 UNIQUE(kind,resource_id,request_id)
);

CREATE INDEX IF NOT EXISTS regional_local_slot_grants_resource_idx ON regional_local_slot_grants(region_id,kind,resource_id,state);
-- Permanent cancellation identities fence delayed commands across restarts.
CREATE TABLE regional_slot_cancellations (
 region_id TEXT NOT NULL,
 kind TEXT NOT NULL,
 resource_id BIGINT NOT NULL,
 request_id VARCHAR(128) NOT NULL,
 PRIMARY KEY(region_id,kind,resource_id,request_id)
);
CREATE TABLE regional_key_queue (
 sequence BIGSERIAL UNIQUE NOT NULL,
 region_id TEXT NOT NULL,
 key_id BIGINT NOT NULL,
 request_id VARCHAR(128) NOT NULL,
 deadline_ms BIGINT NOT NULL,
 key_limit INTEGER NOT NULL,
 state TEXT NOT NULL CHECK(state IN ('waiting','acquired','aborted','timeout')),
 PRIMARY KEY(region_id,key_id,request_id)
);
CREATE INDEX regional_key_queue_head ON regional_key_queue(region_id,key_id,sequence) WHERE state='waiting';
CREATE TABLE regional_broker_operations (
 operation_id VARCHAR(128) PRIMARY KEY,
 operation TEXT NOT NULL,
 payload JSONB NOT NULL,
 state TEXT NOT NULL DEFAULT 'pending' CHECK(state IN ('pending','installed','rejected')),
 created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp()
);
CREATE TABLE regional_live_handoffs (
 region_id TEXT NOT NULL,
 lease_id VARCHAR(128) NOT NULL,
 identity JSONB NOT NULL,
 state TEXT NOT NULL CHECK(state IN ('active','aborted','closed')),
 PRIMARY KEY(region_id,lease_id)
);
CREATE TABLE regional_runtime_members (
 epoch VARCHAR(128) NOT NULL,
 instance_id VARCHAR(128) NOT NULL,
 role TEXT NOT NULL,
 heartbeat_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(epoch,instance_id)
);

CREATE TABLE regional_slot_issue_rejections (
 lease_id VARCHAR(63) PRIMARY KEY,
 payload JSONB NOT NULL
);

CREATE TABLE regional_cutover_evidence (
 epoch VARCHAR(128) PRIMARY KEY,
 inventory_sha256 CHAR(64) NOT NULL,
 payload JSONB NOT NULL,
 verified_at TIMESTAMPTZ NOT NULL
);
-- Immutable content-addressed pricing. Application roles must not UPDATE or
-- DELETE published prices while requests/outbox/settlements refer to them.
CREATE TABLE IF NOT EXISTS regional_prices (
 version VARCHAR(64) PRIMARY KEY CHECK (version ~ '^[0-9a-f]{64}$'),
 price JSONB NOT NULL,
 created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE FUNCTION reject_regional_price_mutation() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 RAISE EXCEPTION 'regional pricing is immutable; publish a new version';
END;
$$;
CREATE TRIGGER regional_prices_immutable BEFORE UPDATE OR DELETE ON regional_prices
 FOR EACH ROW EXECUTE FUNCTION reject_regional_price_mutation();

-- Main-site in-flight money is deducted from the SAME spendable user row as
-- regional grants. Identity and unresolved holds survive process restart.
CREATE TABLE IF NOT EXISTS regional_primary_requests (
 request_id VARCHAR(63) PRIMARY KEY,
 user_id BIGINT NOT NULL REFERENCES users(id),
 request JSONB NOT NULL,
 maximum BIGINT NOT NULL CHECK (maximum > 0 AND maximum % 10 = 0),
 state TEXT NOT NULL CHECK (state IN ('reserved','started','completed','canceled')),
 event JSONB
);
ALTER TABLE regional_primary_requests ADD COLUMN balance_funded BOOLEAN NOT NULL DEFAULT true;

ALTER TABLE regional_quota_leases ADD COLUMN api_key_id BIGINT NOT NULL DEFAULT 0;
ALTER TABLE regional_quota_leases ADD COLUMN account_id BIGINT NOT NULL DEFAULT 0;
ALTER TABLE regional_quota_leases ADD COLUMN billing_mode TEXT NOT NULL DEFAULT '';
CREATE TABLE regional_budget_allocations (
 allocation_id VARCHAR(80) PRIMARY KEY,
 user_id BIGINT NOT NULL,
 api_key_id BIGINT NOT NULL,
 account_id BIGINT NOT NULL,
 subscription_id BIGINT NOT NULL DEFAULT 0,
 platform TEXT NOT NULL,
 maximum BIGINT NOT NULL CHECK(maximum>0 AND maximum%10=0),
 spent BIGINT NOT NULL DEFAULT 0 CHECK(spent>=0 AND spent%10=0),
 state TEXT NOT NULL DEFAULT 'held' CHECK(state IN ('held','closed')),
 CHECK(spent<=maximum)
);
CREATE INDEX regional_budget_key ON regional_budget_allocations(api_key_id) WHERE state='held';
CREATE INDEX regional_budget_account ON regional_budget_allocations(account_id) WHERE state='held';
CREATE INDEX regional_budget_user ON regional_budget_allocations(user_id,platform) WHERE state='held';

CREATE TABLE regional_funds_imports(epoch TEXT PRIMARY KEY, imported_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp());
CREATE TABLE regional_funds_members(epoch TEXT NOT NULL,instance_id TEXT NOT NULL,heartbeat_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),PRIMARY KEY(epoch,instance_id));
-- Additive upgrade: never change migration 282 after it has been distributed.
-- Both API keys and subscriptions can change groups. Neither current row proves
-- an old allocation's original admission group, so never backfill from them.
ALTER TABLE regional_budget_allocations ADD COLUMN group_id BIGINT;
ALTER TABLE regional_budget_allocations ADD CONSTRAINT regional_allocation_group_positive CHECK(group_id IS NULL OR group_id>0);
-- NULL group is explicit unknown attribution. Existing money and permanent IDs
-- remain intact. Stop new admissions before this upgrade and drain old grants.
-- Runtime refuses new primary admissions/grants while any unknown held allocation
-- exists; verified late settlement retains NULL group metadata, never guesses it.

-- Funding kind/subscription ID are already persisted in the old allocation.
-- Repair that proven metadata without guessing a historical group or changing
-- money, event identities, outbox acknowledgments or spent counters.
UPDATE usage_logs u SET subscription_id=NULLIF(a.subscription_id,0),
 billing_type=CASE WHEN a.subscription_id=0 THEN 0 ELSE 1 END,billing_mode='token'
FROM regional_budget_allocations a
WHERE a.allocation_id='request:'||u.request_id AND a.api_key_id=u.api_key_id;
UPDATE usage_logs u SET subscription_id=NULLIF(a.subscription_id,0),
 billing_type=CASE WHEN a.subscription_id=0 THEN 0 ELSE 1 END,billing_mode='token'
FROM regional_settled_events e,regional_budget_allocations a
WHERE e.event_id=u.request_id AND a.allocation_id='grant:'||e.lease_id AND a.api_key_id=u.api_key_id;
