//go:build integration

package repository

import (
	"context"
	"strings"
	"testing"

	dbmigrations "github.com/Wei-Shaw/sub2api/migrations"
	"github.com/stretchr/testify/require"
)

func TestMigration431PaymentProviderSupportedTypes(t *testing.T) {
	tx := testTx(t)
	ctx := context.Background()
	// Shadow the live test table to exercise the legacy shape in isolation.
	_, err := tx.ExecContext(ctx, `CREATE TEMP TABLE payment_provider_instances
        (LIKE public.payment_provider_instances INCLUDING DEFAULTS) ON COMMIT DROP`)
	require.NoError(t, err)
	_, err = tx.ExecContext(ctx, `ALTER TABLE payment_provider_instances ALTER COLUMN supported_types TYPE VARCHAR(200)`)
	require.NoError(t, err)
	_, err = tx.ExecContext(ctx, `INSERT INTO payment_provider_instances (provider_key, name, config, supported_types)
        VALUES ('easypay', 'existing', 'preserved-config', 'usdt.trc20')`)
	require.NoError(t, err)
	migrationSQL, err := dbmigrations.FS.ReadFile("431_payment_provider_supported_types_text.sql")
	require.NoError(t, err)
	for range 2 {
		_, err = tx.ExecContext(ctx, string(migrationSQL))
		require.NoError(t, err)
	}
	var methods, config string
	require.NoError(t, tx.QueryRowContext(ctx, `SELECT supported_types, config FROM payment_provider_instances WHERE name = 'existing'`).Scan(&methods, &config))
	require.Equal(t, "usdt.trc20", methods)
	require.Equal(t, "preserved-config", config)
	all := strings.Repeat("custom_method,", 30)
	require.Greater(t, len(all), 200)
	_, err = tx.ExecContext(ctx, `UPDATE payment_provider_instances SET supported_types = $1 WHERE name = 'existing'`, all)
	require.NoError(t, err)
	require.NoError(t, tx.QueryRowContext(ctx, `SELECT supported_types FROM payment_provider_instances WHERE name = 'existing'`).Scan(&methods))
	require.Equal(t, all, methods)
}
