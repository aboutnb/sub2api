CREATE TABLE qq_ranking_activity (
    app_id TEXT NOT NULL, group_id TEXT NOT NULL, day DATE NOT NULL,
    member_id TEXT NOT NULL, user_id BIGINT NOT NULL, messages BIGINT NOT NULL,
    PRIMARY KEY(app_id,group_id,day,member_id,user_id)
);
CREATE TABLE qq_ranking_settlements (
    app_id TEXT NOT NULL, group_id TEXT NOT NULL, day DATE NOT NULL,
    receipt JSONB NOT NULL, created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    notified_at TIMESTAMPTZ,
    PRIMARY KEY(app_id,group_id,day)
);
