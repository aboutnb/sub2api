//go:build unit

package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestDeepSeekPlatformBalanceDefaultCard(t *testing.T) {
	bs := NewBillingService(nil, nil)
	for _, model := range []string{"deepseek-flash", "deepseek-v4.1-flash", "deepseek-v4.1-flash-1017", "deepseek-v4-flash", "deepseek-v4-flash-vision-exp"} {
		t.Run(model, func(t *testing.T) {
			card := bs.DefaultChannelPricing(context.Background(), model)
			require.NotNil(t, card)
			require.InDelta(t, 1, *card.InputPrice*1e6, 1e-12)
			require.InDelta(t, 4, *card.OutputPrice*1e6, 1e-12)
			require.InDelta(t, .02, *card.CacheReadPrice*1e6, 1e-12)
			require.Nil(t, card.TimePricing, "a price lookup must not create or overwrite time periods")
		})
	}
}

func TestDeepSeekPlatformBalancePeakAndGroupRate(t *testing.T) {
	bs := NewBillingService(nil, nil)
	resolver := NewModelPricingResolver(nil, bs)
	loc := time.FixedZone("Asia/Shanghai", 8*3600)
	for _, tc := range []struct {
		name string
		at   time.Time
		peak float64
	}{
		{"before morning peak", time.Date(2026, 12, 4, 8, 59, 59, 0, loc), 1},
		{"morning peak", time.Date(2026, 12, 4, 9, 0, 0, 0, loc), 2},
		{"noon", time.Date(2026, 12, 4, 12, 0, 0, 0, loc), 1},
		{"afternoon peak", time.Date(2026, 12, 4, 14, 0, 0, 0, loc), 2},
		{"evening", time.Date(2026, 12, 4, 18, 0, 0, 0, loc), 1},
		{"weekend", time.Date(2026, 12, 5, 10, 0, 0, 0, loc), 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, rate := range []float64{1, .3, .5} {
				for _, usage := range []struct {
					tokens UsageTokens
					base   float64
				}{
					{UsageTokens{InputTokens: 1e6}, 1},
					{UsageTokens{OutputTokens: 1e6}, 4},
					{UsageTokens{CacheReadTokens: 1e6}, .02},
				} {
					cost, err := bs.CalculateCostUnified(CostInput{Ctx: context.Background(), Model: "deepseek-v4.1-flash",
						Resolver: resolver, Tokens: usage.tokens, RateMultiplier: rate, PricingAt: tc.at})
					require.NoError(t, err)
					require.InDelta(t, usage.base*tc.peak*rate, cost.ActualCost, 1e-12)
				}
			}
		})
	}
}

func TestDeepSeekPlatformBalanceExplicitChannelPriceUnchanged(t *testing.T) {
	card := ChannelModelPricing{Platform: PlatformDeepseek, Models: []string{"deepseek-v4.1-flash"}, BillingMode: BillingModeToken,
		InputPrice: testPtrFloat64(3e-6), OutputPrice: testPtrFloat64(7e-6), TimePricing: validTimePricingForTest()}
	bs, resolver := newTokenCostTestEnv(t, PlatformDeepseek, []ChannelModelPricing{card}, nil)
	group := &Group{ID: 100, Platform: PlatformDeepseek}
	for _, tc := range []struct {
		hour   int
		factor float64
	}{{10, 2}, {13, 1}} {
		cost, err := bs.CalculateTokenCostForRequest(TokenCostRequest{Ctx: context.Background(), Model: "deepseek-v4.1-flash",
			Group: group, Tokens: UsageTokens{InputTokens: 1e6, OutputTokens: 1e6}, RateMultiplier: .3, Resolver: resolver,
			PricingAt: time.Date(2026, 12, 4, tc.hour, 0, 0, 0, time.FixedZone("CST", 8*3600))})
		require.NoError(t, err)
		require.InDelta(t, (3+7)*.3*tc.factor, cost.ActualCost, 1e-12)
	}
}
