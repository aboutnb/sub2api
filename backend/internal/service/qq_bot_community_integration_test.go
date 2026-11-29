//go:build integration

package service

import (
	"context"
	"database/sql"
	"net/url"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/qqbot"
	"github.com/Wei-Shaw/sub2api/migrations"
	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

func qqCommunityUpgradeDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("QQBOT_TEST_DSN")
	if dsn == "" {
		t.Skip("QQBOT_TEST_DSN is required")
	}
	admin, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	schema := "qq_upgrade_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	_, err = admin.Exec("CREATE SCHEMA " + schema)
	require.NoError(t, err)
	t.Cleanup(func() { _, _ = admin.Exec("DROP SCHEMA " + schema + " CASCADE"); _ = admin.Close() })
	u, err := url.Parse(dsn)
	require.NoError(t, err)
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	db, err := sql.Open("postgres", u.String())
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	_, err = db.Exec(`CREATE TABLE settings(key TEXT PRIMARY KEY,value TEXT NOT NULL,updated_at TIMESTAMPTZ DEFAULT NOW());
	CREATE TABLE users(id BIGINT PRIMARY KEY,balance NUMERIC(20,8) NOT NULL DEFAULT 0);
	CREATE TABLE payment_orders(id BIGINT PRIMARY KEY);
	CREATE TABLE redeem_codes(id BIGINT PRIMARY KEY);
	INSERT INTO users VALUES(1,42),(2,10);`)
	require.NoError(t, err)
	entries, err := migrations.FS.ReadDir(".")
	require.NoError(t, err)
	names := []string{"261_recharge_coupon_core.sql", "263_qq_community_finance.sql", "264_qq_community_event_ingress.sql"}
	for _, entry := range entries {
		if entry.Name() >= "392_" && entry.Name() < "422_" && strings.HasSuffix(entry.Name(), ".sql") {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	for _, name := range names {
		body, err := migrations.FS.ReadFile(name)
		require.NoError(t, err)
		_, err = db.Exec(string(body))
		require.NoError(t, err, name)
	}
	_, err = db.Exec(`INSERT INTO qq_community_apps VALUES('app','cipher:test-secret',true,ARRAY['group'],NOW());
	INSERT INTO qq_community_bindings(app_id,member_id,user_id,group_id,nickname) VALUES('app','member',1,'group','Member');
	INSERT INTO qq_community_members(app_id,group_id,member_id) VALUES('app','group','member');
	INSERT INTO qq_community_rewards(app_id,activity_key,kind,group_id,member_id,user_id,amount)
	VALUES('app','checkin-once','checkin','group','member',1,2),('app','activity-once','activity','group','member',1,1);
	INSERT INTO qq_community_transfer_history(app_id,from_member_id,from_user_id,to_user_id,from_email,to_email,amount,fee,net_amount)
	VALUES('app','member',1,2,'from@example.test','to@example.test',10,1,9);`)
	require.NoError(t, err)
	return db
}

func TestQQBotCommunityUpgradePreservesBalancesAndIsOneTime(t *testing.T) {
	db := qqCommunityUpgradeDB(t)
	ctx := context.Background()
	draft, err := migrations.FS.ReadFile("421_qq_bot_community_upgrade.sql")
	require.NoError(t, err)
	_, err = db.Exec(string(draft))
	require.NoError(t, err)
	var enabled bool
	require.NoError(t, db.QueryRow(`SELECT (value::jsonb->>'enabled')::boolean FROM settings WHERE key='qq_bot_config'`).Scan(&enabled))
	require.False(t, enabled, "existing application must not be silently switched")
	tx, err := db.BeginTx(ctx, nil)
	require.NoError(t, err)
	require.NoError(t, activateQQBotCommunity(ctx, tx, qqbot.Config{AppID: "app", Enabled: true}))
	require.NoError(t, tx.Commit())
	var balance string
	require.NoError(t, db.QueryRow("SELECT balance::text FROM users WHERE id=1").Scan(&balance))
	require.Equal(t, "42.00000000", balance)
	require.NoError(t, db.QueryRow("SELECT enabled FROM qq_community_apps WHERE app_id='app'").Scan(&enabled))
	require.False(t, enabled)
	for table, want := range map[string]int{"qq_bot_bindings": 1, "qq_bot_groups": 1, "qq_bot_members": 1, "qq_bot_rewards": 2, "qq_bot_transfer_history": 1, "qq_bot_community_upgrades": 1} {
		var n int
		require.NoError(t, db.QueryRow("SELECT count(*) FROM "+table).Scan(&n))
		require.Equal(t, want, n, table)
	}
	// Removing a binding after upgrade must not resurrect it on configuration save.
	_, err = db.Exec("DELETE FROM qq_bot_bindings")
	require.NoError(t, err)
	tx, err = db.BeginTx(ctx, nil)
	require.NoError(t, err)
	require.NoError(t, activateQQBotCommunity(ctx, tx, qqbot.Config{AppID: "app", Enabled: true}))
	require.NoError(t, tx.Commit())
	var n int
	require.NoError(t, db.QueryRow("SELECT count(*) FROM qq_bot_bindings").Scan(&n))
	require.Zero(t, n)
	require.NoError(t, db.QueryRow("SELECT count(*) FROM qq_bot_rewards").Scan(&n))
	require.Equal(t, 2, n)
	_, err = db.Exec("UPDATE qq_community_apps SET enabled=TRUE WHERE app_id='app'")
	require.ErrorContains(t, err, "managed by QQBot")
}

func TestQQBotCommunityUpgradeConflictRollsBack(t *testing.T) {
	db := qqCommunityUpgradeDB(t)
	ctx := context.Background()
	_, err := db.Exec(`INSERT INTO qq_bot_bindings(app_id,member_id,user_id,group_id) VALUES('app','member',2,'group')`)
	require.NoError(t, err)
	tx, err := db.BeginTx(ctx, nil)
	require.NoError(t, err)
	require.ErrorContains(t, activateQQBotCommunity(ctx, tx, qqbot.Config{AppID: "app", Enabled: true}), "绑定存在冲突")
	require.NoError(t, tx.Rollback())
	var enabled bool
	require.NoError(t, db.QueryRow("SELECT enabled FROM qq_community_apps WHERE app_id='app'").Scan(&enabled))
	require.True(t, enabled)
	var n int
	require.NoError(t, db.QueryRow("SELECT count(*) FROM qq_bot_rewards").Scan(&n))
	require.Zero(t, n)
}
