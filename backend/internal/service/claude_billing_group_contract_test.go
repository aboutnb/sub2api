package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

// Unlike the reference fork's catalogue rebasing, this branch treats group
// cards as deliberate administrator prices. The selected request group owns
// both the price and multiplier, regardless of the account's other groups.
func TestClaudeBillingKeepsSelectedGroupAndDefaultUserContract(t *testing.T) {
	for _, platform := range []string{PlatformOpenAI, PlatformAnthropic, PlatformComposite} {
		for _, useDefault := range []bool{false, true} {
			t.Run(platform+map[bool]string{false: "/custom", true: "/default"}[useDefault], func(t *testing.T) {
				logs := &openAIRecordUsageLogRepoStub{inserted: true}
				bills := &openAIRecordUsageBillingRepoStub{}
				svc := newOpenAIRecordUsageServiceWithBillingRepoForTest(logs, bills, nil, nil, nil)
				svc.resolver = NewModelPricingResolver(nil, svc.billingService)
				model := "claude-sonnet-4-5"
				group := &Group{ID: 12, Platform: platform, RateMultiplier: .5, ModelPricing: []ChannelModelPricing{{
					Models: []string{model}, BillingMode: BillingModeToken, InputPrice: f64p(.00002), OutputPrice: f64p(.00004),
				}}}
				user := &User{ID: 2, DefaultModelPricing: useDefault}
				key := &APIKey{ID: 3, Group: group, GroupID: &group.ID, User: user}
				account := &Account{ID: 4, Platform: PlatformAnthropic, Type: AccountTypeAPIKey, GroupIDs: []int64{99, 12}}
				result := &OpenAIForwardResult{RequestID: "claude-group-contract", Model: model, Usage: OpenAIUsage{InputTokens: 1000, OutputTokens: 100}}
				require.NoError(t, svc.RecordUsage(context.Background(), &OpenAIRecordUsageInput{Result: result, APIKey: key, User: user, Account: account}))
				expected := .012
				if useDefault {
					cost, err := svc.billingService.CalculateCost(model, UsageTokens{InputTokens: 1000, OutputTokens: 100}, .5)
					require.NoError(t, err)
					expected = cost.ActualCost
				}
				require.InDelta(t, expected, bills.lastCmd.BalanceCost, 1e-10)
				require.Equal(t, group.ID, *logs.lastLog.GroupID)
				require.Equal(t, .5, logs.lastLog.RateMultiplier)
				require.Equal(t, group, key.Group, "billing must not mutate the authorization group")
			})
		}
	}
}
