ALTER TABLE scheduled_test_plans ADD COLUMN latency_budget_ms integer NOT NULL DEFAULT 0 CHECK (latency_budget_ms BETWEEN 0 AND 300000);
ALTER TABLE scheduled_test_results ADD COLUMN latency_budget_ms integer NOT NULL DEFAULT 0 CHECK (latency_budget_ms BETWEEN 0 AND 300000);
