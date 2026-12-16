ALTER TABLE groups
    ADD COLUMN IF NOT EXISTS refusal_billing_mode varchar(16) NOT NULL DEFAULT 'free',
    ADD COLUMN IF NOT EXISTS refusal_price numeric(18,8) NOT NULL DEFAULT 0;
