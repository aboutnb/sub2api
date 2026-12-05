-- Additive delivery journal: no historical charges are replayed or backfilled.
CREATE TABLE usage_billing_events (
    request_id VARCHAR(255) NOT NULL,
    api_key_id BIGINT NOT NULL,
    request_fingerprint VARCHAR(64) NOT NULL,
    schema_version INTEGER NOT NULL,
    payload JSONB NOT NULL,
    state TEXT NOT NULL DEFAULT 'pending' CHECK (state IN ('pending','applied','complete','legacy','blocked')),
    result JSONB,
    observed_at TIMESTAMPTZ NOT NULL,
    staged_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    attempts INTEGER NOT NULL DEFAULT 0,
    failure_code TEXT,
    applied_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    PRIMARY KEY (request_id, api_key_id)
);
CREATE INDEX usage_billing_events_pending ON usage_billing_events(next_attempt_at, staged_at) WHERE state IN ('pending','applied');

-- Keep durable increments separate from legacy Redis absolute-value snapshots.
CREATE TABLE usage_platform_quota_totals (
    quota_id BIGINT PRIMARY KEY REFERENCES user_platform_quotas(id) ON DELETE CASCADE,
    daily_usage_usd NUMERIC(20,8) NOT NULL DEFAULT 0,
    daily_window_start TIMESTAMPTZ NOT NULL,
    legacy_daily_anchor TIMESTAMPTZ NOT NULL,
    weekly_usage_usd NUMERIC(20,8) NOT NULL DEFAULT 0,
    weekly_window_start TIMESTAMPTZ NOT NULL,
    legacy_weekly_anchor TIMESTAMPTZ NOT NULL,
    monthly_usage_usd NUMERIC(20,8) NOT NULL DEFAULT 0,
    monthly_window_start TIMESTAMPTZ NOT NULL,
    legacy_monthly_anchor TIMESTAMPTZ NOT NULL
);
CREATE VIEW usage_platform_quota_effective AS
SELECT q.id, q.user_id, q.platform, q.daily_limit_usd, q.weekly_limit_usd, q.monthly_limit_usd,
    CASE WHEN p.daily_window_start >= COALESCE(q.daily_window_start, '-infinity'::timestamptz)
         THEN p.daily_usage_usd + CASE WHEN p.daily_window_start = q.daily_window_start THEN q.daily_usage_usd ELSE 0 END
         ELSE q.daily_usage_usd END AS daily_usage_usd,
    GREATEST(q.daily_window_start, p.daily_window_start) AS daily_window_start,
    CASE WHEN p.weekly_window_start >= COALESCE(q.weekly_window_start, '-infinity'::timestamptz)
         THEN p.weekly_usage_usd + CASE WHEN p.weekly_window_start = q.weekly_window_start THEN q.weekly_usage_usd ELSE 0 END
         ELSE q.weekly_usage_usd END AS weekly_usage_usd,
    GREATEST(q.weekly_window_start, p.weekly_window_start) AS weekly_window_start,
    CASE WHEN p.monthly_window_start >= COALESCE(q.monthly_window_start, '-infinity'::timestamptz)
         THEN p.monthly_usage_usd + CASE WHEN p.monthly_window_start = q.monthly_window_start THEN q.monthly_usage_usd ELSE 0 END
         ELSE q.monthly_usage_usd END AS monthly_usage_usd,
    GREATEST(q.monthly_window_start, p.monthly_window_start) AS monthly_window_start,
    q.deleted_at
FROM user_platform_quotas q LEFT JOIN usage_platform_quota_totals p ON p.quota_id=q.id;

