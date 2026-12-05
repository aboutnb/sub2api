package repository

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestScheduledTestResultBudgetRoundTrip(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = db.Close() }()
	repo := NewScheduledTestResultRepository(db)
	now := time.Now().UTC()
	input := &service.ScheduledTestResult{PlanID: 9, Status: "success", LatencyMs: 110, LatencyBudgetMs: 100, StartedAt: now, FinishedAt: now.Add(110 * time.Millisecond)}
	rows := func() *sqlmock.Rows {
		return sqlmock.NewRows([]string{"id", "plan_id", "status", "response_text", "error_message", "latency_ms", "started_at", "finished_at", "created_at", "pelican_config", "quality_action", "quality_judgment", "quality_round_id", "latency_budget_ms"}).
			AddRow(1, 9, "success", "", "", 110, input.StartedAt, input.FinishedAt, now, nil, "", nil, "", 100)
	}
	mock.ExpectQuery("INSERT INTO scheduled_test_results").WithArgs(input.PlanID, input.Status, "", "", input.LatencyMs, input.StartedAt, input.FinishedAt, nil, "", nil, "", 100).WillReturnRows(rows())
	created, err := repo.Create(context.Background(), input)
	require.NoError(t, err)
	require.Equal(t, 100, created.LatencyBudgetMs)
	mock.ExpectQuery("FROM scheduled_test_results").WithArgs(input.PlanID, 10, true).WillReturnRows(rows())
	history, err := repo.ListByPlanID(context.Background(), input.PlanID, 10)
	require.NoError(t, err)
	require.Len(t, history, 1)
	require.Equal(t, created, history[0])
	require.NoError(t, mock.ExpectationsWereMet())
}
