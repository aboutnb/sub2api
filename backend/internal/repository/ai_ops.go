package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
)

// AIOpsRuntime is consumed by the final request admission guard.
func (r *accountRepository) AIOpsRuntime(ctx context.Context, ids []int64) (map[int64]service.AIOpsRuntime, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	out := map[int64]service.AIOpsRuntime{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := r.sql.QueryContext(ctx, `SELECT a.id,a.concurrency,a.load_factor,a.ai_ops_revision,COALESCE(c.ai_paused,false) FROM accounts a LEFT JOIN ai_ops_controls c ON c.account_id=a.id WHERE a.id=ANY($1) AND a.deleted_at IS NULL`, pq.Array(ids))
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var id int64
		var v service.AIOpsRuntime
		var lf sql.NullInt64
		if err = rows.Scan(&id, &v.Concurrency, &lf, &v.Revision, &v.Paused); err != nil {
			return nil, err
		}
		if lf.Valid {
			x := int(lf.Int64)
			v.LoadFactor = &x
		}
		out[id] = v
	}
	return out, rows.Err()
}
