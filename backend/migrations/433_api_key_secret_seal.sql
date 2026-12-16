ALTER TABLE api_keys ADD COLUMN IF NOT EXISTS secret_seal VARCHAR(256);

-- Also invalidate backups on credential changes made outside the application.
CREATE OR REPLACE FUNCTION invalidate_api_key_seal() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.key IS DISTINCT FROM OLD.key OR NEW.deleted_at IS NOT NULL THEN
        NEW.secret_seal := NULL;
    END IF;
    RETURN NEW;
END;
$$;
CREATE TRIGGER trg_invalidate_api_key_seal BEFORE UPDATE OF key, deleted_at ON api_keys
FOR EACH ROW EXECUTE FUNCTION invalidate_api_key_seal();
