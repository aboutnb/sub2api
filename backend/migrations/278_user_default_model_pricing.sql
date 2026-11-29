ALTER TABLE users ADD COLUMN default_model_pricing BOOLEAN NOT NULL DEFAULT FALSE;

CREATE FUNCTION enqueue_user_pricing_auth_invalidation()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    PERFORM enqueue_auth_cache_invalidation(k.key)
    FROM api_keys k WHERE k.user_id = NEW.id AND k.deleted_at IS NULL AND k.key <> '';
    RETURN NEW;
END;
$$;
CREATE TRIGGER trg_user_pricing_auth_invalidation
AFTER UPDATE OF default_model_pricing ON users
FOR EACH ROW WHEN (OLD.default_model_pricing IS DISTINCT FROM NEW.default_model_pricing)
EXECUTE FUNCTION enqueue_user_pricing_auth_invalidation();
