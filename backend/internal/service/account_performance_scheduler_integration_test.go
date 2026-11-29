package service

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

type performanceSchedulerRepo struct {
	AccountRepository
	paused map[int64]bool
	err    error
}

func (r *performanceSchedulerRepo) PerformancePaused(context.Context, []int64) (map[int64]bool, error) {
	return r.paused, r.err
}

func TestPerformanceSchedulerPauseReleaseDoesNotMutateCache(t *testing.T) {
	ctx := context.Background()
	repo := &performanceSchedulerRepo{paused: map[int64]bool{1: true}}
	s := &SchedulerSnapshotService{accountRepo: repo}
	cached := &Account{ID: 1, Status: StatusActive, Schedulable: true}
	marked, err := s.markPerformanceAccounts(ctx, map[int64]*Account{1: cached})
	require.NoError(t, err)
	require.False(t, marked[1].IsSchedulable())
	require.True(t, cached.IsSchedulable())
	filtered, err := s.filterPerformanceAccounts(ctx, []Account{*cached})
	require.NoError(t, err)
	require.Empty(t, filtered)

	repo.paused[1] = false
	released, err := s.markPerformanceAccounts(ctx, marked)
	require.NoError(t, err)
	require.True(t, released[1].IsSchedulable())
	filtered, err = s.filterPerformanceAccounts(ctx, []Account{*marked[1]})
	require.NoError(t, err)
	require.Len(t, filtered, 1)
	require.True(t, filtered[0].IsSchedulable())
	require.True(t, marked[1].PerformancePaused)
}

func TestPerformanceSchedulerReadFailureDoesNotAdmit(t *testing.T) {
	repo := &performanceSchedulerRepo{err: errors.New("pause storage unavailable")}
	s := &SchedulerSnapshotService{accountRepo: repo}
	accounts, err := s.filterPerformanceAccounts(context.Background(), []Account{{ID: 1}})
	require.ErrorIs(t, err, repo.err)
	require.Nil(t, accounts)
	marked, err := s.markPerformanceAccounts(context.Background(), map[int64]*Account{1: {ID: 1}})
	require.ErrorIs(t, err, repo.err)
	require.Nil(t, marked)
}

type performanceSlotCache struct {
	ConcurrencyCache
	acquired, released int
}

func (c *performanceSlotCache) AcquireAccountSlot(context.Context, int64, int, string) (bool, error) {
	c.acquired++
	return true, nil
}

func (c *performanceSlotCache) ReleaseAccountSlot(context.Context, int64, string) error {
	c.released++
	return nil
}

func TestPerformancePauseRecheckedAtSlotAdmission(t *testing.T) {
	ctx := context.Background()
	cache := &performanceSlotCache{}
	repo := &performanceSchedulerRepo{paused: map[int64]bool{1: false}}
	s := NewConcurrencyService(cache)
	s.performancePauses = repo
	held, err := s.AcquireAccountSlot(ctx, 1, 2)
	require.NoError(t, err)
	require.True(t, held.Acquired)
	require.NotEmpty(t, held.RequestID)

	repo.paused[1] = true
	for _, limit := range []int{0, 2} {
		blocked, err := s.AcquireAccountSlot(ctx, 1, limit)
		require.NoError(t, err)
		require.False(t, blocked.Acquired)
	}
	require.Equal(t, 1, cache.acquired)
	require.Zero(t, cache.released, "pause must not interrupt an admitted request")
	held.ReleaseFunc()
	require.Equal(t, 1, cache.released)

	repo.paused[1] = false
	resumed, err := s.AcquireAccountSlot(ctx, 1, 2)
	require.NoError(t, err)
	require.True(t, resumed.Acquired)
	resumed.ReleaseFunc()
	require.Equal(t, 2, cache.acquired)
	require.Equal(t, 2, cache.released)
}

func TestPerformanceSlotReadFailureAndNegativeDenial(t *testing.T) {
	repo := &performanceSchedulerRepo{err: errors.New("pause storage unavailable")}
	s := NewConcurrencyService(nil)
	s.performancePauses = repo
	result, err := s.AcquireAccountSlot(context.Background(), 1, 0)
	require.ErrorIs(t, err, repo.err)
	require.Nil(t, result)
	result, err = s.AcquireAccountSlot(context.Background(), 1, -1)
	require.NoError(t, err, "negative concurrency must deny before consulting storage")
	require.False(t, result.Acquired)
}
