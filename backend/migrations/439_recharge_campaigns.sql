-- No data migration: existing pools and historical payment contributions stay intact.
CREATE TABLE IF NOT EXISTS lottery_campaigns (
    pool_id BIGINT PRIMARY KEY REFERENCES lottery_pools(id) ON DELETE CASCADE,
    state TEXT NOT NULL CHECK (state IN ('draft','published','paused','ended','archived')),
    description TEXT NOT NULL,
    steps TEXT NOT NULL,
    starts_at TIMESTAMPTZ,
    ends_at TIMESTAMPTZ,
    CHECK (ends_at IS NULL OR starts_at IS NULL OR starts_at < ends_at)
);

CREATE TABLE IF NOT EXISTS lottery_payment_bindings (
    order_id BIGINT PRIMARY KEY REFERENCES payment_orders(id),
    pool_id BIGINT NOT NULL REFERENCES lottery_pools(id),
    currency TEXT NOT NULL,
    pay_base NUMERIC NOT NULL CHECK (pay_base > 0),
    quoted_total NUMERIC NOT NULL CHECK (quoted_total > 0),
    multiplier NUMERIC NOT NULL CHECK (multiplier > 0),
    cutoff TIMESTAMPTZ NOT NULL,
    settled_at TIMESTAMPTZ,
    outcome TEXT
);
CREATE INDEX IF NOT EXISTS lottery_binding_pending ON lottery_payment_bindings(pool_id, order_id)
    WHERE settled_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS lottery_paid_source_once ON lottery_contributions(source_id)
    WHERE source_type = 'paid_order';
