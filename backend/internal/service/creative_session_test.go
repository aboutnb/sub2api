package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

type creativeKeyRepo struct {
	APIKeyRepository
	key *APIKey
}

func (r *creativeKeyRepo) GetByID(context.Context, int64) (*APIKey, error) { return r.key, nil }

type creativeGroupRepo struct{ GroupRepository }

type creativeUserRepo struct{ UserRepository }

type creativeRateRepo struct{ UserGroupRateRepository }

func (creativeRateRepo) GetRPMOverrideByUserAndGroup(_ context.Context, _, groupID int64) (*int, error) {
	rpm := int(groupID) * 10
	return &rpm, nil
}

func (creativeRateRepo) GetDeniedModelsByUserAndGroup(_ context.Context, _, groupID int64) ([]string, error) {
	if groupID == 3 {
		return []string{"restricted-model"}, nil
	}
	return nil, nil
}

func (creativeUserRepo) GetByID(_ context.Context, id int64) (*User, error) {
	return &User{ID: id, Status: StatusActive, RestrictPublicGroups: true, AllowedGroups: []int64{3, 4}}, nil
}

func (creativeGroupRepo) GetByID(_ context.Context, id int64) (*Group, error) {
	return &Group{ID: id, Status: StatusActive, RateMultiplier: 0.3}, nil
}

func TestCreativeRequestRotationAndGroupIsolation(t *testing.T) {
	repo := &creativeKeyRepo{key: &APIKey{ID: 11, UserID: 7, Purpose: ImageStudioKeyPurpose, Key: "studio-internal-new", Status: StatusActive, Quota: 9}}
	svc := &APIKeyService{apiKeyRepo: repo, groupRepo: creativeGroupRepo{}, userRepo: creativeUserRepo{}, userGroupRateRepo: creativeRateRepo{}}
	groupA, groupB := int64(3), int64(4)
	first := &APIKey{ID: 11, UserID: 7, GroupID: &groupA, Key: "studio-internal-old"}
	second := &APIKey{ID: 11, UserID: 7, GroupID: &groupB, Key: "studio-internal-new"}
	for _, submitted := range []*APIKey{first, second} {
		ctx := WithCreativeRequest(context.Background(), submitted)
		got, err := svc.GetByKey(ctx, submitted.Key)
		require.NoError(t, err)
		require.Equal(t, *submitted.GroupID, *got.GroupID)
		require.Equal(t, *submitted.GroupID, got.Group.ID)
		require.Equal(t, 0.3, got.Group.RateMultiplier)
		require.Equal(t, float64(9), got.Quota)
		require.Equal(t, int(*submitted.GroupID)*10, *got.User.UserGroupRPMOverride)
		if *submitted.GroupID == 3 {
			require.Equal(t, []string{"restricted-model"}, got.User.UserGroupDeniedModels)
		} else {
			require.Empty(t, got.User.UserGroupDeniedModels)
		}
		require.True(t, got.User.CanBindGroup(*got.GroupID, true))
		require.False(t, got.User.CanBindGroup(5, false))
		require.True(t, creativeRequestPinsGroup(ctx, got))
		resolved, config, err := (&SmartRouteService{}).Resolve(ctx, got, SmartRouteRequest{Path: "/v1/videos"})
		require.NoError(t, err)
		require.Same(t, got, resolved)
		require.Nil(t, config)
		queued, err := svc.RefreshQueuedKey(ctx, submitted.Key)
		require.NoError(t, err)
		require.Equal(t, got.GroupID, queued.GroupID)
	}
	require.Nil(t, repo.key.GroupID, "request selection must not mutate persisted/cached key")
	_, err := svc.GetByKey(context.Background(), first.Key)
	require.ErrorIs(t, err, ErrAPIKeyNotFound)
	_, err = svc.GetByKey(WithCreativeRequest(context.Background(), first), second.Key)
	require.ErrorIs(t, err, ErrAPIKeyNotFound)
	repo.key.Status = StatusDisabled
	got, err := svc.RefreshQueuedKey(WithCreativeRequest(context.Background(), first), first.Key)
	require.NoError(t, err)
	require.Equal(t, StatusDisabled, got.Status, "gateway must see current revocation")
	repo.key.UserID = 8
	_, err = svc.GetByKey(WithCreativeRequest(context.Background(), first), first.Key)
	require.ErrorIs(t, err, ErrAPIKeyNotFound)
	repo.key.UserID = 7
	repo.key.Purpose = ""
	_, err = svc.GetByKey(WithCreativeRequest(context.Background(), first), first.Key)
	require.ErrorIs(t, err, ErrAPIKeyNotFound)
}
