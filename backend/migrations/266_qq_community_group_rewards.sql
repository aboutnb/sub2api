-- Per-group, operator-controlled reward switches. A daily member reward is
-- credited only after an authenticated QQ event and verified account binding.
CREATE TABLE IF NOT EXISTS qq_community_group_settings (
    app_id TEXT NOT NULL REFERENCES qq_community_apps(app_id) ON DELETE CASCADE,
    group_id TEXT NOT NULL,
    checkin_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    checkin_amount NUMERIC(20,8) NOT NULL DEFAULT 0 CHECK (checkin_amount >= 0 AND checkin_amount <= 1000),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (app_id, group_id)
);
