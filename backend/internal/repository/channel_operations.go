package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

const channelOperationEligibleSQL = `EXISTS (SELECT 1 FROM account_groups ag JOIN channel_groups cg ON cg.group_id=ag.group_id WHERE ag.account_id=a.id AND cg.channel_id=$1)`

func (r *channelRepository) ChannelOperationsCatalog(ctx context.Context, id int64, search string, page, pageSize int) (*service.ChannelOperationsCatalog, error) {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	out := &service.ChannelOperationsCatalog{Upstreams: []service.ChannelOperationUpstream{}, Accounts: []service.ChannelOperationAccount{}}
	if err = tx.QueryRowContext(ctx, `SELECT operations_revision FROM channels WHERE id=$1`, id).Scan(&out.Revision); errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrChannelNotFound
	} else if err != nil {
		return nil, err
	}
	rows, err := tx.QueryContext(ctx, `SELECT u.id,u.name,(SELECT count(*) FROM channel_operation_members m WHERE m.upstream_id=u.id) FROM channel_operation_upstreams u WHERE u.channel_id=$1 ORDER BY u.id`, id)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var upstream service.ChannelOperationUpstream
		if err = rows.Scan(&upstream.ID, &upstream.Name, &upstream.Members); err != nil {
			_ = rows.Close()
			return nil, err
		}
		out.Upstreams = append(out.Upstreams, upstream)
	}
	err = rows.Err()
	_ = rows.Close()
	if err != nil {
		return nil, err
	}
	filter := ` WHERE ((a.deleted_at IS NULL AND ` + channelOperationEligibleSQL + `) OR m.account_id IS NOT NULL) AND ($2='' OR a.name ILIKE '%' || $2 || '%' OR a.id::text=$2)`
	if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM accounts a LEFT JOIN channel_operation_members m ON m.account_id=a.id AND m.channel_id=$1`+filter, id, search).Scan(&out.Total); err != nil {
		return nil, err
	}
	rows, err = tx.QueryContext(ctx, `SELECT a.id,a.name,a.platform,a.status,a.schedulable,a.concurrency,COALESCE(m.upstream_id,0),(a.deleted_at IS NULL AND `+channelOperationEligibleSQL+`),perf.requests,perf.samples,perf.p50,perf.p90,perf.p95
		FROM accounts a LEFT JOIN channel_operation_members m ON m.account_id=a.id AND m.channel_id=$1
		LEFT JOIN LATERAL (
			SELECT count(*) AS requests,
				count(*) FILTER (WHERE ul.stream AND ul.first_token_ms>0) AS samples,
				(percentile_cont(ARRAY[0.5,0.9,0.95]) WITHIN GROUP (ORDER BY ul.first_token_ms) FILTER (WHERE ul.stream AND ul.first_token_ms>0))[1] AS p50,
				(percentile_cont(ARRAY[0.5,0.9,0.95]) WITHIN GROUP (ORDER BY ul.first_token_ms) FILTER (WHERE ul.stream AND ul.first_token_ms>0))[2] AS p90,
				(percentile_cont(ARRAY[0.5,0.9,0.95]) WITHIN GROUP (ORDER BY ul.first_token_ms) FILTER (WHERE ul.stream AND ul.first_token_ms>0))[3] AS p95
			FROM usage_logs ul WHERE ul.account_id=a.id AND ul.channel_id=$1
				AND ul.created_at>=NOW()-INTERVAL '24 hours' AND ul.created_at<NOW()
		) perf ON TRUE`+filter+` ORDER BY a.id LIMIT $3 OFFSET $4`, id, search, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var account service.ChannelOperationAccount
		if err = rows.Scan(&account.ID, &account.Name, &account.Platform, &account.Status, &account.Schedulable, &account.Concurrency, &account.UpstreamID, &account.Eligible, &account.Requests, &account.TTFTSamples, &account.TtftP50, &account.TtftP90, &account.TtftP95); err != nil {
			_ = rows.Close()
			return nil, err
		}
		out.Accounts = append(out.Accounts, account)
	}
	err = rows.Err()
	_ = rows.Close()
	if err != nil {
		return nil, err
	}
	if out.Metrics, err = readChannelOperationsMetrics(ctx, tx, id); err != nil {
		return nil, err
	}
	if out.Models, err = readChannelModelMetrics(ctx, tx, id); err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *channelRepository) MutateChannelOperations(ctx context.Context, id int64, m service.ChannelOperationsMutation) (revision int64, err error) {
	if err = service.ValidateChannelOperationsMutation(&m); err != nil {
		return 0, err
	}
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	err = r.runInTx(ctx, func(tx *sql.Tx) error {
		if e := tx.QueryRowContext(ctx, `SELECT operations_revision FROM channels WHERE id=$1 FOR UPDATE`, id).Scan(&revision); errors.Is(e, sql.ErrNoRows) {
			return service.ErrChannelNotFound
		} else if e != nil {
			return e
		}
		if revision != *m.Revision {
			return service.ErrChannelOperationsConflict
		}
		if m.UpstreamID > 0 {
			var found int64
			if e := tx.QueryRowContext(ctx, `SELECT id FROM channel_operation_upstreams WHERE id=$1 AND channel_id=$2`, m.UpstreamID, id).Scan(&found); errors.Is(e, sql.ErrNoRows) {
				return service.ErrChannelOperationsValidation
			} else if e != nil {
				return e
			}
		}
		var e error
		switch m.Action {
		case "create_upstream":
			_, e = tx.ExecContext(ctx, `INSERT INTO channel_operation_upstreams(channel_id,name) VALUES($1,$2)`, id, m.Name)
		case "update_upstream":
			_, e = tx.ExecContext(ctx, `UPDATE channel_operation_upstreams SET name=$3 WHERE id=$1 AND channel_id=$2`, m.UpstreamID, id, m.Name)
		case "delete_upstream":
			_, e = tx.ExecContext(ctx, `DELETE FROM channel_operation_upstreams WHERE id=$1 AND channel_id=$2`, m.UpstreamID, id)
		case "assign", "detach":
			var eligible bool
			e = tx.QueryRowContext(ctx, `SELECT (a.deleted_at IS NULL AND `+channelOperationEligibleSQL+`) FROM accounts a WHERE a.id=$2 FOR UPDATE OF a`, id, m.AccountID).Scan(&eligible)
			if errors.Is(e, sql.ErrNoRows) {
				return service.ErrChannelOperationsValidation
			}
			if e != nil {
				return e
			}
			var previous int64
			e = tx.QueryRowContext(ctx, `SELECT upstream_id FROM channel_operation_members WHERE channel_id=$1 AND account_id=$2`, id, m.AccountID).Scan(&previous)
			if e != nil && !errors.Is(e, sql.ErrNoRows) {
				return e
			}
			if previous != m.ExpectedUpstreamID {
				return service.ErrChannelOperationsConflict
			}
			if m.Action == "assign" {
				if !eligible {
					return service.ErrChannelOperationsValidation
				}
				_, e = tx.ExecContext(ctx, `INSERT INTO channel_operation_members(channel_id,account_id,upstream_id) VALUES($1,$2,$3) ON CONFLICT(channel_id,account_id) DO UPDATE SET upstream_id=EXCLUDED.upstream_id`, id, m.AccountID, m.UpstreamID)
			} else {
				_, e = tx.ExecContext(ctx, `DELETE FROM channel_operation_members WHERE channel_id=$1 AND account_id=$2`, id, m.AccountID)
			}
		}
		if e != nil {
			if isUniqueViolation(e) {
				return service.ErrChannelOperationsConflict
			}
			return e
		}
		revision++
		_, e = tx.ExecContext(ctx, `UPDATE channels SET operations_revision=$2 WHERE id=$1`, id, revision)
		return e
	})
	return revision, err
}

var _ service.ChannelOperationsRepository = (*channelRepository)(nil)
