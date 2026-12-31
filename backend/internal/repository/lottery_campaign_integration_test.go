//go:build integration

package repository

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"fmt"
	"io/fs"
	"net/url"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/service"
	dbmigrations "github.com/Wei-Shaw/sub2api/migrations"
	"github.com/stretchr/testify/require"
)

func TestRechargeMigrationUpgradeAndRestart(t *testing.T) {
	ctx := context.Background()
	// Use a separate database: some historical migrations qualify public tables.
	dsn, err := url.Parse(integrationDSN)
	require.NoError(t, err)
	name := fmt.Sprintf("recharge_upgrade_%d", time.Now().UnixNano())
	_, err = integrationDB.ExecContext(ctx, "CREATE DATABASE "+name)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, e := integrationDB.ExecContext(ctx, "DROP DATABASE "+name)
		require.NoError(t, e)
	})
	dsn.Path = "/" + name
	db, err := sql.Open("postgres", dsn.String())
	require.NoError(t, err)
	defer db.Close()

	files, err := fs.Glob(dbmigrations.FS, "*.sql")
	require.NoError(t, err)
	subset := fstest.MapFS{}
	for _, limit := range []string{"433", "437", "440", "441", "442", "443", "444", "445", "446", "447"} {
		for _, file := range files {
			if file[:3] > limit || subset[file] != nil {
				continue
			}
			body, e := dbmigrations.FS.ReadFile(file)
			require.NoError(t, e)
			subset[file] = &fstest.MapFile{Data: body}
		}
		require.NoError(t, applyMigrationsFS(ctx, db, subset), limit)
		if limit == "433" {
			_, err = db.ExecContext(ctx, "INSERT INTO lottery_pools(name,mode,threshold_units) VALUES('legacy','single',5000000000)")
			require.NoError(t, err)
		}
		if limit == "443" {
			var legacy bool
			require.NoError(t, db.QueryRowContext(ctx, "SELECT first_block IS NULL AND replay_from IS NULL AND next_block=456 FROM crypto_deposit_addresses WHERE user_id=7 AND chain='solana'").Scan(&legacy))
			require.True(t, legacy)
		}
		if limit == "442" {
			_, err = db.ExecContext(ctx, "INSERT INTO crypto_scan_cursors(chain,next_block) VALUES('bsc',321)")
			require.NoError(t, err)
		}
		if limit == "440" {
			_, err = db.ExecContext(ctx, `INSERT INTO crypto_deposit_addresses(user_id,chain,address,next_block,derivation_index)
 VALUES (7,'bsc','0xAbCd000000000000000000000000000000000000',321,9),
 (7,'solana','Es9vMFrzaCERmJfrF4H2FYD4KCoNkY11McCe8BenwNYB',456,3);
 INSERT INTO crypto_deposits(chain,tx_hash,log_index,block_number,block_hash,user_id,to_address,asset_symbol,asset_decimals,raw_amount,token_amount,rate,status)
 VALUES ('bsc','fixture',1,320,'block',7,'0xabcd000000000000000000000000000000000000','USDT',18,1000000000000000000,1,7,'credited')`)
			require.NoError(t, err)
		}
	}
	require.NoError(t, ApplyMigrations(ctx, db))
	require.NoError(t, ApplyMigrations(ctx, db))
	var count int
	require.NoError(t, db.QueryRowContext(ctx, "SELECT count(*) FROM crypto_deposit_addresses WHERE user_id=7 AND first_block IS NULL AND ((chain='bsc' AND replay_from=321) OR (chain='solana' AND replay_from=456))").Scan(&count))
	require.Equal(t, 2, count)
	require.NoError(t, db.QueryRowContext(ctx, "SELECT count(*) FROM crypto_scan_cursors WHERE chain='bsc' AND next_block=321 AND replay_state IS NULL").Scan(&count))
	require.Equal(t, 1, count)
	require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM crypto_deposit_addresses a
 JOIN crypto_deposits d ON d.user_id=a.user_id AND d.chain=a.chain AND d.to_address=a.address
 WHERE a.retired_at IS NULL AND a.first_block IS NULL AND a.next_block=321 AND a.derivation_index=9 AND d.tx_hash='fixture' AND d.status='credited'`).Scan(&count))
	require.Equal(t, 1, count)
	require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM crypto_deposit_addresses WHERE chain='solana'
 AND address='Es9vMFrzaCERmJfrF4H2FYD4KCoNkY11McCe8BenwNYB' AND next_block=456 AND derivation_index=3 AND retired_at IS NULL`).Scan(&count))
	require.Equal(t, 1, count)
	require.NoError(t, db.QueryRowContext(ctx, "SELECT count(*) FROM lottery_pools WHERE name='legacy' AND NOT grant_enabled").Scan(&count))
	require.Equal(t, 1, count)
	for _, file := range []string{
		"434_bsc_usdt_deposits.sql", "435_crypto_deposits.sql", "436_crypto_hd_derivation.sql",
		"437_crypto_sweep_jobs.sql", "438_crypto_solana_sweeps.sql", "439_recharge_campaigns.sql",
		"440_payment_order_gateway_precision.sql",
		"441_crypto_evm_address_generations.sql",
		"442_crypto_address_scan_origin.sql",
		"443_crypto_recent_replay.sql",
		"444_crypto_recovery.sql",
		"445_crypto_wallet_controls.sql",
		"446_crypto_shared_orders.sql",
		"447_lottery_unlimited_prizes.sql",
	} {
		var got string
		require.NoError(t, db.QueryRowContext(ctx, "SELECT checksum FROM schema_migrations WHERE filename=$1", file).Scan(&got))
		require.Equal(t, fmt.Sprintf("%x", sha256.Sum256([]byte(strings.TrimSpace(string(subset[file].Data))))), got, file)
	}
}

func TestLotteryCampaignLegacyMigration(t *testing.T) {
	tx := testTx(t)
	_, err := tx.Exec(`CREATE SCHEMA lottery_upgrade;
	SET LOCAL search_path=lottery_upgrade;
	CREATE TABLE users(id bigint primary key);
	CREATE TABLE payment_orders(id bigint primary key, amount numeric(20,2), pay_amount numeric(20,2));
	INSERT INTO payment_orders VALUES(100,108,100.01),(101,1,999999999999999999.99);
	INSERT INTO users VALUES(1)`)
	require.NoError(t, err)
	apply := func(file string) {
		src, e := dbmigrations.FS.ReadFile(file)
		require.NoError(t, e)
		_, e = tx.Exec(string(src))
		require.NoError(t, e)
	}
	apply("262_recharge_lottery_core.sql")
	_, err = tx.Exec(`INSERT INTO lottery_pools(name,mode,threshold_units) VALUES('legacy','cumulative',5000000000),('other','single',5000000000);
	INSERT INTO lottery_contributions(pool_id,user_id,source_type,source_id,amount_units,net_units)
	VALUES(1,1,'payment','100',10800000000,10800000000),(2,1,'payment','100',10800000000,10800000000);
	INSERT INTO lottery_accounts(pool_id,user_id,total_units,earned,used) VALUES(1,1,10800000000,2,1);
	INSERT INTO lottery_prizes(pool_id,name,kind,weight,stock,amount_units)
	VALUES(1,'half','balance',70,140,50000000),(1,'one','balance',24,48,100000000),(1,'two','balance',5,10,200000000),(1,'five','balance',1,2,500000000);
	INSERT INTO lottery_draws(pool_id,user_id,prize_id,request_key,prize_snapshot) VALUES(1,1,2,'previous','{"name":"one"}')`)
	require.NoError(t, err)
	for range 2 {
		apply("439_recharge_campaigns.sql")
		apply("440_payment_order_gateway_precision.sql")
		var unchanged bool
		require.NoError(t, tx.QueryRow(`SELECT NOT EXISTS (SELECT FROM lottery_campaigns)
		 AND NOT EXISTS (SELECT FROM lottery_payment_bindings)
		 AND (SELECT amount=108 AND pay_amount=100.01 FROM payment_orders WHERE id=100)
		 AND (SELECT pay_amount=999999999999999999.99 FROM payment_orders WHERE id=101)
		 AND NOT EXISTS (SELECT FROM lottery_pools WHERE grant_enabled OR draw_enabled)
		 AND (SELECT count(*) FROM lottery_contributions WHERE source_id='100')=2
		 AND (SELECT earned-used FROM lottery_accounts WHERE pool_id=1)=1
		 AND (SELECT SUM(stock) FROM lottery_prizes)=200
		 AND (SELECT SUM(stock*amount_units) FROM lottery_prizes)=14800000000
		 AND (SELECT prize_snapshot->>'name' FROM lottery_draws)='one'`).Scan(&unchanged))
		require.True(t, unchanged)
	}

	apply("325_lottery_invitations.sql")
	_, err = tx.Exec(`INSERT INTO lottery_campaigns(pool_id,state,description,steps) VALUES(2,'ended','','');
	INSERT INTO lottery_pools(name,mode,threshold_units) VALUES('retired','invite_visit',1),('deleted','single',1),('current','single',1);
	UPDATE lottery_pools SET deleted_at=NOW() WHERE id=4;
	INSERT INTO lottery_prizes(pool_id,name,kind,weight,stock,enabled) VALUES
	    (1,'empty','text',1,0,true),(1,'disabled','text',2,1,false),(1,'removed','text',3,2,true),
	    (2,'campaign','text',1,3,true),(3,'invite','text',1,4,true),(4,'deleted','text',1,5,true),
	    (5,'single','text',1,6,true);
	UPDATE lottery_prizes SET deleted_at=NOW() WHERE name='removed'`)
	require.NoError(t, err)
	for range 2 {
		apply("447_lottery_unlimited_prizes.sql")
		var valid bool
		require.NoError(t, tx.QueryRow(`SELECT
		    (SELECT array_agg(stock ORDER BY id) FROM lottery_prizes) = ARRAY[-1,-1,-1,-1,-1,-1,2,3,4,5,-1]::bigint[]
		    AND NOT (SELECT enabled FROM lottery_prizes WHERE name='disabled')
		    AND (SELECT SUM(weight) FROM lottery_prizes WHERE kind='balance')=100
		    AND (SELECT earned-used FROM lottery_accounts WHERE pool_id=1)=1
		    AND (SELECT prize_snapshot->>'name' FROM lottery_draws)='one'`).Scan(&valid))
		require.True(t, valid)
	}
}

func TestLotteryOrderSettlement(t *testing.T) {
	ctx := context.Background()
	c := testEntClient(t)
	s := service.NewLotteryService(c, NewUserRepository(c, integrationDB), nil, nil, nil, nil)
	uid := func(i int) int64 {
		u := c.User.Create().SetEmail(fmt.Sprintf("lottery-fixture-%d@example.test", i)).SetPasswordHash("test").SetStatus(service.StatusActive).SaveX(ctx)
		t.Cleanup(func() {
			for _, table := range []string{"lottery_ledger", "lottery_draws", "lottery_contributions", "lottery_accounts", "payment_orders"} {
				_, _ = integrationDB.Exec("DELETE FROM "+table+" WHERE user_id=$1", u.ID)
			}
			_, _ = integrationDB.Exec("DELETE FROM users WHERE id=$1", u.ID)
		})
		return u.ID
	}
	_, err := s.SetEnabled(ctx, true)
	require.NoError(t, err)
	settings, err := s.Settings(ctx)
	require.NoError(t, err)
	require.True(t, settings.Enabled)
	end := time.Now().Add(time.Hour).Truncate(time.Second)
	input := service.LotteryPoolInput{Name: "paid reward", Mode: "cumulative", Threshold: 50, SortOrder: 1}
	p, err := s.SavePool(ctx, 0, input)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, _ = integrationDB.Exec("DELETE FROM lottery_prizes WHERE pool_id=$1", p.ID)
		_, _ = integrationDB.Exec("DELETE FROM lottery_pools WHERE id=$1", p.ID)
		_, _ = integrationDB.Exec("DELETE FROM settings WHERE key=$1", service.SettingKeyLotteryEnabled)
	})
	a, b := uid(1), uid(2)
	prize, err := s.SavePrize(ctx, p.ID, 0, service.LotteryPrizeInput{Name: "credit", Kind: "balance", Weight: 1, Amount: 1, Enabled: true})
	require.NoError(t, err)
	require.EqualValues(t, -1, prize.Stock)
	// Exercise reservations for a historical finite-stock prize.
	_, err = integrationDB.Exec("UPDATE lottery_prizes SET stock=3 WHERE id=$1", prize.ID)
	require.NoError(t, err)
	input.GrantEnabled, input.DrawEnabled = true, true
	_, err = s.SavePool(ctx, p.ID, input)
	require.NoError(t, err)
	get := func(id int64) service.LotteryPoolView {
		views, e := s.Pools(ctx, id, false)
		require.NoError(t, e)
		require.Len(t, views, 1)
		return views[0]
	}
	// Simulate a crash between successful balance fulfillment and the separate
	// lottery transaction. No recovery is allowed without a pre-existing binding.
	makeOrder := func(user int64, base, credit float64, bound bool) int64 {
		name := fmt.Sprintf("lottery-%d", time.Now().UnixNano())
		o := c.PaymentOrder.Create().SetUserID(user).SetUserName("fixture").SetUserEmail("test@example.test").
			SetAmount(credit).SetPayAmount(base).SetPaymentTradeNo(name).SetRechargeCode(name).SetPaymentType("alipay").
			SetStatus(service.OrderStatusCompleted).SetPaidAt(time.Now()).SetCompletedAt(time.Now()).SetExpiresAt(end).SetClientIP("127.0.0.1").SetSrcHost("localhost").SaveX(ctx)
		if bound {
			_, e := integrationDB.Exec("INSERT INTO lottery_payment_bindings(order_id,pool_id,currency,pay_base,quoted_total,multiplier,cutoff) VALUES ($1,$2,'CNY',$3,$3,1,$4)", o.ID, p.ID, base, end)
			require.NoError(t, e)
			t.Cleanup(func() { _, _ = integrationDB.Exec("DELETE FROM lottery_payment_bindings WHERE order_id=$1", o.ID) })
		}
		return o.ID
	}
	makeOrder(a, 100, 108, false)
	require.Zero(t, get(a).Total)
	first := makeOrder(a, 100, 108, true)
	require.Equal(t, int64(2), get(a).Available)
	makeOrder(a, 42, 42, true)
	require.Equal(t, 42.0, get(a).Progress)
	require.Equal(t, 142.0, get(a).Total)
	delayed := makeOrder(a, 50, 51.5, true)
	_, err = s.SetEnabled(ctx, false)
	require.NoError(t, err)
	_, err = integrationDB.Exec("UPDATE payment_orders SET paid_at=clock_timestamp() WHERE id=$1", delayed)
	require.NoError(t, err)
	_, err = s.SetEnabled(ctx, true)
	require.NoError(t, err)
	require.Equal(t, 142.0, get(a).Total)
	_, err = s.SetEnabled(ctx, false)
	require.NoError(t, err)
	settings, err = s.Settings(ctx)
	require.NoError(t, err)
	require.False(t, settings.Enabled)
	pools, err := s.Pools(ctx, a, false)
	require.NoError(t, err)
	require.Empty(t, pools)
	_, err = s.SetEnabled(ctx, true)
	require.NoError(t, err)
	makeOrder(b, 50, 51.5, true)
	require.Equal(t, int64(1), get(b).Available)
	require.Zero(t, get(b).Progress)
	require.Zero(t, get(a).Inventory.Free)
	require.Error(t, s.DeletePrize(ctx, p.ID, prize.ID))
	require.Error(t, s.DeletePool(ctx, p.ID))
	_, err = s.SavePrize(ctx, p.ID, prize.ID, service.LotteryPrizeInput{UpdatedAt: prize.UpdatedAt, Name: "credit", Kind: "balance", Weight: 1, Enabled: false, Amount: 1})
	require.Error(t, err)
	input.GrantEnabled = false
	_, err = s.SavePool(ctx, p.ID, input)
	require.NoError(t, err)
	require.False(t, get(a).GrantEnabled)
	require.Equal(t, int64(2), get(a).Available)
	for i := 0; i < 2; i++ {
		_, err = s.Draw(ctx, a, p.ID, "one")
		require.NoError(t, err)
	}
	require.Equal(t, float64(1), c.User.GetX(ctx, a).Balance)
	require.Equal(t, int64(1), get(a).Available)
	refund := func(value float64) {
		tx, err := c.Tx(ctx)
		require.NoError(t, err)
		require.NoError(t, s.RefundPaymentTx(dbent.NewTxContext(ctx, tx), a, first, value))
		require.NoError(t, tx.Commit())
	}
	refund(54)
	refund(54)
	require.Equal(t, 92.0, get(a).Total)
	refund(108)
	refund(54)
	require.Equal(t, 42.0, get(a).Total)
	require.Equal(t, int64(1), get(a).Debt)
	require.Equal(t, int64(1), get(b).Inventory.Reserved)
	require.Equal(t, int64(1), get(b).Inventory.Free)
	input.GrantEnabled = true
	_, err = s.SavePool(ctx, p.ID, input)
	require.NoError(t, err)
	// Twelve concurrent users, two concurrent deliveries per paid order.
	var ids []int64
	for i := 3; i < 15; i++ {
		id := uid(i)
		ids = append(ids, id)
		makeOrder(id, 50, 51.5, true)
	}
	var wg sync.WaitGroup
	errs := make(chan error, len(ids)*2)
	for _, id := range ids {
		for range 2 {
			wg.Add(1)
			go func() { defer wg.Done(); _, e := s.Pools(ctx, id, false); errs <- e }()
		}
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		require.NoError(t, e)
	}
	var winners int64
	for _, id := range ids {
		winners += get(id).Available
	}
	require.Equal(t, int64(1), winners)
	require.Zero(t, get(b).Inventory.Free)
	require.Equal(t, int64(2), get(b).Inventory.Reserved)
	// Retired pools never reappear for admins or new participants. Existing
	// tickets remain redeemable, but new balance credits cannot grant any.
	_, err = integrationDB.Exec("INSERT INTO lottery_campaigns(pool_id,state,description,steps) VALUES($1,'published','','')", p.ID)
	require.NoError(t, err)
	admin, err := s.Pools(ctx, 0, true)
	require.NoError(t, err)
	require.Empty(t, admin)
	_, err = s.SavePool(ctx, p.ID, input)
	require.Error(t, err)
	newUser := uid(16)
	tx, err := c.Tx(ctx)
	require.NoError(t, err)
	for _, source := range []string{"admin", "redeem", "payment", "reward"} {
		require.NoError(t, s.RecordRechargeTx(dbent.NewTxContext(ctx, tx), newUser, source, "legacy", 100))
	}
	require.NoError(t, tx.Commit())
	pools, err = s.Pools(ctx, newUser, false)
	require.NoError(t, err)
	require.Empty(t, pools)
	require.False(t, get(b).GrantEnabled)
	_, err = s.Draw(ctx, b, p.ID, "after-end")
	require.NoError(t, err)
	require.Equal(t, float64(1), c.User.GetX(ctx, b).Balance)
	history := get(b)
	require.Zero(t, history.Available)
	require.False(t, history.GrantEnabled)
}
