ALTER TABLE qq_community_group_settings
    ADD COLUMN IF NOT EXISTS activity_messages INTEGER NOT NULL DEFAULT 0 CHECK (activity_messages BETWEEN 0 AND 10000),
    ADD COLUMN IF NOT EXISTS activity_amount NUMERIC(20,8) NOT NULL DEFAULT 0 CHECK (activity_amount BETWEEN 0 AND 1000);

CREATE TABLE IF NOT EXISTS qq_community_daily_activity (
    app_id TEXT NOT NULL,
    group_id TEXT NOT NULL,
    member_id TEXT NOT NULL,
    activity_day DATE NOT NULL,
    messages INTEGER NOT NULL,
    PRIMARY KEY(app_id, group_id, member_id, activity_day)
);
