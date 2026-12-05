//go:build integration

package repository

import (
	"context"
	"fmt"
	"math"
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func batchImageTerminalFixture(t *testing.T) (*usageBillingRepository, int64, int64) {
	t.Helper()
	ctx := context.Background()
	client := testEntClient(t)
	user := mustCreateUser(t, client, &service.User{
		Email: fmt.Sprintf("batch-terminal-%d@example.test", time.Now().UnixNano()), PasswordHash: "hash", Balance: 100,
	})
	key := mustCreateApiKey(t, client, &service.APIKey{UserID: user.ID, Name: "batch-terminal", Key: fmt.Sprintf("batch-terminal-%d", user.ID)})
	t.Cleanup(func() {
		for _, table := range []string{"usage_billing_dedup", "usage_billing_dedup_archive"} {
			_, err := integrationDB.ExecContext(ctx, "DELETE FROM "+table+" WHERE api_key_id=$1", key.ID)
			require.NoError(t, err)
		}
		require.NoError(t, client.APIKey.DeleteOneID(key.ID).Exec(ctx))
		require.NoError(t, client.User.DeleteOneID(user.ID).Exec(ctx))
	})
	return &usageBillingRepository{db: integrationDB}, user.ID, key.ID
}

func terminalCommand(uid, key int64, batch, operation string) *service.BatchImageBalanceHoldCommand {
	cmd := &service.BatchImageBalanceHoldCommand{UserID: uid, APIKeyID: key, BatchID: batch, HoldAmount: 20}
	switch operation {
	case "hold":
		cmd.RequestID = service.BatchImageHoldRequestID(batch)
	case "capture":
		cmd.RequestID = service.BatchImageCaptureRequestID(batch)
		cmd.ActualAmount = 10
	case "release":
		cmd.RequestID = service.BatchImageReleaseRequestID(batch)
	}
	return cmd
}

func TestBatchImageTerminalOperationsCannotSpendOtherHold(t *testing.T) {
	for _, first := range []string{"capture", "release"} {
		for _, archived := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/archived=%t", first, archived), func(t *testing.T) {
				repo, uid, key := batchImageTerminalFixture(t)
				ctx := context.Background()
				for _, batch := range []string{"first", "other"} {
					_, err := repo.ReserveBatchImageBalance(ctx, terminalCommand(uid, key, batch, "hold"))
					require.NoError(t, err)
				}
				apply := func(operation string) (*service.BatchImageBalanceHoldResult, error) {
					cmd := terminalCommand(uid, key, "first", operation)
					if operation == "capture" {
						return repo.CaptureBatchImageBalance(ctx, cmd)
					}
					return repo.ReleaseBatchImageBalance(ctx, cmd)
				}
				result, err := apply(first)
				require.NoError(t, err)
				require.True(t, result.Applied)
				if archived {
					_, err = integrationDB.ExecContext(ctx, `WITH moved AS (
						DELETE FROM usage_billing_dedup WHERE api_key_id=$1 RETURNING request_id,api_key_id,request_fingerprint,created_at
					) INSERT INTO usage_billing_dedup_archive(request_id,api_key_id,request_fingerprint,created_at)
					SELECT request_id,api_key_id,request_fingerprint,created_at FROM moved`, key)
					require.NoError(t, err)
				}
				result, err = apply(first)
				require.NoError(t, err)
				require.False(t, result.Applied, "same terminal receipt must remain idempotent")
				other := "capture"
				want := 80.0
				if first == "capture" {
					other, want = "release", 70
				}
				_, err = apply(other)
				require.ErrorIs(t, err, service.ErrBatchImageTerminalConflict)
				var balance, frozen float64
				require.NoError(t, integrationDB.QueryRowContext(ctx, "SELECT balance,frozen_balance FROM users WHERE id=$1", uid).Scan(&balance, &frozen))
				require.Equal(t, want, balance)
				require.Equal(t, 20.0, frozen, "the second batch must retain its entire hold")
				_, err = repo.ReleaseBatchImageBalance(ctx, terminalCommand(uid, key, "other", "release"))
				require.NoError(t, err)
			})
		}
	}
}

func TestBatchImageTerminalOperationsConcurrent(t *testing.T) {
	repo, uid, key := batchImageTerminalFixture(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	for _, batch := range []string{"first", "other"} {
		_, err := repo.ReserveBatchImageBalance(ctx, terminalCommand(uid, key, batch, "hold"))
		require.NoError(t, err)
	}
	start := make(chan struct{})
	errors := make(chan error, 2)
	var wg sync.WaitGroup
	for _, operation := range []string{"capture", "release"} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			cmd := terminalCommand(uid, key, "first", operation)
			var err error
			if operation == "capture" {
				_, err = repo.CaptureBatchImageBalance(ctx, cmd)
			} else {
				_, err = repo.ReleaseBatchImageBalance(ctx, cmd)
			}
			errors <- err
		}()
	}
	close(start)
	wg.Wait()
	close(errors)
	succeeded := 0
	for err := range errors {
		if err == nil {
			succeeded++
		} else {
			require.ErrorIs(t, err, service.ErrBatchImageTerminalConflict)
		}
	}
	require.Equal(t, 1, succeeded)
	var balance, frozen float64
	require.NoError(t, integrationDB.QueryRowContext(ctx, "SELECT balance,frozen_balance FROM users WHERE id=$1", uid).Scan(&balance, &frozen))
	require.Contains(t, []float64{70, 80}, balance)
	require.Equal(t, 20.0, frozen)
}

func TestBatchImageTerminalRequiresHoldAndRollsBackRejectedClaim(t *testing.T) {
	repo, uid, key := batchImageTerminalFixture(t)
	ctx := context.Background()
	_, err := repo.ReserveBatchImageBalance(ctx, terminalCommand(uid, key, "other", "hold"))
	require.NoError(t, err)
	_, err = repo.CaptureBatchImageBalance(ctx, terminalCommand(uid, key, "first", "capture"))
	require.ErrorIs(t, err, service.ErrBatchImageTerminalConflict)
	var receipts int
	require.NoError(t, integrationDB.QueryRowContext(ctx, "SELECT count(*) FROM usage_billing_dedup WHERE api_key_id=$1 AND request_id=$2", key, service.BatchImageCaptureRequestID("first")).Scan(&receipts))
	require.Zero(t, receipts, "a rejected capture must not leave a success receipt")
	_, err = repo.ReserveBatchImageBalance(ctx, terminalCommand(uid, key, "first", "hold"))
	require.NoError(t, err)
	_, err = repo.CaptureBatchImageBalance(ctx, terminalCommand(uid, key, "first", "capture"))
	require.NoError(t, err)
	var balance, frozen float64
	require.NoError(t, integrationDB.QueryRowContext(ctx, "SELECT balance,frozen_balance FROM users WHERE id=$1", uid).Scan(&balance, &frozen))
	require.Equal(t, 70.0, balance)
	require.Equal(t, 20.0, frozen)
}

func TestBatchImageTerminalFreeJobAndCancelledBeforeHold(t *testing.T) {
	repo, uid, key := batchImageTerminalFixture(t)
	ctx := context.Background()
	free := terminalCommand(uid, key, "free", "capture")
	free.HoldAmount, free.ActualAmount = 0, 0
	result, err := repo.CaptureBatchImageBalance(ctx, free)
	require.NoError(t, err)
	require.True(t, result.Applied)
	result, err = repo.CaptureBatchImageBalance(ctx, free)
	require.NoError(t, err)
	require.False(t, result.Applied)
	_, err = repo.ReleaseBatchImageBalance(ctx, terminalCommand(uid, key, "cancelled", "release"))
	require.NoError(t, err)
	_, err = repo.ReserveBatchImageBalance(ctx, terminalCommand(uid, key, "cancelled", "hold"))
	require.ErrorIs(t, err, service.ErrBatchImageTerminalConflict)
	var balance, frozen float64
	require.NoError(t, integrationDB.QueryRowContext(ctx, "SELECT balance,frozen_balance FROM users WHERE id=$1", uid).Scan(&balance, &frozen))
	require.Equal(t, 100.0, balance)
	require.Zero(t, frozen)
}

func TestBatchImageTerminalRejectsInvalidCommand(t *testing.T) {
	repo, uid, key := batchImageTerminalFixture(t)
	for _, mutate := range []func(*service.BatchImageBalanceHoldCommand){
		func(cmd *service.BatchImageBalanceHoldCommand) { cmd.RequestID += "-retry" },
		func(cmd *service.BatchImageBalanceHoldCommand) { cmd.BatchID = "" },
		func(cmd *service.BatchImageBalanceHoldCommand) { cmd.HoldAmount = -1 },
		func(cmd *service.BatchImageBalanceHoldCommand) { cmd.ActualAmount = -1 },
		func(cmd *service.BatchImageBalanceHoldCommand) { cmd.HoldAmount = math.NaN() },
		func(cmd *service.BatchImageBalanceHoldCommand) { cmd.ActualAmount = math.Inf(1) },
	} {
		cmd := terminalCommand(uid, key, "invalid", "capture")
		mutate(cmd)
		_, err := repo.CaptureBatchImageBalance(context.Background(), cmd)
		require.Error(t, err)
	}
	var receipts int
	require.NoError(t, integrationDB.QueryRowContext(context.Background(), "SELECT count(*) FROM usage_billing_dedup WHERE api_key_id=$1", key).Scan(&receipts))
	require.Zero(t, receipts)
}
