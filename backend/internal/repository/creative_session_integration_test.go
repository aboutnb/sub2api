//go:build integration

package repository

import (
	"context"
	"fmt"
	"sync"
	"testing"

	"github.com/Wei-Shaw/sub2api/ent/apikey"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestCreativeSessionRefreshIsAtomicAndPreservesIdentity(t *testing.T) {
	routes, initial, _ := studioRouteFixture(t)
	ctx := context.Background()
	repo := newAPIKeyRepositoryWithSQL(routes.client, integrationDB)
	original, err := repo.GetByID(ctx, initial.APIKeyID)
	require.NoError(t, err)
	maxRate := 1.2
	initial.RateGuard = service.SmartRouteRateGuard{Enabled: true, MaxRateMultiplier: &maxRate}
	require.NoError(t, routes.Replace(ctx, initial))
	_, err = routes.client.APIKey.UpdateOneID(original.ID).SetQuota(12).SetQuotaUsed(3).SetStatus(service.StatusDisabled).Save(ctx)
	require.NoError(t, err)
	groups := []service.Group{{ID: initial.CandidateGroupIDs[0]}}
	first, err := repo.RefreshCreativeSession(ctx, original.UserID, "studio-internal-rotated-first", groups)
	require.NoError(t, err)
	require.Equal(t, original.ID, first.ID)
	require.Equal(t, service.ImageStudioPromptRouteName, first.Name)
	require.Equal(t, service.StatusDisabled, first.Status)
	require.Equal(t, float64(12), first.Quota)
	require.Equal(t, float64(3), first.QuotaUsed)
	require.Nil(t, first.GroupID)
	cfg, err := routes.getManyDB(ctx, []int64{first.ID})
	require.NoError(t, err)
	require.Equal(t, []int64{groups[0].ID}, cfg[first.ID].CandidateGroupIDs)
	require.Equal(t, initial.RateGuard, cfg[first.ID].RateGuard)
	second, err := repo.RefreshCreativeSession(ctx, original.UserID, "studio-internal-rotated-second", nil)
	require.NoError(t, err)
	require.Equal(t, first.ID, second.ID)
	require.NotEqual(t, first.Key, second.Key)
	cfg, err = routes.getManyDB(ctx, []int64{first.ID})
	require.NoError(t, err)
	require.Empty(t, cfg[first.ID].CandidateGroupIDs, "revoked groups must be removed even when none remain")
	_, err = repo.RefreshCreativeSession(ctx, original.UserID, "studio-internal-must-rollback", []service.Group{{ID: -1}})
	require.Error(t, err)
	current, err := repo.GetByID(ctx, original.ID)
	require.NoError(t, err)
	require.Equal(t, second.Key, current.Key, "failed route update must roll back rotation")
}

func TestCreativeSessionConcurrentEntryKeepsOneSharedKey(t *testing.T) {
	routes, initial, _ := studioRouteFixture(t)
	ctx := context.Background()
	repo := newAPIKeyRepositoryWithSQL(routes.client, integrationDB)
	original, err := repo.GetByID(ctx, initial.APIKeyID)
	require.NoError(t, err)
	var wg sync.WaitGroup
	errors := make(chan error, 8)
	ids := make(chan int64, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			key, err := repo.RefreshCreativeSession(ctx, original.UserID, fmt.Sprintf("studio-internal-concurrent-%d-%d", original.ID, i), []service.Group{{ID: initial.CandidateGroupIDs[0]}})
			errors <- err
			if key != nil {
				ids <- key.ID
			}
		}(i)
	}
	wg.Wait()
	close(errors)
	close(ids)
	for err := range errors {
		require.NoError(t, err)
	}
	for id := range ids {
		require.Equal(t, original.ID, id)
	}
	count, err := routes.client.APIKey.Query().Where(apikey.UserIDEQ(original.UserID), apikey.GroupIDIsNil(), apikey.PurposeEQ(service.ImageStudioKeyPurpose)).Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, count)
}

func TestCreativeSessionServiceRefreshAndCurrentGroupGrants(t *testing.T) {
	routes, initial, _ := studioRouteFixture(t)
	ctx := context.Background()
	repo := newAPIKeyRepositoryWithSQL(routes.client, integrationDB)
	original, err := repo.GetByID(ctx, initial.APIKeyID)
	require.NoError(t, err)
	groupA, groupB := initial.CandidateGroupIDs[0], initial.CandidateGroupIDs[1]
	_, err = routes.client.User.UpdateOneID(original.UserID).SetRestrictPublicGroups(true).AddAllowedGroupIDs(groupA).Save(ctx)
	require.NoError(t, err)
	svc := service.NewAPIKeyService(repo, NewUserRepository(routes.client, integrationDB), NewGroupRepository(routes.client, integrationDB), NewUserSubscriptionRepository(routes.client), nil, nil, nil)
	key, groups, err := svc.RefreshCreativeSession(ctx, original.UserID)
	require.NoError(t, err)
	require.Len(t, groups, 1)
	require.Equal(t, groupA, groups[0].ID)
	requestKey, err := svc.ImageStudioKey(ctx, original.UserID, groupA, true)
	require.NoError(t, err)
	requestCtx := service.WithCreativeRequest(ctx, requestKey)
	_, err = routes.client.User.UpdateOneID(original.UserID).ClearAllowedGroups().AddAllowedGroupIDs(groupB).Save(ctx)
	require.NoError(t, err)
	rotated, groups, err := svc.RefreshCreativeSession(ctx, original.UserID)
	require.NoError(t, err)
	require.Equal(t, key.ID, rotated.ID)
	require.NotEqual(t, key.Key, rotated.Key)
	require.Len(t, groups, 1)
	require.Equal(t, groupB, groups[0].ID)
	resolved, err := svc.RefreshQueuedKey(requestCtx, requestKey.Key)
	require.NoError(t, err)
	require.False(t, resolved.User.CanBindGroup(groupA, true))
	require.True(t, resolved.User.CanBindGroup(groupB, true))
	_, err = svc.GetByKey(ctx, rotated.Key)
	require.ErrorIs(t, err, service.ErrAPIKeyNotFound)
	stored, err := repo.GetByID(ctx, rotated.ID)
	require.NoError(t, err)
	require.Nil(t, stored.GroupID)
}
