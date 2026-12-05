//go:build integration

package repository

import (
	"context"
	"database/sql"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/Wei-Shaw/sub2api/migrations"
	"github.com/stretchr/testify/require"
)

func assertRetiredOperationsSchema(t *testing.T, q interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}) {
	t.Helper()
	for _, table := range []string{"channel_operation_members", "channel_operation_upstreams", "provider_spend_snapshots", "provider_profit_links", "provider_profit_channel_history", "provider_profit_manual_history", "provider_profit_account_source_history", "provider_profit_charges", "provider_profit_sync_runs"} {
		var absent bool
		require.NoError(t, q.QueryRowContext(context.Background(), `SELECT to_regclass($1) IS NULL`, table).Scan(&absent))
		require.True(t, absent, table)
	}
	var absent bool
	require.NoError(t, q.QueryRowContext(context.Background(), `SELECT NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema=current_schema() AND table_name='channels' AND column_name='operations_revision')`).Scan(&absent))
	require.True(t, absent)
	for _, table := range []string{"accounts", "account_groups", "channels", "channel_groups", "channel_model_pricing", "mature_providers", "supplier_daily_spend", "upstream_channels", "upstream_channel_bindings", "account_performance_monitors"} {
		var present bool
		require.NoError(t, q.QueryRowContext(context.Background(), `SELECT to_regclass($1) IS NOT NULL`, table).Scan(&present))
		require.True(t, present, table)
	}
	require.NoError(t, q.QueryRowContext(context.Background(), `SELECT NOT EXISTS (SELECT 1 FROM pg_proc WHERE pronamespace=current_schema()::regnamespace AND proname LIKE 'provider_profit_%')`).Scan(&absent))
	require.True(t, absent, "retired report functions must not remain")
}

func TestRetiredOperationsFreshSchema(t *testing.T) {
	assertRetiredOperationsSchema(t, integrationDB)
}

func TestRetiredOperationsMissingObjectsAndRestart(t *testing.T) {
	ctx := context.Background()
	tx, err := integrationDB.BeginTx(ctx, nil)
	require.NoError(t, err)
	defer tx.Rollback()
	assertRetiredOperationsSchema(t, tx)
	_, err = tx.ExecContext(ctx, `DELETE FROM settings WHERE key='priority_scheduling_v1'`)
	require.NoError(t, err)
	for _, name := range []string{"428_retire_operations_modules.sql", "430_retire_provider_profit_runtime.sql"} {
		body, err := migrations.FS.ReadFile(name)
		require.NoError(t, err)
		_, err = tx.ExecContext(ctx, string(body))
		require.NoError(t, err, "cleanup must succeed when retired objects and settings are absent")
	}
	assertRetiredOperationsSchema(t, tx)
	require.NoError(t, tx.Rollback())
	// Run the startup entrypoint again to verify the recorded migration checksums.
	require.NoError(t, ApplyMigrations(ctx, integrationDB))
	assertRetiredOperationsSchema(t, integrationDB)
}

func TestRetiredOperationsUpgradePreservesSharedData(t *testing.T) {
	ctx := context.Background()
	account := mustCreateAccount(t, integrationEntClient, &service.Account{Name: "retired-schema-account", Platform: service.PlatformOpenAI})
	t.Cleanup(func() { _, _ = integrationDB.Exec(`DELETE FROM accounts WHERE id=$1`, account.ID) })
	tx, err := integrationDB.BeginTx(ctx, nil)
	require.NoError(t, err)
	defer tx.Rollback()
	// Reconstruct the old module schema inside a rollback-only transaction.
	for _, name := range []string{"267_channel_operations.sql", "383_provider_profit_channels.sql", "384_provider_profit_charges.sql", "386_provider_profit_sync_runs.sql", "387_provider_spend_snapshots.sql"} {
		body, err := migrations.FS.ReadFile(name)
		require.NoError(t, err)
		_, err = tx.ExecContext(ctx, string(body))
		require.NoError(t, err)
	}
	var channelID, providerID, upstreamID int64
	require.NoError(t, tx.QueryRowContext(ctx, `INSERT INTO channels(name,operations_revision) VALUES ('retired-schema-channel',7) RETURNING id`).Scan(&channelID))
	require.NoError(t, tx.QueryRowContext(ctx, `INSERT INTO mature_providers(name,site_type,base_url) VALUES ('retired-schema-provider','newapi','https://supplier.example.org') RETURNING id`).Scan(&providerID))
	var sharedChannelID int64
	require.NoError(t, tx.QueryRowContext(ctx, `SELECT channel_id FROM provider_profit_links WHERE provider_id=$1`, providerID).Scan(&sharedChannelID))
	_, err = tx.ExecContext(ctx, `INSERT INTO upstream_channel_bindings(account_id,channel_id,revision) VALUES ($1,$2,1)`, account.ID, sharedChannelID)
	require.NoError(t, err)
	_, err = tx.ExecContext(ctx, `INSERT INTO provider_profit_sync_runs(provider_id,window_from,window_until,matched,unmatched) VALUES ($1,now()-interval '1 day',now(),1,0)`, providerID)
	require.NoError(t, err)
	_, err = tx.ExecContext(ctx, `INSERT INTO provider_profit_charges(usage_log_id,provider_id,account_id,channel_id,identity_from,origin_hash,upstream_usage_id,upstream_user_id,key_id,upstream_request_id_hash,local_created_at,upstream_created_at,amount)
		VALUES (1,$1,$2,$3,now(),repeat('a',64),1,1,1,repeat('b',64),now(),now(),1)`, providerID, account.ID, sharedChannelID)
	require.NoError(t, err)
	require.NoError(t, tx.QueryRowContext(ctx, `INSERT INTO channel_operation_upstreams(channel_id,name) VALUES ($1,'old') RETURNING id`, channelID).Scan(&upstreamID))
	_, err = tx.ExecContext(ctx, `INSERT INTO channel_operation_members(channel_id,account_id,upstream_id) VALUES ($1,$2,$3)`, channelID, account.ID, upstreamID)
	require.NoError(t, err)
	_, err = tx.ExecContext(ctx, `INSERT INTO provider_spend_snapshots(provider_id,window_from,window_until,amount) VALUES ($1,now()-interval '1 day',now(),12.5)`, providerID)
	require.NoError(t, err)
	_, err = tx.ExecContext(ctx, `INSERT INTO settings(key,value) VALUES ('priority_scheduling_v1','{"enabled":true}'),('retired_schema_keep','preserved') ON CONFLICT(key) DO UPDATE SET value=EXCLUDED.value`)
	require.NoError(t, err)
	for i := 0; i < 2; i++ {
		for _, name := range []string{"428_retire_operations_modules.sql", "430_retire_provider_profit_runtime.sql"} {
			body, err := migrations.FS.ReadFile(name)
			require.NoError(t, err)
			_, err = tx.ExecContext(ctx, string(body))
			require.NoError(t, err)
		}
		assertRetiredOperationsSchema(t, tx)
	}
	var preserved bool
	require.NoError(t, tx.QueryRowContext(ctx, `SELECT
		EXISTS(SELECT 1 FROM channels WHERE id=$1 AND name='retired-schema-channel') AND
		EXISTS(SELECT 1 FROM mature_providers WHERE id=$2 AND name='retired-schema-provider') AND
		EXISTS(SELECT 1 FROM accounts WHERE id=$3) AND
		EXISTS(SELECT 1 FROM upstream_channel_bindings WHERE account_id=$3 AND channel_id=$4) AND
		EXISTS(SELECT 1 FROM upstream_channels WHERE id=$4) AND
		EXISTS(SELECT 1 FROM settings WHERE key='retired_schema_keep' AND value='preserved') AND
		NOT EXISTS(SELECT 1 FROM settings WHERE key='priority_scheduling_v1')`, channelID, providerID, account.ID, sharedChannelID).Scan(&preserved))
	require.True(t, preserved)
	// Normal writes must still work after removing triggers on shared tables.
	_, err = tx.ExecContext(ctx, `UPDATE mature_providers SET base_url='https://new-supplier.example.org' WHERE id=$1`, providerID)
	require.NoError(t, err)
	_, err = tx.ExecContext(ctx, `UPDATE accounts SET extra='{"provider_binding":{"provider_id":1,"key_id":"test"}}' WHERE id=$1`, account.ID)
	require.NoError(t, err)
	_, err = tx.ExecContext(ctx, `DELETE FROM upstream_channel_bindings WHERE account_id=$1`, account.ID)
	require.NoError(t, err)
}

func TestRetiredOperationsPreservesChannelBindingLifecycle(t *testing.T) {
	ctx := context.Background()
	repo := &channelRepository{db: integrationDB}
	account := mustCreateAccount(t, integrationEntClient, &service.Account{Name: "retired-binding-account", Platform: service.PlatformOpenAI})
	channel, err := repo.CreateUpstreamChannel(ctx, service.UpstreamChannelMutation{Code: "retired-binding-test", Name: "shared channel", Confirm: true})
	require.NoError(t, err)
	t.Cleanup(func() {
		_, _ = integrationDB.Exec(`DELETE FROM upstream_channel_bindings WHERE account_id=$1`, account.ID)
		_, _ = integrationDB.Exec(`DELETE FROM accounts WHERE id=$1`, account.ID)
		_, _ = integrationDB.Exec(`DELETE FROM upstream_channels WHERE id=$1`, channel.ID)
	})
	bindings, err := repo.ReadUpstreamChannelBindings(ctx, []int64{account.ID})
	require.NoError(t, err)
	bindings, err = repo.BindUpstreamChannelAccounts(ctx, service.UpstreamChannelBindingsMutation{ChannelID: channel.ID, Bindings: bindings, Confirm: true})
	require.NoError(t, err)
	require.Len(t, bindings, 1)
	require.Equal(t, channel.ID, bindings[0].ChannelID)
	members, err := repo.UpstreamChannelMembers(ctx, channel.ID, 1, 10)
	require.NoError(t, err)
	require.EqualValues(t, 1, members.Total)
	channel, err = repo.GetUpstreamChannel(ctx, channel.ID)
	require.NoError(t, err)
	deleteMutation := service.UpstreamChannelMutation{Revision: &channel.Revision, Confirm: true}
	require.ErrorIs(t, repo.DeleteUpstreamChannel(ctx, channel.ID, deleteMutation), service.ErrUpstreamChannelConflict)
	bindings, err = repo.BindUpstreamChannelAccounts(ctx, service.UpstreamChannelBindingsMutation{Bindings: bindings, Confirm: true})
	require.NoError(t, err)
	require.Zero(t, bindings[0].ChannelID)
	require.ErrorIs(t, repo.DeleteUpstreamChannel(ctx, channel.ID, deleteMutation), service.ErrUpstreamChannelConflict, "stale revision remains rejected")
	channel, err = repo.GetUpstreamChannel(ctx, channel.ID)
	require.NoError(t, err)
	deleteMutation.Revision = &channel.Revision
	require.NoError(t, repo.DeleteUpstreamChannel(ctx, channel.ID, deleteMutation))
	_, err = repo.GetUpstreamChannel(ctx, channel.ID)
	require.ErrorIs(t, err, service.ErrUpstreamChannelNotFound)
}
