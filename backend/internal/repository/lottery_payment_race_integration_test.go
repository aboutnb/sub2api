//go:build integration

package repository

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/coupon"
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type lotteryRaceProvider struct {
	payment.Provider
	queryStarted chan struct{}
	queryReply   chan struct{}
}

func (*lotteryRaceProvider) ProviderKey() string { return payment.TypeEasyPay }
func (*lotteryRaceProvider) SupportedTypes() []payment.PaymentType {
	return []payment.PaymentType{payment.TypeAlipay}
}

func (p *lotteryRaceProvider) QueryOrder(ctx context.Context, ref string) (*payment.QueryOrderResponse, error) {
	p.queryStarted <- struct{}{}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-p.queryReply:
		return &payment.QueryOrderResponse{TradeNo: "tx-" + ref, Amount: 100, Status: payment.ProviderStatusPaid}, nil
	}
}

func (*lotteryRaceProvider) VerifyNotification(_ context.Context, body string, _ map[string]string) (*payment.PaymentNotification, error) {
	v, err := url.ParseQuery(body)
	if err != nil {
		return nil, err
	}
	ref := v.Get("out_trade_no")
	return &payment.PaymentNotification{OrderID: ref, TradeNo: "tx-" + ref, Amount: 100, Status: payment.NotificationStatusSuccess}, nil
}

type lotteryPaymentFixture struct {
	client  *dbent.Client
	user    *dbent.User
	payment *service.PaymentService
	lottery *service.LotteryService
	poolID  int64
	end     time.Time
}

func newLotteryPaymentFixture(t *testing.T, ctx context.Context, reg *payment.Registry) lotteryPaymentFixture {
	t.Helper()
	// Local Ent hooks: never attach barriers to the suite's shared client.
	c := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, integrationDB)))
	users := NewUserRepository(c, integrationDB)
	lottery := service.NewLotteryService(c, users, nil, nil, nil, nil)
	redeem := service.NewRedeemService(NewRedeemCodeRepository(c), users, nil, nil, nil, c, nil, nil)
	redeem.SetLotteryRechargeRecorder(lottery)

	svc := service.NewPaymentService(c, reg, nil, redeem, nil, nil, users, nil, nil)
	svc.SetLotteryService(lottery)
	user := c.User.Create().SetEmail("race-" + strconv.FormatInt(time.Now().UnixNano(), 10) + "@example.test").SetPasswordHash("fixture").SetStatus(service.StatusActive).SaveX(ctx)
	end := time.Now().Add(time.Hour).Truncate(time.Second)
	var pools []int64
	t.Cleanup(func() {
		for _, table := range []string{"lottery_ledger", "lottery_contributions", "lottery_accounts", "payment_orders"} {
			_, _ = integrationDB.Exec("DELETE FROM "+table+" WHERE user_id=$1", user.ID)
		}
		for _, id := range pools {
			_, _ = integrationDB.Exec("DELETE FROM lottery_prizes WHERE pool_id=$1", id)
			_, _ = integrationDB.Exec("DELETE FROM lottery_pools WHERE id=$1", id)
		}
		_, _ = integrationDB.Exec("DELETE FROM settings WHERE key=$1", service.SettingKeyLotteryEnabled)
		_, _ = integrationDB.Exec("DELETE FROM users WHERE id=$1", user.ID)
	})
	_, err := lottery.SetEnabled(ctx, true)
	require.NoError(t, err)
	for _, name := range []string{"other", "selected"} {
		in := service.LotteryPoolInput{Name: name, Mode: "cumulative", Threshold: 50, SortOrder: 1}
		p, e := lottery.SavePool(ctx, 0, in)
		require.NoError(t, e)
		pools = append(pools, p.ID)
		_, e = lottery.SavePrize(ctx, p.ID, 0, service.LotteryPrizeInput{Name: "prize", Kind: "balance", Weight: 1, Amount: 1, Enabled: true})
		require.NoError(t, e)
		// Simulate a pre-existing finite prize; new prizes are unlimited.
		_, e = integrationDB.Exec("UPDATE lottery_prizes SET stock=2 WHERE pool_id=$1", p.ID)
		require.NoError(t, e)
		in.GrantEnabled, in.DrawEnabled = true, true
		_, e = lottery.SavePool(ctx, p.ID, in)
		require.NoError(t, e)
	}

	return lotteryPaymentFixture{c, user, svc, lottery, pools[1], end}
}

func (f lotteryPaymentFixture) order(t *testing.T, ctx context.Context, currency string, base, paid, credit float64) *dbent.PaymentOrder {
	t.Helper()
	// This fixture also uses the order reference as a 32-byte redeem code.
	ref := fmt.Sprintf("sub2_race_%x", time.Now().UnixNano())
	builder := f.client.PaymentOrder.Create().SetUserID(f.user.ID).SetUserName("fixture").SetUserEmail(f.user.Email).
		SetAmount(credit).SetPayAmount(paid).SetOutTradeNo(ref).SetPaymentTradeNo("").SetRechargeCode(ref).SetPaymentType(payment.TypeAlipay).
		SetStatus(service.OrderStatusPending).SetOrderType(payment.OrderTypeBalance).SetExpiresAt(f.end).SetClientIP("127.0.0.1").SetSrcHost("localhost")
	if currency != "CNY" {
		builder.SetPaymentType(payment.TypeStripe).SetProviderSnapshot(map[string]any{"schema_version": 2, "currency": currency, "provider_key": payment.TypeStripe})
	}
	o := builder.SaveX(ctx)
	t.Cleanup(func() {
		_, _ = integrationDB.Exec("DELETE FROM payment_audit_logs WHERE order_id=$1", strconv.FormatInt(o.ID, 10))
		_, _ = integrationDB.Exec("DELETE FROM lottery_payment_bindings WHERE order_id=$1", o.ID)
		_, _ = integrationDB.Exec("DELETE FROM redeem_codes WHERE code=$1", ref)
	})
	_, err := integrationDB.Exec("INSERT INTO lottery_payment_bindings(order_id,pool_id,currency,pay_base,quoted_total,multiplier,cutoff) VALUES ($1,$2,$3,$4,$5,1,$6)", o.ID, f.poolID, currency, base, paid, f.end)
	require.NoError(t, err)
	return o
}

type lotteryCheckoutSettings struct{ service.SettingRepository }

func (lotteryCheckoutSettings) GetMultiple(context.Context, []string) (map[string]string, error) {
	return map[string]string{
		service.SettingPaymentEnabled: "true", service.SettingMaxPendingOrders: "10",
		service.SettingBalanceRechargeMult: "1", service.SettingRechargeFeeRate: "2",
	}, nil
}

type lotteryRedirectGateway struct{ payment.LoadBalancer }

func (lotteryRedirectGateway) SelectInstance(context.Context, string, payment.PaymentType, payment.Strategy, float64) (*payment.InstanceSelection, error) {
	// EasyPay popup creates a local redirect, never a gateway request.
	return &payment.InstanceSelection{InstanceID: "1", ProviderKey: payment.TypeEasyPay, Config: map[string]string{
		"paymentMode": "popup", "pid": "1", "pkey": "fixture", "apiBase": "https://gateway.invalid",
		"returnUrl": "https://site.invalid/return", "notifyUrl": "https://site.invalid/notify",
	}}, nil
}

func TestLotteryCheckoutPoolOrderAndDisable(t *testing.T) {
	ctx := context.Background()
	f := newLotteryPaymentFixture(t, ctx, payment.NewRegistry())
	// Use the in-memory selector instead of resolving a configured payment merchant.
	cfg := service.NewPaymentConfigService(nil, lotteryCheckoutSettings{NewSettingRepository(f.client)}, nil)
	svc := service.NewPaymentService(f.client, payment.NewRegistry(), lotteryRedirectGateway{}, nil, nil, cfg, NewUserRepository(f.client, integrationDB), nil, nil)
	svc.SetLotteryService(f.lottery)
	pools, err := f.lottery.Pools(ctx, 0, true)
	require.NoError(t, err)
	require.Len(t, pools, 2)
	first, second := pools[0], pools[1]
	require.Less(t, first.ID, second.ID)

	var templateID int64
	require.NoError(t, integrationDB.QueryRow(`INSERT INTO recharge_coupon_templates(name,kind,currency,min_amount,value,valid_days)
		VALUES('checkout','fixed','CNY',50,10,7) RETURNING id`).Scan(&templateID))
	t.Cleanup(func() {
		_, _ = integrationDB.Exec("DELETE FROM recharge_coupon_orders WHERE user_id=$1", f.user.ID)
		_, _ = integrationDB.Exec("DELETE FROM user_recharge_coupons WHERE user_id=$1", f.user.ID)
		_, _ = integrationDB.Exec("DELETE FROM recharge_coupon_templates WHERE id=$1", templateID)
	})
	tx, err := f.client.Tx(ctx)
	require.NoError(t, err)
	defer func() { _ = tx.Rollback() }()
	ids, err := coupon.Issue(ctx, tx.Client(), templateID, f.user.ID, 1, "test", fmt.Sprintf("checkout:%d", f.user.ID), time.Now())
	require.NoError(t, err)
	require.NoError(t, tx.Commit())
	checkout := func(couponID int64) int64 {
		t.Helper()
		o, err := svc.CreateOrder(ctx, service.CreateOrderRequest{
			UserID: f.user.ID, PaymentType: payment.TypeAlipay, Amount: 100, CouponID: couponID,
			ClientIP: "127.0.0.1", SrcHost: "site.invalid",
		})
		require.NoError(t, err)
		t.Cleanup(func() {
			_, _ = integrationDB.Exec("DELETE FROM payment_audit_logs WHERE order_id=$1", strconv.FormatInt(o.OrderID, 10))
			_, _ = integrationDB.Exec("DELETE FROM lottery_payment_bindings WHERE order_id=$1", o.OrderID)
		})
		return o.OrderID
	}
	assertBinding := func(id, poolID int64, base, paid float64) {
		t.Helper()
		var matches int
		require.NoError(t, integrationDB.QueryRow(`SELECT count(*) FROM lottery_payment_bindings
			WHERE order_id=$1 AND pool_id=$2 AND pay_base=$3 AND quoted_total=$4`, id, poolID, base, paid).Scan(&matches))
		require.Equal(t, 1, matches)
	}
	original := checkout(ids[0])
	assertBinding(original, first.ID, 90, 91.8)
	_, err = f.lottery.SavePool(ctx, second.ID, service.LotteryPoolInput{
		Name: second.Name, Mode: second.Mode, Threshold: second.Threshold, GrantEnabled: true, DrawEnabled: true, SortOrder: 0,
	})
	require.NoError(t, err)
	assertBinding(checkout(0), second.ID, 100, 102)
	assertBinding(original, first.ID, 90, 91.8)
	_, err = integrationDB.Exec("UPDATE lottery_prizes SET stock=0 WHERE pool_id=$1", second.ID)
	require.NoError(t, err)
	assertBinding(checkout(0), first.ID, 100, 102)
	_, err = f.lottery.SetEnabled(ctx, false)
	require.NoError(t, err)
	var bound bool
	require.NoError(t, integrationDB.QueryRow("SELECT EXISTS(SELECT FROM lottery_payment_bindings WHERE order_id=$1)", checkout(0)).Scan(&bound))
	require.False(t, bound)
}

func TestLotteryThreeDecimalSettlement(t *testing.T) {
	ctx := context.Background()
	f := newLotteryPaymentFixture(t, ctx, payment.NewRegistry())
	check := func(total, progress float64, tickets int64) {
		t.Helper()
		pools, err := f.lottery.Pools(ctx, f.user.ID, false)
		require.NoError(t, err)
		require.Len(t, pools, 2)
		require.Zero(t, pools[0].Total)
		require.Equal(t, total, pools[1].Total)
		require.Equal(t, progress, pools[1].Progress)
		require.Equal(t, tickets, pools[1].Available)
		require.Equal(t, tickets, pools[1].Inventory.Reserved)
		require.Equal(t, 2-tickets, pools[1].Inventory.Free)
	}
	pay := func(base, credit float64) int64 {
		t.Helper()
		paid, err := strconv.ParseFloat(payment.CalculatePayAmountForCurrency(base, 2, "KWD"), 64)
		require.NoError(t, err)
		o := f.order(t, ctx, "KWD", base, paid, credit)
		notify := func(amount float64) error {
			return f.payment.HandlePaymentNotification(ctx, &payment.PaymentNotification{
				OrderID: o.OutTradeNo, TradeNo: "tx-" + o.OutTradeNo, Amount: amount, Status: payment.NotificationStatusSuccess,
				Metadata: map[string]string{"currency": "KWD"},
			}, payment.TypeStripe)
		}
		require.ErrorContains(t, notify(paid-.001), "amount mismatch")
		require.Equal(t, service.OrderStatusPending, f.client.PaymentOrder.GetX(ctx, o.ID).Status)
		require.NoError(t, notify(paid))
		require.NoError(t, notify(paid))
		confirmed := f.client.PaymentOrder.GetX(ctx, o.ID)
		require.Equal(t, service.OrderStatusCompleted, confirmed.Status)
		require.Equal(t, paid, confirmed.PayAmount)
		return o.ID
	}
	first := pay(24.994, 27)
	check(24.99, 24.99, 0)
	pay(25.005, 25.01)
	check(50, 0, 1)
	pay(49.995, 50)
	check(100, 0, 2)
	require.Equal(t, 102.01, f.client.User.GetX(ctx, f.user.ID).Balance)
	refund := func(amount float64) {
		t.Helper()
		tx, err := f.client.Tx(ctx)
		require.NoError(t, err)
		defer func() { _ = tx.Rollback() }()
		require.NoError(t, f.lottery.RefundPaymentTx(dbent.NewTxContext(ctx, tx), f.user.ID, first, amount))
		require.NoError(t, tx.Commit())
	}
	refund(.01)
	check(99.99, 49.99, 1)
	refund(13.50)
	refund(13.50)
	refund(.01)
	check(87.51, 37.51, 1)
	refund(27)
	refund(27)
	check(75.01, 25.01, 1)
}

func TestLotteryPaymentQueryWebhookRace(t *testing.T) {
	for _, scenario := range []string{"query-first", "notification-first", "failed-completion", "timeout"} {
		t.Run(scenario, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			prov := &lotteryRaceProvider{queryStarted: make(chan struct{}, 1), queryReply: make(chan struct{})}
			reg := payment.NewRegistry()
			reg.Register(prov)
			f := newLotteryPaymentFixture(t, ctx, reg)
			c, user, svc, lottery := f.client, f.user, f.payment, f.lottery
			webhook := handler.NewPaymentWebhookHandler(svc, reg)
			o := f.order(t, ctx, "CNY", 100, 100, 108)
			ref := o.OutTradeNo

			// Freeze the owner after the balance transaction committed but before
			// COMPLETED. A second request must actually lose the database lease.
			held, release, contended := make(chan struct{}), make(chan struct{}), make(chan struct{}, 1)
			var first atomic.Bool
			c.PaymentOrder.Use(func(next ent.Mutator) ent.Mutator {
				return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
					status, _ := m.(*dbent.PaymentOrderMutation).Status()
					if status == service.OrderStatusCompleted && first.CompareAndSwap(false, true) {
						close(held)
						select {
						case <-release:
						case <-ctx.Done():
							return nil, ctx.Err()
						}
						if scenario == "failed-completion" {
							return nil, errors.New("simulated completion write failure")
						}
					}
					v, e := next.Mutate(ctx, m)
					if status == service.OrderStatusRecharging && v == 0 && e == nil {
						contended <- struct{}{}
					}
					return v, e
				})
			})
			notify := func() *httptest.ResponseRecorder {
				w := httptest.NewRecorder()
				g, _ := gin.CreateTestContext(w)
				g.Request = httptest.NewRequestWithContext(ctx, http.MethodGet, "/notify?out_trade_no="+ref, nil)
				webhook.EasyPayNotify(g)
				return w
			}
			verified := make(chan error, 1)
			notified := make(chan *httptest.ResponseRecorder, 1)
			go func() { _, e := svc.VerifyOrderByOutTradeNo(ctx, ref, user.ID); verified <- e }()
			wait := func(ch <-chan struct{}) {
				t.Helper()
				select {
				case <-ch:
				case <-ctx.Done():
					t.Fatal(ctx.Err())
				}
			}
			wait(prov.queryStarted)
			if scenario == "notification-first" {
				go func() { notified <- notify() }()
				wait(held)
				close(prov.queryReply)
			} else {
				close(prov.queryReply)
				wait(held)
				go func() { notified <- notify() }()
			}
			wait(contended)
			require.Equal(t, 108.0, c.User.GetX(ctx, user.ID).Balance)
			var duplicates chan *httptest.ResponseRecorder
			if scenario == "query-first" {
				duplicates = make(chan *httptest.ResponseRecorder, 3)
				for range cap(duplicates) {
					go func() { duplicates <- notify() }()
				}
				for range cap(duplicates) {
					wait(contended)
					cur, e := svc.VerifyOrderByOutTradeNo(ctx, ref, user.ID)
					require.NoError(t, e)
					require.Equal(t, service.OrderStatusRecharging, cur.Status)
				}
			}
			var response *httptest.ResponseRecorder
			if scenario == "timeout" {
				response = <-notified
				require.Equal(t, http.StatusServiceUnavailable, response.Code)
				require.Equal(t, service.OrderStatusRecharging, c.PaymentOrder.GetX(ctx, o.ID).Status)
			} else {
				select {
				case early := <-duplicates:
					t.Errorf("premature duplicate callback response: %d", early.Code)
					duplicates <- early
				case response = <-notified:
					t.Errorf("premature response while owner held: %d %s", response.Code, response.Body.String())
				case <-time.After(60 * time.Millisecond):
				}
			}
			close(release)
			require.NoError(t, <-verified)
			for range cap(duplicates) {
				require.Equal(t, http.StatusOK, (<-duplicates).Code)
			}
			if response == nil {
				response = <-notified
			}
			switch scenario {
			case "failed-completion":
				require.Equal(t, http.StatusInternalServerError, response.Code)
				require.Equal(t, service.OrderStatusFailed, c.PaymentOrder.GetX(ctx, o.ID).Status)
				var count int
				require.NoError(t, integrationDB.QueryRow("SELECT count(*) FROM lottery_ledger WHERE user_id=$1", user.ID).Scan(&count))
				require.Zero(t, count)
			case "timeout":
			default:
				require.Equal(t, http.StatusOK, response.Code, response.Body.String())
				require.Equal(t, "success", response.Body.String())
			}
			for range 3 {
				require.Equal(t, http.StatusOK, notify().Code)
				order, e := svc.VerifyOrderByOutTradeNo(ctx, ref, user.ID)
				require.NoError(t, e)
				require.Equal(t, service.OrderStatusCompleted, order.Status)
				require.Equal(t, "tx-"+ref, order.PaymentTradeNo)
			}
			require.Equal(t, 108.0, c.User.GetX(ctx, user.ID).Balance)
			var ok bool
			require.NoError(t, integrationDB.QueryRow(`SELECT
				(SELECT count(*) FROM redeem_codes WHERE code=$1 AND used_by=$2)=1 AND
				(SELECT count(*) FROM lottery_contributions WHERE user_id=$2 AND source_type='paid_order')=1 AND
				(SELECT count(*) FROM lottery_ledger WHERE user_id=$2)=1 AND
				(SELECT count(*) FROM lottery_ledger WHERE user_id=$2 AND pool_id=$3 AND ticket_delta=2 AND amount_units=10000000000)=1 AND
				(SELECT count(*) FROM lottery_payment_bindings WHERE order_id=$4 AND outcome='recharge' AND settled_at IS NOT NULL)=1`, ref, user.ID, f.poolID, o.ID).Scan(&ok))
			require.True(t, ok)
			views, e := lottery.Pools(ctx, user.ID, false)
			require.NoError(t, e)
			require.Len(t, views, 2)
			require.Zero(t, views[0].Total)
			require.Equal(t, int64(2), views[1].Available)
			require.Equal(t, int64(2), views[1].Inventory.Reserved)
			require.Zero(t, views[1].Inventory.Free)
		})
	}
}
