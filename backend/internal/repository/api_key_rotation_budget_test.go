package repository

import (
	"context"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	"testing"
	"time"
)

func TestAPIKeyRotationBudgetAndReplay(t *testing.T) {
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	first := &apiKeyCache{rdb: client}
	second := &apiKeyCache{rdb: client}
	ctx := context.Background()
	for i := 0; i < 10; i++ {
		ok, err := first.AllowAPIKeyRotationAttempt(ctx, 7)
		require.NoError(t, err)
		require.True(t, ok)
	}
	ok, err := second.AllowAPIKeyRotationAttempt(ctx, 7)
	require.NoError(t, err)
	require.False(t, ok)
	ok, err = second.AllowAPIKeyRotationAttempt(ctx, 8)
	require.NoError(t, err)
	require.True(t, ok)
	server.FastForward(10 * time.Minute)
	ok, err = second.AllowAPIKeyRotationAttempt(ctx, 7)
	require.NoError(t, err)
	require.True(t, ok)
	ok, err = first.ConsumeAPIKeyRotationCode(ctx, 7, "123456")
	require.NoError(t, err)
	require.True(t, ok)
	ok, err = second.ConsumeAPIKeyRotationCode(ctx, 7, "123456")
	require.NoError(t, err)
	require.False(t, ok)
	for _, key := range server.Keys() {
		require.NotContains(t, key, "123456")
	}
	server.FastForward(2 * time.Minute)
	ok, err = second.ConsumeAPIKeyRotationCode(ctx, 7, "123456")
	require.NoError(t, err)
	require.True(t, ok)
}
