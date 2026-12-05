-- Retire report-only ownership and bill synchronization. Preserve supplier,
-- pricing, usage, upstream channel and account binding records. Do not infer
-- which upstream channels are disposable from their names or old ownership.
SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '10min';

DROP TRIGGER IF EXISTS provider_profit_on_create ON mature_providers;
DROP TRIGGER IF EXISTS provider_profit_identity_change ON mature_providers;
DROP TRIGGER IF EXISTS provider_profit_record_manual ON upstream_channel_bindings;
DROP TRIGGER IF EXISTS provider_profit_source_create ON accounts;
DROP TRIGGER IF EXISTS provider_profit_source_delete ON accounts;
DROP TRIGGER IF EXISTS provider_profit_source_edit ON accounts;

DROP FUNCTION IF EXISTS provider_profit_account_at(bigint, timestamptz);
DROP FUNCTION IF EXISTS provider_profit_import_source(jsonb, text, text, text);
DROP TABLE IF EXISTS provider_profit_sync_runs;
DROP TABLE IF EXISTS provider_profit_charges;
DROP TABLE IF EXISTS provider_profit_links;
DROP TABLE IF EXISTS provider_profit_channel_history;
DROP TABLE IF EXISTS provider_profit_manual_history;
DROP TABLE IF EXISTS provider_profit_account_source_history;

DROP FUNCTION IF EXISTS provider_profit_on_create();
DROP FUNCTION IF EXISTS provider_profit_on_identity_change();
DROP FUNCTION IF EXISTS provider_profit_make_link(bigint, text, bigint);
DROP FUNCTION IF EXISTS provider_profit_record_link();
DROP FUNCTION IF EXISTS provider_profit_record_manual();
DROP FUNCTION IF EXISTS provider_profit_record_source();
DROP FUNCTION IF EXISTS provider_profit_guard_charge_update();
DROP FUNCTION IF EXISTS provider_profit_positive_id(text);
DROP FUNCTION IF EXISTS provider_profit_origin(text);
