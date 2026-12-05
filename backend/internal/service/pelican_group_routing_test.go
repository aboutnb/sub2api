//go:build unit

package service

import (
	"context"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

func TestPelicanGroupRoutingHonorsMappingsWithoutChangingUserPassthrough(t *testing.T) {
	for _, mode := range []string{"legacy", "load-batch", "advanced"} {
		t.Run(mode, func(t *testing.T) {
			resetOpenAIAdvancedSchedulerSettingCacheForTest()
			defer resetOpenAIAdvancedSchedulerSettingCacheForTest()
			cfg := &config.Config{}
			cfg.Gateway.Scheduling.LoadBatchEnabled = mode == "load-batch"
			svc := &OpenAIGatewayService{
				accountRepo: schedulerTestOpenAIAccountRepo{accounts: passthroughModelFilterAccounts(true, 2)},
				cfg:         cfg, cache: &schedulerTestGatewayCache{},
				concurrencyService: NewConcurrencyService(schedulerTestConcurrencyCache{}),
			}
			if mode == "advanced" {
				svc.rateLimitService = newOpenAIAdvancedSchedulerRateLimitService("true")
			}
			group := &Group{ID: 17, Platform: PlatformOpenAI}
			ordinary, _, err := svc.SelectAccountWithSchedulerForCapability(context.Background(), &group.ID, "", "", "gpt-6.1-sol", map[int64]struct{}{2: {}}, OpenAIUpstreamTransportAny, OpenAIEndpointCapabilityChatCompletions, false, false, true, PlatformOpenAI)
			require.NoError(t, err)
			require.Equal(t, int64(1), ordinary.Account.ID)
			if ordinary.ReleaseFunc != nil {
				ordinary.ReleaseFunc()
			}
			router := &gatewayPelicanGroupRouter{openai: svc}
			route, err := router.route(context.Background(), group, "gpt-6.1-sol", nil)
			require.NoError(t, err)
			defer route.release()
			require.Equal(t, int64(2), route.account.ID)
			_, err = router.route(context.Background(), group, "gpt-6.1-sol", map[int64]struct{}{2: {}})
			require.Error(t, err, "excluded eligible account must not fall back to an unmapped model")
		})
	}
}

func TestPelicanGroupMappingEligibility(t *testing.T) {
	ctx := context.WithValue(context.Background(), pelicanGroupTestRoutingKey{}, true)
	for _, tc := range []struct {
		name    string
		mapping map[string]any
		model   string
		allowed bool
	}{
		{"empty", nil, "gpt-6.1-sol", true},
		{"exact", map[string]any{"gpt-6.1-sol": "target"}, "gpt-6.1-sol", true},
		{"wildcard", map[string]any{"gpt-*": "target"}, "gpt-6.1-sol", true},
		{"target is not source", map[string]any{"alias": "gpt-6.1-sol"}, "gpt-6.1-sol", false},
		{"unmapped", map[string]any{"qwen": "qwen"}, "gpt-6.1-sol", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			account := &Account{Platform: PlatformOpenAI, Type: AccountTypeAPIKey,
				Credentials: map[string]any{"model_mapping": tc.mapping},
				Extra:       map[string]any{"openai_passthrough": true}}
			svc := &GatewayService{}
			require.True(t, svc.isModelSupportedByAccountWithContext(context.Background(), account, tc.model))
			require.Equal(t, tc.allowed, svc.isModelSupportedByAccountWithContext(ctx, account, tc.model))
		})
	}
}
