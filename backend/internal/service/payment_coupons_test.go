package service

import (
	"testing"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/coupon"
	"github.com/stretchr/testify/require"
)

func TestCouponRechargeQuotePreservesBonusAndCouponStackingRules(t *testing.T) {
	cfg := &PaymentConfig{
		BalanceRechargeMultiplier: 2,
		RechargeBonusMode:         RechargeBonusModeBonus,
		RechargeBonusTiers:        []RechargeBonusTier{{MinAmount: 100, BonusPercent: 20}},
	}
	item := coupon.Item{
		ID:        4,
		Status:    "available",
		ExpiresAt: time.Now().Add(time.Hour),
		Snapshot:  coupon.Template{Name: "Ten off", Kind: "fixed", Currency: "USD", MinAmount: 100, Value: 10, ValidDays: 30},
	}
	quote, err := couponRechargeQuote(item, cfg, 100, "USD")
	require.NoError(t, err)
	require.Equal(t, 90.0, quote.PayBase)
	require.Equal(t, 90.0, quote.PayAmount)
	require.Equal(t, 200.0, quote.Credited)
	require.Equal(t, 20.0, quote.BonusAmount)

	item.Snapshot.Stackable = true
	quote, err = couponRechargeQuote(item, cfg, 100, "USD")
	require.NoError(t, err)
	require.Equal(t, 240.0, quote.Credited)
	require.Equal(t, 60.0, quote.BonusAmount)

	item.Snapshot.Kind = "bonus"
	item.Snapshot.Value = 10
	quote, err = couponRechargeQuote(item, cfg, 100, "USD")
	require.NoError(t, err)
	require.Equal(t, 264.0, quote.Credited)
	require.Equal(t, 24.0, quote.CouponBonus)
	require.Equal(t, 64.0, quote.BonusAmount)
}

func TestOrderHasCouponOnlyForCouponSnapshots(t *testing.T) {
	require.False(t, orderHasCoupon(nil))
	require.False(t, orderHasCoupon(&dbent.PaymentOrder{ProviderSnapshot: map[string]any{}}))
	require.True(t, orderHasCoupon(&dbent.PaymentOrder{ProviderSnapshot: map[string]any{"recharge_coupon_id": int64(8)}}))
}
