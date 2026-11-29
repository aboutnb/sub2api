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
