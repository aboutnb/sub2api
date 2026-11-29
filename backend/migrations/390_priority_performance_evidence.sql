-- Additive performance evidence; existing connectivity plans remain unchanged.
CREATE TABLE IF NOT EXISTS request_timing_details (
    usage_log_id BIGINT NOT NULL,
    trace_id UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    detail JSONB NOT NULL,
    PRIMARY KEY (usage_log_id, trace_id)
);
CREATE INDEX IF NOT EXISTS request_timing_details_created_at_idx
    ON request_timing_details(created_at);

ALTER TABLE scheduled_test_plans ADD COLUMN IF NOT EXISTS pelican_config JSONB;
ALTER TABLE scheduled_test_plans ADD COLUMN IF NOT EXISTS running_until TIMESTAMPTZ;
ALTER TABLE scheduled_test_results ADD COLUMN IF NOT EXISTS pelican_config JSONB;
ALTER TABLE scheduled_test_results ADD COLUMN IF NOT EXISTS quality_judgment JSONB;
ALTER TABLE scheduled_test_results ADD COLUMN IF NOT EXISTS quality_round_id TEXT NOT NULL DEFAULT '';
ALTER TABLE scheduled_test_results ADD COLUMN IF NOT EXISTS quality_action TEXT NOT NULL DEFAULT '';
CREATE UNIQUE INDEX IF NOT EXISTS scheduled_test_quality_account_unique
    ON scheduled_test_plans(account_id) WHERE pelican_config->'quality' IS NOT NULL;
CREATE TABLE IF NOT EXISTS account_quality_states (
    plan_id BIGINT PRIMARY KEY REFERENCES scheduled_test_plans(id) ON DELETE CASCADE,
    state JSONB NOT NULL DEFAULT '{}'
);
