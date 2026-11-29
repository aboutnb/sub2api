//go:build unit

package service

import (
	"context"
	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestAPIKeyRotatePreservesConfigurationAndUsage(t *testing.T) {
	old := &APIKey{ID: 3, UserID: 7, Key: "sk-old-secret", Name: "test", Quota: 100, QuotaUsed: 42, Usage5h: 9, Status: StatusDisabled, IPWhitelist: []string{"::1"}}
	svc, repo := newUpdateFieldsAPIKeyService(old)
	svc.cfg = &config.Config{}
	fresh, err := svc.Rotate(context.Background(), 3, 7)
	require.NoError(t, err)
	require.NotEqual(t, old.Key, fresh.Key)
	require.Equal(t, old.QuotaUsed, fresh.QuotaUsed)
	require.Equal(t, old.Usage5h, fresh.Usage5h)
	require.Equal(t, old.Status, fresh.Status)
	require.Equal(t, old.IPWhitelist, fresh.IPWhitelist)
	require.Equal(t, []APIKeyUpdateFields{{Credential: true, PreviousKey: old.Key}}, repo.updateFields)
}

func TestAPIKeyRotateRejectsOtherOwnerAndManagedKey(t *testing.T) {
	for _, key := range []*APIKey{{UserID: 8}, {UserID: 7, Purpose: ImageStudioKeyPurpose}} {
		svc, repo := newUpdateFieldsAPIKeyService(key)
		_, err := svc.Rotate(context.Background(), 3, 7)
		require.ErrorIs(t, err, ErrAPIKeyNotFound)
		require.Empty(t, repo.updateFields)
	}
}
