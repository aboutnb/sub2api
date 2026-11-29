//go:build integration

package repository

import (
	"context"
	"testing"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/lotteryaccount"
	"github.com/Wei-Shaw/sub2api/ent/lotterycontribution"
	"github.com/Wei-Shaw/sub2api/ent/lotterydraw"
	"github.com/Wei-Shaw/sub2api/ent/lotteryledger"
	"github.com/Wei-Shaw/sub2api/ent/lotterypool"
	"github.com/Wei-Shaw/sub2api/ent/lotteryprize"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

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
		Name: "integration credit", Kind: "balance", Weight: 1, Stock: 5, Enabled: true, Amount: 5,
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

	first, err := lottery.Draw(ctx, int64(user.ID), pool.ID, "integration-draw-key")
	require.NoError(t, err)
	retry, err := lottery.Draw(ctx, int64(user.ID), pool.ID, "integration-draw-key")
	require.NoError(t, err)
	require.Equal(t, first.ID, retry.ID)
	require.Equal(t, 1, client.LotteryDraw.Query().Where(lotterydraw.UserIDEQ(user.ID)).CountX(ctx))
	require.Equal(t, int64(4), client.LotteryPrize.Query().Where(lotteryprize.PoolIDEQ(pool.ID)).OnlyX(ctx).Stock)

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
