package repository

import (
	"context"
	"database/sql"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

func (r *channelRepository) SupplierCosts(ctx context.Context, channel int64, day string) ([]service.SupplierCostRow, error) {
	return readSupplierCosts(ctx, r.db, channel, day)
}

func readSupplierCosts(ctx context.Context, db interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}, channel int64, day string) ([]service.SupplierCostRow, error) {
	rows, err := db.QueryContext(ctx, `WITH daily AS (
		SELECT created_at,channel_id,(supplier_cost_snapshot->>'id')::bigint AS supplier,
			supplier_cost_snapshot->>'name' AS supplier_name,actual_cost,
			(supplier_cost_snapshot->>'estimate')::numeric AS estimate
		FROM usage_logs WHERE created_at>=($2::date::timestamp AT TIME ZONE 'Asia/Shanghai')
			AND created_at<((($2::date+1)::timestamp) AT TIME ZONE 'Asia/Shanghai')
	), channel_totals AS (
		SELECT supplier,max(supplier_name) AS name,sum(actual_cost) AS billed,
			CASE WHEN count(estimate)=count(*) THEN sum(estimate) END AS estimate
		FROM daily WHERE channel_id=$1 GROUP BY supplier
	)
	SELECT COALESCE(c.name,''),c.billed::text,c.estimate::text,s.currency,s.spend::text,s.observed_at,
		CASE WHEN upper(s.currency)='USD' THEN (SELECT CASE WHEN count(*)>0 AND count(d.estimate)=count(*)
			THEN (s.spend-sum(d.estimate))::text END FROM daily d
			WHERE d.supplier=c.supplier AND d.created_at<=s.observed_at) END
	FROM channel_totals c LEFT JOIN supplier_daily_spend s ON s.provider_id=c.supplier AND s.spend_day=$2::date
	ORDER BY c.name,s.currency`, channel, day)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []service.SupplierCostRow{}
	for rows.Next() {
		var row service.SupplierCostRow
		if err := rows.Scan(&row.Supplier, &row.Billed, &row.Estimate, &row.Currency, &row.SupplierSpend, &row.ObservedAt, &row.SupplierVariance); err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}
