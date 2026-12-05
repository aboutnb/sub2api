package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLotteryRechargeContextRequiresTransaction(t *testing.T) {
	s := &LotteryService{}
	ctx := contextWithLotteryPaymentOrder(context.Background(), 991)
	require.Equal(t, int64(991), ctx.Value(lotteryPaymentOrderIDContextKey{}))
	for _, source := range []string{"payment", "redeem", "admin"} {
		t.Run(source, func(t *testing.T) {
			err := s.RecordRechargeTx(ctx, 1, source, "991", 25)
			require.EqualError(t, err, "lottery accounting requires a transaction")
		})
	}
	require.NoError(t, s.RecordRechargeTx(ctx, 1, "payment", "991", 0))
	require.NoError(t, s.RecordRechargeTx(ctx, 1, "payment", "991", -1))
}
