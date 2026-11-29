//go:build integration

package repository

import (
	"context"
	"database/sql"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestChannelOperationsMigrationIsAdditive(t *testing.T) {
	ctx := context.Background()
	var upstreams, members sql.NullString
	require.NoError(t, integrationDB.QueryRowContext(ctx, `SELECT to_regclass('channel_operation_upstreams'), to_regclass('channel_operation_members')`).Scan(&upstreams, &members))
	require.True(t, upstreams.Valid)
	require.True(t, members.Valid)
	var revisionColumn bool
	require.NoError(t, integrationDB.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='channels' AND column_name='operations_revision')`).Scan(&revisionColumn))
	require.True(t, revisionColumn)
	var routingColumnsUntouched bool
	require.NoError(t, integrationDB.QueryRowContext(ctx, `SELECT to_regclass('account_groups') IS NOT NULL AND to_regclass('channel_groups') IS NOT NULL`).Scan(&routingColumnsUntouched))
	require.True(t, routingColumnsUntouched)
	tx, err := integrationDB.BeginTx(ctx, nil)
	require.NoError(t, err)
	defer tx.Rollback()
	metrics, err := readChannelOperationsMetrics(ctx, tx, -1)
	require.NoError(t, err)
	require.Zero(t, metrics.Requests)
	require.Nil(t, metrics.P50)
	models, err := readChannelModelMetrics(ctx, tx, -1)
	require.NoError(t, err)
	require.Empty(t, models)
}
