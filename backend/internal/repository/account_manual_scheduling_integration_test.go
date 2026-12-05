//go:build integration

package repository

import (
	"context"
	"testing"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/accounttimer"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func seedManualSchedulingTimers(t *testing.T, exec sqlExecutor, id int64) {
	t.Helper()
	_, err := exec.ExecContext(context.Background(), `INSERT INTO account_schedulable_timers
	(account_id,action,version,execute_at,timezone,requested_by,status,next_attempt_at)
	VALUES ($1,'open',1,NOW()+INTERVAL '1 hour','UTC',19,'pending',NOW()+INTERVAL '1 hour'),
	($1,'close',1,NOW()+INTERVAL '2 hours','UTC',19,'pending',NOW()+INTERVAL '2 hours')`, id)
	require.NoError(t, err)
}

func countSchedulingRows(t *testing.T, exec sqlExecutor, query string, id int64) int {
	t.Helper()
	rows, err := exec.QueryContext(context.Background(), query, id)
	require.NoError(t, err)
	defer func() { require.NoError(t, rows.Close()) }()
	require.True(t, rows.Next())
	var count int
	require.NoError(t, rows.Scan(&count))
	require.NoError(t, rows.Err())
	return count
}

func TestManualSchedulingCancelsPendingTimers(t *testing.T) {
	for _, mode := range []string{"single", "bulk", "automatic", "unrelated"} {
		t.Run(mode, func(t *testing.T) {
			tx := testEntTx(t)
			ctx := dbent.NewTxContext(context.Background(), tx)
			repo := newAccountRepositoryWithSQL(tx.Client(), tx.Client(), nil)
			acc := mustCreateAccount(t, tx.Client(), &service.Account{Name: "manual-timer", Platform: service.PlatformOpenAI, Type: service.AccountTypeAPIKey, Schedulable: true})
			other := mustCreateAccount(t, tx.Client(), &service.Account{Name: "other-timer", Platform: service.PlatformOpenAI, Type: service.AccountTypeAPIKey})
			seedManualSchedulingTimers(t, tx.Client(), acc.ID)
			seedManualSchedulingTimers(t, tx.Client(), other.ID)
			manualCtx := accounttimer.WithManualIntent(ctx, 19)
			disabled := false
			switch mode {
			case "single":
				require.NoError(t, repo.SetSchedulable(manualCtx, acc.ID, false))
			case "bulk":
				n, err := repo.BulkUpdate(manualCtx, []int64{acc.ID, acc.ID}, service.AccountBulkUpdate{Schedulable: &disabled})
				require.NoError(t, err)
				require.EqualValues(t, 1, n)
			case "automatic":
				require.NoError(t, repo.SetSchedulable(ctx, acc.ID, false))
			case "unrelated":
				name := "renamed"
				_, err := repo.BulkUpdate(manualCtx, []int64{acc.ID}, service.AccountBulkUpdate{Name: &name})
				require.NoError(t, err)
			}
			cancelled := countSchedulingRows(t, tx.Client(), `SELECT count(*) FROM account_schedulable_timers WHERE account_id=$1 AND status='cancelled' AND reason='manual_override' AND version=2`, acc.ID)
			audit := countSchedulingRows(t, tx.Client(), `SELECT count(*) FROM account_schedulable_timer_audit WHERE account_id=$1 AND actor_id=19 AND result='cancelled' AND reason='manual_override'`, acc.ID)
			want := 0
			if mode == "single" || mode == "bulk" {
				want = 2
			}
			require.Equal(t, want, cancelled)
			require.Equal(t, want, audit)
			otherPending := countSchedulingRows(t, tx.Client(), `SELECT count(*) FROM account_schedulable_timers WHERE account_id=$1 AND status='pending'`, other.ID)
			require.Equal(t, 2, otherPending)
			got, err := repo.GetByID(ctx, acc.ID)
			require.NoError(t, err)
			require.Equal(t, mode == "unrelated", got.Schedulable)
		})
	}
}

func TestManualSchedulingTransactionRollback(t *testing.T) {
	ctx := context.Background()
	client := testEntClient(t)
	repo := newAccountRepositoryWithSQL(client, integrationDB, nil)
	acc := mustCreateAccount(t, client, &service.Account{Name: "manual-timer-transaction", Platform: service.PlatformOpenAI, Type: service.AccountTypeAPIKey, Schedulable: true})
	t.Cleanup(func() {
		_, err := integrationDB.ExecContext(ctx, `DELETE FROM scheduler_outbox WHERE account_id=$1 OR payload @> jsonb_build_object('account_ids',jsonb_build_array($1::bigint))`, acc.ID)
		require.NoError(t, err)
		for _, table := range []string{"account_schedulable_timer_audit", "account_schedulable_timers"} {
			_, err := integrationDB.ExecContext(ctx, "DELETE FROM "+table+" WHERE account_id=$1", acc.ID)
			require.NoError(t, err)
		}
		require.NoError(t, client.Account.DeleteOneID(acc.ID).Exec(ctx))
	})
	seedManualSchedulingTimers(t, integrationDB, acc.ID)
	manualCtx := accounttimer.WithManualIntent(ctx, 19)
	disabled, overflowingPriority := false, int(1<<40)
	_, err := repo.BulkUpdate(manualCtx, []int64{acc.ID}, service.AccountBulkUpdate{Schedulable: &disabled, Priority: &overflowingPriority})
	require.Error(t, err, "force the account write to fail after cancelling timers")
	require.Equal(t, 2, countSchedulingRows(t, integrationDB, `SELECT count(*) FROM account_schedulable_timers WHERE account_id=$1 AND status='pending' AND version=1`, acc.ID))
	require.Equal(t, 0, countSchedulingRows(t, integrationDB, `SELECT count(*) FROM account_schedulable_timer_audit WHERE account_id=$1`, acc.ID))
	got, err := repo.GetByID(ctx, acc.ID)
	require.NoError(t, err)
	require.True(t, got.Schedulable)
	require.NoError(t, repo.SetSchedulable(manualCtx, acc.ID, false))
	require.Equal(t, 2, countSchedulingRows(t, integrationDB, `SELECT count(*) FROM account_schedulable_timers WHERE account_id=$1 AND status='cancelled'`, acc.ID))
	require.Equal(t, 2, countSchedulingRows(t, integrationDB, `SELECT count(*) FROM account_schedulable_timer_audit WHERE account_id=$1 AND actor_id=19`, acc.ID))
	// Repeating the same explicit intent must not duplicate cancellation audits.
	require.NoError(t, repo.SetSchedulable(manualCtx, acc.ID, false))
	require.Equal(t, 2, countSchedulingRows(t, integrationDB, `SELECT count(*) FROM account_schedulable_timer_audit WHERE account_id=$1`, acc.ID))
	worker := &accounttimer.Store{DB: integrationDB, Now: func() time.Time { return time.Now().Add(90 * time.Minute) }}
	require.NoError(t, worker.RunDue(ctx))
	got, err = repo.GetByID(ctx, acc.ID)
	require.NoError(t, err)
	require.False(t, got.Schedulable, "cancelled open timer must not reenable a manually disabled account")
}
