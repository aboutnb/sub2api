//go:build unit

package service

import (
	"context"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

func cnyChannelFixture() Channel {
	return Channel{ID: 1, Name: "yuan", Status: StatusActive, GroupIDs: []int64{10},
		FeaturesConfig: map[string]any{"billing_currency": "CNY"},
		ModelPricing: []ChannelModelPricing{{Platform: PlatformDeepseek, Models: []string{"deepseek-chat"}, BillingMode: BillingModeToken,
			InputPrice: testPtrFloat64(10e-6), OutputPrice: testPtrFloat64(20e-6),
			CacheWritePrice: testPtrFloat64(0), CacheReadPrice: testPtrFloat64(1e-6),
			TimePricing: peakValleyTestSchedule(),
		}},
	}
}

func TestChannelCurrencyValidationAndLegacyUpdate(t *testing.T) {
	ch := cnyChannelFixture()
	require.NoError(t, validateChannelCurrency(&ch))
	ch.ModelPricing[0].InputPrice = nil
	require.ErrorContains(t, validateChannelCurrency(&ch), "input_price")
	ch.FeaturesConfig["billing_currency"] = "EUR"
	require.ErrorContains(t, validateChannelCurrency(&ch), "USD or CNY")
	ch.FeaturesConfig = nil
	require.Equal(t, "USD", ch.BillingCurrency())
	require.NoError(t, validateChannelCurrency(&ch))
	ch = cnyChannelFixture()
	svc := &ChannelService{}
	require.NoError(t, svc.applyUpdateInput(context.Background(), &ch, &UpdateChannelInput{FeaturesConfig: map[string]any{"other": true}}))
	require.Equal(t, "CNY", ch.BillingCurrency())
	require.NoError(t, svc.applyUpdateInput(context.Background(), &ch, &UpdateChannelInput{FeaturesConfig: map[string]any{"billing_currency": "USD"}}))
	require.Equal(t, "USD", ch.BillingCurrency())
}

func TestCNYPeakValleyRecordUsage(t *testing.T) {
	loc, err := time.LoadLocation("Asia/Shanghai")
	require.NoError(t, err)
	for _, stream := range []bool{false, true} {
		for _, hour := range []int{1, 2, 22} {
			ch := cnyChannelFixture()
			logs := &openAIRecordUsageLogRepoStub{inserted: true}
			users := &openAIRecordUsageUserRepoStub{}
			svc := newOpenAIRecordUsageServiceForTest(logs, users, &openAIRecordUsageSubRepoStub{}, nil)
			cs := newTestChannelService(makeStandardRepo(ch, map[int64]string{10: PlatformDeepseek}))
			svc.resolver = NewModelPricingResolver(cs, NewBillingService(&config.Config{}, nil))
			ctx := WithResolvedTargetPlatform(context.Background(), PlatformDeepseek)
			err := svc.RecordUsage(ctx, &OpenAIRecordUsageInput{
				Result: &OpenAIForwardResult{RequestID: "cny-peak-valley", Model: "deepseek-chat", Stream: stream, Usage: OpenAIUsage{InputTokens: 1000, OutputTokens: 500}},
				APIKey: &APIKey{ID: 1, GroupID: i64p(10), Group: &Group{ID: 10, Platform: PlatformDeepseek, RateMultiplier: .3}},
				User:   &User{ID: 2}, Account: &Account{ID: 3, Platform: PlatformDeepseek},
				PricingAt: time.Date(2026, 11, 30, hour, 0, 0, 0, loc),
			})
			require.NoError(t, err)
			rate := 1.2
			if hour == 2 {
				rate = .8
			}
			want := (1000*10e-6 + 500*20e-6) * .3 * rate
			require.NotNil(t, logs.lastLog)
			require.InDelta(t, want, logs.lastLog.ActualCost, 1e-12)
			require.InDelta(t, want, users.lastAmount, 1e-12)
		}
	}
}

func TestChannelCNYBillingPlazaAndReservation(t *testing.T) {
	ch := cnyChannelFixture()
	cs := newTestChannelService(makeStandardRepo(ch, map[int64]string{10: PlatformDeepseek}))
	bs := NewBillingService(&config.Config{}, nil)
	r := NewModelPricingResolver(cs, bs)
	g := &Group{ID: 10, Platform: PlatformDeepseek, RateMultiplier: 0.3, LongContextPricingEnabled: true}
	ctx := WithResolvedTargetPlatform(context.Background(), PlatformDeepseek)
	loc, err := time.LoadLocation("Asia/Shanghai")
	require.NoError(t, err)
	for _, tc := range []struct {
		hour int
		rate float64
	}{{1, 1.2}, {2, 0.8}, {22, 1.2}} {
		at := time.Date(2026, 11, 30, tc.hour, 0, 0, 0, loc)
		resolved := r.Resolve(ctx, PricingInput{Model: "deepseek-chat", Group: g, GroupID: &g.ID})
		require.Equal(t, "CNY", resolved.channelPricing.BillingCurrency)
		require.Equal(t, 10e-6, resolved.BasePricing.InputPricePerToken)
		require.Zero(t, resolved.BasePricing.CacheCreationPricePerToken)
		cost, err := bs.CalculateTokenCostForRequest(TokenCostRequest{Ctx: ctx, Model: "deepseek-chat", Group: g,
			Tokens: UsageTokens{InputTokens: 1000000}, RateMultiplier: .3, PricingAt: at, Resolver: r, Resolved: resolved})
		require.NoError(t, err)
		require.InDelta(t, 3*tc.rate, cost.ActualCost, 1e-9, "yuan numbers must not be divided by an exchange rate")
		key := &APIKey{User: &User{ID: 1}, GroupID: &g.ID, Group: g}
		for _, contextKey := range []any{openAIPricingAtCtxKey{}, gatewayTokenRequestPricingAtCtxKey{}} {
			frozen := context.WithValue(ctx, contextKey, at)
			estimate, ok := (inflightEstimateDeps{resolver: r}).estimate(frozen, key, InflightEstimateRequest{Model: "deepseek-chat", BodyBytes: 4000, MaxTokens: 500})
			require.True(t, ok)
			require.InDelta(t, (1000*10e-6+500*20e-6)*.3*tc.rate, estimate, 1e-12)
		}
	}
	// Legacy user exemptions and group cards retain their existing precedence.
	defaultPrice := r.Resolve(ctx, PricingInput{Model: "deepseek-chat", Group: g, GroupID: &g.ID, User: &User{DefaultModelPricing: true}})
	require.NotEqual(t, PricingSourceChannel, defaultPrice.Source)
	g.ModelPricing = []ChannelModelPricing{{Models: []string{"deepseek-chat"}, InputPrice: testPtrFloat64(4e-6)}}
	groupPrice := r.Resolve(ctx, PricingInput{Model: "deepseek-chat", Group: g, GroupID: &g.ID})
	require.Equal(t, PricingSourceGroup, groupPrice.Source)
	require.Equal(t, 4e-6, groupPrice.BasePricing.InputPricePerToken)
	g.ModelPricing = nil
	plaza := &ModelPlazaService{resolver: r, billingService: bs}
	m := PlazaModel{Name: "deepseek-chat", Platform: PlatformDeepseek}
	plaza.fillDisplayPricing(ctx, &m, g)
	plaza.fillChannelCurrency(ctx, &m, g)
	require.Equal(t, "CNY", m.OfficialCurrency)
	require.Equal(t, 10e-6, *m.OfficialPricing.InputPrice)
	require.InDelta(t, 10e-6, *m.Pricing.InputPrice, 1e-12)
	require.Len(t, m.TimePricing.Periods, 2)
	// Explicit CNY cards also work without a catalog entry and never inherit USD TTL prices.
	card := ch.ModelPricing[0].Clone()
	card.BillingCurrency = "CNY"
	price, err := bs.GetModelPricingWithChannel("unknown-yuan-model", &card)
	require.NoError(t, err)
	require.Equal(t, 10e-6, price.InputPricePerToken)
	require.Zero(t, price.CacheCreation1hPrice)
}
