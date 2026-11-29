package service

import (
	"context"
	"github.com/stretchr/testify/require"
	"strings"
	"testing"
)

func TestAPIKeyStorageCompatibility(t *testing.T) {
	for _, raw := range []string{"sk-existing-user-key-0123456789", "custom_legacy_0123456789", "short", "密钥前缀-existing-key-0123456789", "短密钥测试"} {
		stored := APIKeyStorageValue(raw)
		digest, ok := StoredAPIKeyDigest(stored)
		require.True(t, ok)
		require.Equal(t, HashAPIKey(raw), digest)
		require.Equal(t, APIKeyInvalidationDigest(raw), APIKeyInvalidationDigest(stored))
		require.Equal(t, MaskAPIKey(raw), MaskAPIKey(stored))
		require.False(t, strings.Contains(stored, raw))
		svc := &APIKeyService{}
		_, err := svc.GetByKey(context.Background(), stored)
		require.ErrorIs(t, err, ErrAPIKeyNotFound)
		_, err = svc.RefreshQueuedKey(context.Background(), stored)
		require.ErrorIs(t, err, ErrAPIKeyNotFound)
	}
}
