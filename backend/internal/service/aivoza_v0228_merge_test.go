//go:build unit

package service

import (
	"context"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/stretchr/testify/require"
)

func TestAPIKeyGroupProbePreservesCompositePoolModel(t *testing.T) {
	group := newGenericPoolTestGroup(45001)
	account := genericPoolTestAccount(45002, PlatformKimi, group.ID, 1,
		map[string]any{"model_mapping": map[string]any{"public-model": "kimi-k3"}, "api_protocol": APIProtocolAdaptive}, nil)
	svc, _ := newGenericPoolTestService([]Account{account}, group, &compositePoolTestCache{}, nil)
	ctx := genericPoolTestContext([]string{PlatformAnthropic, PlatformKimi})
	available, err := svc.ProbeAPIKeyGroup(ctx, group, "public-model", "token")
	require.NoError(t, err)
	require.True(t, available.Available)
	unavailable, err := svc.ProbeAPIKeyGroup(ctx, group, "unclaimed-model", "token")
	require.NoError(t, err)
	require.False(t, unavailable.Available)
}

func TestCouponLatePaymentCreditsHonoredOrderOnlyOnce(t *testing.T) {
	ctx := context.Background()
	client := newPaymentConfigServiceTestClient(t)
	ensurePaymentAuditOrderActionUniqueIndex(t, ctx, client)
	_, err := client.ExecContext(ctx, `CREATE TABLE recharge_coupon_orders (order_id INTEGER PRIMARY KEY, coupon_id INTEGER, status TEXT)`)
	require.NoError(t, err)
	expiredAt := time.Now().Add(-24 * time.Hour)
	order := createPaymentFulfillmentSubscriptionOrder(t, ctx, client, OrderStatusExpired, expiredAt)
	order, err = client.PaymentOrder.UpdateOneID(order.ID).
		SetOrderType(payment.OrderTypeBalance).ClearPlanID().ClearSubscriptionGroupID().ClearSubscriptionDays().
		ClearPaidAt().SetUpdatedAt(expiredAt).SetProviderSnapshot(map[string]any{"recharge_coupon_id": 1}).Save(ctx)
	require.NoError(t, err)
	_, err = client.ExecContext(ctx, `INSERT INTO recharge_coupon_orders(order_id,coupon_id,status) VALUES($1,1,'honored')`, order.ID)
	require.NoError(t, err)
	credited := 0.0
	users := &mockUserRepo{getByIDUser: &User{ID: order.UserID}}
	users.updateBalanceFn = func(_ context.Context, _ int64, amount float64) error { credited += amount; return nil }
	redeemer := NewRedeemService(&paymentFulfillmentRedeemRepo{}, users, nil, &paymentFulfillmentRedeemCacheStub{}, nil, client, nil, nil)
	svc := &PaymentService{entClient: client, redeemService: redeemer, userRepo: users}
	for i := 0; i < 2; i++ {
		err = svc.HandlePaymentNotification(ctx, &payment.PaymentNotification{
			TradeNo: "coupon-late-trade", OrderID: order.OutTradeNo, Amount: order.PayAmount, Status: payment.NotificationStatusSuccess,
		}, payment.TypeAlipay)
		require.NoError(t, err)
	}
	require.InDelta(t, order.Amount, credited, 1e-8)
	reloaded, err := client.PaymentOrder.Get(ctx, order.ID)
	require.NoError(t, err)
	require.Equal(t, OrderStatusCompleted, reloaded.Status)
}
