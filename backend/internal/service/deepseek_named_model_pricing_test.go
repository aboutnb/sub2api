//go:build unit

package service

import (
	"context"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestDeepSeekNamedModelAdmissionKeepsExplicitRestrictions(t *testing.T) {
	for _, kind := range []string{"tts", "ocr", "asr", "search", "fetch"} {
		model := "deepseek-" + kind
		account := &Account{Platform: PlatformDeepseek, Type: AccountTypeAPIKey}
		require.True(t, supportsOpenAIRequestModelForCapability(account, model, false, OpenAIEndpointCapabilityDeepSeekTools))
		require.False(t, supportsOpenAIRequestModelForCapability(account, model, false, OpenAIEndpointCapabilityChatCompletions))
		account.Credentials = map[string]any{"model_mapping": map[string]any{"deepseek-flash": "deepseek-flash"}}
		require.False(t, supportsOpenAIRequestModelForCapability(account, model, false, OpenAIEndpointCapabilityDeepSeekTools))
	}
}

func TestDeepSeekModelPricesDoNotOverwriteToolLabelPrices(t *testing.T) {
	ctx := context.Background()
	for _, kind := range []string{"tts", "ocr", "asr", "search", "fetch"} {
		t.Run(kind, func(t *testing.T) {
			model, label := "deepseek-"+kind, "deepseek-tools-"+kind
			modelPrice, toolPrice := 2.0, 9.0
			cards := []ChannelModelPricing{
				{Platform: PlatformDeepseek, Models: []string{model}, BillingMode: BillingModePerRequest, PerRequestPrice: &modelPrice},
				{Platform: PlatformDeepseek, Models: []string{label}, BillingMode: BillingModePerRequest, PerRequestPrice: &toolPrice},
			}
			_, resolver := newTokenCostTestEnv(t, PlatformDeepseek, cards, nil)
			group := &Group{ID: 100, Platform: PlatformDeepseek, RateMultiplier: .3}
			require.InDelta(t, .6, CalculateDeepSeekToolCost(ctx, resolver, group, model, 1, .3).ActualCost, 1e-12)
			require.InDelta(t, 2.7, CalculateDeepSeekToolCost(ctx, resolver, group, label, 1, .3).ActualCost, 1e-12)
			group.ModelPricing = []ChannelModelPricing{{Models: []string{model}, BillingMode: BillingModePerRequest, PerRequestPrice: f64p(0)}}
			require.Zero(t, CalculateDeepSeekToolCost(ctx, resolver, group, model, 1, .3).ActualCost)
		})
	}
}
