//go:build integration

package repository

import (
	"context"
	"fmt"
	"sync"
	"testing"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/lotteryaccount"
	"github.com/Wei-Shaw/sub2api/ent/lotterycontribution"
	"github.com/Wei-Shaw/sub2api/ent/lotterydraw"
	"github.com/Wei-Shaw/sub2api/ent/lotteryledger"
	"github.com/Wei-Shaw/sub2api/ent/lotterypool"
	"github.com/Wei-Shaw/sub2api/ent/lotteryprize"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestLotteryPrizeProbabilityRebalancesAcrossEdits(t *testing.T) {
	ctx := context.Background()
	f := newLotteryPaymentFixture(t, ctx, payment.NewRegistry())
	pool, err := f.lottery.SavePool(ctx, 0, service.LotteryPoolInput{Name: "weights", Mode: "single", Threshold: 10})
	require.NoError(t, err)
	t.Cleanup(func() {
		_, _ = integrationDB.Exec("DELETE FROM lottery_prizes WHERE pool_id=$1", pool.ID)
		_, _ = integrationDB.Exec("DELETE FROM lottery_pools WHERE id=$1", pool.ID)
	})
	weights := []int64{50, 25, 15, 9, 1}
	var first *service.LotteryPrizeView
	var sum int64
	for i, weight := range weights {
		in := service.LotteryPrizeInput{Name: fmt.Sprintf("credit-%d", i), Kind: "balance", Amount: 1, Weight: weight, Enabled: true}
		prize, err := f.lottery.SavePrize(ctx, pool.ID, 0, in)
		require.NoError(t, err)
		sum += weight
		require.Equal(t, float64(weight)/float64(sum), prize.Probability)
		require.EqualValues(t, -1, prize.Stock)
		if i == 0 {
			first = prize
		}
	}
	input := service.LotteryPoolInput{Name: pool.Name, Mode: pool.Mode, Threshold: pool.Threshold, DrawEnabled: true}
	active, err := f.lottery.SavePool(ctx, pool.ID, input)
	require.NoError(t, err)
	require.Len(t, active.Prizes, len(weights))
	for i, weight := range weights {
		require.Equal(t, float64(weight)/100, active.Prizes[i].Probability)
	}
	disabled, err := f.lottery.SavePrize(ctx, pool.ID, first.ID, service.LotteryPrizeInput{
		Name: first.Name, Kind: first.Kind, Amount: first.Amount, Weight: first.Weight, Enabled: false, UpdatedAt: first.UpdatedAt,
	})
	require.NoError(t, err)
	require.False(t, disabled.Available)
	require.Zero(t, disabled.Probability)
	views, err := f.lottery.Pools(ctx, f.user.ID, false)
	require.NoError(t, err)
	for _, v := range views {
		if v.ID != pool.ID {
			continue
		}
		require.Len(t, v.Prizes, 4)
		for i, weight := range weights[1:] {
			require.Equal(t, float64(weight)/50, v.Prizes[i].Probability)
		}
		return
	}
	t.Fatal("activated pool must be visible")
}

func TestQQSiteLotterySharedConcurrentSettlement(t *testing.T) {
	ctx := context.Background()
	client := testEntClient(t)
	u := client.User.Create().SetEmail("qq-shared-lottery@example.test").SetPasswordHash("test").SetStatus(service.StatusActive).SaveX(ctx)
	s := service.NewLotteryService(client, NewUserRepository(client, integrationDB), nil, nil, nil, nil)
	_, err := s.SetEnabled(ctx, true)
	require.NoError(t, err)
	pool, err := s.SavePool(ctx, 0, service.LotteryPoolInput{Name: "shared", Mode: "cumulative", Threshold: 10})
	require.NoError(t, err)
	_, err = s.SavePrize(ctx, pool.ID, 0, service.LotteryPrizeInput{Name: "shared credit", Kind: "balance", Weight: 1, Enabled: true, Amount: 1})
	require.NoError(t, err)
	_, err = s.SavePool(ctx, pool.ID, service.LotteryPoolInput{Name: "shared", Mode: "cumulative", Threshold: 10, GrantEnabled: true, DrawEnabled: true})
	require.NoError(t, err)
	t.Cleanup(func() {
		for _, table := range []string{"lottery_ledger", "lottery_draws", "lottery_contributions", "lottery_accounts"} {
			_, _ = integrationDB.ExecContext(ctx, "DELETE FROM "+table+" WHERE user_id=$1", u.ID)
		}
		_, _ = integrationDB.ExecContext(ctx, "DELETE FROM lottery_prizes WHERE pool_id=$1", pool.ID)
		_, _ = integrationDB.ExecContext(ctx, "DELETE FROM lottery_pools WHERE id=$1", pool.ID)
		_, _ = integrationDB.ExecContext(ctx, "DELETE FROM settings WHERE key=$1", service.SettingKeyLotteryEnabled)
		_, _ = integrationDB.ExecContext(ctx, "DELETE FROM users WHERE id=$1", u.ID)
	})
	tx, err := client.Tx(ctx)
	require.NoError(t, err)
	require.NoError(t, s.RecordRechargeTx(dbent.NewTxContext(ctx, tx), u.ID, "payment", "qq-shared-grant", 50))
	require.NoError(t, tx.Commit())
	qq := service.NewQQSiteLotteryProvider(s)
	first, err := qq.Draw(ctx, u.ID, pool.ID, "app:message:first", 1)
	require.NoError(t, err)
	retry, err := qq.Draw(ctx, u.ID, pool.ID, "app:message:first", 1)
	require.NoError(t, err)
	require.Equal(t, first, retry)
	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if i%2 == 0 {
				_, _ = qq.Draw(ctx, u.ID, pool.ID, fmt.Sprintf("app:message:%d", i), 1)
			} else {
				_, _ = s.Draw(ctx, u.ID, pool.ID, fmt.Sprintf("web:%d", i))
			}
		}(i)
	}
	wg.Wait()
	a := client.LotteryAccount.Query().Where(lotteryaccount.UserIDEQ(u.ID), lotteryaccount.PoolIDEQ(pool.ID)).OnlyX(ctx)
	require.Equal(t, int64(5), a.Earned)
	require.Equal(t, int64(5), a.Used)
	require.Equal(t, 5, client.LotteryDraw.Query().Where(lotterydraw.UserIDEQ(u.ID)).CountX(ctx))
	require.Equal(t, int64(-1), client.LotteryPrize.Query().Where(lotteryprize.PoolIDEQ(pool.ID)).OnlyX(ctx).Stock)
	require.Equal(t, float64(5), client.User.GetX(ctx, u.ID).Balance)
	state, err := qq.State(ctx, u.ID, pool.ID)
	require.NoError(t, err)
	require.Zero(t, state.Remaining)
}

func TestAdminBalanceLotteryTransactionRetry(t *testing.T) {
	ctx := context.Background()
	client := testEntClient(t)
	user := client.User.Create().SetEmail("admin-lottery@example.test").SetPasswordHash("test").SetStatus(service.StatusActive).SaveX(ctx)
	users := NewUserRepository(client, integrationDB)
	lottery := service.NewLotteryService(client, users, nil, nil, nil, nil)
	_, err := lottery.SetEnabled(ctx, true)
	require.NoError(t, err)
	pool, err := lottery.SavePool(ctx, 0, service.LotteryPoolInput{Name: "admin recharge", Mode: "cumulative", Threshold: 10})
	require.NoError(t, err)
	_, err = lottery.SavePrize(ctx, pool.ID, 0, service.LotteryPrizeInput{Name: "credit", Kind: "balance", Weight: 1, Enabled: true, Amount: 1})
	require.NoError(t, err)
	_, err = lottery.SavePool(ctx, pool.ID, service.LotteryPoolInput{Name: "admin recharge", Mode: "cumulative", Threshold: 10, GrantEnabled: true})
	require.NoError(t, err)
	t.Cleanup(func() {
		_, _ = integrationDB.ExecContext(ctx, "DELETE FROM admin_balance_operations WHERE user_id=$1", user.ID)
		for _, table := range []string{"lottery_ledger", "lottery_contributions", "lottery_accounts"} {
			_, _ = integrationDB.ExecContext(ctx, "DELETE FROM "+table+" WHERE user_id=$1", user.ID)
		}
		_, _ = integrationDB.ExecContext(ctx, "DELETE FROM redeem_codes WHERE used_by=$1", user.ID)
		_, _ = integrationDB.ExecContext(ctx, "DELETE FROM lottery_prizes WHERE pool_id=$1", pool.ID)
		_, _ = integrationDB.ExecContext(ctx, "DELETE FROM lottery_pools WHERE id=$1", pool.ID)
		_, _ = integrationDB.ExecContext(ctx, "DELETE FROM settings WHERE key=$1", service.SettingKeyLotteryEnabled)
		_, _ = integrationDB.ExecContext(ctx, "DELETE FROM users WHERE id=$1", user.ID)
	})
	admin := service.ProvideAdminService(nil, users, nil, nil, nil, nil, NewRedeemCodeRepository(client),
		nil, nil, nil, nil, nil, nil, client, nil, nil, nil, nil, nil, nil, nil, nil, nil, lottery, nil, nil, nil)
	opCtx := service.WithAdminBalanceOperation(ctx, "admin-1", "recharge-1")
	var wg sync.WaitGroup
	errs := make(chan error, 6)
	for i := 0; i < cap(errs); i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := admin.UpdateUserBalance(opCtx, user.ID, 25, "add", "test recharge", 0)
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		require.NoError(t, err)
	}
	require.Equal(t, 25.0, client.User.GetX(ctx, user.ID).Balance)
	_, err = admin.UpdateUserBalance(opCtx, user.ID, 50, "add", "test recharge", 0)
	require.ErrorIs(t, err, service.ErrIdempotencyKeyConflict)
	require.Equal(t, 25.0, client.User.GetX(ctx, user.ID).Balance)
	account := client.LotteryAccount.Query().Where(lotteryaccount.UserIDEQ(user.ID), lotteryaccount.PoolIDEQ(pool.ID)).OnlyX(ctx)
	require.Equal(t, int64(2), account.Earned)
	require.Equal(t, 1, client.LotteryContribution.Query().Where(lotterycontribution.UserIDEQ(user.ID)).CountX(ctx))
	_, err = admin.UpdateUserBalance(service.WithAdminBalanceOperation(ctx, "admin-1", "subtract-1"), user.ID, 5, "subtract", "test correction", 0)
	require.NoError(t, err)
	require.Equal(t, 20.0, client.User.GetX(ctx, user.ID).Balance)
	require.Equal(t, int64(2), client.LotteryAccount.Query().Where(lotteryaccount.UserIDEQ(user.ID), lotteryaccount.PoolIDEQ(pool.ID)).OnlyX(ctx).Earned)
	_, err = admin.UpdateUserBalance(service.WithAdminBalanceOperation(ctx, "admin-1", "invalid-1"), user.ID, 100, "subtract", "insufficient balance", 0)
	require.Error(t, err)
	require.Equal(t, 20.0, client.User.GetX(ctx, user.ID).Balance)

	// A $100 credit grants ten tickets at this pool's $10 threshold, not
	// eleven. The earlier $25 contribution still has $5 carried forward.
	bonusCtx := service.WithAdminBalanceOperation(ctx, "admin-1", "bonus-1")
	for i := 0; i < 2; i++ {
		u, err := admin.UpdateUserBalance(bonusCtx, user.ID, 100, "add", "offline", 10)
		require.NoError(t, err)
		require.Equal(t, 130.0, u.Balance)
	}
	_, err = admin.UpdateUserBalance(bonusCtx, user.ID, 100, "add", "offline", 11)
	require.ErrorIs(t, err, service.ErrIdempotencyKeyConflict)
	require.Equal(t, 130.0, client.User.GetX(ctx, user.ID).Balance)
	account = client.LotteryAccount.GetX(ctx, account.ID)
	require.Equal(t, int64(12), account.Earned)
	require.Equal(t, int64(12500000000), account.TotalUnits)
	var count int
	require.NoError(t, integrationDB.QueryRowContext(ctx, `SELECT count(*) FROM redeem_codes r
 JOIN lottery_contributions c ON c.source_type='admin' AND c.source_id=r.id::text AND c.user_id=r.used_by
 WHERE r.used_by=$1 AND r.type='admin_balance' AND r.value=110 AND c.amount_units=10000000000 AND c.pool_id=$2`, user.ID, pool.ID).Scan(&count))
	require.Equal(t, 1, count)

	redeem := service.ProvideRedeemService(NewRedeemCodeRepository(client), users, nil, nil, nil, client, nil, nil, lottery)
	code := &service.RedeemCode{Type: service.RedeemTypeBalance, Value: 5, Code: "admin-lottery-redeem"}
	require.NoError(t, redeem.CreateCode(ctx, code))
	_, err = redeem.Redeem(ctx, user.ID, code.Code)
	require.NoError(t, err)
	_, err = redeem.Redeem(ctx, user.ID, code.Code)
	require.ErrorIs(t, err, service.ErrRedeemCodeUsed)
	account = client.LotteryAccount.GetX(ctx, account.ID)
	require.Equal(t, int64(13), account.Earned)
	require.Equal(t, int64(13000000000), account.TotalUnits)
	require.Equal(t, 135.0, client.User.GetX(ctx, user.ID).Balance)

	// The bonus crosses the threshold, but only the next cent of principal qualifies.
	_, err = admin.UpdateUserBalance(service.WithAdminBalanceOperation(ctx, "admin-1", "below"), user.ID, 9.99, "add", "", 10)
	require.NoError(t, err)
	account = client.LotteryAccount.GetX(ctx, account.ID)
	require.Equal(t, int64(13), account.Earned)
	require.Equal(t, int64(13999000000), account.TotalUnits)
	require.Equal(t, 145.99, client.User.GetX(ctx, user.ID).Balance)
	_, err = admin.UpdateUserBalance(service.WithAdminBalanceOperation(ctx, "admin-1", "exact"), user.ID, 0.01, "add", "", 0)
	require.NoError(t, err)
	account = client.LotteryAccount.GetX(ctx, account.ID)
	require.Equal(t, int64(14), account.Earned)
	require.Equal(t, int64(14000000000), account.TotalUnits)
	require.Equal(t, 146.0, client.User.GetX(ctx, user.ID).Balance)

	// The site switch overrides grant-enabled pools. Credits still settle
	// and cannot backfill tickets if retried after re-enabling the site.
	_, err = lottery.SetEnabled(ctx, false)
	require.NoError(t, err)
	pausedCtx := service.WithAdminBalanceOperation(ctx, "admin-1", "paused")
	_, err = admin.UpdateUserBalance(pausedCtx, user.ID, 10, "add", "", 10)
	require.NoError(t, err)
	pausedCode := &service.RedeemCode{Type: service.RedeemTypeBalance, Value: 10, Code: "admin-lottery-paused"}
	require.NoError(t, redeem.CreateCode(ctx, pausedCode))
	_, err = redeem.Redeem(ctx, user.ID, pausedCode.Code)
	require.NoError(t, err)
	_, err = lottery.SetEnabled(ctx, true)
	require.NoError(t, err)
	_, err = admin.UpdateUserBalance(pausedCtx, user.ID, 10, "add", "", 10)
	require.NoError(t, err)
	_, err = redeem.Redeem(ctx, user.ID, pausedCode.Code)
	require.ErrorIs(t, err, service.ErrRedeemCodeUsed)
	after := client.LotteryAccount.GetX(ctx, account.ID)
	require.Equal(t, account.Earned, after.Earned)
	require.Equal(t, account.TotalUnits, after.TotalUnits)
	require.Equal(t, 167.0, client.User.GetX(ctx, user.ID).Balance)
}

func TestLotteryRechargeDrawRetryAndRefundAccounting(t *testing.T) {
	ctx := context.Background()
	client := testEntClient(t)
	user, err := client.User.Create().
		SetEmail("lottery-integration@example.test").
		SetPasswordHash("test").
		SetRole(service.RoleUser).
		SetStatus(service.StatusActive).
		Save(ctx)
	require.NoError(t, err)

	lottery := service.NewLotteryService(client, NewUserRepository(client, integrationDB), nil, nil, nil, nil)
	_, err = lottery.SetEnabled(ctx, true)
	require.NoError(t, err)
	pool, err := lottery.SavePool(ctx, 0, service.LotteryPoolInput{
		Name: "integration recharge pool", Mode: "cumulative", Threshold: 10,
	})
	require.NoError(t, err)
	_, err = lottery.SavePrize(ctx, pool.ID, 0, service.LotteryPrizeInput{
		Name: "integration credit", Kind: "balance", Weight: 1, Enabled: true, Amount: 5,
	})
	require.NoError(t, err)
	_, err = lottery.SavePool(ctx, pool.ID, service.LotteryPoolInput{
		Name: "integration recharge pool", Mode: "cumulative", Threshold: 10, GrantEnabled: true, DrawEnabled: true,
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		_, _ = integrationDB.ExecContext(ctx, `DELETE FROM lottery_ledger WHERE user_id=$1`, user.ID)
		_, _ = integrationDB.ExecContext(ctx, `DELETE FROM lottery_draws WHERE user_id=$1`, user.ID)
		_, _ = integrationDB.ExecContext(ctx, `DELETE FROM lottery_contributions WHERE user_id=$1`, user.ID)
		_, _ = integrationDB.ExecContext(ctx, `DELETE FROM lottery_accounts WHERE user_id=$1`, user.ID)
		_, _ = integrationDB.ExecContext(ctx, `DELETE FROM lottery_prizes WHERE pool_id=$1`, pool.ID)
		_, _ = integrationDB.ExecContext(ctx, `DELETE FROM lottery_pools WHERE id=$1`, pool.ID)
		_, _ = integrationDB.ExecContext(ctx, `DELETE FROM settings WHERE key=$1`, service.SettingKeyLotteryEnabled)
		_, _ = integrationDB.ExecContext(ctx, `DELETE FROM users WHERE id=$1`, user.ID)
	})

	grantTx, err := client.Tx(ctx)
	require.NoError(t, err)
	grantCtx := dbent.NewTxContext(ctx, grantTx)
	require.NoError(t, lottery.RecordRechargeTx(grantCtx, int64(user.ID), "payment", "991", 25))
	require.NoError(t, grantTx.Commit())

	retryTx, err := client.Tx(ctx)
	require.NoError(t, err)
	require.NoError(t, lottery.RecordRechargeTx(dbent.NewTxContext(ctx, retryTx), int64(user.ID), "payment", "991", 25))
	require.NoError(t, retryTx.Commit())
	require.Equal(t, 1, client.LotteryContribution.Query().Where(lotterycontribution.PoolIDEQ(pool.ID)).CountX(ctx))
	require.Equal(t, int64(2), client.LotteryAccount.Query().Where(lotteryaccount.PoolIDEQ(pool.ID), lotteryaccount.UserIDEQ(user.ID)).OnlyX(ctx).Earned)

	rollbackTx, err := client.Tx(ctx)
	require.NoError(t, err)
	require.NoError(t, lottery.RecordRechargeTx(dbent.NewTxContext(ctx, rollbackTx), int64(user.ID), "payment", "992", 10))
	require.NoError(t, rollbackTx.Rollback())
	require.Equal(t, 1, client.LotteryContribution.Query().Where(lotterycontribution.PoolIDEQ(pool.ID)).CountX(ctx))
	require.Equal(t, int64(2), client.LotteryAccount.Query().Where(lotteryaccount.PoolIDEQ(pool.ID), lotteryaccount.UserIDEQ(user.ID)).OnlyX(ctx).Earned)

	first, err := lottery.Draw(ctx, int64(user.ID), pool.ID, "integration-draw-key")
	require.NoError(t, err)
	retry, err := lottery.Draw(ctx, int64(user.ID), pool.ID, "integration-draw-key")
	require.NoError(t, err)
	require.Equal(t, first.ID, retry.ID)
	require.Equal(t, 1, client.LotteryDraw.Query().Where(lotterydraw.UserIDEQ(user.ID)).CountX(ctx))
	require.Equal(t, int64(-1), client.LotteryPrize.Query().Where(lotteryprize.PoolIDEQ(pool.ID)).OnlyX(ctx).Stock)

	refundTx, err := client.Tx(ctx)
	require.NoError(t, err)
	refundCtx := dbent.NewTxContext(ctx, refundTx)
	require.NoError(t, lottery.RefundPaymentTx(refundCtx, int64(user.ID), 991, 15))
	require.NoError(t, refundTx.Commit())

	account, err := client.LotteryAccount.Query().Where(lotteryaccount.PoolIDEQ(pool.ID), lotteryaccount.UserIDEQ(user.ID)).Only(ctx)
	require.NoError(t, err)
	require.Equal(t, int64(1000000000), account.TotalUnits)
	require.Equal(t, int64(1), account.Earned)
	require.Equal(t, int64(1), account.Used)
	contribution, err := client.LotteryContribution.Query().Where(lotterycontribution.PoolIDEQ(pool.ID), lotterycontribution.SourceTypeEQ("payment"), lotterycontribution.SourceIDEQ("991")).Only(ctx)
	require.NoError(t, err)
	require.Equal(t, int64(1000000000), contribution.NetUnits)
	refundEntry, err := client.LotteryLedger.Query().Where(lotteryledger.PoolIDEQ(pool.ID), lotteryledger.ActionEQ("refund")).Only(ctx)
	require.NoError(t, err)
	require.Equal(t, int64(-1), refundEntry.TicketDelta)
	require.Equal(t, int64(0), account.Earned-account.Used)
	_, err = client.LotteryPool.Query().Where(lotterypool.IDEQ(pool.ID)).Only(ctx)
	require.NoError(t, err)
}
