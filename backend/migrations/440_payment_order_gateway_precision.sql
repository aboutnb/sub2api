-- Keep the 18 integer digits; only the gateway amount needs a third decimal.
-- Do not infer discarded digits for historical payments or change USD balances.
SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '60s';
ALTER TABLE payment_orders ALTER COLUMN pay_amount TYPE NUMERIC(21,3);
