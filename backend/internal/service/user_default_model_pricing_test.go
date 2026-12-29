//go:build unit

package service

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

func TestUserDefaultModelPricingBilling(t *testing.T) {
	ctx := context.Background()
	bs, resolver := newTokenCostTestEnv(t, PlatformGemini, []ChannelModelPricing{{
		Platform: PlatformGemini, Models: []string{"gemini-2.5-pro"}, BillingMode: BillingModeToken,
		InputPrice: testPtrFloat64(10e-6), OutputPrice: testPtrFloat64(40e-6),
	}}, geminiCatalogStub())
	group := &Group{ID: 100, Platform: PlatformGemini, ModelPricing: []ChannelModelPricing{{
		Models: []string{"gemini-2.5-pro"}, BillingMode: BillingModeToken,
		InputPrice: testPtrFloat64(20e-6), OutputPrice: testPtrFloat64(80e-6),
	}}}
	tokens := UsageTokens{InputTokens: 1000, OutputTokens: 100}
	for _, enabled := range []bool{false, true} {
		t.Run(map[bool]string{false: "existing_user", true: "default_price_user"}[enabled], func(t *testing.T) {
			user := &User{DefaultModelPricing: enabled}
			key := &APIKey{User: user, Group: group, GroupID: &group.ID}
			resolved := resolver.Resolve(ctx, PricingInput{Model: "gemini-2.5-pro", Group: group, GroupID: &group.ID})
			want := (1000*20e-6 + 100*80e-6) * 0.5
			if enabled {
				want = (1000*1.25e-6 + 100*10e-6) * 0.5
			}
			cost, err := bs.CalculateCostUnified(CostInput{Ctx: ctx, User: user, Model: "gemini-2.5-pro", Group: group,
				GroupID: &group.ID, Tokens: tokens, RateMultiplier: 0.5, Resolver: resolver, Resolved: resolved})
			require.NoError(t, err)
			require.InDelta(t, want, cost.ActualCost, 1e-12, "pre-resolved overrides must not bypass user policy")
			gateway := &GatewayService{billingService: bs, resolver: resolver}
			result := &ForwardResult{Usage: ClaudeUsage{InputTokens: 1000, OutputTokens: 100}}
			got := gateway.calculateTokenCost(ctx, result, key, "gemini-2.5-pro", 0.5, time.Time{})
			require.InDelta(t, want, got.ActualCost, 1e-12)
			deps := inflightEstimateDeps{billing: bs, resolver: resolver, cfg: &config.Config{}}
			estimate := deps.estimateOne(ctx, key, "gemini-2.5-pro", InflightEstimateRequest{BodyBytes: 4000, MaxTokens: 100}, 0.5, 0.5)
			require.InDelta(t, want, estimate, 1e-12, "reservation must use the same user price")
			openai := &OpenAIGatewayService{billingService: bs, resolver: resolver}
			got, err = openai.calculateOpenAIRecordUsageTokenCost(ctx, key, "gemini-2.5-pro", 0.5, time.Time{}, tokens, 0, false, "", "", nil, false)
			require.NoError(t, err)
			require.InDelta(t, want, got.ActualCost, 1e-12)
		})
	}
	// Neither calculation mutates the shared group/card.
	require.InDelta(t, 20e-6, *group.ModelPricing[0].InputPrice, 1e-12)
}

func TestUserDefaultModelPricingPrecedesZeroImageGuard(t *testing.T) {
	const model = "gemini-2.5-pro"
	bs, resolver := newTokenCostTestEnv(t, PlatformGemini, nil, geminiCatalogStub())
	group := &Group{ID: 100, Platform: PlatformGemini, ModelPricing: []ChannelModelPricing{{
		Models: []string{model}, BillingMode: BillingModeImage, PerRequestPrice: testPtrFloat64(3),
	}}}
	svc := &OpenAIGatewayService{billingService: bs, resolver: resolver}
	key := &APIKey{User: &User{}, Group: group, GroupID: &group.ID}
	tokens := UsageTokens{InputTokens: 1000, OutputTokens: 100}
	for _, useDefault := range []bool{false, true} {
		key.User.DefaultModelPricing = useDefault
		got, err := svc.calculateOpenAIRecordUsageTokenCost(context.Background(), key, model, 0.5, time.Time{}, tokens, 0, false, "", "", nil, false)
		require.NoError(t, err)
		if useDefault {
			require.InDelta(t, (1000*1.25e-6+100*10e-6)*0.5, got.ActualCost, 1e-12)
		} else {
			require.Zero(t, got.ActualCost)
		}
	}
}

func TestUserDefaultModelPricingMissingCatalogRetainsConfiguredPrice(t *testing.T) {
	bs, resolver := newTokenCostTestEnv(t, PlatformGemini, []ChannelModelPricing{{
		Platform: PlatformGemini, Models: []string{"unknown-private-model"}, BillingMode: BillingModeToken,
		InputPrice: testPtrFloat64(10e-6), OutputPrice: testPtrFloat64(40e-6),
	}}, geminiCatalogStub())
	group := &Group{ID: 100, Platform: PlatformGemini}
	user := &User{DefaultModelPricing: true}
	resolved := resolver.Resolve(context.Background(), PricingInput{User: user, Model: "unknown-private-model", Group: group, GroupID: &group.ID})
	require.Equal(t, PricingSourceChannel, resolved.Source)
	cost, err := bs.CalculateTokenCostForRequest(TokenCostRequest{Ctx: context.Background(), User: user,
		Model: "unknown-private-model", Group: group, Tokens: UsageTokens{InputTokens: 1000}, RateMultiplier: 0.5, Resolver: resolver})
	require.NoError(t, err)
	require.InDelta(t, 0.005, cost.ActualCost, 1e-12)
}

func TestAdminUserDefaultPricingToggleInvalidatesAuth(t *testing.T) {
	repo := &rpmUserRepoStub{userRepoStub: &userRepoStub{user: &User{ID: 42, Email: "pricing@example.com"}}}
	invalidator := &authCacheInvalidatorStub{}
	svc := &adminServiceImpl{userRepo: repo, redeemCodeRepo: &redeemRepoStub{}, authCacheInvalidator: invalidator}
	for _, enabled := range []bool{true, false} {
		updated, err := svc.UpdateUser(context.Background(), 42, &UpdateUserInput{DefaultModelPricing: &enabled})
		require.NoError(t, err)
		require.Equal(t, enabled, updated.DefaultModelPricing)
	}
	require.Equal(t, []int64{42, 42}, invalidator.userIDs)
	_, err := svc.UpdateUser(context.Background(), 42, &UpdateUserInput{})
	require.NoError(t, err)
	require.Len(t, invalidator.userIDs, 2)
}

func TestUserDefaultModelPricingAuthRoundtrip(t *testing.T) {
	svc := &APIKeyService{}
	key := profitAuthTestAPIKey()
	key.User.DefaultModelPricing = true
	payload, err := json.Marshal(&APIKeyAuthCacheEntry{Snapshot: svc.snapshotFromAPIKey(context.Background(), key)})
	require.NoError(t, err)
	var entry APIKeyAuthCacheEntry
	require.NoError(t, json.Unmarshal(payload, &entry))
	got, used, err := svc.applyAuthCacheEntry(key.Key, &entry)
	require.NoError(t, err)
	require.True(t, used)
	require.True(t, got.User.DefaultModelPricing)
}

func TestUserDefaultModelPricingMediaOverrides(t *testing.T) {
	key := &APIKey{User: &User{DefaultModelPricing: true}, Group: &Group{
		ImagePrice1K: testPtrFloat64(2), VideoPrice480P: testPtrFloat64(3),
		WebSearchPricePerCall: testPtrFloat64(4), SearchPricePer1k: testPtrFloat64(5),
		AudioSTTPricePerHour: testPtrFloat64(6),
	}}
	require.Nil(t, imagePriceConfigFromAPIKey(key))
	require.Nil(t, videoPriceConfigFromAPIKey(key))
	require.Nil(t, webSearchPricePerCallFromAPIKey(key))
	require.Nil(t, groupSearchPricePer1kFromAPIKey(key))
	require.Nil(t, groupAudioPriceConfigFromAPIKey(key))
	key.User.DefaultModelPricing = false
	require.NotNil(t, imagePriceConfigFromAPIKey(key))
	require.NotNil(t, videoPriceConfigFromAPIKey(key))
	require.NotNil(t, groupAudioPriceConfigFromAPIKey(key))
}

func TestPlazaDefaultReferenceAndUnpricedModels(t *testing.T) {
	bs, resolver := newTokenCostTestEnv(t, PlatformGemini, nil, geminiCatalogStub())
	ch := plazaPricedChannel(1, "test", []int64{100}, PlatformGemini, "gemini-2.5-pro", "unknown-unpriced-model")
	svc := newPlazaService([]Channel{ch}, []Group{{ID: 100, Platform: PlatformGemini, RateMultiplier: 5}}, nil)
	svc.billingService, svc.resolver = bs, resolver
	groups, err := svc.ListGroups(context.Background())
	require.NoError(t, err)
	require.Len(t, groups, 1)
	require.Len(t, groups[0].Models, 2)
	priced, unpriced := groups[0].Models[0], groups[0].Models[1]
	require.NotNil(t, priced.DefaultPricing)
	require.InDelta(t, 1.25e-6, *priced.DefaultPricing.InputPrice, 1e-12)
	require.Nil(t, unpriced.DefaultPricing)
	require.Equal(t, "unknown-unpriced-model", unpriced.Name)
	_, err = bs.CalculateCostUnified(CostInput{Ctx: context.Background(), User: &User{DefaultModelPricing: true},
		Model: unpriced.Name, Resolver: resolver, RateMultiplier: 1})
	require.Error(t, err, "a missing default price must not be interpreted as zero")
}
