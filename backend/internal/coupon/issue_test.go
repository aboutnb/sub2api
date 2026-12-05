package coupon

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

func TestIssueUsesStableSourceKeyForRetry(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = db.Close() }()
	now := time.Date(2026, 11, 21, 12, 0, 0, 0, time.UTC)
	templateRows := func() *sqlmock.Rows {
		return sqlmock.NewRows([]string{"id", "name", "kind", "currency", "min_amount", "value", "max_discount", "valid_days", "stackable", "enabled", "max_issues", "per_user_limit", "issued_count"}).AddRow(3, "Test coupon", "fixed", "USD", 20, 5, 0, 30, false, true, 1, 0, 0)
	}
	for retry := 0; retry < 2; retry++ {
		mock.ExpectExec(`SELECT id FROM users WHERE id=\$1 FOR UPDATE`).WithArgs(int64(7)).WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectQuery(`SELECT id,name,kind,currency,min_amount,value,max_discount,valid_days,stackable,enabled,max_issues,per_user_limit,issued_count FROM recharge_coupon_templates WHERE id=\$1 FOR UPDATE`).WithArgs(int64(3)).WillReturnRows(templateRows())
		lookup := mock.ExpectQuery(`SELECT id,user_id,template_id FROM user_recharge_coupons WHERE source_key=\$1`).WithArgs("admin:retry:7:0")
		if retry == 0 {
			lookup.WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "template_id"}))
			mock.ExpectQuery(`INSERT INTO user_recharge_coupons`).WithArgs(int64(3), int64(7), sqlmock.AnyArg(), "admin", "admin:retry:7:0", now.AddDate(0, 0, 30), now).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(91))
			mock.ExpectExec(`UPDATE recharge_coupon_templates SET issued_count=issued_count\+1`).WithArgs(int64(3)).WillReturnResult(sqlmock.NewResult(0, 1))
		} else {
			lookup.WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "template_id"}).AddRow(91, 7, 3))
		}
		ids, issueErr := Issue(context.Background(), db, 3, 7, 1, "admin", "admin:retry:7", now)
		require.NoError(t, issueErr)
		require.Equal(t, []int64{91}, ids)
	}
	require.NoError(t, mock.ExpectationsWereMet())
}
