package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestMutateChannelOperationsUsesRevisionLockedTransaction(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()
	repo := &channelRepository{db: db}
	revision := int64(8)
	mutation := service.ChannelOperationsMutation{Action: "create_upstream", Revision: &revision, Name: "Vendor"}
	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT operations_revision FROM channels WHERE id=\$1 FOR UPDATE`).WithArgs(int64(4)).WillReturnRows(sqlmock.NewRows([]string{"operations_revision"}).AddRow(8))
	mock.ExpectExec(`INSERT INTO channel_operation_upstreams`).WithArgs(int64(4), "Vendor").WillReturnResult(sqlmock.NewResult(9, 1))
	mock.ExpectExec(`UPDATE channels SET operations_revision=\$2 WHERE id=\$1`).WithArgs(int64(4), int64(9)).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	got, err := repo.MutateChannelOperations(context.Background(), 4, mutation)
	require.NoError(t, err)
	require.EqualValues(t, 9, got)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestMutateChannelOperationsRejectsStaleRevisionWithoutWrite(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()
	repo := &channelRepository{db: db}
	revision := int64(8)
	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT operations_revision FROM channels WHERE id=\$1 FOR UPDATE`).WithArgs(int64(4)).WillReturnRows(sqlmock.NewRows([]string{"operations_revision"}).AddRow(9))
	mock.ExpectRollback()
	_, err = repo.MutateChannelOperations(context.Background(), 4, service.ChannelOperationsMutation{Action: "create_upstream", Revision: &revision, Name: "Vendor"})
	require.ErrorIs(t, err, service.ErrChannelOperationsConflict)
	require.NoError(t, mock.ExpectationsWereMet())
}
