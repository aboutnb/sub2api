package service

import (
	"context"
	"github.com/stretchr/testify/require"
	"testing"
	"time"
)

func TestDeepSeekToolPricingUnitsAndExactMatching(t *testing.T) {
	wildcard, free := 99.0, 0.0
	group := &Group{ModelPricing: []ChannelModelPricing{
		{Models: []string{"deepseek-*"}, BillingMode: BillingModePerRequest, PerRequestPrice: &wildcard},
		{Models: []string{DeepSeekToolsLabelOCR}, BillingMode: BillingModePerRequest, PerRequestPrice: &free},
	}}
	ctx := context.Background()
	require.Equal(t, 0.01, CalculateDeepSeekToolCost(ctx, nil, group, DeepSeekToolsLabelSearch, 2, 1).ActualCost)
	require.Zero(t, CalculateDeepSeekToolCost(ctx, nil, group, DeepSeekToolsLabelOCR, 100, 1).ActualCost)
	require.Equal(t, 150.0, CalculateDeepSeekToolCost(ctx, nil, nil, DeepSeekToolsLabelTTS, 1, 0.5).ActualCost)
	require.Equal(t, 0.39, CalculateDeepSeekToolCost(ctx, nil, nil, DeepSeekToolsLabelASR, 0.5, 1).ActualCost)
	require.Equal(t, 5, DeepSeekTTSBillableCharacters("你好a"))
}

func TestDeepSeekDefaultUserDoesNotUseGroupPrice(t *testing.T) {
	price := 10.0
	svc := &OpenAIGatewayService{}
	key := &APIKey{User: &User{DefaultModelPricing: true}, Group: &Group{SearchPricePer1k: &price}}
	result := &OpenAIForwardResult{Model: DeepSeekToolsLabelSearch, FixedToolBilling: true, WebSearchCalls: 1}
	cost, err := svc.calculateOpenAIRecordUsageCost(context.Background(), result, key, []string{result.Model}, 1, 1, 1, 1, UsageTokens{}, "", nil, false, time.Time{})
	require.NoError(t, err)
	require.Equal(t, 0.005, cost.ActualCost)
}

func TestDeepSeekToolsCatalogPlazaAndSettlementUseNativeUnits(t *testing.T) {
	bs := NewBillingService(nil, nil)
	resolver := NewModelPricingResolver(nil, bs)
	plaza := &ModelPlazaService{billingService: bs, resolver: resolver}
	group := &Group{ID: 1, Platform: PlatformDeepseek, RateMultiplier: .3}
	for model, price := range map[string]float64{
		"deepseek-search": .005, "deepseek-fetch": .005, "deepseek-ocr": .0015, "deepseek-tts": 300, "deepseek-asr": .78,
		DeepSeekToolsLabelSearch: .005, DeepSeekToolsLabelFetch: .005,
		DeepSeekToolsLabelOCR: .0015, DeepSeekToolsLabelTTS: 300, DeepSeekToolsLabelASR: .78,
	} {
		t.Run(model, func(t *testing.T) {
			_, err := bs.GetModelPricing(model)
			require.ErrorIs(t, err, ErrModelPricingUnavailable, "tools must never fall back to token prices")
			m := &PlazaModel{Name: model, Platform: PlatformDeepseek}
			plaza.fillDefaultPricing(context.Background(), m)
			plaza.fillDisplayPricing(context.Background(), m, group)
			official := plaza.lookupOfficialPricing(context.Background(), model, map[string]*PlazaOfficialPricing{})
			require.Equal(t, price, *official.PerRequestPrice)
			require.Nil(t, official.InputPrice)
			require.Equal(t, price, *m.DefaultPricing.PerRequestPrice)
			require.Equal(t, price, *m.Pricing.PerRequestPrice)
			for _, units := range []float64{0, .5, 1, 1000} {
				cost := CalculateDeepSeekToolCost(context.Background(), resolver, group, model, units, .3)
				require.InDelta(t, units*price*.3, cost.ActualCost, 1e-10)
			}
		})
	}
}
