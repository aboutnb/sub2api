//go:build unit

package service

import (
	"context"
	"errors"
	"math"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

func globalPriceTestService(t *testing.T) (*BillingService, *mockSettingRepo) {
	t.Helper()
	repo := newMockSettingRepo()
	bs, err := ProvideBillingService(&config.Config{}, geminiCatalogStub(), repo)
	require.NoError(t, err)
	return bs, repo
}

func globalTokenPrice(model string, input, output float64) ChannelModelPricing {
	return ChannelModelPricing{Models: []string{model}, BillingMode: BillingModeToken,
		InputPrice: testPtrFloat64(input), OutputPrice: testPtrFloat64(output)}
}

func TestGlobalPricingPrecedenceAndAllGroups(t *testing.T) {
	ctx := context.Background()
	bs, _ := globalPriceTestService(t)
	channelPrice := globalTokenPrice("gemini-2.5-pro", 10e-6, 40e-6)
	channelPrice.Platform = PlatformGemini
	_, resolver := newTokenCostTestEnv(t, PlatformGemini, []ChannelModelPricing{channelPrice}, geminiCatalogStub())
	resolver.billingService = bs
	require.NoError(t, bs.SaveGlobalModelPricing(ctx, []ChannelModelPricing{globalTokenPrice("gemini-2.5-pro", 2e-6, 8e-6)}))
	for _, tc := range []struct {
		name   string
		group  *Group
		user   *User
		source string
		cost   float64
	}{
		{"global without group", nil, nil, PricingSourceGlobal, .002},
		{"global unrelated group", &Group{ID: 200}, nil, PricingSourceGlobal, .002},
		{"channel override", &Group{ID: 100, Platform: PlatformGemini}, nil, PricingSourceChannel, .01},
		{"user default bypasses channel", &Group{ID: 100, Platform: PlatformGemini}, &User{DefaultModelPricing: true}, PricingSourceGlobal, .002},
		{"group override", &Group{ID: 200, ModelPricing: []ChannelModelPricing{globalTokenPrice("gemini-2.5-pro", 5e-6, 20e-6)}}, nil, PricingSourceGroup, .005},
		{"user default bypasses group", &Group{ID: 200, ModelPricing: []ChannelModelPricing{globalTokenPrice("gemini-2.5-pro", 5e-6, 20e-6)}}, &User{DefaultModelPricing: true}, PricingSourceGlobal, .002},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := PricingInput{Model: "gemini-2.5-pro", User: tc.user, Group: tc.group}
			if tc.group != nil {
				in.GroupID = &tc.group.ID
			}
			resolved := resolver.Resolve(ctx, in)
			require.Equal(t, tc.source, resolved.Source)
			cost, err := bs.CalculateTokenCostForRequest(TokenCostRequest{Ctx: ctx, Model: in.Model, User: tc.user,
				Group: tc.group, Resolver: resolver, Resolved: resolved, Tokens: UsageTokens{InputTokens: 1000}, RateMultiplier: .5})
			require.NoError(t, err)
			require.InDelta(t, tc.cost*.5, cost.ActualCost, 1e-12)
		})
	}
	// Default reference and catalog reference remain distinct.
	svc := &ModelPlazaService{billingService: bs, resolver: resolver}
	m := PlazaModel{Name: "gemini-2.5-pro", Platform: PlatformGemini}
	svc.fillDefaultPricing(ctx, &m)
	require.InDelta(t, 2e-6, *m.DefaultPricing.InputPrice, 1e-12)
	official := svc.lookupOfficialPricing(ctx, m.Name, map[string]*PlazaOfficialPricing{})
	require.InDelta(t, 1.25e-6, *official.InputPrice, 1e-12)
	upstream := tryModelFilePricing(bs, m.Name, UsageTokens{InputTokens: 1000}, "", time.Time{}, true)
	require.NotNil(t, upstream)
	require.InDelta(t, .00125, *upstream, 1e-12, "retail defaults must not overwrite upstream cost statistics")
}

func TestGlobalPricingPersistenceRefreshDeleteAndFailure(t *testing.T) {
	ctx := context.Background()
	bs, repo := globalPriceTestService(t)
	other, err := ProvideBillingService(&config.Config{}, nil, repo)
	require.NoError(t, err)
	entries := []ChannelModelPricing{globalTokenPrice("new-private-model", 2e-6, 8e-6)}
	require.NoError(t, bs.SaveGlobalModelPricing(ctx, entries))
	other.globalPricing.loadedAt = time.Time{}
	price, err := other.GetModelPricing("NEW-PRIVATE-MODEL")
	require.NoError(t, err)
	require.Equal(t, 2e-6, price.InputPricePerToken)
	require.Equal(t, 2e-6, price.CacheReadPricePerToken, "missing cache price must not silently be free for a new model")
	entries[0].Models[0] = "mutated"
	*entries[0].InputPrice = 99
	listed, err := bs.GlobalModelPricing(ctx)
	require.NoError(t, err)
	*listed[0].InputPrice = 100
	price, err = bs.GetModelPricing("new-private-model")
	require.NoError(t, err)
	require.Equal(t, 2e-6, price.InputPricePerToken)
	repo.getValueErr = errors.New("offline")
	bs.globalPricing.loadedAt = time.Time{}
	price, err = bs.GetModelPricing("new-private-model")
	require.NoError(t, err)
	require.Equal(t, 2e-6, price.InputPricePerToken)
	_, err = bs.GlobalModelPricing(ctx)
	require.Error(t, err, "management must not replace a failed read with an empty list")
	repo.getValueErr = nil
	require.NoError(t, bs.SaveGlobalModelPricing(ctx, nil))
	other.globalPricing.loadedAt = time.Time{}
	_, err = other.GetModelPricing("new-private-model")
	require.Error(t, err)
}

func TestGlobalPricingRejectsMisconfiguration(t *testing.T) {
	bs, _ := globalPriceTestService(t)
	valid := globalTokenPrice("private-model", 1e-6, 2e-6)
	for _, tc := range []struct {
		name   string
		change func(*ChannelModelPricing)
	}{
		{"blank name", func(p *ChannelModelPricing) { p.Models = []string{" "} }},
		{"wildcard", func(p *ChannelModelPricing) { p.Models = []string{"*"} }},
		{"missing output", func(p *ChannelModelPricing) { p.OutputPrice = nil }},
		{"negative", func(p *ChannelModelPricing) { p.InputPrice = testPtrFloat64(-1) }},
		{"nan", func(p *ChannelModelPricing) { p.InputPrice = testPtrFloat64(math.NaN()) }},
		{"unsupported mode", func(p *ChannelModelPricing) { p.BillingMode = "wat" }},
		{"missing unit price", func(p *ChannelModelPricing) { p.BillingMode = BillingModeImage }},
		{"schedule", func(p *ChannelModelPricing) { p.TimePricing = &ChannelTimePricing{} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			entry := valid.Clone()
			tc.change(&entry)
			require.Error(t, bs.SaveGlobalModelPricing(context.Background(), []ChannelModelPricing{entry}))
		})
	}
	duplicate := valid.Clone()
	duplicate.Models = []string{"PRIVATE-MODEL"}
	require.Error(t, bs.SaveGlobalModelPricing(context.Background(), []ChannelModelPricing{valid, duplicate}))
}

func TestGlobalPricingMediaAndReservation(t *testing.T) {
	ctx := context.Background()
	bs, _ := globalPriceTestService(t)
	require.NoError(t, bs.SaveGlobalModelPricing(ctx, []ChannelModelPricing{
		{Models: []string{"private-image"}, BillingMode: BillingModeImage, PerRequestPrice: testPtrFloat64(.2)},
		{Models: []string{"private-video"}, BillingMode: BillingModeVideo, PerRequestPrice: testPtrFloat64(.3)},
	}))
	resolver := NewModelPricingResolver(nil, bs)
	key := &APIKey{User: &User{DefaultModelPricing: true}, Group: &Group{ID: 8, ImagePrice1K: testPtrFloat64(9), VideoPrice480P: testPtrFloat64(9)}}
	key.GroupID = &key.Group.ID
	svc := &OpenAIGatewayService{billingService: bs, resolver: resolver}
	imageCost := svc.calculateOpenAIImageCost(ctx, "private-image", key, &OpenAIForwardResult{ImageCount: 2, ImageSize: "1K"}, .5)
	require.InDelta(t, .2, imageCost.ActualCost, 1e-12)
	videoCost := svc.calculateOpenAIVideoCost(ctx, "private-video", key, &OpenAIForwardResult{VideoCount: 2, VideoDurationSeconds: 5}, .5)
	require.InDelta(t, 1.5, videoCost.ActualCost, 1e-12)
	deps := inflightEstimateDeps{billing: bs, resolver: resolver, cfg: &config.Config{}}
	estimate := deps.estimateOne(ctx, key, "private-image", InflightEstimateRequest{Kind: InflightEstimateImage, Units: 2}, .5, .5)
	require.InDelta(t, .2, estimate, 1e-12)
}
