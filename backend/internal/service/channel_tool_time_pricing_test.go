//go:build unit

package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestToolTimePricingBillingAndPlaza(t *testing.T) {
	ctx := context.Background()
	at := time.Date(2026, 12, 2, 10, 0, 0, 0, time.FixedZone("CST", 8*3600))
	for _, model := range DeepSeekToolCatalogOrder {
		t.Run(model, func(t *testing.T) {
			price, _ := DeepSeekToolOfficialUnitPrice(model)
			card := ChannelModelPricing{Platform: PlatformDeepseek, Models: []string{model}, BillingMode: BillingModePerRequest,
				PerRequestPrice: &price, TimePricing: validTimePricingForTest()}
			require.NoError(t, validatePricingEntries([]ChannelModelPricing{card}))
			bs, resolver := newTokenCostTestEnv(t, PlatformDeepseek, []ChannelModelPricing{card}, nil)
			group := &Group{ID: 100, Platform: PlatformDeepseek}
			peak := CalculateDeepSeekToolCost(ctx, resolver, group, model, 3, .5, at)
			base := CalculateDeepSeekToolCost(ctx, resolver, group, model, 3, .5, at.Add(4*time.Hour))
			require.InDelta(t, price*3, peak.ActualCost, 1e-12)
			require.InDelta(t, price*1.5, base.ActualCost, 1e-12)
			plaza := &ModelPlazaService{billingService: bs, resolver: resolver}
			m := &PlazaModel{Name: model, Platform: PlatformDeepseek}
			plaza.fillDisplayPricing(ctx, m, group)
			require.NotNil(t, m.TimePricing)
			require.Equal(t, 2.0, m.TimePricing.Periods[0].Multiplier)
			require.Equal(t, price, *m.Pricing.PerRequestPrice)
			// A group override must not accidentally inherit the channel's schedule.
			group.ModelPricing = []ChannelModelPricing{{Models: []string{model}, BillingMode: BillingModePerRequest, PerRequestPrice: &price}}
			require.InDelta(t, price*1.5, CalculateDeepSeekToolCost(ctx, resolver, group, model, 3, .5, at).ActualCost, 1e-12)
			m = &PlazaModel{Name: model, Platform: PlatformDeepseek}
			plaza.fillDisplayPricing(ctx, m, group)
			require.Nil(t, m.TimePricing)
		})
	}
}

func TestDefaultChannelPricingTools(t *testing.T) {
	bs := NewBillingService(nil, nil)
	for _, model := range DeepSeekToolCatalogOrder {
		want, _ := DeepSeekToolOfficialUnitPrice(model)
		card := bs.DefaultChannelPricing(context.Background(), model)
		require.NotNil(t, card)
		require.Equal(t, BillingModePerRequest, card.BillingMode)
		require.Equal(t, want, *card.PerRequestPrice)
	}
}

func TestDefaultDeepSeekPricingDoesNotCreateChannelPeriods(t *testing.T) {
	bs := NewBillingService(nil, nil)
	resolver := NewModelPricingResolver(nil, bs)
	ctx := context.Background()
	schedule, err := bs.ResolveContextPricingSchedule(ctx, resolver, ContextPricingScheduleInput{Model: "deepseek-flash"})
	require.NoError(t, err)
	require.Nil(t, schedule.TimePricing, "only explicitly saved channel periods are exposed as channel schedules")
	for _, hour := range []int{8, 10, 13, 16, 20} {
		at := time.Date(2026, 12, 2, hour, 0, 0, 0, time.FixedZone("CST", 8*3600))
		cost, err := bs.CalculateCostUnified(CostInput{Model: "deepseek-flash", Resolver: resolver,
			Tokens: UsageTokens{InputTokens: 1000}, RateMultiplier: 1, PricingAt: at})
		require.NoError(t, err)
		require.InDelta(t, *schedule.Tiers[0].Input*1000*deepseekPeakMultiplierAt(at), cost.ActualCost, 1e-12)
	}
	card := bs.DefaultChannelPricing(ctx, "deepseek-flash")
	require.Nil(t, card.TimePricing, "default price lookup must not install a peak/valley template")
}

func TestPerRequestTimePricingMatchesPlaza(t *testing.T) {
	price := 2.0
	card := ChannelModelPricing{Platform: PlatformOpenAI, Models: []string{"custom-call"}, BillingMode: BillingModePerRequest,
		PerRequestPrice: &price, TimePricing: validTimePricingForTest()}
	bs, resolver := newTokenCostTestEnv(t, PlatformOpenAI, []ChannelModelPricing{card}, nil)
	group := &Group{ID: 100, Platform: PlatformOpenAI}
	ctx := context.Background()
	resolved := resolver.Resolve(ctx, PricingInput{Model: "custom-call", Group: group, GroupID: &group.ID})
	at := time.Date(2026, 12, 2, 10, 0, 0, 0, time.FixedZone("CST", 8*3600))
	cost, err := bs.CalculateCostUnified(CostInput{Model: "custom-call", Resolved: resolved, Resolver: resolver, RateMultiplier: .5, PricingAt: at, RequestCount: 1})
	require.NoError(t, err)
	require.InDelta(t, 2, cost.ActualCost, 1e-12)
	plaza := &ModelPlazaService{billingService: bs, resolver: resolver}
	m := &PlazaModel{Name: "custom-call", Platform: PlatformOpenAI, Pricing: &card}
	plaza.fillDisplayPricing(ctx, m, group)
	require.NotNil(t, m.TimePricing)
	require.Equal(t, 2.0, m.TimePricing.Periods[0].Multiplier)
}
