package service

import (
	"context"
	"crypto/sha256"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

func TestGroupProbeDecisionAudit(t *testing.T) {
	cfg := DefaultGroupAntiDistillationConfig()
	cfg.LowTokenThreshold = 37
	require.Contains(t, pauseExplanation("low_token", cfg), "37")
	require.NotContains(t, pauseExplanation("low_token", cfg), "零缓存")
	require.Contains(t, pauseExplanation("zero_cache", cfg), "零缓存")
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = db.Close() }()
	s := ProvideGroupAntiDistillationService(nil, nil, nil, nil, nil, db)
	until := time.Now().Add(time.Minute)
	digest := sha256.Sum256([]byte("test-id"))
	mock.ExpectExec("INSERT INTO group_probe_decisions").WithArgs(int64(3), int64(2), int64(1), digest[:], "low_token", sqlmock.AnyArg(), until).WillReturnResult(sqlmock.NewResult(0, 1))
	s.recordPause(context.Background(), &APIKey{ID: 1, UserID: 2, Group: &Group{ID: 3}}, "test-id", "low_token", cfg, until)
	require.NoError(t, mock.ExpectationsWereMet())
}
