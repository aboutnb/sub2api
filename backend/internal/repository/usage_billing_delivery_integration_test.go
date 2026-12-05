//go:build integration

package repository

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestDurableUsageBillingRecoveryAndQuota(t *testing.T) {
	ctx := context.Background()
	client := testEntClient(t)
	raw := NewUsageBillingRepository(client, integrationDB)
	lanes := service.NewUsageBillingLaneCombiner(raw)
	defer lanes.Stop()
	production := service.ProvideUsageBillingRepository(lanes)
	repo, ok := production.(service.DurableUsageBillingRepository)
	require.True(t, ok)
	user := mustCreateUser(t, client, &service.User{Email: uuid.NewString() + "@example.com", PasswordHash: "hash", Balance: 100})
	key := mustCreateApiKey(t, client, &service.APIKey{UserID: user.ID, Key: "sk-" + uuid.NewString(), Name: "durable"})
	account := mustCreateAccount(t, client, &service.Account{Name: uuid.NewString(), Type: service.AccountTypeAPIKey})
	quotas := NewUserPlatformQuotaRepository(client)
	mustSeedQuotaRow(t, ctx, quotas, user.ID, service.PlatformOpenAI)
	now := time.Now().UTC()
	require.NoError(t, quotas.IncrementUsageWithReset(ctx, user.ID, service.PlatformOpenAI, 3, now))
	cmd := &service.UsageBillingCommand{RequestID: uuid.NewString(), APIKeyID: key.ID, UserID: user.ID, AccountID: account.ID, AccountType: account.Type, BalanceCost: 1.25, PlatformQuotaCost: 1.25, PlatformQuotaPlatform: service.PlatformOpenAI, PlatformUsageAt: now}
	usage := &service.UsageLog{RequestID: cmd.RequestID, APIKeyID: key.ID, UserID: user.ID, AccountID: account.ID, Model: "test", ActualCost: 1.25, TotalCost: 1.25, CreatedAt: now}
	require.NoError(t, repo.StageUsageBilling(ctx, cmd, usage))
	pending, err := repo.PendingUsageBilling(ctx, 64)
	require.NoError(t, err)
	eventKey := service.UsageBillingEventKey{RequestID: cmd.RequestID, APIKeyID: key.ID}
	require.Contains(t, pending, eventKey)
	// Concurrent recovery after staging must commit exactly one debit and log.
	var wg sync.WaitGroup
	results := make(chan error, 8)
	for range 8 {
		wg.Add(1)
		go func() { defer wg.Done(); _, err := repo.ApplyStagedUsageBilling(ctx, eventKey); results <- err }()
	}
	wg.Wait()
	close(results)
	for err := range results {
		require.NoError(t, err)
	}
	var balance float64
	var count int
	require.NoError(t, integrationDB.QueryRowContext(ctx, "SELECT balance FROM users WHERE id=$1", user.ID).Scan(&balance))
	require.Equal(t, 98.75, balance)
	require.NoError(t, integrationDB.QueryRowContext(ctx, "SELECT count(*) FROM usage_logs WHERE request_id=$1 AND api_key_id=$2", cmd.RequestID, key.ID).Scan(&count))
	require.Equal(t, 1, count)
	rec, err := quotas.GetByUserPlatform(ctx, user.ID, service.PlatformOpenAI)
	require.NoError(t, err)
	require.Equal(t, 4.25, rec.DailyUsageUSD)
	// Legacy snapshots cannot erase durable increments.
	require.NoError(t, quotas.IncrementUsageWithReset(ctx, user.ID, service.PlatformOpenAI, 2, now))
	rec, err = quotas.GetByUserPlatform(ctx, user.ID, service.PlatformOpenAI)
	require.NoError(t, err)
	require.Equal(t, 6.25, rec.DailyUsageUSD)
	require.NoError(t, repo.AcknowledgeUsageBillingCache(ctx, eventKey))
	pending, err = repo.PendingUsageBilling(ctx, 64)
	require.NoError(t, err)
	require.NotContains(t, pending, eventKey)
	conflict := *cmd
	conflict.BalanceCost = 9
	require.ErrorIs(t, repo.StageUsageBilling(ctx, &conflict, usage), service.ErrUsageBillingRequestConflict)
	require.NoError(t, quotas.ResetExpiredWindow(ctx, user.ID, service.PlatformOpenAI, "daily", now.Add(time.Second)))
	rec, err = quotas.GetByUserPlatform(ctx, user.ID, service.PlatformOpenAI)
	require.NoError(t, err)
	require.Zero(t, rec.DailyUsageUSD)
	// A delayed pre-reset event cannot resurrect the reset daily usage.
	delayed := *cmd
	delayed.RequestID = uuid.NewString()
	delayed.RequestFingerprint = ""
	delayedUsage := *usage
	delayedUsage.RequestID = delayed.RequestID
	require.NoError(t, repo.StageUsageBilling(ctx, &delayed, &delayedUsage))
	_, err = repo.ApplyStagedUsageBilling(ctx, service.UsageBillingEventKey{RequestID: delayed.RequestID, APIKeyID: key.ID})
	require.NoError(t, err)
	rec, err = quotas.GetByUserPlatform(ctx, user.ID, service.PlatformOpenAI)
	require.NoError(t, err)
	require.Zero(t, rec.DailyUsageUSD)
}

func TestDurableUsageBillingFailureRollsBackAndRetries(t *testing.T) {
	ctx := context.Background()
	client := testEntClient(t)
	repo := NewUsageBillingRepository(client, integrationDB).(service.DurableUsageBillingRepository)
	user := mustCreateUser(t, client, &service.User{Email: uuid.NewString() + "@example.com", Balance: 50})
	key := mustCreateApiKey(t, client, &service.APIKey{UserID: user.ID, Key: "sk-" + uuid.NewString(), Name: "retry"})
	account := mustCreateAccount(t, client, &service.Account{Name: uuid.NewString(), Type: service.AccountTypeAPIKey})
	cmd := &service.UsageBillingCommand{RequestID: uuid.NewString(), APIKeyID: key.ID, UserID: user.ID, AccountID: account.ID, BalanceCost: 2}
	usage := &service.UsageLog{RequestID: cmd.RequestID, APIKeyID: key.ID, UserID: user.ID, AccountID: account.ID, Model: "test", ActualCost: 2, CreatedAt: time.Now().UTC()}
	require.NoError(t, repo.StageUsageBilling(ctx, cmd, usage))
	// A deleted payer makes monetary settlement fail, then a restored payer can recover.
	_, err := integrationDB.ExecContext(ctx, "UPDATE users SET deleted_at=NOW() WHERE id=$1", user.ID)
	require.NoError(t, err)
	event := service.UsageBillingEventKey{RequestID: cmd.RequestID, APIKeyID: key.ID}
	_, err = repo.ApplyStagedUsageBilling(ctx, event)
	require.Error(t, err)
	var count int
	require.NoError(t, integrationDB.QueryRowContext(ctx, "SELECT count(*) FROM usage_billing_dedup WHERE request_id=$1", cmd.RequestID).Scan(&count))
	require.Zero(t, count)
	_, err = integrationDB.ExecContext(ctx, "UPDATE users SET deleted_at=NULL WHERE id=$1", user.ID)
	require.NoError(t, err)
	recovered, err := repo.ApplyStagedUsageBilling(ctx, event)
	require.NoError(t, err)
	require.True(t, recovered.Result.Applied)
	var balance float64
	require.NoError(t, integrationDB.QueryRowContext(ctx, "SELECT balance FROM users WHERE id=$1", user.ID).Scan(&balance))
	require.Equal(t, 48.0, balance, fmt.Sprint(recovered))
}
