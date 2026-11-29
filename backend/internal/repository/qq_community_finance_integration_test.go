//go:build integration

package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestQQCommunityFinanceMigrationConstraints(t *testing.T) {
	ctx := context.Background()
	client := testEntClient(t)
	user, err := client.User.Create().
		SetEmail("qq-community-migration@example.test").
		SetPasswordHash("test").
		SetRole(service.RoleUser).
		SetStatus(service.StatusActive).
		Save(ctx)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, _ = integrationDB.ExecContext(ctx, `DELETE FROM qq_community_transfer_history WHERE from_user_id=$1 OR to_user_id=$1`, user.ID)
		_, _ = integrationDB.ExecContext(ctx, `DELETE FROM qq_community_transfer_requests WHERE from_user_id=$1 OR to_user_id=$1`, user.ID)
		_, _ = integrationDB.ExecContext(ctx, `DELETE FROM qq_community_rewards WHERE user_id=$1`, user.ID)
		_, _ = integrationDB.ExecContext(ctx, `DELETE FROM qq_community_bindings WHERE user_id=$1`, user.ID)
		_, _ = integrationDB.ExecContext(ctx, `DELETE FROM qq_community_bind_codes WHERE user_id=$1`, user.ID)
		_, _ = integrationDB.ExecContext(ctx, `DELETE FROM users WHERE id=$1`, user.ID)
	})

	_, err = integrationDB.ExecContext(ctx, `
		INSERT INTO qq_community_bindings (app_id, member_id, user_id, group_id)
		VALUES ('app-test', 'member-test', $1, 'group-test')`, user.ID)
	require.NoError(t, err)
	_, err = integrationDB.ExecContext(ctx, `
		INSERT INTO qq_community_rewards (app_id, activity_key, kind, group_id, member_id, user_id, amount)
		VALUES ('app-test', 'event-1', 'activity', 'group-test', 'member-test', $1, 2.5)`, user.ID)
	require.NoError(t, err)

	_, err = integrationDB.ExecContext(ctx, `
		INSERT INTO qq_community_rewards (app_id, activity_key, kind, group_id, member_id, user_id, amount)
		VALUES ('app-test', 'event-1', 'activity', 'group-test', 'member-test', $1, 2.5)`, user.ID)
	require.Error(t, err, "activity key must prevent duplicate reward grants")
	_, err = integrationDB.ExecContext(ctx, `
		INSERT INTO qq_community_transfer_history
		(app_id, from_member_id, from_user_id, to_user_id, from_email, to_email, amount, fee, net_amount)
		VALUES ('app-test', 'member-test', $1, $1, 'from@example.test', 'to@example.test', 10, 1, 9)`, user.ID)
	require.NoError(t, err)
	_, err = integrationDB.ExecContext(ctx, `
		INSERT INTO qq_community_transfer_history
		(app_id, from_member_id, from_user_id, to_user_id, from_email, to_email, amount, fee, net_amount)
		VALUES ('app-test', 'member-test', $1, $1, 'from@example.test', 'to@example.test', 10, 1, 8)`, user.ID)
	require.Error(t, err, "amount must equal fee plus recipient amount")
}

func TestQQCommunityIngressMigrationAndEventReplayConstraint(t *testing.T) {
	ctx := context.Background()
	var apps, receipts, members sql.NullString
	require.NoError(t, integrationDB.QueryRowContext(ctx, `
		SELECT to_regclass('qq_community_apps'), to_regclass('qq_community_event_receipts'), to_regclass('qq_community_members')`).
		Scan(&apps, &receipts, &members))
	require.True(t, apps.Valid)
	require.True(t, receipts.Valid)
	require.True(t, members.Valid)
	appID := fmt.Sprintf("qq-ingress-%d", time.Now().UnixNano())
	_, err := integrationDB.ExecContext(ctx, `INSERT INTO qq_community_apps(app_id, encrypted_app_secret, enabled, allowed_group_ids) VALUES($1,'ciphertext',TRUE,ARRAY['group-test'])`, appID)
	require.NoError(t, err)
	t.Cleanup(func() { _, _ = integrationDB.ExecContext(ctx, `DELETE FROM qq_community_apps WHERE app_id=$1`, appID) })
	args := []any{appID, "event-once", "GROUP_MEMBER_ADD", "group-test", "member-test", strings.Repeat("a", 64)}
	result, err := integrationDB.ExecContext(ctx, `INSERT INTO qq_community_event_receipts(app_id,event_id,event_type,group_id,member_id,payload_sha256) VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT(app_id,event_id) DO NOTHING`, args...)
	require.NoError(t, err)
	count, err := result.RowsAffected()
	require.NoError(t, err)
	require.EqualValues(t, 1, count)
	result, err = integrationDB.ExecContext(ctx, `INSERT INTO qq_community_event_receipts(app_id,event_id,event_type,group_id,member_id,payload_sha256) VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT(app_id,event_id) DO NOTHING`, args...)
	require.NoError(t, err)
	count, err = result.RowsAffected()
	require.NoError(t, err)
	require.Zero(t, count, "an app may process a QQ event ID only once")
}
