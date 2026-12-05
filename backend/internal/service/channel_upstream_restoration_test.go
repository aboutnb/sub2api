//go:build unit

package service

import (
	"context"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

func TestUpstreamChannelPricingIgnoresRetiredFlags(t *testing.T) {
	ctx := WithResolvedTargetPlatform(context.Background(), PlatformOpenAI)
	for _, flags := range []map[string]any{
		nil,
		{channelCustomBillingKey: false, channelBillingCurrencyKey: "CNY"},
		{channelCustomBillingKey: true, plazaShowOriginal: false},
		{plazaShowOriginal: true, plazaOriginalPrices: map[string]any{
			"openai:gpt-6-astra": map[string]any{"input": 999.0, "output": 999.0},
		}},
	} {
		ch := plazaPricedChannel(1, "channel", []int64{10}, PlatformOpenAI, "gpt-6-astra")
		ch.FeaturesConfig = flags
		ch.ModelPricing[0].InputPrice = testPtrFloat64(20e-6)
		ch.ModelPricing[0].Intervals = []PricingInterval{{MinTokens: 272000, InputPrice: testPtrFloat64(40e-6)}}
		group := Group{ID: 10, Platform: PlatformOpenAI, RateMultiplier: .3, LongContextPricingEnabled: true}
		svc := newPlazaServiceWithBilling([]Channel{ch}, []Group{group}, map[int64]string{10: PlatformOpenAI}, nil)

		card := svc.resolver.channelService.GetChannelModelPricing(ctx, group.ID, "gpt-6-astra")
		require.Equal(t, 20e-6, *card.InputPrice, "admin price remains the unmultiplied channel unit price")
		require.Equal(t, ch.ModelPricing[0].Intervals, card.Intervals, "saved context tiers must not be discarded")
		resolved := svc.resolver.Resolve(ctx, PricingInput{Model: "gpt-6-astra", GroupID: &group.ID, Group: &group})
		require.Equal(t, PricingSourceChannel, resolved.Source)
		require.Equal(t, card.Intervals, resolved.Intervals)

		listed, err := svc.ListGroups(ctx)
		require.NoError(t, err)
		require.Len(t, listed, 1)
		model := listed[0].Models[0]
		require.InDelta(t, 20e-6, *model.Pricing.InputPrice, 1e-15)
		require.InDelta(t, 10e-6, *model.OfficialPricing.InputPrice, 1e-15)
		require.Equal(t, .3, listed[0].RateMultiplier)
		for _, tc := range []struct {
			tokens int
			unit   float64
		}{{1000, 20e-6}, {272001, 40e-6}} {
			cost, err := svc.billingService.CalculateTokenCostForRequest(TokenCostRequest{
				Ctx: ctx, Model: "gpt-6-astra", Group: &group, Tokens: UsageTokens{InputTokens: tc.tokens},
				RateMultiplier: .3, Resolver: svc.resolver,
			})
			require.NoError(t, err)
			require.InDelta(t, float64(tc.tokens)*tc.unit*.3, cost.ActualCost, 1e-12)
		}
	}
}

func TestChannelRetiredDisplayMetadataSurvivesUnrelatedEdits(t *testing.T) {
	prices := map[string]any{"openai:gpt-6-astra": map[string]any{"input": 999.0}}
	ch := Channel{FeaturesConfig: map[string]any{
		plazaShowOriginal: true, plazaOriginalPrices: prices,
		channelCustomBillingKey: false, channelBillingCurrencyKey: "CNY",
	}}
	svc := &ChannelService{}
	err := svc.applyUpdateInput(context.Background(), &ch, &UpdateChannelInput{
		FeaturesConfig: map[string]any{"other": true},
	})
	require.NoError(t, err)
	require.Equal(t, prices, ch.FeaturesConfig[plazaOriginalPrices])
	require.Equal(t, true, ch.FeaturesConfig[plazaShowOriginal])
	require.Equal(t, false, ch.FeaturesConfig[channelCustomBillingKey])
	require.Equal(t, "CNY", ch.BillingCurrency())
}

func TestUpstreamChannelThreePeriodsAndBoundaries(t *testing.T) {
	ch := plazaPricedChannel(1, "channel", []int64{10}, PlatformOpenAI, "gpt-6-astra")
	ch.ModelPricing[0].InputPrice = testPtrFloat64(20e-6)
	ch.ModelPricing[0].TimePricing = &ChannelTimePricing{Timezone: "UTC", Periods: []ChannelTimePricingPeriod{
		{StartTime: "09:00", EndTime: "12:00", Multiplier: 2},
		{StartTime: "14:00", EndTime: "18:00", Multiplier: 3},
		{StartTime: "20:00", EndTime: "22:00", Multiplier: .5},
	}}
	require.NoError(t, validatePricingEntries(ch.ModelPricing))
	bs := NewBillingService(&config.Config{}, nil)
	resolver := NewModelPricingResolver(newTestChannelService(makeStandardRepo(ch, map[int64]string{10: PlatformOpenAI})), bs)
	group := &Group{ID: 10, Platform: PlatformOpenAI}
	for _, tc := range []struct {
		h, m, s int
		factor  float64
	}{
		{8, 59, 59, 1}, {9, 0, 0, 2}, {11, 59, 59, 2}, {12, 0, 0, 1},
		{14, 0, 0, 3}, {18, 0, 0, 1}, {20, 0, 0, .5}, {22, 0, 0, 1},
	} {
		cost, err := bs.CalculateTokenCostForRequest(TokenCostRequest{Ctx: context.Background(), Model: "gpt-6-astra", Group: group,
			Tokens: UsageTokens{InputTokens: 100000}, RateMultiplier: .3,
			PricingAt: time.Date(2026, 12, 4, tc.h, tc.m, tc.s, 0, time.UTC), Resolver: resolver})
		require.NoError(t, err)
		require.InDelta(t, .6*tc.factor, cost.ActualCost, 1e-12)
	}
}

func TestUpstreamChannelRecordUsageSyncAndStream(t *testing.T) {
	for _, retiredFlag := range []bool{false, true} {
		for _, stream := range []bool{false, true} {
			ch := plazaPricedChannel(1, "billing", []int64{10}, PlatformOpenAI, "gpt-6-astra")
			ch.FeaturesConfig = map[string]any{channelCustomBillingKey: retiredFlag}
			ch.ModelPricing[0].InputPrice = testPtrFloat64(20e-6)
			ch.ModelPricing[0].TimePricing = &ChannelTimePricing{Timezone: "UTC", Periods: []ChannelTimePricingPeriod{{StartTime: "09:00", EndTime: "12:00", Multiplier: 2}}}
			logs := &openAIRecordUsageLogRepoStub{inserted: true}
			users := &openAIRecordUsageUserRepoStub{}
			svc := newOpenAIRecordUsageServiceForTest(logs, users, &openAIRecordUsageSubRepoStub{}, nil)
			cs := newTestChannelService(makeStandardRepo(ch, map[int64]string{10: PlatformOpenAI}))
			svc.resolver = NewModelPricingResolver(cs, NewBillingService(&config.Config{}, nil))
			err := svc.RecordUsage(WithResolvedTargetPlatform(context.Background(), PlatformOpenAI), &OpenAIRecordUsageInput{
				Result: &OpenAIForwardResult{RequestID: "upstream-restored", Model: "gpt-6-astra", Stream: stream, Usage: OpenAIUsage{InputTokens: 1000}},
				APIKey: &APIKey{ID: 1, GroupID: i64p(10), Group: &Group{ID: 10, Platform: PlatformOpenAI, RateMultiplier: .3}},
				User:   &User{ID: 2}, Account: &Account{ID: 3, Platform: PlatformOpenAI},
				PricingAt: time.Date(2026, 12, 4, 9, 0, 0, 0, time.UTC),
			})
			require.NoError(t, err)
			require.NotNil(t, logs.lastLog)
			require.InDelta(t, .012, logs.lastLog.ActualCost, 1e-12)
			require.InDelta(t, .012, users.lastAmount, 1e-12)
		}
	}
}
