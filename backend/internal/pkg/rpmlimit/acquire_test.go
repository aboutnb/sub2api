package rpmlimit

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func TestAcquireConcurrentCeilingAndNextMinute(t *testing.T) {
	s := miniredis.RunT(t)
	now := time.Date(2026, 11, 26, 9, 0, 10, 0, time.UTC)
	s.SetTime(now)
	c := redis.NewClient(&redis.Options{Addr: s.Addr()})
	t.Cleanup(func() { _ = c.Close() })
	var accepted atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ok, count, reset, err := Acquire(context.Background(), c, 42, 7)
			if err != nil {
				t.Errorf("acquire: %v", err)
				return
			}
			if count > 7 || !reset.Equal(now.Truncate(time.Minute).Add(time.Minute)) {
				t.Errorf("unexpected count/reset: %d %v", count, reset)
			}
			if ok {
				accepted.Add(1)
			}
		}()
	}
	wg.Wait()
	require.Equal(t, int64(7), accepted.Load())
	key := fmt.Sprintf("rpm:42:%d", now.Unix()/60)
	value, err := s.Get(key)
	require.NoError(t, err)
	require.Equal(t, "7", value)
	require.Equal(t, 120*time.Second, s.TTL(key))
	s.SetTime(now.Add(time.Minute))
	ok, count, _, err := Acquire(context.Background(), c, 42, 7)
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, 1, count)
}

func TestAcquireRetriesMinuteBoundaryWithoutChargingOldBucket(t *testing.T) {
	s := miniredis.RunT(t)
	now := time.Date(2026, 11, 26, 9, 0, 59, 0, time.UTC)
	s.SetTime(now.Add(time.Second))
	c := redis.NewClient(&redis.Options{Addr: s.Addr()})
	t.Cleanup(func() { _ = c.Close() })
	oldKey := fmt.Sprintf("rpm:42:%d", now.Unix()/60)
	result, err := tryRPMScript.Run(context.Background(), c, []string{oldKey}, 7, 120, now.Unix()/60).Slice()
	require.NoError(t, err)
	require.Equal(t, int64(-1), result[0])
	require.False(t, s.Exists(oldKey))
	ok, count, _, err := Acquire(context.Background(), c, 42, 7)
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, 1, count)
}

func TestAcquireStoreFailureAndCancellation(t *testing.T) {
	s := miniredis.RunT(t)
	c := redis.NewClient(&redis.Options{Addr: s.Addr(), MaxRetries: -1})
	t.Cleanup(func() { _ = c.Close() })
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	ok, _, _, err := Acquire(ctx, c, 42, 7)
	require.Error(t, err)
	require.False(t, ok)
	s.SetError("backend unavailable")
	ok, _, _, err = Acquire(context.Background(), c, 42, 7)
	require.Error(t, err)
	require.False(t, ok)
}
