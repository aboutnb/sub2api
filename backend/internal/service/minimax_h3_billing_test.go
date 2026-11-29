package service

import (
	"context"
	"github.com/stretchr/testify/require"
	"testing"
	"time"
)

func TestMiniMaxH3BillingUsesFrozenQuoteRatherThanCurrentTariff(t *testing.T) {
	quote := 0.6
	svc := &OpenAIGatewayService{}
	key := &APIKey{Group: &Group{VideoModelPrices: map[string]map[string]float64{MiniMaxH3PriceFamily: {MiniMaxH3PerSecond: 99}}}}
	result := &OpenAIForwardResult{MiniMaxH3BaseCost: &quote, VideoCount: 1, VideoDurationSeconds: 6}
	cost := svc.calculateOpenAIVideoCost(context.Background(), MiniMaxH3PriceFamily, key, result, 0.5)
	if cost.TotalCost != 0.6 || cost.ActualCost != 0.3 {
		t.Fatalf("unexpected cost: %+v", cost)
	}
	quote = 0
	cost = svc.calculateOpenAIVideoCost(context.Background(), MiniMaxH3PriceFamily, key, result, 1)
	if cost.ActualCost != 0 {
		t.Fatal("explicit free tariff lost")
	}
}

func TestMiniMaxH3DefaultUserUsesGlobalMediaPrice(t *testing.T) {
	globalPrice := .05
	resolver := NewModelPricingResolver(nil, &BillingService{globalPricing: &globalModelPricingStore{
		loadedAt: time.Now(), entries: []ChannelModelPricing{{Models: []string{MiniMaxH3PriceFamily}, BillingMode: BillingModeVideo, PerRequestPrice: &globalPrice}},
	}})
	key := &APIKey{User: &User{DefaultModelPricing: true}, Group: &Group{VideoModelPrices: map[string]map[string]float64{MiniMaxH3PriceFamily: {MiniMaxH3PerSecond: 1}}}}
	quote, err := quoteMiniMaxH3ForAPIKey(resolver, key, 6)
	require.NoError(t, err)
	require.InDelta(t, .3, quote, 1e-12)
	key.User.DefaultModelPricing = false
	quote, err = quoteMiniMaxH3ForAPIKey(resolver, key, 6)
	require.NoError(t, err)
	require.Equal(t, 6.0, quote)
}

func TestMiniMaxH3TariffPersistenceAndInflightParity(t *testing.T) {
	for _, key := range []string{MiniMaxH3PerSecond, "request_6s"} {
		for _, price := range []float64{0, .2} {
			prices := map[string]map[string]float64{MiniMaxH3PriceFamily: {key: price}}
			require.NoError(t, validateMiniMaxH3VideoPrices(prices))
			require.Equal(t, prices, NormalizeVideoModelPrices(prices))
			group := &Group{ID: 1, RateMultiplier: .5, VideoModelPrices: NormalizeVideoModelPrices(prices)}
			apiKey := &APIKey{Group: group, GroupID: &group.ID, User: &User{ID: 2}}
			d := inflightEstimateDeps{}
			estimate, priced := d.estimate(context.Background(), apiKey, InflightEstimateRequest{Model: MiniMaxH3PriceFamily, Kind: InflightEstimateVideo, VideoDurationSeconds: 6})
			require.True(t, priced)
			quote, err := QuoteMiniMaxH3Video(group.VideoModelPrices, 6)
			require.NoError(t, err)
			require.InDelta(t, quote*.5, estimate, 1e-12)
		}
	}
	require.Error(t, validateMiniMaxH3VideoPrices(map[string]map[string]float64{MiniMaxH3PriceFamily: {"480p": 1}}))
	require.Error(t, validateMiniMaxH3VideoPrices(map[string]map[string]float64{MiniMaxH3PriceFamily: {MiniMaxH3PerSecond: 1, "request_6s": 1}}))
}
