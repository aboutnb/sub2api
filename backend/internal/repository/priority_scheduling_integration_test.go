//go:build integration

package repository

import (
	"context"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/upstreamstats"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestPriorityPerformancePauseReleaseLifecycle(t *testing.T) {
	ctx := context.Background()
	account := mustCreateAccount(t, integrationEntClient, &service.Account{Name: "performance-lifecycle", Platform: service.PlatformOpenAI})
	t.Cleanup(func() {
		_, _ = integrationDB.Exec(`DELETE FROM account_performance_events WHERE account_id=$1`, account.ID)
		_, _ = integrationDB.Exec(`DELETE FROM accounts WHERE id=$1`, account.ID)
	})
	repo := &accountPerformanceRepository{db: integrationDB}
	maximum := 10.0
	cfg := service.PerformanceConfig{Enabled: true, UpstreamError: service.PerformanceBounds{Max: &maximum}}
	require.NoError(t, repo.Save(ctx, account.ID, cfg, 0, 0))
	now := time.Now()
	upstreamstats.Default.Record(account.ID, 503, now)
	require.NoError(t, repo.Evaluate(ctx, account.ID, now))
	metrics, err := repo.Read(ctx, []int64{account.ID}, now)
	require.NoError(t, err)
	m := metrics[account.ID]
	require.True(t, m.Paused)
	require.Equal(t, "upstream_error", m.Reason)
	require.Equal(t, int64(1), m.PauseGeneration)
	paused, err := repo.Paused(ctx, []int64{account.ID})
	require.NoError(t, err)
	require.True(t, paused[account.ID])
	require.ErrorIs(t, repo.Release(ctx, account.ID, m.Revision-1, m.PauseGeneration, 0), service.ErrPerformanceConflict)
	require.NoError(t, repo.Release(ctx, account.ID, m.Revision, m.PauseGeneration, 0))
	require.NoError(t, repo.Evaluate(ctx, account.ID, now.Add(time.Second)))
	metrics, err = repo.Read(ctx, []int64{account.ID}, now.Add(time.Second))
	require.NoError(t, err)
	require.False(t, metrics[account.ID].Paused)
	require.False(t, metrics[account.ID].Config.Enabled)
	require.Equal(t, m.Revision+1, metrics[account.ID].Revision)
	events, err := repo.Events(ctx, account.ID)
	require.NoError(t, err)
	require.Len(t, events, 3)
	require.Equal(t, "release", events[0].Action)
	require.Equal(t, "pause", events[1].Action)
	require.Equal(t, "configure", events[2].Action)
	var status string
	var schedulable bool
	require.NoError(t, integrationDB.QueryRow(`SELECT status,schedulable FROM accounts WHERE id=$1`, account.ID).Scan(&status, &schedulable))
	require.Equal(t, account.Status, status)
	require.Equal(t, account.Schedulable, schedulable)
}

func TestPriorityPerformancePauseUsesInstalledSchema(t *testing.T) {
	tx := testEntTx(t)
	account := mustCreateAccount(t, tx.Client(), &service.Account{Name: "pause-schema", Platform: service.PlatformOpenAI})
	ctx := context.Background()
	paused, err := performancePaused(ctx, tx, []int64{account.ID})
	require.NoError(t, err)
	require.Empty(t, paused)
	_, err = tx.ExecContext(ctx, `INSERT INTO account_performance_monitors(account_id,paused) VALUES($1,true)`, account.ID)
	require.NoError(t, err)
	paused, err = performancePaused(ctx, tx, []int64{account.ID})
	require.NoError(t, err)
	require.True(t, paused[account.ID])
	_, err = tx.ExecContext(ctx, `UPDATE account_performance_monitors SET paused=false WHERE account_id=$1`, account.ID)
	require.NoError(t, err)
	paused, err = performancePaused(ctx, tx, []int64{account.ID})
	require.NoError(t, err)
	require.Empty(t, paused)
}

func TestPriorityAccountCostMultiplierRoundTrip(t *testing.T) {
	ctx := context.Background()
	tx := testEntTx(t)
	repo := newAccountRepositoryWithSQL(tx.Client(), tx, nil)
	billing := 1.0
	account := mustCreateAccount(t, tx.Client(), &service.Account{Name: "cost-roundtrip", Platform: service.PlatformOpenAI, RateMultiplier: &billing, Extra: map[string]any{"untouched": true}})
	require.NoError(t, repo.Update(ctx, account))
	require.Equal(t, 0.1, account.CostMultiplier())
	for _, cost := range []float64{0.25, 0} {
		require.NoError(t, repo.UpdateExtra(ctx, account.ID, map[string]any{service.AccountCostMultiplierExtraKey: cost}))
		loaded, err := repo.GetByID(ctx, account.ID)
		require.NoError(t, err)
		require.Equal(t, cost, loaded.CostMultiplier())
		require.Equal(t, billing, loaded.BillingRateMultiplier())
		require.Equal(t, true, loaded.Extra["untouched"])
	}
	require.True(t, shouldEnqueueSchedulerOutboxForExtraUpdates(map[string]any{service.AccountCostMultiplierExtraKey: 0.1}), "cost edits invalidate cached scheduler accounts")
}

// Multi-model plans save the executed model on each result. Plan.ModelID is
// only the legacy fallback, and a malformed legacy round cannot poison usage.

func TestPrioritySchedulingFinanceScopeAndMissingPerformance(t *testing.T) {
	ctx := context.Background()
	tx := testEntTx(t)
	client := tx.Client()
	repo := newUsageLogRepositoryWithSQL(client, tx)
	user := mustCreateUser(t, client, &service.User{Email: "priority-finance@test.invalid"})
	key := mustCreateApiKey(t, client, &service.APIKey{UserID: user.ID, Key: "synthetic-priority-finance", Name: "test"})
	account := mustCreateAccount(t, client, &service.Account{Name: "finance", Platform: service.PlatformOpenAI})
	now := time.Now()
	for _, model := range []string{"model-a", "model-b"} {
		_, err := repo.Create(ctx, &service.UsageLog{UserID: user.ID, APIKeyID: key.ID, AccountID: account.ID, RequestID: model, Model: model, InputTokens: 10, ActualCost: 2, TotalCost: 4, CreatedAt: now})
		require.NoError(t, err)
	}
	query := service.PrioritySchedulingQuery{AccountIDs: []int64{account.ID}, Model: "model-a", UsageSince: now.Add(-time.Hour), UsageUntil: now.Add(time.Second)}
	got, err := repo.ReadPrioritySchedulingSignals(ctx, query)
	require.NoError(t, err)
	require.Equal(t, 1, got[account.ID].ProfitSamples)
	require.Equal(t, 2.0, got[account.ID].Revenue)
	require.NotNil(t, got[account.ID].Performance)
	require.Nil(t, got[account.ID].Performance.AvgTPS)
	require.Nil(t, got[account.ID].Performance.AvgTTFTMs)
	require.Nil(t, got[account.ID].Performance.DegradationPercent)
	query.Model = "missing-model"
	missing, err := repo.ReadPrioritySchedulingSignals(ctx, query)
	require.NoError(t, err)
	require.Zero(t, missing[account.ID].ProfitSamples)
	require.Equal(t, got[account.ID].Performance, missing[account.ID].Performance)
}
