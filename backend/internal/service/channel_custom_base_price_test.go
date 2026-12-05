//go:build unit

package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestInflightEstimate_ChannelCustomBasePrice(t *testing.T) {
	gid := int64(10)
	ch := Channel{ID: 1, Status: StatusActive, GroupIDs: []int64{gid}, ModelPricing: []ChannelModelPricing{{
		Platform: PlatformAnthropic, Models: []string{"custom-base"}, BillingMode: BillingModeToken,
		InputPrice: float64Ptr(2e-6), OutputPrice: float64Ptr(8e-6),
	}}}
	cs := newTestChannelService(makeStandardRepo(ch, map[int64]string{gid: PlatformAnthropic}))
	svc := newInflightEstimateGateway(t, cs)
	key := &APIKey{User: &User{ID: 1}, GroupID: &gid, Group: &Group{ID: gid, Platform: PlatformAnthropic, RateMultiplier: .3}}
	cost, ok := svc.EstimateInflightReservation(context.Background(), key, InflightEstimateRequest{Model: "custom-base", BodyBytes: 4000, MaxTokens: 500})
	require.True(t, ok)
	require.InDelta(t, .0018, cost, 1e-12)
}
