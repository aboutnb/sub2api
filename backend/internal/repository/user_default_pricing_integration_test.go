//go:build integration

package repository

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestUserDefaultPricingPersistenceAndAuthProjection(t *testing.T) {
	ctx := context.Background()
	suffix := time.Now().UnixNano()
	user := mustCreateUser(t, integrationEntClient, &service.User{Email: fmt.Sprintf("pricing-%d@example.com", suffix), Concurrency: 5})
	keyRepo := NewAPIKeyRepository(integrationEntClient, integrationDB)
	key := &service.APIKey{UserID: user.ID, Key: fmt.Sprintf("sk-pricing-%d", suffix), Name: "pricing", Status: service.StatusActive}
	require.NoError(t, keyRepo.Create(ctx, key))
	repo := NewUserRepository(integrationEntClient, integrationDB)
	got, err := keyRepo.GetByKeyForAuth(ctx, key.Key)
	require.NoError(t, err)
	require.False(t, got.User.DefaultModelPricing, "existing accounts keep their pricing")
	for _, enabled := range []bool{true, false} {
		_, err = integrationDB.ExecContext(ctx, "DELETE FROM auth_cache_invalidation_outbox WHERE cache_key = api_key_invalidation_digest($1)", key.Key)
		require.NoError(t, err)
		user.DefaultModelPricing = enabled
		require.NoError(t, repo.Update(ctx, user, service.UserUpdateFields{DefaultModelPricing: true}))
		stored, err := repo.GetByID(ctx, user.ID)
		require.NoError(t, err)
		require.Equal(t, enabled, stored.DefaultModelPricing)
		got, err = keyRepo.GetByKeyForAuth(ctx, key.Key)
		require.NoError(t, err)
		require.Equal(t, enabled, got.User.DefaultModelPricing)
		var invalidations int
		require.NoError(t, integrationDB.QueryRowContext(ctx, "SELECT count(*) FROM auth_cache_invalidation_outbox WHERE cache_key = api_key_invalidation_digest($1)", key.Key).Scan(&invalidations))
		require.Positive(t, invalidations, "database writes must invalidate distributed auth caches")
	}
}

func TestGlobalModelPricingPersistsAcrossServiceRestart(t *testing.T) {
	ctx := context.Background()
	repo := NewSettingRepository(integrationEntClient)
	bs, err := service.ProvideBillingService(&config.Config{}, nil, repo)
	require.NoError(t, err)
	input, output := 2e-6, 8e-6
	require.NoError(t, bs.SaveGlobalModelPricing(ctx, []service.ChannelModelPricing{{Models: []string{"private-integration-model"},
		BillingMode: service.BillingModeToken, InputPrice: &input, OutputPrice: &output}}))
	restarted, err := service.ProvideBillingService(&config.Config{}, nil, repo)
	require.NoError(t, err)
	cost, err := restarted.CalculateCost("private-integration-model", service.UsageTokens{InputTokens: 1000, OutputTokens: 100}, .5)
	require.NoError(t, err)
	require.InDelta(t, .0014, cost.ActualCost, 1e-12)
	require.NoError(t, restarted.SaveGlobalModelPricing(ctx, nil))
	cleared, err := service.ProvideBillingService(&config.Config{}, nil, repo)
	require.NoError(t, err)
	_, err = cleared.GetModelPricing("private-integration-model")
	require.Error(t, err)
}
