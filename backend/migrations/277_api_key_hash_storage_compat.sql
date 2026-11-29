-- Compatibility phase only: do not rewrite existing credentials at startup.
-- Enable only after both serving and rollback binaries understand the envelope.
CREATE TABLE IF NOT EXISTS api_key_storage_policy (
    id BOOLEAN PRIMARY KEY DEFAULT TRUE CHECK (id),
    hash_writes BOOLEAN NOT NULL DEFAULT FALSE
);
INSERT INTO api_key_storage_policy (id, hash_writes) VALUES (TRUE, FALSE)
ON CONFLICT (id) DO NOTHING;

CREATE OR REPLACE FUNCTION api_key_invalidation_digest(value TEXT)
RETURNS TEXT LANGUAGE sql IMMUTABLE STRICT AS $$
    SELECT CASE WHEN value ~ '^sha256\$[0-9a-f]{64}\$[^$]{0,8}$'
        THEN split_part(value, '$', 2)
        ELSE encode(sha256(convert_to(value, 'UTF8')), 'hex') END
$$;

CREATE OR REPLACE FUNCTION protect_api_key_storage()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.purpose = 'image_studio' OR NEW.deleted_at IS NOT NULL THEN RETURN NEW; END IF;
    IF COALESCE((SELECT hash_writes FROM api_key_storage_policy WHERE id), FALSE)
       AND NEW.key NOT LIKE 'sha256$%' THEN
        NEW.key := 'sha256$' || encode(sha256(convert_to(NEW.key, 'UTF8')), 'hex') || '$' ||
            CASE WHEN char_length(NEW.key) >= 13 THEN left(NEW.key, 8) ELSE '' END;
    END IF;
    RETURN NEW;
END;
$$;
CREATE TRIGGER trg_api_key_hash_storage BEFORE INSERT OR UPDATE OF key ON api_keys
FOR EACH ROW EXECUTE FUNCTION protect_api_key_storage();

-- Preserve every existing invalidation condition while changing only how its
-- cache identity is computed. Old plaintext and hashes resolve to the same ID.
DO $$
DECLARE
    fn TEXT;
    definition TEXT;
BEGIN
    FOREACH fn IN ARRAY ARRAY['enqueue_auth_cache_invalidation(text)',
        'enqueue_user_auth_cache_invalidation()', 'enqueue_group_auth_cache_invalidation()',
        'enqueue_allowed_group_auth_cache_invalidation()'] LOOP
        definition := pg_get_functiondef(fn::regprocedure);
        definition := replace(definition, 'encode(sha256(convert_to(raw_key, ''UTF8'')), ''hex'')',
            'api_key_invalidation_digest(raw_key)');
        definition := replace(definition, 'encode(sha256(convert_to(k.key, ''UTF8'')), ''hex'')',
            'api_key_invalidation_digest(k.key)');
        EXECUTE definition;
    END LOOP;
END;
$$;
