package repository

import (
	"context"
	"database/sql"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"time"
)

func (r *scheduledTestPlanRepository) ClaimPelican(ctx context.Context, plan *service.ScheduledTestPlan, now, until, next time.Time) (bool, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback() }()
	var locked bool
	if err := tx.QueryRowContext(ctx, `SELECT pg_try_advisory_xact_lock(hashtextextended('pelican-account:' || $1::text, 0))`, plan.AccountID).Scan(&locked); err != nil {
		return false, err
	}
	if !locked {
		return false, nil
	}
	var manualQualityRun bool
	var manualQualityRunID string
	err = tx.QueryRowContext(ctx, `WITH candidate AS (
 SELECT id AS candidate_id, COALESCE(pelican_config->>'_manual_quality_run','false')='true' AS manual_quality_run,
 COALESCE(pelican_config->>'_manual_quality_run_id','') AS manual_quality_run_id
 FROM scheduled_test_plans WHERE id=$1 FOR UPDATE
 ) UPDATE scheduled_test_plans
 SET running_until = $3, next_run_at = $4, pelican_config = pelican_config - '_manual_quality_run' - '_manual_quality_run_id'
 FROM candidate
 WHERE id = $1 AND enabled = true
 AND id=candidate_id
 AND manual_quality_run=$9 AND manual_quality_run_id=$10
 -- A 5xx probe may substitute a different question/configuration. Only the
 -- scheduled claimant may consume an explicit manual request.
 AND (NOT $7 OR NOT manual_quality_run)
 AND (next_run_at <= $2 OR ($7 AND pelican_config->'quality'->>'trigger_on_upstream_5xx'='true'))
 AND (NOT $7 OR (pelican_config->'quality'->>'trigger_on_upstream_5xx'='true'
   AND EXISTS (SELECT 1 FROM accounts WHERE accounts.id=account_id AND type='oauth')
   AND ($8::timestamptz IS NULL OR last_run_at IS NULL OR last_run_at < $8 OR pelican_config->'quality'->>'action'='remove_models')))
 AND (running_until IS NULL OR running_until < $2) AND updated_at = $5 AND next_run_at = $6
 AND NOT EXISTS (SELECT 1 FROM account_quality_states rest WHERE rest.plan_id=scheduled_test_plans.id
 AND COALESCE((pelican_config->'quality'->>'retest_rest_minutes')::int,0)>0
 AND (rest.state->>'retest_after')::timestamptz>$2)
 AND EXISTS (SELECT 1 FROM accounts WHERE accounts.id = account_id AND deleted_at IS NULL)
 AND NOT EXISTS (SELECT 1 FROM scheduled_test_plans other WHERE other.account_id = scheduled_test_plans.account_id
 AND other.id <> scheduled_test_plans.id AND other.pelican_config IS NOT NULL AND other.running_until > $2)
 RETURNING manual_quality_run,manual_quality_run_id`, plan.ID, now, until, next, plan.UpdatedAt, plan.NextRunAt, plan.TriggerSource == "upstream_5xx", plan.TriggerObservedAt, plan.ManualQualityRun, plan.ManualQualityRunID).Scan(&manualQualityRun, &manualQualityRunID)
	claimed := err == nil
	if err != nil && err != sql.ErrNoRows {
		return false, err
	}
	var bpsRecoveryPending bool
	if claimed && plan.PelicanConfig != nil && plan.PelicanConfig.Quality != nil {
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS(
 SELECT 1 FROM account_quality_states WHERE plan_id=$1 AND state->>'action'=$2)`,
			plan.ID, service.QualityActionEnableBPS).Scan(&bpsRecoveryPending); err != nil {
			return false, err
		}
	}
	if claimed && plan.PelicanConfig != nil && plan.PelicanConfig.Quality != nil && plan.PelicanConfig.Quality.Action == service.QualityActionRemoveModel {
		if err := tx.QueryRowContext(ctx, `SELECT COALESCE((SELECT (state->>'quality_5xx_episode')::bigint FROM account_quality_states WHERE plan_id=$1),0)`, plan.ID).Scan(&plan.Quality5xxEpisode); err != nil {
			return false, err
		}
	}
	if claimed && plan.PelicanConfig != nil && plan.PelicanConfig.Quality != nil && plan.PelicanConfig.Quality.OAuth401MaxRounds > 0 {
		if err := claimQualityOAuth401Tx(ctx, tx, plan, until); err != nil {
			return false, err
		}
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	if claimed {
		// The bypass belongs to the marker actually consumed under this lease,
		// never to an earlier in-memory selection or an input configuration.
		plan.ManualQualityRun = manualQualityRun
		plan.ManualQualityRunID = manualQualityRunID
	}
	if claimed && plan.PelicanConfig != nil {
		config := *plan.PelicanConfig
		config.BPSRecoveryPending = bpsRecoveryPending
		plan.PelicanConfig = &config
	}
	return claimed, nil
}

func (r *scheduledTestPlanRepository) FinishPelican(ctx context.Context, id int64, until, finished time.Time) error {
	_, err := r.db.ExecContext(ctx, `UPDATE scheduled_test_plans SET running_until = NULL, last_run_at = $3,
 next_run_at=CASE WHEN pelican_config->'quality'->>'action'='openai_two_fa_admission'
 THEN $3::timestamptz+make_interval(secs => (pelican_config->'quality'->'admission'->>'wait_seconds')::int) ELSE next_run_at END
 WHERE id = $1 AND running_until = $2`, id, until, finished)
	return err
}

func (r *scheduledTestPlanRepository) FinishTriggeredQuality(ctx context.Context, plan *service.ScheduledTestPlan, until, finished, next time.Time) error {
	_, err := r.db.ExecContext(ctx, `UPDATE scheduled_test_plans SET running_until=NULL,last_run_at=$3,
 next_run_at=CASE WHEN updated_at=$4 AND next_run_at=$5 AND next_run_at<=$3 THEN $6 ELSE next_run_at END
 WHERE id=$1 AND running_until=$2`, plan.ID, until, finished, plan.UpdatedAt, plan.NextRunAt, next)
	return err
}
