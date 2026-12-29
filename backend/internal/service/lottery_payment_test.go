package service

import (
	"testing"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

func TestLotteryPaidPrincipal(t *testing.T) {
	for _, tc := range []struct {
		name, currency                 string
		base, quoted, paid, rate, want float64
	}{
		{"credited fee excluded", "CNY", 100, 103, 103, 1, 100},
		{"discount and coupon", "USD", 42, 42.84, 42.84, 1, 42},
		{"conversion", "CNY", 100, 102, 102, .14, 14},
		{"half cent", "CNY", 1, 1, 1, 1.005, 1.01},
		{"no fallback", "CNY", 0, 100, 100, 1, 0},
		{"no payment", "CNY", 50, 50, 0, 1, 0},
		{"underpayment", "USD", 50, 51, 50.99, 1, 49.99},
		{"overpayment", "USD", 50, 51, 51.01, 1, 50},
		{"zero decimals", "JPY", 101, 104, 104, .14, 14.14},
		{"three decimals", "KWD", 12.345, 12.5, 12.5, 2, 24.69},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := lotteryQuote{currency: tc.currency, base: decimal.NewFromFloat(tc.base), quoted: decimal.NewFromFloat(tc.quoted), multiplier: decimal.NewFromFloat(tc.rate)}
			require.Equal(t, tc.want, q.principal(tc.paid).InexactFloat64())
		})
	}
	q := lotteryQuote{currency: "CNY", base: decimal.NewFromInt(100), quoted: decimal.NewFromInt(103), multiplier: decimal.NewFromInt(1)}
	order := &dbent.PaymentOrder{Amount: 108, PayAmount: 103}
	require.Equal(t, 50*lotteryScale, q.remaining(order, 54))
	require.Zero(t, q.remaining(order, 108))
}

func TestLotteryThreeDecimalRefundPrecision(t *testing.T) {
	q := lotteryQuote{currency: "KWD", base: decimal.RequireFromString("24.994"), quoted: decimal.RequireFromString("25.494"), multiplier: decimal.NewFromInt(1)}
	order := &dbent.PaymentOrder{Amount: 27, PayAmount: 25.494, ProviderSnapshot: map[string]any{"currency": "KWD"}}
	for _, tc := range []struct {
		refund  float64
		gateway string
		cents   int64
	}{
		{0, "0.000", 2499},
		{0.01, "0.009", 2498},
		{13.50, "12.747", 1250},
		{26.99, "25.485", 1},
		{27, "25.494", 0},
	} {
		gateway := calculateGatewayRefundAmount(order.Amount, order.PayAmount, tc.refund, PaymentOrderCurrency(order))
		require.Equal(t, tc.gateway, formatGatewayRefundAmount(gateway, order))
		require.Equal(t, tc.cents*(lotteryScale/100), q.remaining(order, tc.refund))
	}
}
