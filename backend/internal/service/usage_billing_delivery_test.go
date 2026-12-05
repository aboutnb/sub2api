package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

type durableDeliveryStub struct {
	UsageBillingRepository
	staged       int
	applied      int
	acknowledged int
	failure      error
	started      chan struct{}
}

func (r *durableDeliveryStub) StageUsageBilling(context.Context, *UsageBillingCommand, *UsageLog) error {
	r.staged++
	return nil
}
func (r *durableDeliveryStub) ApplyStagedUsageBilling(context.Context, UsageBillingEventKey) (*UsageBillingRecovery, error) {
	r.applied++
	return &UsageBillingRecovery{Result: UsageBillingApplyResult{Applied: true}, NeedsCache: true}, r.failure
}
func (r *durableDeliveryStub) AcknowledgeUsageBillingCache(context.Context, UsageBillingEventKey) error {
	r.acknowledged++
	return nil
}
func (r *durableDeliveryStub) PendingUsageBilling(ctx context.Context, _ int) ([]UsageBillingEventKey, error) {
	if r.started != nil {
		close(r.started)
		<-ctx.Done()
		return nil, ctx.Err()
	}
	return []UsageBillingEventKey{{RequestID: "recover", APIKeyID: 1}}, nil
}

func TestUsageBillingProductionDeliverySelectsJournal(t *testing.T) {
	for _, failure := range []error{nil, errors.New("transaction unavailable")} {
		t.Run("apply", func(t *testing.T) {
			repo := &durableDeliveryStub{failure: failure}
			p := &postUsageBillingParams{Cost: &CostBreakdown{ActualCost: 1}, User: &User{ID: 1}, APIKey: &APIKey{ID: 2}, Account: &Account{ID: 3}}
			_, err := applyUsageBilling(context.Background(), "request", &UsageLog{}, p, &billingDeps{}, repo)
			require.ErrorIs(t, err, failure)
			require.Equal(t, 1, repo.staged)
			require.Equal(t, 1, repo.applied)
			if failure == nil {
				require.Equal(t, 1, repo.acknowledged)
			} else {
				require.Zero(t, repo.acknowledged)
			}
		})
	}
}

func TestUsageBillingRecoveryWorkerStops(t *testing.T) {
	repo := &durableDeliveryStub{started: make(chan struct{})}
	pool := ProvideUsageRecordWorkerPool(&config.Config{}, repo, nil, nil)
	select {
	case <-repo.started:
	case <-time.After(5 * time.Second):
		t.Fatal("recovery worker did not start")
	}
	stopped := make(chan struct{})
	go func() { pool.Stop(); close(stopped) }()
	select {
	case <-stopped:
	case <-time.After(5 * time.Second):
		t.Fatal("recovery worker prevented shutdown")
	}
}

func TestUsageBillingRecoveryAcknowledgesAfterApply(t *testing.T) {
	repo := &durableDeliveryStub{}
	require.NoError(t, recoverUsageBillingBatch(context.Background(), repo, nil, nil))
	require.Equal(t, 1, repo.applied)
	require.Equal(t, 1, repo.acknowledged)
	repo.failure = errors.New("database unavailable")
	require.Error(t, recoverUsageBillingBatch(context.Background(), repo, nil, nil))
	require.Equal(t, 1, repo.acknowledged)
}
