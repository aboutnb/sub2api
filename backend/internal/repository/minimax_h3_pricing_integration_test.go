//go:build integration

package repository

import (
	"context"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestMiniMaxH3TariffDatabaseRoundTrip(t *testing.T) {
	ctx := context.Background()
	client := testEntClient(t)
	repo := NewGroupRepository(client, integrationDB)
	group := &service.Group{Name: "h3-pricing-" + uuid.NewString(), Platform: service.PlatformMiniMax,
		Status: service.StatusActive, RateMultiplier: 1,
		VideoModelPrices: service.NormalizeVideoModelPrices(map[string]map[string]float64{
			service.MiniMaxH3PriceFamily: {service.MiniMaxH3PerSecond: .2},
		}),
	}
	require.NoError(t, repo.Create(ctx, group))
	stored, err := repo.GetByID(ctx, group.ID)
	require.NoError(t, err)
	quote, err := service.QuoteMiniMaxH3Video(stored.VideoModelPrices, 6)
	require.NoError(t, err)
	require.InDelta(t, 1.2, quote, 1e-12)
	stored.VideoModelPrices = service.NormalizeVideoModelPrices(map[string]map[string]float64{
		service.MiniMaxH3PriceFamily: {"request_6s": 0},
	})
	require.NoError(t, repo.Update(ctx, stored))
	stored, err = repo.GetByIDLite(ctx, group.ID)
	require.NoError(t, err)
	quote, err = service.QuoteMiniMaxH3Video(stored.VideoModelPrices, 6)
	require.NoError(t, err)
	require.Zero(t, quote)
	_, err = service.QuoteMiniMaxH3Video(stored.VideoModelPrices, 7)
	require.Error(t, err)
	stored.VideoModelPrices = map[string]map[string]float64{}
	require.NoError(t, repo.Update(ctx, stored))
	stored, err = repo.GetByID(ctx, group.ID)
	require.NoError(t, err)
	_, err = service.QuoteMiniMaxH3Video(stored.VideoModelPrices, 6)
	require.Error(t, err)
}
