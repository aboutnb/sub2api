//go:build unit

package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestPlazaPublicQuoteAndPrivateBilling(t *testing.T) {
	for _, custom := range []bool{false, true} {
		t.Run(map[bool]string{false: "official fallback", true: "private override"}[custom], func(t *testing.T) {
			ctx := WithResolvedTargetPlatform(context.Background(), PlatformDeepseek)
			card := ChannelModelPricing{Platform: PlatformDeepseek, Models: []string{"deepseek-v4.1-flash"}, BillingMode: BillingModeToken,
				TimePricing: &ChannelTimePricing{Timezone: "Asia/Shanghai", WeekdaysOnly: true, Periods: []ChannelTimePricingPeriod{
					{StartTime: "09:00", EndTime: "12:00", Multiplier: 2},
					{StartTime: "14:00", EndTime: "18:00", Multiplier: 2},
				}}}
			if custom {
				card.InputPrice, card.OutputPrice = testPtrFloat64(2e-6), testPtrFloat64(8e-6)
				card.CacheReadPrice = testPtrFloat64(.5e-6)
			}
			ch := Channel{ID: 1, Name: "ds", Status: StatusActive, GroupIDs: []int64{10}, ModelPricing: []ChannelModelPricing{card}}
			g := Group{ID: 10, Platform: PlatformDeepseek, RateMultiplier: .3}
			svc := newPlazaServiceWithBilling([]Channel{ch}, []Group{g}, map[int64]string{10: PlatformDeepseek}, nil)
			groups, err := svc.ListGroups(ctx)
			require.NoError(t, err)
			m := groups[0].Models[0]
			require.NotNil(t, m.PublicPricing)
			require.InDelta(t, 1e-6, *m.PublicPricing.InputPrice, 1e-15)
			require.InDelta(t, 4e-6, *m.PublicPricing.OutputPrice, 1e-15)
			require.InDelta(t, .02e-6, *m.PublicPricing.CacheReadPrice, 1e-15)
			require.Equal(t, m.OfficialPricing.InputPrice, m.PublicPricing.InputPrice)
			require.Len(t, m.TimePricing.Periods, 2)
			for _, tc := range []struct {
				day, hour int
				factor    float64
			}{{4, 8, 1}, {4, 10, 2}, {4, 13, 1}, {4, 15, 2}, {5, 10, 1}} {
				at := time.Date(2026, 12, tc.day, tc.hour, 0, 0, 0, time.FixedZone("CST", 8*3600))
				for _, usage := range []struct {
					tokens            UsageTokens
					official, private float64
				}{
					{UsageTokens{InputTokens: 1000}, .001, .002},
					{UsageTokens{OutputTokens: 1000}, .004, .008},
					{UsageTokens{CacheReadTokens: 1000}, .00002, .0005},
				} {
					cost, err := svc.billingService.CalculateTokenCostForRequest(TokenCostRequest{Ctx: ctx, Model: m.Name, Group: &g,
						Tokens: usage.tokens, RateMultiplier: .3, Resolver: svc.resolver, PricingAt: at})
					require.NoError(t, err)
					base := usage.official * .3
					if custom {
						base = usage.private * .3
					}
					require.InDelta(t, base*tc.factor, cost.ActualCost, 1e-12)
				}
			}
			// Reading the public quote must not replace the stored billing card.
			saved := svc.resolver.channelService.GetChannelModelPricing(ctx, g.ID, m.Name)
			require.Equal(t, card.InputPrice, saved.InputPrice)
			require.Equal(t, card.CacheReadPrice, saved.CacheReadPrice)
		})
	}
}

func TestPlazaPublicPricingNeverFallsBackToPrivatePrices(t *testing.T) {
	ctx := context.Background()
	bs, _ := globalPriceTestService(t)
	require.NoError(t, bs.SaveGlobalModelPricing(ctx, []ChannelModelPricing{globalTokenPrice("gemini-2.5-pro", 99e-6, 199e-6)}))
	svc := &ModelPlazaService{billingService: bs}
	for _, name := range []string{"gemini-2.5-pro", "deepseek-tts", "private-unknown-model"} {
		m := PlazaModel{Name: name, Pricing: &ChannelModelPricing{BillingMode: BillingModeToken, InputPrice: testPtrFloat64(99e-6)}}
		svc.fillPublicPricing(ctx, &m, nil)
		switch name {
		case "gemini-2.5-pro":
			require.InDelta(t, 1.25e-6, *m.PublicPricing.InputPrice, 1e-15)
		case "deepseek-tts":
			require.Equal(t, BillingModePerRequest, m.PublicPricing.BillingMode)
			require.Equal(t, 300.0, *m.PublicPricing.PerRequestPrice)
		default:
			require.Nil(t, m.PublicPricing.InputPrice)
			require.Nil(t, m.PublicPricing.OutputPrice)
			require.Empty(t, m.PublicPricing.Intervals)
		}
	}
}

func TestPlazaPublishedCustomPricing(t *testing.T) {
	// Manual channel base prices use the group multiplier regardless of the
	// publication flag; catalog-priced models keep their official plaza quotes.
	for _, model := range []string{"deepseek-v4.1-flash", "preview-model-not-in-catalog"} {
		for _, published := range []bool{false, true} {
			t.Run(model+map[bool]string{false: "/private", true: "/public"}[published], func(t *testing.T) {
				card := ChannelModelPricing{Platform: PlatformDeepseek, Models: []string{model}, BillingMode: BillingModeToken,
					PublishCustomPrice: published, InputPrice: testPtrFloat64(2e-6), OutputPrice: testPtrFloat64(8e-6)}
				ch := Channel{ID: 1, Name: "ds", Status: StatusActive, GroupIDs: []int64{10}, ModelPricing: []ChannelModelPricing{card}}
				g := Group{ID: 10, Platform: PlatformDeepseek, RateMultiplier: .3}
				svc := newPlazaServiceWithBilling([]Channel{ch}, []Group{g}, map[int64]string{10: PlatformDeepseek}, nil)
				groups, err := svc.ListGroups(context.Background())
				require.NoError(t, err)
				m := groups[0].Models[0]
				if model == "deepseek-v4.1-flash" {
					require.False(t, m.PublicPricing.PublishCustomPrice)
					require.InDelta(t, 1e-6, *m.PublicPricing.InputPrice, 1e-15)
					require.InDelta(t, 4e-6, *m.PublicPricing.OutputPrice, 1e-15)
					require.InDelta(t, .3, *m.PublicPricing.InputPrice*1e6*g.RateMultiplier, 1e-12)
					require.InDelta(t, 1.2, *m.PublicPricing.OutputPrice*1e6*g.RateMultiplier, 1e-12)
				} else if published {
					require.True(t, m.PublicPricing.PublishCustomPrice)
					require.Equal(t, card.InputPrice, m.PublicPricing.InputPrice)
					require.Equal(t, card.OutputPrice, m.PublicPricing.OutputPrice)
				} else {
					require.Nil(t, m.PublicPricing.InputPrice)
				}
				cost, err := svc.billingService.CalculateTokenCostForRequest(TokenCostRequest{
					Ctx: WithResolvedTargetPlatform(context.Background(), PlatformDeepseek), Model: model,
					Group: &g, Tokens: UsageTokens{InputTokens: 1000, OutputTokens: 1000},
					RateMultiplier: .3, Resolver: svc.resolver,
				})
				require.NoError(t, err)
				require.InDelta(t, .003, cost.ActualCost, 1e-12)
				for _, tc := range []struct {
					tokens UsageTokens
					want   float64
				}{{UsageTokens{InputTokens: 1_000_000}, .6}, {UsageTokens{OutputTokens: 1_000_000}, 2.4}} {
					cost, err := svc.billingService.CalculateTokenCostForRequest(TokenCostRequest{
						Ctx: WithResolvedTargetPlatform(context.Background(), PlatformDeepseek), Model: model,
						Group: &g, Tokens: tc.tokens, RateMultiplier: .3, Resolver: svc.resolver,
					})
					require.NoError(t, err)
					require.InDelta(t, tc.want, cost.ActualCost, 1e-12)
				}
			})
		}
	}
}

func TestPlazaPublicContextTiersIgnorePrivateIntervals(t *testing.T) {
	ch := plazaPricedChannel(1, "ch", []int64{10}, PlatformOpenAI, "gpt-6-astra")
	ch.ModelPricing[0].InputPrice = testPtrFloat64(33e-6)
	ch.ModelPricing[0].Intervals = []PricingInterval{{MinTokens: 100, InputPrice: testPtrFloat64(77e-6)}}
	for _, enabled := range []bool{false, true} {
		g := Group{ID: 10, Platform: PlatformOpenAI, LongContextPricingEnabled: enabled}
		svc := newPlazaServiceWithBilling([]Channel{ch}, []Group{g}, map[int64]string{10: PlatformOpenAI}, nil)
		groups, err := svc.ListGroups(context.Background())
		require.NoError(t, err)
		m := groups[0].Models[0]
		require.InDelta(t, 10e-6, *m.PublicPricing.InputPrice, 1e-15)
		if enabled {
			require.Len(t, m.PublicPricing.Intervals, 2)
			require.Equal(t, 272000, m.PublicPricing.Intervals[1].MinTokens)
			require.InDelta(t, 20e-6, *m.PublicPricing.Intervals[1].InputPrice, 1e-15)
		} else {
			require.Empty(t, m.PublicPricing.Intervals)
		}
	}
}

func TestPlazaPublishedPriceRetainsOfficialContextLadder(t *testing.T) {
	ch := plazaPricedChannel(1, "ch", []int64{10}, PlatformOpenAI, "gpt-6-astra")
	ch.ModelPricing[0].PublishCustomPrice = true
	ch.ModelPricing[0].InputPrice = testPtrFloat64(13e-6)
	g := Group{ID: 10, Platform: PlatformOpenAI, LongContextPricingEnabled: true}
	svc := newPlazaServiceWithBilling([]Channel{ch}, []Group{g}, map[int64]string{10: PlatformOpenAI}, nil)
	groups, err := svc.ListGroups(context.Background())
	require.NoError(t, err)
	m := groups[0].Models[0]
	require.False(t, m.PublicPricing.PublishCustomPrice)
	require.Len(t, m.PublicPricing.Intervals, 2)
	require.InDelta(t, 10e-6, *m.PublicPricing.Intervals[0].InputPrice, 1e-15)
	require.InDelta(t, 20e-6, *m.PublicPricing.Intervals[1].InputPrice, 1e-15)
	require.InDelta(t, 10e-6, *m.CatalogPricing.InputPrice, 1e-15)
}
