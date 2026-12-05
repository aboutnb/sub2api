//go:build unit

package handler

import (
	"context"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

type creativeLegacyRepo struct{ service.APIKeyRepository }

func (creativeLegacyRepo) ImageStudioKey(_ context.Context, user, group int64, _, _ string, create bool) (*service.APIKey, error) {
	if create {
		panic("legacy task reads must not create keys")
	}
	return &service.APIKey{ID: 20, UserID: user, GroupID: &group, Purpose: service.ImageStudioKeyPurpose, Key: "studio-internal-legacy"}, nil
}
func (creativeLegacyRepo) ImageStudioPromptRouteKey(context.Context, int64, string, string) (*service.APIKey, error) {
	panic("task lookup already has the shared key")
}

func TestCreativeImageTaskOwnershipSurvivesSharedKeyMigration(t *testing.T) {
	ctx := context.Background()
	tasks := service.NewImageTaskServiceWithUploader(&asyncImageMemoryStore{tasks: map[string]*service.ImageTaskRecord{}}, nil, time.Hour, time.Minute)
	h := &AsyncImageHandler{tasks: tasks}
	keys := service.NewAPIKeyService(creativeLegacyRepo{}, nil, nil, nil, nil, nil, nil)
	groupID := int64(24)
	shared := &service.APIKey{ID: 30, UserID: 10, GroupID: &groupID, Purpose: service.ImageStudioKeyPurpose, Key: "studio-internal-current"}
	for _, id := range []int64{20, 30} {
		task, err := tasks.Create(ctx, service.ImageTaskOwner{UserID: 10, APIKeyID: id, GroupID: 24})
		require.NoError(t, err)
		key, err := h.ImageStudioTaskKey(ctx, keys, shared, task.TaskID)
		require.NoError(t, err)
		require.Equal(t, id, key.ID)
		shared.Key = "studio-internal-rotated"
		key, err = h.ImageStudioTaskKey(ctx, keys, shared, task.TaskID)
		require.NoError(t, err)
		require.Equal(t, id, key.ID)
		other := *shared
		other.UserID++
		_, err = h.ImageStudioTaskKey(ctx, keys, &other, task.TaskID)
		require.ErrorIs(t, err, service.ErrImageTaskNotFound)
	}
	task, err := tasks.Create(ctx, service.ImageTaskOwner{UserID: 10, APIKeyID: 30, GroupID: 25})
	require.NoError(t, err)
	_, err = h.ImageStudioTaskKey(ctx, keys, shared, task.TaskID)
	require.ErrorIs(t, err, service.ErrImageTaskNotFound)
}

func TestCreativeVideoTaskOwnershipSurvivesSharedKeyMigration(t *testing.T) {
	ctx := context.Background()
	h, _, bindings, upstream := newGrokMediaSlotHandler(t, false, false)
	keys := service.NewAPIKeyService(creativeLegacyRepo{}, nil, nil, nil, nil, nil, nil)
	groupID := int64(24)
	shared := &service.APIKey{ID: 30, UserID: 10, GroupID: &groupID, Purpose: service.ImageStudioKeyPurpose, Key: "studio-internal-current"}
	legacy, err := h.CreativeVideoTaskKey(ctx, keys, shared, "task")
	require.NoError(t, err)
	require.Equal(t, int64(20), legacy.ID)
	require.Zero(t, bindings.writes)
	require.Zero(t, upstream.calls)
	for _, taskID := range []string{"task", "seedance:task", "minimax-h3:task"} {
		require.NoError(t, h.gatewayService.BindGrokMediaVideoRequestAccount(ctx, &groupID, taskID, 10, 30, 1))
		key, err := h.CreativeVideoTaskKey(ctx, keys, shared, taskID)
		require.NoError(t, err)
		require.Equal(t, shared.ID, key.ID)
		other := *shared
		other.UserID++
		_, err = h.CreativeVideoTaskKey(ctx, keys, &other, taskID)
		require.ErrorIs(t, err, service.ErrImageTaskNotFound)
	}
}
