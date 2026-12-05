package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/accounttimer"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
)

// Lock accounts in stable order before their timers, matching the timer worker.
// The caller owns the transaction containing cancellation, audit and mutation.
func cancelManualAccountTimers(ctx context.Context, exec sqlExecutor, ids []int64) error {
	rows, err := exec.QueryContext(ctx, `SELECT id FROM accounts WHERE id=ANY($1) AND deleted_at IS NULL ORDER BY id FOR NO KEY UPDATE`, pq.Array(ids))
	if err != nil {
		return err
	}
	locked := make([]int64, 0, len(ids))
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			_ = rows.Close()
			return err
		}
		locked = append(locked, id)
	}
	err = rows.Err()
	closeErr := rows.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	now := time.Now()
	for _, id := range locked {
		if err := accounttimer.CancelPending(ctx, exec, id, now); err != nil {
			return err
		}
	}
	return nil
}

// SchedulableTimers exposes an optional capability without expanding the broad
// AccountRepository interface (and every unrelated mock). Production uses sql.DB.
func (r *accountRepository) SchedulableTimers() accounttimer.Repository {
	db, ok := r.sql.(*sql.DB)
	if !ok || db == nil {
		return nil
	}
	return &accounttimer.Store{
		DB: db, Policy: accounttimer.ConfiguredPolicy(),
		Enqueue: func(ctx context.Context, tx *sql.Tx, id int64) error {
			return enqueueSchedulerOutbox(ctx, tx, service.SchedulerOutboxEventAccountChanged, &id, nil, nil)
		},
		AfterCommit: r.syncSchedulerAccountSnapshotDetached,
	}
}
