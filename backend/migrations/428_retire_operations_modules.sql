-- Retire only the private state of channel/profit operations and priority scheduling.
-- Shared provider, pricing, routing and account-performance data must survive.
SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '10min';

DROP TABLE IF EXISTS channel_operation_members;
DROP TABLE IF EXISTS channel_operation_upstreams;
ALTER TABLE channels DROP COLUMN IF EXISTS operations_revision;
DROP TABLE IF EXISTS provider_spend_snapshots;

DELETE FROM settings WHERE key = 'priority_scheduling_v1';
