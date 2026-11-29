-- Preserve the provider attribution and procurement terms at request write time.
ALTER TABLE usage_logs ADD COLUMN IF NOT EXISTS supplier_cost_snapshot JSONB;
CREATE FUNCTION capture_supplier_cost_snapshot() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    SELECT jsonb_build_object('id',p.id,'name',p.name,'estimate',
        COALESCE(NEW.account_stats_cost,NEW.total_cost)*p.cost_multiplier)
      INTO NEW.supplier_cost_snapshot
      FROM accounts a JOIN mature_providers p ON p.id::text=a.extra->>'provider_id'
      WHERE a.id=NEW.account_id;
    RETURN NEW;
END $$;
CREATE TRIGGER capture_supplier_cost BEFORE INSERT ON usage_logs FOR EACH ROW
    EXECUTE FUNCTION capture_supplier_cost_snapshot();
CREATE TABLE supplier_daily_spend (
    provider_id BIGINT NOT NULL, spend_day DATE NOT NULL, currency TEXT NOT NULL,
    spend NUMERIC NOT NULL, observed_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY(provider_id,spend_day,currency)
);
