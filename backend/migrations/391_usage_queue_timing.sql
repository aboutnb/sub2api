-- NULL preserves historical requests whose queue timing was not measured.
ALTER TABLE usage_logs ADD COLUMN IF NOT EXISTS queue_timing JSONB;
ALTER TABLE usage_logs ADD COLUMN IF NOT EXISTS queue_wait_ms INTEGER;
COMMENT ON COLUMN usage_logs.queue_timing IS 'Measured server/forward timing with source and scope; NULL means unknown';
