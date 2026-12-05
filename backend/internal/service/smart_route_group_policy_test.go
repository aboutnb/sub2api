package service

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

type routedGroupPolicyRepo struct {
	UserGroupRateRepository
	rpm int
	err error
}

func (r *routedGroupPolicyRepo) GetRPMOverrideByUserAndGroup(_ context.Context, userID, groupID int64) (*int, error) {
	if userID != 1 || groupID != 9 {
		return nil, errors.New("wrong group policy lookup")
	}
	return &r.rpm, r.err
}
func (r *routedGroupPolicyRepo) GetDeniedModelsByUserAndGroup(_ context.Context, userID, groupID int64) ([]string, error) {
	if userID != 1 || groupID != 9 {
		return nil, errors.New("wrong model policy lookup")
	}
	return []string{"restricted-model"}, r.err
}

func TestSmartRouteSelectedGroupReloadsUserPolicy(t *testing.T) {
	repo := &routedGroupPolicyRepo{rpm: 7}
	svc := &APIKeyService{userGroupRateRepo: repo}
	oldRPM := 100
	key := &APIKey{UserID: 1, User: &User{ID: 1, UserGroupRPMOverride: &oldRPM, UserGroupDeniedModels: []string{"old-model"}}, ModelMapping: map[string]string{"a": "b"}}
	selected, err := svc.apiKeyWithGroup(context.Background(), key, &Group{ID: 9})
	require.NoError(t, err)
	require.Equal(t, 7, *selected.User.UserGroupRPMOverride)
	require.Equal(t, []string{"restricted-model"}, selected.User.UserGroupDeniedModels)
	selected.ModelMapping["a"] = "changed"
	require.Equal(t, "b", key.ModelMapping["a"])
	require.Equal(t, 100, *key.User.UserGroupRPMOverride)
	require.Equal(t, []string{"old-model"}, key.User.UserGroupDeniedModels)
	require.Nil(t, key.GroupID)
	repo.err = errors.New("policy store unavailable")
	_, err = svc.apiKeyWithGroup(context.Background(), key, &Group{ID: 9})
	require.Error(t, err, "never route without the selected group's user restrictions")
}
