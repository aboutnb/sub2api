//go:build integration

package repository

import (
	"context"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestSupplierFirstRefreshCapturesWallet(t *testing.T) {
	ctx := context.Background()
	r := &channelRepository{db: integrationDB}
	p, err := r.CreateMatureProvider(ctx, service.MatureProviderInput{Name: "Test wallet", SiteType: "newapi", BaseURL: "https://supplier.example.org"})
	require.NoError(t, err)
	t.Cleanup(func() {
		_, _ = integrationDB.ExecContext(ctx, `DELETE FROM supplier_daily_spend WHERE provider_id=$1`, p.ID)
		_, _ = integrationDB.ExecContext(ctx, `DELETE FROM mature_providers WHERE id=$1`, p.ID)
	})
	spend := 2.5
	updated, err := r.WithMatureProviderSession(ctx, p.ID, p.Revision, func(context.Context, *service.MatureProvider, string) (service.ProviderSessionUpdate, error) {
		return service.ProviderSessionUpdate{Metrics: &service.ProviderMetrics{TodaySpend: &spend, Currency: "USD"}}, nil
	})
	require.NoError(t, err)
	var matches bool
	require.NoError(t, integrationDB.QueryRowContext(ctx, `SELECT observed_at=$2 AND spend=$3 FROM supplier_daily_spend WHERE provider_id=$1`, p.ID, updated.ObservedAt, spend).Scan(&matches))
	require.True(t, matches)
}

func TestSupplierSnapshotsKeepAttributionAndSharedWalletScope(t *testing.T) {
	ctx := context.Background()
	tx, err := integrationDB.BeginTx(ctx, nil)
	require.NoError(t, err)
	defer tx.Rollback()
	for _, statement := range []string{
		"CREATE TEMP TABLE accounts(id bigint,extra jsonb) ON COMMIT DROP",
		"CREATE TEMP TABLE mature_providers(id bigint,name text,cost_multiplier numeric) ON COMMIT DROP",
		"CREATE TEMP TABLE usage_logs(account_id bigint,channel_id bigint,actual_cost numeric,total_cost numeric,account_stats_cost numeric,supplier_cost_snapshot jsonb,created_at timestamptz) ON COMMIT DROP",
		"CREATE TEMP TABLE supplier_daily_spend(provider_id bigint,spend_day date,currency text,spend numeric,observed_at timestamptz) ON COMMIT DROP",
		"CREATE TRIGGER capture BEFORE INSERT ON usage_logs FOR EACH ROW EXECUTE FUNCTION capture_supplier_cost_snapshot()",
		`INSERT INTO accounts VALUES(1,'{"provider_id":7}')`,
		"INSERT INTO mature_providers VALUES(7,'Supplier',2)",
		"INSERT INTO usage_logs VALUES (1,1,10,2,NULL,NULL,'2026-11-20 17:00Z'),(1,2,20,3,NULL,NULL,'2026-11-20 18:00Z')",
		"UPDATE mature_providers SET cost_multiplier=12",
		"INSERT INTO supplier_daily_spend VALUES(7,'2026-11-21','USD',11,'2026-11-21 03:00Z')",
	} {
		_, err = tx.ExecContext(ctx, statement)
		require.NoError(t, err)
	}
	rows, err := readSupplierCosts(ctx, tx, 1, "2026-11-21")
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Equal(t, "10", rows[0].Billed)
	require.Equal(t, "4", *rows[0].Estimate)
	require.Equal(t, "1", *rows[0].SupplierVariance)
	_, err = tx.ExecContext(ctx, "UPDATE supplier_daily_spend SET currency='CNY'")
	require.NoError(t, err)
	rows, err = readSupplierCosts(ctx, tx, 1, "2026-11-21")
	require.NoError(t, err)
	require.Nil(t, rows[0].SupplierVariance)
}
