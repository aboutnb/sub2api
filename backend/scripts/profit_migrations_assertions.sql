INSERT INTO mature_providers (id, name, site_type, base_url)
VALUES (7001, 'Profit fixture', 'sub2api', 'https://supplier.invalid');
INSERT INTO accounts (id, extra, credentials, type, platform)
VALUES (7002, '{"provider_binding":{"provider_id":7001,"provider_revision":1,"key_id":"fixture"}}',
    '{"api_key":"synthetic","base_url":"https://supplier.invalid"}', 'apikey', 'openai');

DO $$
DECLARE cid BIGINT; original_time TIMESTAMPTZ; owner RECORD;
BEGIN
    SELECT channel_id INTO STRICT cid FROM provider_profit_links WHERE provider_id=7001;
    original_time := clock_timestamp();
    SELECT * INTO STRICT owner FROM provider_profit_account_at(7002, original_time);
    IF owner.provider_id <> 7001 OR owner.channel_id <> cid OR owner.key_id <> 'fixture' THEN
        RAISE EXCEPTION 'import ownership was not captured';
    END IF;
    INSERT INTO upstream_channel_bindings (account_id, channel_id, revision) VALUES (7002, NULL, 1);
    SELECT * INTO STRICT owner FROM provider_profit_account_at(7002, clock_timestamp());
    IF owner.channel_id IS NOT NULL OR owner.assignment <> 'manual_unlinked' THEN
        RAISE EXCEPTION 'explicit unlink did not take precedence';
    END IF;
    SELECT * INTO STRICT owner FROM provider_profit_account_at(7002, original_time);
    IF owner.channel_id <> cid THEN RAISE EXCEPTION 'historical ownership changed'; END IF;

    UPDATE mature_providers SET base_url='https://replacement.invalid', revision=2 WHERE id=7001;
    IF (SELECT count(*) FROM provider_profit_channel_history WHERE provider_id=7001) <> 2 THEN
        RAISE EXCEPTION 'provider identity change did not create history';
    END IF;
END;
$$;

INSERT INTO provider_profit_charges (usage_log_id, provider_id, account_id, channel_id,
    identity_from, origin_hash, upstream_usage_id, upstream_user_id, key_id,
    upstream_request_id_hash, local_created_at, upstream_created_at, amount)
VALUES (1,7001,7002,1,clock_timestamp(),repeat('a',64),1,1,1,repeat('b',64),clock_timestamp(),clock_timestamp(),2);
UPDATE provider_profit_charges SET settled_amount=2 WHERE usage_log_id=1;
DO $$
BEGIN
    BEGIN
        UPDATE provider_profit_charges SET amount=3 WHERE usage_log_id=1;
        RAISE EXCEPTION 'immutable amount was changed';
    EXCEPTION WHEN raise_exception THEN
        IF SQLERRM <> 'provider profit charge evidence is immutable' THEN RAISE; END IF;
    END;
    BEGIN
        DELETE FROM provider_profit_charges WHERE usage_log_id=1;
        RAISE EXCEPTION 'immutable evidence was deleted';
    EXCEPTION WHEN raise_exception THEN
        IF SQLERRM <> 'provider profit charge evidence is immutable' THEN RAISE; END IF;
    END;
    IF (SELECT evidence_kind FROM provider_profit_charges WHERE usage_log_id=1) <> 'settled_debit' THEN
        RAISE EXCEPTION 'settlement classification failed';
    END IF;
END;
$$;
INSERT INTO provider_profit_sync_runs VALUES (7001,'2026-11-01','2026-11-02',clock_timestamp(),1,0);
INSERT INTO provider_spend_snapshots (provider_id,window_from,window_until,amount,currency)
VALUES (7001,'2026-11-01','2026-11-02',2,'USD');
INSERT INTO account_performance_monitors (account_id) VALUES (7002);
INSERT INTO account_performance_events (account_id,action,revision,pause_generation,evidence)
VALUES (7002,'configure',0,0,'{}');
SELECT 'profit migrations and ownership/immutability checks passed' AS result;
ROLLBACK;
