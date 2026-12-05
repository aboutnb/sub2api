//go:build integration

package repository

import (
	"context"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestUpstreamChannelSaveCachePlazaAndBilling(t *testing.T) {
	ctx := service.WithResolvedTargetPlatform(context.Background(), service.PlatformDeepseek)
	groups := NewGroupRepository(integrationEntClient, integrationDB)
	g := &service.Group{Name: t.Name(), Platform: service.PlatformDeepseek, RateMultiplier: .3, Status: service.StatusActive, SubscriptionType: service.SubscriptionTypeStandard}
	require.NoError(t, groups.Create(ctx, g))
	t.Cleanup(func() { require.NoError(t, groups.Delete(ctx, g.ID)) })
	repo := NewChannelRepository(integrationDB)
	channels := service.NewChannelService(repo, groups, nil, nil, nil)
	input, output, zero := 10e-6, 20e-6, 0.0
	cards := []service.ChannelModelPricing{{Platform: service.PlatformDeepseek, Models: []string{"deepseek-chat"}, BillingMode: service.BillingModeToken, InputPrice: &input, OutputPrice: &output, CacheWritePrice: &zero, CacheReadPrice: &zero,
		TimePricing: &service.ChannelTimePricing{Timezone: "Asia/Shanghai", Periods: []service.ChannelTimePricingPeriod{{StartTime: "22:00", EndTime: "02:00", Multiplier: 1.2}}},
	}}
	ch, err := channels.Create(ctx, &service.CreateChannelInput{Name: t.Name(), GroupIDs: []int64{g.ID}, FeaturesConfig: map[string]any{"billing_currency": "CNY"}, ModelPricing: cards,
		ModelMapping: map[string]map[string]string{service.PlatformDeepseek: {"public-alias": "deepseek-chat"}}})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, repo.Delete(ctx, ch.ID)) })
	billing := service.NewBillingService(&config.Config{}, nil)
	resolver := service.NewModelPricingResolver(channels, billing)
	at, err := time.Parse(time.RFC3339, "2026-11-30T17:00:00Z")
	require.NoError(t, err)
	check := func(want float64) {
		t.Helper()
		cost, err := billing.CalculateTokenCostForRequest(service.TokenCostRequest{Ctx: ctx, Model: "deepseek-chat", Group: g, Resolver: resolver, PricingAt: at, Tokens: service.UsageTokens{InputTokens: 1000000}, RateMultiplier: .3})
		require.NoError(t, err)
		require.InDelta(t, want, cost.ActualCost, 1e-9)
	}
	check(3.6)
	standardTime := at.Add(8 * time.Hour)
	standard, err := billing.CalculateTokenCostForRequest(service.TokenCostRequest{Ctx: ctx, Model: "deepseek-chat", Group: g, Resolver: resolver, PricingAt: standardTime, Tokens: service.UsageTokens{InputTokens: 1000000}, RateMultiplier: 1})
	require.NoError(t, err)
	require.InDelta(t, 10, standard.ActualCost, 1e-9)
	view := service.NewModelPlazaService(repo, groups, nil, billing, resolver)
	readModel := func(name string) service.PlazaModel {
		t.Helper()
		listed, err := view.ListGroups(ctx)
		require.NoError(t, err)
		for _, pg := range listed {
			if pg.ID == g.ID {
				for _, m := range pg.Models {
					if m.Name == name {
						return m
					}
				}
			}
		}
		t.Fatal("missing configured domestic model")
		return service.PlazaModel{}
	}
	official := readModel("deepseek-chat").OfficialPricing
	require.NotNil(t, official)
	flags := map[string]any{"plaza_show_original_price": true}
	_, err = channels.Update(ctx, ch.ID, &service.UpdateChannelInput{FeaturesConfig: flags})
	require.NoError(t, err)
	require.Equal(t, official, readModel("deepseek-chat").OfficialPricing)
	flags["plaza_original_prices"] = map[string]any{"deepseek:deepseek-chat": map[string]any{"input": 25, "cache_read": 0}}
	_, err = channels.Update(ctx, ch.ID, &service.UpdateChannelInput{FeaturesConfig: flags})
	require.NoError(t, err)
	model := readModel("deepseek-chat")
	alias := readModel("public-alias")
	require.Equal(t, model.Pricing, alias.Pricing)
	require.Equal(t, model.OfficialPricing, alias.OfficialPricing)
	require.Equal(t, model.TimePricing, alias.TimePricing)
	require.NotNil(t, model.OfficialPricing)
	require.Equal(t, official, model.OfficialPricing, "legacy reference edits cannot change public official prices")
	require.InDelta(t, input, *model.Pricing.InputPrice, 1e-12, "plaza uses the active channel card before the customer multiplier")
	check(3.6)
	_, err = channels.Update(ctx, ch.ID, &service.UpdateChannelInput{FeaturesConfig: map[string]any{"plaza_show_original_price": false}})
	require.NoError(t, err)
	require.Equal(t, official, readModel("deepseek-chat").OfficialPricing)
	check(3.6)
	// Upstream permits omitted fields and falls back to catalog pricing.
	invalid := cards[0].Clone()
	invalid.InputPrice = nil
	invalidCards := []service.ChannelModelPricing{invalid}
	_, err = channels.Update(ctx, ch.ID, &service.UpdateChannelInput{ModelPricing: &invalidCards})
	require.NoError(t, err)
	check(*official.InputPrice * 1000000 * .3 * 1.2)
	changed := cards[0].Clone()
	changedInput := 15e-6
	changed.InputPrice = &changedInput
	changed.TimePricing = nil
	updatedCards := []service.ChannelModelPricing{changed}
	_, err = channels.Update(ctx, ch.ID, &service.UpdateChannelInput{ModelPricing: &updatedCards})
	require.NoError(t, err)
	check(4.5)
	// A fresh service must reload the same face-value price after restart.
	resolver = service.NewModelPricingResolver(service.NewChannelService(repo, groups, nil, nil, nil), billing)
	check(4.5)
	_, err = channels.Update(ctx, ch.ID, &service.UpdateChannelInput{FeaturesConfig: map[string]any{"custom_billing_enabled": false}})
	require.NoError(t, err)
	resolver = service.NewModelPricingResolver(service.NewChannelService(repo, groups, nil, nil, nil), billing)
	check(4.5)
	require.Equal(t, official, readModel("deepseek-chat").OfficialPricing)
	_, err = channels.Update(ctx, ch.ID, &service.UpdateChannelInput{FeaturesConfig: map[string]any{"custom_billing_enabled": true}})
	require.NoError(t, err)
	resolver = service.NewModelPricingResolver(service.NewChannelService(repo, groups, nil, nil, nil), billing)
	check(4.5)
}

func TestChannelCurrencyAndPeakValleyDatabaseRoundTrip(t *testing.T) {
	ctx := context.Background()
	repo := NewChannelRepository(integrationDB)
	input, output, zero, cache := 10e-6, 20e-6, 0.0, 1e-6
	ch := &service.Channel{Name: "cny-qa-" + uuid.NewString(), Status: service.StatusActive,
		BillingModelSource: service.BillingModelSourceRequested,
		FeaturesConfig:     map[string]any{"billing_currency": "CNY", "existing_feature": true},
		ModelPricing: []service.ChannelModelPricing{{Platform: service.PlatformDeepseek, Models: []string{"deepseek-chat"},
			BillingMode: service.BillingModeToken, InputPrice: &input, OutputPrice: &output, CacheWritePrice: &zero, CacheReadPrice: &cache,
			TimePricing: &service.ChannelTimePricing{Timezone: "Asia/Shanghai", Periods: []service.ChannelTimePricingPeriod{
				{StartTime: "22:00:00", EndTime: "02:00:00", Multiplier: 1.2},
				{StartTime: "02:00:00", EndTime: "22:00:00", Multiplier: .8},
			}},
		}},
	}
	require.NoError(t, repo.Create(ctx, ch))
	t.Cleanup(func() { require.NoError(t, repo.Delete(ctx, ch.ID)) })
	stored, err := repo.GetByID(ctx, ch.ID)
	require.NoError(t, err)
	require.Equal(t, "CNY", stored.BillingCurrency())
	require.Equal(t, true, stored.FeaturesConfig["existing_feature"])
	require.Len(t, stored.ModelPricing, 1)
	require.InDelta(t, input, *stored.ModelPricing[0].InputPrice, 1e-12)
	loc, err := time.LoadLocation("Asia/Shanghai")
	require.NoError(t, err)
	require.Equal(t, 1.2, stored.ModelPricing[0].TimePricing.MultiplierAt(time.Date(2026, 11, 30, 1, 0, 0, 0, loc)))
	require.Equal(t, .8, stored.ModelPricing[0].TimePricing.MultiplierAt(time.Date(2026, 11, 30, 2, 0, 0, 0, loc)))
	stored.FeaturesConfig["billing_currency"] = "USD"
	stored.ModelPricing[0].TimePricing = nil
	require.NoError(t, repo.Update(ctx, stored))
	stored, err = repo.GetByID(ctx, ch.ID)
	require.NoError(t, err)
	require.Equal(t, "USD", stored.BillingCurrency())
	require.Nil(t, stored.ModelPricing[0].TimePricing)
	require.InDelta(t, input, *stored.ModelPricing[0].InputPrice, 1e-12, "currency switch never converts stored numbers")
}
