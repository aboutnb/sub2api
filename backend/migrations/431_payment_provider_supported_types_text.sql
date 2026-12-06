-- Multi-network providers can exceed the legacy 200-character method list.
-- Widen storage without changing existing provider configuration or orders.
ALTER TABLE payment_provider_instances
    ALTER COLUMN supported_types TYPE TEXT;
