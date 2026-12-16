//go:build unit

package service

import (
	"context"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestProviderRefusalBilling(t *testing.T) {
	const ds = `{"error":{"message":"Content Exists Risk"},"usage":{"prompt_tokens":1000}}`
	const grok = `{"error":{"message":"Failed check: SAFETY_CHECK_TYPE"}}`
	for _, tc := range []struct {
		name, platform, mode, body string
		status                     int
		amount                     float64
	}{
		{"default", PlatformDeepseek, "", ds, 400, 0},
		{"metered", PlatformDeepseek, "usage", ds, 400, 0.00005},
		{"missing usage", PlatformGrok, "usage", grok, 403, 0},
		{"fixed subscription", PlatformGrok, "fixed", grok, 403, 0.1},
		{"fixed ignores tokens", PlatformDeepseek, "fixed", ds, 400, 0.1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			logs := &openAIRecordUsageLogRepoStub{inserted: true}
			users := &openAIRecordUsageUserRepoStub{}
			svc := newOpenAIRecordUsageServiceForTest(logs, users, &openAIRecordUsageSubRepoStub{}, nil)
			svc.resolver = NewModelPricingResolver(nil, svc.billingService)
			model := tc.platform + "-test"
			cache, inputPrice := 1e-7, 1e-6
			group := &Group{ID: 1, Platform: tc.platform, RateMultiplier: 0.5, RefusalBillingMode: tc.mode, RefusalPrice: 0.1, ModelPricing: []ChannelModelPricing{{Models: []string{model}, BillingMode: BillingModeToken, InputPrice: &inputPrice, OutputPrice: &inputPrice, CacheReadPrice: &cache}}}
			in := providerClaudeRecordUsageInput(tc.platform, model, group, OpenAIUsage{})
			if tc.mode == "fixed" {
				group.SubscriptionType = "subscription"
				in.Subscription = &UserSubscription{ID: 18}
			}
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			in.Result = providerRefusal(c, in.Account, &http.Response{StatusCode: tc.status, Header: http.Header{"X-Request-Id": {"test-refusal"}}}, []byte(tc.body), []byte(`{"stream":true}`), model, model, model)
			require.NotNil(t, in.Result)
			require.True(t, in.Result.Stream)
			require.Equal(t, tc.status, w.Code)
			require.NoError(t, svc.RecordUsage(context.Background(), in))
			require.Equal(t, 1, logs.calls)
			require.Equal(t, RequestTypeCyberBlocked, logs.lastLog.RequestType)
			require.InDelta(t, tc.amount, logs.lastLog.ActualCost, 1e-12)
			if tc.amount == 0 {
				require.Zero(t, users.deductCalls)
			} else {
				require.Equal(t, 1, users.deductCalls)
				require.InDelta(t, tc.amount, users.lastAmount, 1e-12)
			}
			if tc.mode == "fixed" {
				require.Nil(t, logs.lastLog.SubscriptionID)
				require.Equal(t, 1.0, logs.lastLog.RateMultiplier)
			}
		})
	}
}
func TestProviderRefusalDuplicate(t *testing.T) {
	repo := &simpleModeUsageBillingRepoStub{}
	p := &postUsageBillingParams{
		Cost: refusalCost(&Group{RefusalBillingMode: "fixed", RefusalPrice: 0.1}, OpenAIUsage{}, nil),
		User: &User{ID: 7}, APIKey: &APIKey{ID: 13}, Account: &Account{ID: 9, Type: AccountTypeAPIKey},
	}
	for _, expected := range []bool{true, false} {
		applied, err := applyUsageBilling(context.Background(), "refusal-42", nil, p, &billingDeps{deferredService: &DeferredService{}}, repo)
		require.NoError(t, err)
		require.Equal(t, expected, applied)
	}
	require.Len(t, repo.seen, 1)
	require.Equal(t, 0.1, repo.cmds[0].BalanceCost)
	require.Zero(t, repo.cmds[0].SubscriptionCost)
}

func TestProviderRefusalExclusions(t *testing.T) {
	for _, p := range []string{PlatformGrok, PlatformDeepseek, PlatformOpenAI} {
		for _, status := range []int{400, 403, 429, 500} {
			for _, msg := range []string{"invalid key", "rate limit", "invalid request", "SAFETY_CHECK_TYPE not found", "request referenced Content Exists Risk"} {
				_, ok := providerRefusalUsage(p, status, []byte(`{"error":{"message":"`+msg+`"}}`))
				require.False(t, ok)
			}
		}
	}
	for _, price := range []float64{0, -1, math.NaN(), math.Inf(1), 1e-9, 1e10} {
		_, _, err := normalizeRefusalBilling("fixed", price)
		require.Error(t, err)
	}
	_, _, err := normalizeRefusalBilling("invalid", 1)
	require.Error(t, err)
}
