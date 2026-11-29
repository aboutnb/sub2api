-- Preserve the existing application as a disabled draft. Enabling the full
-- engine imports current data in the same transaction as the configuration.
INSERT INTO settings(key,value,updated_at)
SELECT 'qq_bot_config', jsonb_build_object(
    'enabled',false,'app_id',app_id,'app_secret',encrypted_app_secret,
    'allowed_groups',to_jsonb(allowed_group_ids),'chat_disabled',true
)::text,NOW()
FROM qq_community_apps
ORDER BY enabled DESC,updated_at DESC,app_id
LIMIT 1
ON CONFLICT(key) DO NOTHING;

ALTER TABLE qq_bot_transfer_history ADD COLUMN IF NOT EXISTS community_source_id BIGINT;
CREATE UNIQUE INDEX IF NOT EXISTS qq_bot_transfer_community_source
    ON qq_bot_transfer_history(community_source_id) WHERE community_source_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS qq_bot_community_upgrades (
    app_id TEXT PRIMARY KEY,
    upgraded_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
ALTER TABLE qq_bot_rewards DROP CONSTRAINT IF EXISTS qq_bot_rewards_kind_check;
ALTER TABLE qq_bot_rewards ADD CONSTRAINT qq_bot_rewards_kind_check CHECK
    (kind IN ('checkin','invite','lottery','redemption','growth','streak','ranking','activity'));

-- Once upgraded, do not silently reactivate the old reward engine.
CREATE OR REPLACE FUNCTION prevent_qq_community_reactivation() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.enabled AND EXISTS(SELECT 1 FROM qq_bot_community_upgrades WHERE app_id=NEW.app_id) THEN
        RAISE EXCEPTION 'This QQ application is managed by QQBot; use QQBot configuration';
    END IF;
    RETURN NEW;
END;
$$;
DROP TRIGGER IF EXISTS qq_community_no_reactivation ON qq_community_apps;
CREATE TRIGGER qq_community_no_reactivation BEFORE INSERT OR UPDATE ON qq_community_apps
FOR EACH ROW EXECUTE FUNCTION prevent_qq_community_reactivation();
