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
