-- NULL retains the pre-existing unrestricted model scope.
ALTER TABLE account_groups ADD COLUMN IF NOT EXISTS allowed_models jsonb;
