\set ON_ERROR_STOP on
BEGIN;
CREATE SCHEMA aivoza_profit_migration_test;
SET LOCAL search_path TO aivoza_profit_migration_test, pg_catalog;

-- Minimal pre-existing tables: this tests the feature migrations in isolation,
-- not the application's full upgrade sequence.
CREATE TABLE accounts (id BIGINT PRIMARY KEY, extra JSONB NOT NULL DEFAULT '{}',
    credentials JSONB NOT NULL DEFAULT '{}', type TEXT, platform TEXT);
