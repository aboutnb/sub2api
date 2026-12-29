//go:build unit

package service

import (
	"context"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

func TestDomesticBalancePricingCatalogAndUnifiedBilling(t *testing.T) {
	// Simulate a remote USD catalog taking precedence over the bundled file.
	catalog := mustCatalogFromJSON(`{
		"glm-5.2":{"input_cost_per_token":0.0000014,"output_cost_per_token":0.0000044,"cache_read_input_token_cost":0.00000026},
		"kimi-k3":{"input_cost_per_token":0.000003,"output_cost_per_token":0.000015,"cache_read_input_token_cost":0.0000003},
		"k3.1-pro":{"input_cost_per_token":0.000002,"output_cost_per_token":0.000010},
		"k3.1-pro-highspeed":{"input_cost_per_token":0.000004,"output_cost_per_token":0.000020},
		"kimi-for-coding-highspeed":{"input_cost_per_token":0.0000019,"output_cost_per_token":0.000008},
		"glm-5.3-flashx-legal":{"input_cost_per_token":0.00000037,"output_cost_per_token":0.00000125},
		"minimax-m4":{"input_cost_per_token":0.0000007,"output_cost_per_token":0.0000028},
		"gpt-5.4-mini":{"input_cost_per_token":0.00000075,"output_cost_per_token":0.0000045}
	}`)
	bs := NewBillingService(&config.Config{}, catalog)
	resolver := NewModelPricingResolver(nil, bs)
	for _, tc := range []struct {
		model                string
		input, output, cache float64
	}{
		{"deepseek-v4-pro", 4.5, 13.5, .15},
		{"glm-5.2", 8, 28, 2},
		{"kimi-k3", 20, 100, 2},
		{"k3.1-pro", 13, 68, 1.3},
		{"k3.1-pro-highspeed", 26, 136, 1.3},
		{"kimi-for-coding-highspeed", 13, 54, 2.6},
		{"glm-5.3-flashx-legal", 2, 7, .57},
		{"minimax-m4", 5, 20, .3},
		{"Qwen/Qwen3-Embedding-8B", .28, 0, 0},
		{"gpt-5.4-mini", .75, 4.5, 0},
	} {
		t.Run(tc.model, func(t *testing.T) {
			p, err := bs.GetModelPricing(tc.model)
			require.NoError(t, err)
			require.InDelta(t, tc.input, p.InputPricePerToken*1e6, 1e-12)
			require.InDelta(t, tc.output, p.OutputPricePerToken*1e6, 1e-12)
			for _, rate := range []float64{0, .3, 1} {
				for _, tokens := range []UsageTokens{{InputTokens: 1000}, {OutputTokens: 1000}, {CacheReadTokens: 1000}} {
					cost, err := bs.CalculateCostUnified(CostInput{
						Ctx: context.Background(), Model: tc.model, Tokens: tokens, RateMultiplier: rate,
						Resolver: resolver, PricingAt: time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC),
					})
					require.NoError(t, err)
					want := (float64(tokens.InputTokens)*tc.input + float64(tokens.OutputTokens)*tc.output + float64(tokens.CacheReadTokens)*tc.cache) / 1e6
					require.InDelta(t, want*rate, cost.ActualCost, 1e-12)
				}
			}
		})
	}
}

func TestDomesticBalancePricingContextCacheAndPriority(t *testing.T) {
	bs := newTestBillingService()
	for _, tc := range []struct {
		model                string
		tokens               int
		input, output, cache float64
	}{
		{"glm-5.1", 31999, 6, 24, 1.3},
		{"glm-5.1", 32000, 8, 28, 2},
		{"minimax-m3", 512000, 2.1, 8.4, .42},
		{"minimax-m3", 512001, 4.2, 16.8, .84},
	} {
		p, err := bs.GetModelPricing(tc.model)
		require.NoError(t, err)
		cost := bs.computeTokenBreakdown(p, UsageTokens{InputTokens: tc.tokens - 100, OutputTokens: 100, CacheReadTokens: 100}, .3, "", true)
		require.InDelta(t, float64(tc.tokens-100)*tc.input/1e6, cost.InputCost, 1e-12)
		require.InDelta(t, 100*tc.output/1e6, cost.OutputCost, 1e-12)
		require.InDelta(t, 100*tc.cache/1e6, cost.CacheReadCost, 1e-12)
	}
	p, err := bs.GetModelPricing("minimax-m3")
	require.NoError(t, err)
	cost := bs.computeTokenBreakdown(p, UsageTokens{InputTokens: 1000}, .3, "priority", false)
	require.InDelta(t, 1000*2.1e-6*1.5*.3, cost.ActualCost, 1e-12)
}

func TestDomesticBalancePricingPreservesOperatorOverrides(t *testing.T) {
	catalog := newPricingServiceWithOverride(t, `{"glm-5.1":{
		"input_cost_per_token":0,"cache_read_input_token_cost":0.000009,
		"long_context_input_token_threshold":0}}`)
	data, err := catalog.parsePricingData([]byte(`{"glm-5.1":{
		"input_cost_per_token":0.0000014,"output_cost_per_token":0.0000044}}`))
	require.NoError(t, err)
	catalog.pricingData = data
	bs := NewBillingService(&config.Config{}, catalog)
	p, err := bs.GetModelPricing("glm-5.1")
	require.NoError(t, err)
	require.Zero(t, p.InputPricePerToken)
	require.Zero(t, p.LongContextInputThreshold)
	require.InDelta(t, 9e-6, p.CacheReadPricePerToken, 1e-15)
	require.InDelta(t, 24e-6, p.OutputPricePerToken, 1e-15)
	custom := &ModelPricing{InputPricePerToken: 11e-6, OutputPricePerToken: 42e-6, CacheReadPricePerToken: 3e-6}
	resolved := channelTimeResolvedForTest(custom, nil)
	cost, err := bs.CalculateCostUnified(CostInput{
		Model: "glm-5.1", Tokens: UsageTokens{InputTokens: 1000}, RateMultiplier: .3,
		Resolver: &ModelPricingResolver{}, Resolved: resolved,
		PricingAt: time.Date(2026, 12, 4, 1, 0, 0, 0, time.UTC),
	})
	require.NoError(t, err)
	require.InDelta(t, 1000*11e-6*.3*2, cost.ActualCost, 1e-12)
	require.Equal(t, custom, resolved.BasePricing, "do not mutate operator cards")
}

func TestDomesticBalancePricingAliasesAndIsolation(t *testing.T) {
	bs := newTestBillingService()
	for _, name := range []string{" GLM-5.2 ", "zai/glm-5.2-20261001", "moonshot/k3-256k", "MiniMax-M4",
		"k3.1-pro", "moonshot/K3.1-PRO-HIGHSPEED", "kimi-for-coding-highspeed", "glm-5.3-flashx-legal"} {
		_, ok := domesticBalancePricing(name)
		require.True(t, ok, name)
		require.True(t, bs.HasIdentifiedPositiveTokenPricing(name), name)
	}
	for _, name := range []string{"glm-unknown", "qwen-unknown", "kimi-k30", "k3.1-pro-preview", "gpt-5.4"} {
		_, ok := domesticBalancePricing(name)
		require.False(t, ok, name)
	}
	before := &ModelPricing{InputPricePerToken: .3e-6, OutputPricePerToken: 1.2e-6}
	after := applyDomesticBalancePricing("minimax-m3", before)
	require.InDelta(t, .3e-6, before.InputPricePerToken, 1e-15)
	require.Equal(t, after, applyDomesticBalancePricing("minimax-m3", after), "normalization is idempotent")
}

func TestDomesticBalancePricingExplicitZeroAlias(t *testing.T) {
	catalog := newPricingServiceWithOverride(t, `{"k3.1-pro":{"input_cost_per_token":0,"output_cost_per_token":0}}`)
	data, err := catalog.parsePricingData([]byte(`{"k3.1-pro":{"input_cost_per_token":0.000002,"output_cost_per_token":0.000010}}`))
	require.NoError(t, err)
	catalog.pricingData = data
	bs := NewBillingService(&config.Config{}, catalog)
	require.True(t, bs.HasIdentifiedTokenPricing("k3.1-pro"))
	require.False(t, bs.HasIdentifiedPositiveTokenPricing("k3.1-pro"))
}

func TestDomesticBalancePricingCatalogAliasOverrides(t *testing.T) {
	catalog := newPricingServiceWithOverride(t, `{
		"glm-5.1":{"input_cost_per_token":0,"cache_read_input_token_cost":0.000009},
		"alias-a":{"output_cost_per_token":0,"cache_read_input_token_cost":null}
	}`)
	data, err := catalog.parsePricingData([]byte(`{
		"glm-5.1":{"input_cost_per_token":0.0000014,"output_cost_per_token":0.0000044},
		"alias-a":{"alias_of":"glm-5.1"},
		"alias-b":{"alias_of":"glm-5.1"},
		"alias-c":{"alias_of":"alias-a"}
	}`))
	require.NoError(t, err)
	catalog.pricingData = data
	bs := NewBillingService(&config.Config{}, catalog)
	for _, name := range []string{"glm-5.1", "alias-b", "alias-a", "alias-c"} {
		wantOutput, wantCache := 24e-6, 9e-6
		if name == "alias-a" || name == "alias-c" {
			wantOutput, wantCache = 0, 1.3e-6
		}
		p, err := bs.GetModelPricing(name)
		require.NoError(t, err)
		require.Zero(t, p.InputPricePerToken, name)
		require.InDelta(t, wantOutput, p.OutputPricePerToken, 1e-15, name)
		require.InDelta(t, wantCache, p.CacheReadPricePerToken, 1e-15, name)
		models := []SupportedModel{{Name: name}}
		fillGlobalPricingFallback(catalog, models)
		require.NotNil(t, models[0].Pricing)
		require.InDelta(t, wantCache, *models[0].Pricing.CacheReadPrice, 1e-15, name)
	}
}

func TestDomesticBalancePricingPlazaScheduleMatchesBilling(t *testing.T) {
	bs := newTestBillingService()
	r := NewModelPricingResolver(nil, bs)
	for _, tc := range []struct {
		model                string
		input, output, cache float64
	}{
		{"deepseek-v4-pro", 4.5, 13.5, .15},
		{"glm-5.1", 6, 24, 1.3},
		{"kimi-k3", 20, 100, 2},
		{"minimax-m3", 2.1, 8.4, .42},
	} {
		s, err := bs.ResolveContextPricingSchedule(context.Background(), r, ContextPricingScheduleInput{Model: tc.model, CatalogOnly: true})
		require.NoError(t, err)
		require.NotEmpty(t, s.Tiers)
		require.InDelta(t, tc.input/1e6, *s.Tiers[0].Input, 1e-14)
		require.InDelta(t, tc.output/1e6, *s.Tiers[0].Output, 1e-14)
		require.InDelta(t, tc.cache/1e6, *s.Tiers[0].CacheRead, 1e-14)
	}
	s, err := bs.ResolveContextPricingSchedule(context.Background(), r, ContextPricingScheduleInput{Model: "glm-5.1", CatalogOnly: true})
	require.NoError(t, err)
	require.Len(t, s.Tiers, 2)
	require.InDelta(t, 2e-6, *s.Tiers[1].CacheRead, 1e-14)
}

func TestDomesticBalancePricingAvailableChannels(t *testing.T) {
	catalog := mustCatalogFromJSON(`{"kimi-k3":{"input_cost_per_token":0.000003,"output_cost_per_token":0.000015,"cache_read_input_token_cost":0.0000003}}`)
	models := []SupportedModel{{Name: "kimi-k3"}, {Name: "kimi-k3", Pricing: &ChannelModelPricing{InputPrice: testPtrFloat64(9e-6)}}}
	fillGlobalPricingFallback(catalog, models)
	require.InDelta(t, 20e-6, *models[0].Pricing.InputPrice, 1e-15)
	require.InDelta(t, 100e-6, *models[0].Pricing.OutputPrice, 1e-15)
	require.InDelta(t, 9e-6, *models[1].Pricing.InputPrice, 1e-15)
	require.InDelta(t, 3e-6, catalog.GetModelPricing("kimi-k3").InputCostPerToken, 1e-15, "shared raw catalog is immutable")
}
