ALTER TABLE channel_model_pricing
    ADD COLUMN IF NOT EXISTS publish_custom_price BOOLEAN NOT NULL DEFAULT FALSE;

COMMENT ON COLUMN channel_model_pricing.publish_custom_price IS
    'Opt in to publish the configured base price and its discounted quote; false keeps custom amounts private.';
