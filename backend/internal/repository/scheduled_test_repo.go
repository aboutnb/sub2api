package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
)

// --- Plan Repository ---

type scheduledTestPlanRepository struct {
	db *sql.DB
}

func NewScheduledTestPlanRepository(db *sql.DB) service.ScheduledTestPlanRepository {
	return &scheduledTestPlanRepository{db: db}
}

func (r *scheduledTestPlanRepository) Create(ctx context.Context, plan *service.ScheduledTestPlan) (*service.ScheduledTestPlan, error) {
	return insertScheduledTestPlan(ctx, r.db, plan)
}

type planRowQuerier interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// insertScheduledTestPlan is shared with group rules, which insert inside their own transaction.
func insertScheduledTestPlan(ctx context.Context, q planRowQuerier, plan *service.ScheduledTestPlan) (*service.ScheduledTestPlan, error) {
	if err := validateQualityGroupReferences(ctx, q, plan.PelicanConfig); err != nil {
		return nil, err
	}
	row := q.QueryRowContext(ctx, `
		INSERT INTO scheduled_test_plans (account_id, model_id, cron_expression, enabled, max_results, auto_recover, next_run_at, created_at, updated_at, pelican_config, latency_budget_ms)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NOW(), NOW(), $8, $9)
		RETURNING id, account_id, model_id, cron_expression, enabled, max_results, auto_recover, last_run_at, next_run_at, created_at, updated_at, pelican_config, running_until, latency_budget_ms
	`, plan.AccountID, plan.ModelID, plan.CronExpression, plan.Enabled, plan.MaxResults, plan.AutoRecover, plan.NextRunAt, marshalPelicanConfig(plan.PelicanConfig), plan.LatencyBudgetMs)
	created, err := scanPlan(row)
	var conflict *pq.Error
	if errors.As(err, &conflict) && conflict.Code == "23505" && conflict.Constraint == "scheduled_test_quality_account_unique" {
		return nil, fmt.Errorf("this account already has a quality test rule; edit the existing rule")
	}
	return created, err
}

func (r *scheduledTestPlanRepository) GetByID(ctx context.Context, id int64) (*service.ScheduledTestPlan, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, account_id, model_id, cron_expression, enabled, max_results, auto_recover, last_run_at, next_run_at, created_at, updated_at, pelican_config, running_until, latency_budget_ms
		FROM scheduled_test_plans WHERE id = $1
	`, id)
	return scanPlan(row)
}

func (r *scheduledTestPlanRepository) ListByAccountID(ctx context.Context, accountID int64) ([]*service.ScheduledTestPlan, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, account_id, model_id, cron_expression, enabled, max_results, auto_recover, last_run_at, next_run_at, created_at, updated_at, pelican_config, running_until, latency_budget_ms
		FROM scheduled_test_plans WHERE account_id = $1
		ORDER BY created_at DESC, id DESC
	`, accountID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	return scanPlans(rows)
}

func (r *scheduledTestPlanRepository) ListDue(ctx context.Context, now time.Time) ([]*service.ScheduledTestPlan, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, account_id, model_id, cron_expression, enabled, max_results, auto_recover, last_run_at, next_run_at, created_at, updated_at, pelican_config, running_until, latency_budget_ms
		FROM scheduled_test_plans
		WHERE enabled = true AND next_run_at <= $1
		ORDER BY next_run_at ASC
	`, now)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	return scanPlans(rows)
}

func (r *scheduledTestPlanRepository) Update(ctx context.Context, plan *service.ScheduledTestPlan) (*service.ScheduledTestPlan, error) {
	// Configuration saves cannot cancel a newer pending manual run or revive
	// one already consumed by a claimant. Read its intent from the locked row.
	// Explicitly pausing/removing quality configuration still cancels it.
	const query = `
		UPDATE scheduled_test_plans
		SET model_id = $2, cron_expression = $3, enabled = $4, max_results = $5, auto_recover = $6,
 latency_budget_ms=$9, next_run_at = CASE WHEN $4 AND $8::jsonb->'quality' IS NOT NULL AND pelican_config->>'_manual_quality_run'='true'
 THEN next_run_at ELSE $7 END, updated_at = NOW(),
 pelican_config = CASE WHEN $4 AND $8::jsonb->'quality' IS NOT NULL AND pelican_config->>'_manual_quality_run'='true'
 THEN $8::jsonb || jsonb_build_object('_manual_quality_run',true,'_manual_quality_run_id',pelican_config->'_manual_quality_run_id') ELSE $8::jsonb END
		WHERE id = $1 AND COALESCE(pelican_config->'quality'->>'action','') <> 'openai_two_fa_admission'
		RETURNING id, account_id, model_id, cron_expression, enabled, max_results, auto_recover, last_run_at, next_run_at, created_at, updated_at, pelican_config, running_until, latency_budget_ms
	`
	args := []any{plan.ID, plan.ModelID, plan.CronExpression, plan.Enabled, plan.MaxResults, plan.AutoRecover, plan.NextRunAt, marshalPelicanConfig(plan.PelicanConfig), plan.LatencyBudgetMs}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	updated, err := scanPlan(tx.QueryRowContext(ctx, query, args...))
	if err != nil {
		return nil, err
	}
	state, err := readQualityState(ctx, tx, plan.ID)
	if err != nil {
		return nil, err
	}
	// Importing configuration cannot implicitly undo account restrictions or
	// discard their ownership. Incompatible live isolation still rejects below.
	if !plan.PreserveQualityState && updated.PelicanConfig != nil && updated.PelicanConfig.Quality != nil &&
		updated.PelicanConfig.Quality.Action == service.QualityActionIsolateModels &&
		(state.Action == "remove_groups" || state.Action == "disable_scheduling") {
		if err = restoreQualityAccountActionForIsolation(ctx, tx, updated, &state); err != nil {
			return nil, err
		}
	}
	if err = checkQualityIsolationScope(updated, &state); err != nil {
		return nil, err
	}
	if hasQualityCooldownOwnership(&state) {
		account := &service.Account{}
		var credentials, extra []byte
		// Use the persisted account ID, never the caller's copy. This follows
		// detection's plan -> account lock order and fences concurrent remapping.
		if err = tx.QueryRowContext(ctx, `SELECT platform,type,COALESCE(credentials,'{}'::jsonb),COALESCE(extra,'{}'::jsonb) FROM accounts WHERE id=$1 FOR UPDATE`, updated.AccountID).Scan(&account.Platform, &account.Type, &credentials, &extra); err != nil {
			return nil, err
		}
		if err = json.Unmarshal(credentials, &account.Credentials); err != nil {
			return nil, err
		}
		if err = json.Unmarshal(extra, &account.Extra); err != nil {
			return nil, err
		}
		if err = checkQualityCooldownTargets(updated, account, &state); err != nil {
			return nil, err
		}
	}
	if err = validateQualityGroupReferences(ctx, tx, updated.PelicanConfig); err != nil {
		return nil, err
	}
	if !plan.PreserveQualityState && updated.PelicanConfig != nil && updated.PelicanConfig.Quality != nil && updated.PelicanConfig.Quality.Action == service.QualityActionObserveOnly {
		if _, err = tx.ExecContext(ctx, `DELETE FROM account_quality_states WHERE plan_id=$1`, plan.ID); err != nil {
			return nil, err
		}
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return updated, nil
}

func (r *scheduledTestPlanRepository) Delete(ctx context.Context, id int64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var locked int64
	if err = tx.QueryRowContext(ctx, `SELECT id FROM scheduled_test_plans WHERE id=$1 FOR UPDATE`, id).Scan(&locked); err == sql.ErrNoRows {
		return nil
	} else if err != nil {
		return err
	}
	if err := deleteScheduledTestPlanTx(ctx, tx, id); err != nil {
		return err
	}
	return tx.Commit()
}

// The caller holds the plan lock. Manual and automated deletion share exactly
// the same ownership checks and never restore or modify the account.
func deleteScheduledTestPlanTx(ctx context.Context, tx *sql.Tx, id int64) error {
	state, err := readQualityState(ctx, tx, id)
	if err != nil {
		return err
	}
	if state.Action == service.QualityActionIsolateModels || state.Models != nil || state.Groups != nil {
		return service.QualityScopeConflict("restore this rule's isolated models and groups before deleting it")
	}
	if hasQualityCooldownOwnership(&state) {
		return service.QualityScopeConflict("restore this rule's cooled models and concurrency before deleting it")
	}
	// Revalidate live ownership as well as durable snapshots. A stale/cleared
	// snapshot must not let deletion leave a marker pointing at a missing rule.
	var liveIsolation, liveCooldowns []byte
	err = tx.QueryRowContext(ctx, `SELECT COALESCE(extra->'quality_model_isolation','{}'::jsonb),COALESCE(extra->'model_rate_limits','{}'::jsonb) FROM accounts WHERE id=(SELECT account_id FROM scheduled_test_plans WHERE id=$1) FOR UPDATE`, id).Scan(&liveIsolation, &liveCooldowns)
	if err != nil && err != sql.ErrNoRows {
		return err
	}
	for _, live := range [][]byte{liveIsolation, liveCooldowns} {
		if len(live) == 0 {
			continue
		}
		var entries map[string]json.RawMessage
		if json.Unmarshal(live, &entries) != nil {
			return service.QualityScopeConflict("review unreadable model ownership before deleting this rule")
		}
		for _, raw := range entries {
			owner, _ := qualityEntryOwner(raw, id)
			if owner == "this_rule" {
				return service.QualityScopeConflict("review remaining model ownership before deleting this rule")
			}
		}
	}

	if _, err = tx.ExecContext(ctx, `DELETE FROM scheduled_test_plans WHERE id=$1`, id); err != nil {
		return err
	}
	return nil
}

func (r *scheduledTestPlanRepository) UpdateAfterRun(ctx context.Context, id int64, lastRunAt time.Time, nextRunAt time.Time) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE scheduled_test_plans SET last_run_at = $2, next_run_at = $3, updated_at = NOW() WHERE id = $1
	`, id, lastRunAt, nextRunAt)
	return err
}

// --- Result Repository ---

type scheduledTestResultRepository struct {
	db *sql.DB
}

func NewScheduledTestResultRepository(db *sql.DB) service.ScheduledTestResultRepository {
	return &scheduledTestResultRepository{db: db}
}

func (r *scheduledTestResultRepository) Create(ctx context.Context, result *service.ScheduledTestResult) (*service.ScheduledTestResult, error) {
	return insertScheduledTestResult(ctx, r.db, result)
}

func insertScheduledTestResult(ctx context.Context, q planRowQuerier, result *service.ScheduledTestResult) (*service.ScheduledTestResult, error) {
	row := q.QueryRowContext(ctx, `
		INSERT INTO scheduled_test_results (plan_id, status, response_text, error_message, latency_ms, started_at, finished_at, created_at, pelican_config, quality_action, quality_judgment, quality_round_id, latency_budget_ms)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NOW(), $8, $9, $10, $11, $12)
		RETURNING id, plan_id, status, response_text, error_message, latency_ms, started_at, finished_at, created_at, pelican_config, quality_action, quality_judgment, quality_round_id, latency_budget_ms
	`, result.PlanID, result.Status, result.ResponseText, result.ErrorMessage, result.LatencyMs, result.StartedAt, result.FinishedAt, marshalPelicanConfig(result.PelicanConfig), result.QualityAction, marshalQualityJudgment(result.QualityJudgment), result.QualityRoundID, result.LatencyBudgetMs)

	out := &service.ScheduledTestResult{}
	var judgment []byte
	var config []byte
	if err := row.Scan(
		&out.ID, &out.PlanID, &out.Status, &out.ResponseText, &out.ErrorMessage,
		&out.LatencyMs, &out.StartedAt, &out.FinishedAt, &out.CreatedAt, &config, &out.QualityAction, &judgment, &out.QualityRoundID, &out.LatencyBudgetMs,
	); err != nil {
		return nil, err
	}
	if len(config) > 0 {
		if err := json.Unmarshal(config, &out.PelicanConfig); err != nil {
			return nil, err
		}
	}
	if len(judgment) > 0 {
		if err := json.Unmarshal(judgment, &out.QualityJudgment); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (r *scheduledTestResultRepository) ListByPlanID(ctx context.Context, planID int64, limit int) ([]*service.ScheduledTestResult, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, plan_id, status, CASE WHEN $3 THEN response_text ELSE '' END, error_message, latency_ms, started_at, finished_at, created_at, pelican_config, quality_action, quality_judgment, quality_round_id, latency_budget_ms
		FROM scheduled_test_results
		WHERE plan_id = $1
		ORDER BY created_at DESC, id DESC
		LIMIT $2
	`, planID, limit, true)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var results []*service.ScheduledTestResult
	for rows.Next() {
		r := &service.ScheduledTestResult{}
		var judgment []byte
		var config []byte
		if err := rows.Scan(
			&r.ID, &r.PlanID, &r.Status, &r.ResponseText, &r.ErrorMessage,
			&r.LatencyMs, &r.StartedAt, &r.FinishedAt, &r.CreatedAt, &config, &r.QualityAction, &judgment, &r.QualityRoundID, &r.LatencyBudgetMs,
		); err != nil {
			return nil, err
		}
		if len(config) > 0 {
			if err := json.Unmarshal(config, &r.PelicanConfig); err != nil {
				return nil, err
			}
		}
		if len(judgment) > 0 {
			if err := json.Unmarshal(judgment, &r.QualityJudgment); err != nil {
				return nil, err
			}
		}
		results = append(results, r)
	}
	return results, rows.Err()
}

func (r *scheduledTestResultRepository) PruneOldResults(ctx context.Context, planID int64, keepCount int) error {
	_, err := r.db.ExecContext(ctx, `
		DELETE FROM scheduled_test_results
		WHERE id IN (
			SELECT id FROM (
				SELECT id, ROW_NUMBER() OVER (PARTITION BY plan_id ORDER BY created_at DESC, id DESC) AS rn
				FROM scheduled_test_results
				WHERE plan_id = $1
			) ranked
			WHERE rn > $2
		)
	`, planID, keepCount)
	return err
}

func (r *scheduledTestResultRepository) GetResult(ctx context.Context, planID, resultID int64) (*service.ScheduledTestResult, error) {
	out := &service.ScheduledTestResult{}
	var config, judgment []byte
	err := r.db.QueryRowContext(ctx, `SELECT id, plan_id, status, response_text, error_message,
 latency_ms, started_at, finished_at, created_at, pelican_config, quality_action, quality_judgment,
 quality_round_id, latency_budget_ms FROM scheduled_test_results WHERE plan_id=$1 AND id=$2`, planID, resultID).Scan(
		&out.ID, &out.PlanID, &out.Status, &out.ResponseText, &out.ErrorMessage, &out.LatencyMs,
		&out.StartedAt, &out.FinishedAt, &out.CreatedAt, &config, &out.QualityAction, &judgment,
		&out.QualityRoundID, &out.LatencyBudgetMs,
	)
	if err != nil {
		return nil, err
	}
	if len(config) > 0 {
		if err := json.Unmarshal(config, &out.PelicanConfig); err != nil {
			return nil, err
		}
	}
	if len(judgment) > 0 {
		if err := json.Unmarshal(judgment, &out.QualityJudgment); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// --- scan helpers ---

type scannable interface {
	Scan(dest ...any) error
}

func scanPlan(row scannable, withAccountName ...bool) (*service.ScheduledTestPlan, error) {
	p := &service.ScheduledTestPlan{}
	var config []byte
	dest := []any{
		&p.ID, &p.AccountID, &p.ModelID, &p.CronExpression, &p.Enabled, &p.MaxResults, &p.AutoRecover,
		&p.LastRunAt, &p.NextRunAt, &p.CreatedAt, &p.UpdatedAt, &config, &p.RunningUntil, &p.LatencyBudgetMs,
	}
	if len(withAccountName) > 0 && withAccountName[0] {
		dest = append(dest, &p.AccountName)
	}
	if err := row.Scan(dest...); err != nil {
		return nil, err
	}
	if len(config) > 0 {
		if err := json.Unmarshal(config, &p.PelicanConfig); err != nil {
			return nil, err
		}
		var internal struct {
			ManualQualityRun   bool   `json:"_manual_quality_run"`
			ManualQualityRunID string `json:"_manual_quality_run_id"`
		}
		if err := json.Unmarshal(config, &internal); err != nil {
			return nil, err
		}
		p.ManualQualityRun = internal.ManualQualityRun
		p.ManualQualityRunID = internal.ManualQualityRunID
	}
	return p, nil
}

func scanPlans(rows *sql.Rows, withAccountName ...bool) ([]*service.ScheduledTestPlan, error) {
	var plans []*service.ScheduledTestPlan
	for rows.Next() {
		p, err := scanPlan(rows, withAccountName...)
		if err != nil {
			return nil, err
		}
		plans = append(plans, p)
	}
	return plans, rows.Err()
}

func marshalPelicanConfig(config *service.PelicanTestConfig) any {
	if config == nil {
		return nil
	}
	data, _ := json.Marshal(config)
	return string(data)
}

func marshalQualityJudgment(judgment *service.QualityJudgment) any {
	if judgment == nil {
		return nil
	}
	data, _ := json.Marshal(judgment)
	return string(data)
}
