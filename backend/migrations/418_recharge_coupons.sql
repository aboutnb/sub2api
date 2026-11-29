ALTER TABLE qq_bot_reward_codes ADD COLUMN IF NOT EXISTS coupon_template_id BIGINT REFERENCES recharge_coupon_templates(id);
ALTER TABLE qq_bot_reward_codes DROP CONSTRAINT IF EXISTS qq_bot_reward_codes_reward_type_check;
ALTER TABLE qq_bot_reward_codes ADD CONSTRAINT qq_bot_reward_codes_reward_type_check CHECK (reward_type IN ('balance','chances','physical','other','coupon'));


ALTER TABLE qq_bot_reward_codes DROP CONSTRAINT IF EXISTS qq_bot_reward_codes_source_check;
ALTER TABLE qq_bot_reward_codes ADD CONSTRAINT qq_bot_reward_codes_source_check CHECK (
 (source_kind='code' AND source_key IS NULL AND code_hash IS NOT NULL)
 OR (source_kind IN ('growth','streak','ranking','checkin','invite','lottery') AND source_key IS NOT NULL AND code_hash IS NULL AND status IN ('pending','fulfilled'))
);
