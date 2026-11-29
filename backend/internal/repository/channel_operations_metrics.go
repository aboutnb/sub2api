package repository

import (
	"context"
	"database/sql"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

func readChannelModelMetrics(ctx context.Context, tx *sql.Tx, channelID int64) ([]service.ChannelModelMetrics, error) {
	rows, err := tx.QueryContext(ctx, `SELECT public,recorded,upstream,requests,samples,ttft[1],ttft[2],ttft[3] FROM (
		SELECT COALESCE(requested_model,'') AS public, model AS recorded, COALESCE(upstream_model,'') AS upstream,
		count(*) AS requests,count(*) FILTER (WHERE stream AND first_token_ms>0) AS samples,
		percentile_cont(ARRAY[0.5,0.9,0.95]) WITHIN GROUP (ORDER BY first_token_ms) FILTER (WHERE stream AND first_token_ms>0) AS ttft
		FROM usage_logs WHERE channel_id=$1 AND created_at>=NOW()-interval '24 hours' AND created_at<NOW()
		GROUP BY 1,2,3 ORDER BY requests DESC,1,2,3 LIMIT 100
	) m ORDER BY requests DESC,public,recorded,upstream`, channelID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	models := make([]service.ChannelModelMetrics, 0)
	for rows.Next() {
		var m service.ChannelModelMetrics
		if err := rows.Scan(&m.Public, &m.Recorded, &m.Upstream, &m.Requests, &m.Samples, &m.P50, &m.P90, &m.P95); err != nil {
			return nil, err
		}
		models = append(models, m)
	}
	return models, rows.Err()
}

func readChannelOperationsMetrics(ctx context.Context, tx *sql.Tx, channelID int64) (service.ChannelOperationsMetrics, error) {
	var metrics service.ChannelOperationsMetrics
	err := tx.QueryRowContext(ctx, `WITH cohort AS (
		SELECT ag.account_id FROM account_groups ag JOIN channel_groups cg USING(group_id) WHERE cg.channel_id=$1
		UNION SELECT account_id FROM channel_operation_members WHERE channel_id=$1
	), usage AS (
		SELECT count(*) AS requests,count(first_token_ms) FILTER (WHERE stream AND first_token_ms>0) AS samples,
		percentile_cont(ARRAY[0.5,0.9,0.95]) WITHIN GROUP (ORDER BY first_token_ms) FILTER (WHERE stream AND first_token_ms>0) AS ttft
		FROM usage_logs WHERE channel_id=$1 AND created_at>=NOW()-INTERVAL '24 hours' AND created_at<NOW()
	), probes AS (
		SELECT count(*) AS samples,count(*) FILTER (WHERE r.status='success') AS passed
		FROM scheduled_test_results r JOIN scheduled_test_plans p ON p.id=r.plan_id JOIN cohort c ON c.account_id=p.account_id
		WHERE r.created_at>=NOW()-INTERVAL '24 hours' AND r.created_at<NOW()
	), errors AS (
		SELECT count(*) AS records FROM ops_error_logs e JOIN cohort c ON c.account_id=e.account_id
		WHERE e.created_at>=NOW()-INTERVAL '24 hours' AND e.created_at<NOW() AND NOT COALESCE(e.is_count_tokens,false)
	)
	SELECT usage.requests,usage.samples,ttft[1],ttft[2],ttft[3],probes.samples,probes.passed,errors.records
	FROM usage,probes,errors`, channelID).Scan(&metrics.Requests, &metrics.StreamSamples, &metrics.P50, &metrics.P90, &metrics.P95, &metrics.Probes, &metrics.Passed, &metrics.ErrorRecords)
	return metrics, err
}
