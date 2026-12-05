//go:build unit

package service

import (
	"bytes"
	"context"
	"encoding/json"
	"path/filepath"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/regional"
	"github.com/stretchr/testify/require"
)

type runtimeAuthSource struct{ records []RegionalAuthRecord }

func (s runtimeAuthSource) ListRegionalAuth(context.Context, []int64) ([]RegionalAuthRecord, error) {
	return s.records, nil
}

func TestRegionalRuntimeAuthenticationRevocation(t *testing.T) {
	ctx := context.Background()
	lookup := bytes.Repeat([]byte{1}, 32)
	codec, err := regional.NewCodec(map[string][]byte{"test": bytes.Repeat([]byte{2}, 32)})
	require.NoError(t, err)
	path := filepath.Join(t.TempDir(), "auth")
	policy := regional.Config{RegionID: "test", MaxSnapshotAgeSeconds: 60}
	replica, err := regional.OpenReplica(path, policy, regional.SnapshotAuth, codec, RegionalAuthValidator([]int64{2}), true)
	require.NoError(t, err)
	reader, err := NewRegionalAuthReader(replica, lookup)
	require.NoError(t, err)
	// Nil database and cache dependencies make unintended fallback fail the test.
	svc := &APIKeyService{localAuth: reader}
	groupID := int64(3)
	key := &APIKey{ID: 1, UserID: 2, GroupID: &groupID, Key: "sk-regional-fixture", Status: StatusActive,
		ContextTokenLimit: 1000, ModelMapping: map[string]string{"alias": "model"},
		User:  &User{ID: 2, Status: StatusActive, Role: RoleUser, AllowedGroups: []int64{3}, UserGroupDeniedModels: []string{"blocked"}},
		Group: &Group{ID: 3, Status: StatusActive, Platform: PlatformOpenAI, IsExclusive: true, SubscriptionType: SubscriptionTypeStandard}}
	for _, read := range []func(context.Context, string) (*APIKey, error){svc.GetByKey, svc.RefreshQueuedKey} {
		_, err := read(ctx, key.Key)
		require.ErrorIs(t, err, ErrRegionalAuthUnavailable)
	}
	payload, err := ExportRegionalAuth(ctx, runtimeAuthSource{[]RegionalAuthRecord{{APIKey: key}}}, []int64{2}, lookup)
	require.NoError(t, err)
	require.NotContains(t, string(payload), key.Key)
	now := time.Now()
	require.NoError(t, replica.Publish(ctx, "test", 1, now, now.Add(time.Minute), payload))
	for _, read := range []func(context.Context, string) (*APIKey, error){svc.GetByKey, svc.RefreshQueuedKey} {
		got, err := read(ctx, key.Key)
		require.NoError(t, err)
		require.Equal(t, key.ID, got.ID)
		require.Equal(t, 1000, got.ContextTokenLimit)
		require.Equal(t, "model", got.ModelMapping["alias"])
		require.Equal(t, []string{"blocked"}, got.User.UserGroupDeniedModels)
		got.User.AllowedGroups = nil
	}
	rawKey := key.Key
	key.Key = APIKeyStorageValue(rawKey)
	payload, err = ExportRegionalAuth(ctx, runtimeAuthSource{[]RegionalAuthRecord{{APIKey: key}}}, []int64{2}, lookup)
	require.NoError(t, err)
	require.NoError(t, replica.Publish(ctx, "test", 2, now, now.Add(time.Minute), payload))
	_, err = svc.RefreshQueuedKey(ctx, rawKey)
	require.NoError(t, err)
	_, err = svc.GetByKey(ctx, key.Key)
	require.ErrorIs(t, err, ErrAPIKeyNotFound)
	key.Key = rawKey
	empty, err := ExportRegionalAuth(ctx, runtimeAuthSource{}, []int64{2}, lookup)
	require.NoError(t, err)
	require.NoError(t, replica.Publish(ctx, "test", 3, now, now.Add(time.Minute), empty))
	for _, read := range []func(context.Context, string) (*APIKey, error){svc.GetByKey, svc.RefreshQueuedKey} {
		_, err := read(ctx, key.Key)
		require.ErrorIs(t, err, ErrAPIKeyNotFound)
	}
	restored, err := regional.OpenReplica(path, policy, regional.SnapshotAuth, codec, RegionalAuthValidator([]int64{2}), false)
	require.NoError(t, err)
	svc.localAuth, err = NewRegionalAuthReader(restored, lookup)
	require.NoError(t, err)
	_, err = svc.GetByKey(ctx, key.Key)
	require.ErrorIs(t, err, ErrAPIKeyNotFound)
}

func TestRegionalRuntimeSchedulerSnapshotAuthoritative(t *testing.T) {
	ctx := context.Background()
	codec, err := regional.NewCodec(map[string][]byte{"test": bytes.Repeat([]byte{2}, 32)})
	require.NoError(t, err)
	replica, err := regional.OpenReplica(filepath.Join(t.TempDir(), "scheduler"),
		regional.Config{RegionID: "test", MaxSnapshotAgeSeconds: 60}, regional.SnapshotScheduler,
		codec, RegionalSchedulerValidator([]int64{1}), true)
	require.NoError(t, err)
	reader, err := NewRegionalSchedulerReader(replica)
	require.NoError(t, err)
	svc := NewSchedulerSnapshotService(nil, nil, nil, nil, nil)
	svc.localSnapshotReader = reader
	groupID := int64(3)
	doc := RegionalSchedulerDocument{Version: 1,
		Buckets: []RegionalSchedulerBucket{{Bucket: SchedulerBucket{GroupID: groupID, Platform: PlatformOpenAI, Mode: SchedulerModeSingle},
			Accounts: []*Account{{ID: 1, GroupIDs: []int64{groupID}, Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Status: StatusActive, Schedulable: true, Credentials: map[string]any{"api_key": "fixture"}}}}},
		Groups: []*Group{{ID: groupID, Platform: PlatformOpenAI, Status: StatusActive}}}
	publish := func(revision uint64) {
		raw, err := json.Marshal(doc)
		require.NoError(t, err)
		now := time.Now()
		require.NoError(t, replica.Publish(ctx, "test", revision, now, now.Add(time.Minute), raw))
	}
	publish(1)
	accounts, _, err := svc.ListSchedulableAccounts(ctx, &groupID, PlatformOpenAI, false)
	require.NoError(t, err)
	require.Len(t, accounts, 1)
	account, err := svc.GetAccount(ctx, 1)
	require.NoError(t, err)
	require.Equal(t, "fixture", account.Credentials["api_key"])
	for _, read := range []func(context.Context, int64) (*Group, error){svc.GetGroupByID, svc.GetGroupByIDLite} {
		group, err := read(ctx, groupID)
		require.NoError(t, err)
		require.Equal(t, groupID, group.ID)
	}
	doc.Buckets[0].Accounts = []*Account{}
	doc.Groups = nil
	publish(2)
	account, err = svc.GetAccount(ctx, 1)
	require.NoError(t, err)
	require.Nil(t, account)
	_, err = svc.GetGroupByID(ctx, groupID)
	require.Error(t, err)
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	_, _, err = svc.ListSchedulableAccounts(canceled, &groupID, PlatformOpenAI, false)
	require.ErrorIs(t, err, context.Canceled)
}
