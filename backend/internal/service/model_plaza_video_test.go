package service

import "testing"

func TestPlazaH3UsesBillingQuote(t *testing.T) {
	for _, tc := range []struct {
		key     string
		seconds int
		mode    BillingMode
	}{
		{MiniMaxH3PerSecond, 1, BillingModeVideo},
		{"request_6s", 6, BillingModePerRequest},
	} {
		t.Run(tc.key, func(t *testing.T) {
			g := &Group{VideoModelPrices: map[string]map[string]float64{MiniMaxH3PriceFamily: {tc.key: 0.2}}}
			got := plazaMiniMaxH3DisplayPricing(g)
			want, err := QuoteMiniMaxH3Video(g.VideoModelPrices, tc.seconds)
			if err != nil || got == nil || got.BillingMode != tc.mode || *got.PerRequestPrice != want {
				t.Fatalf("quote mismatch: %+v %v", got, err)
			}
		})
	}
	if plazaMiniMaxH3DisplayPricing(&Group{}) != nil {
		t.Fatal("unconfigured H3 must remain unpriced")
	}
}

func TestPlazaVideoDisplayPreservesExplicitZeroAndChannelFallback(t *testing.T) {
	zero, channel := 0.0, 0.25
	group := &Group{}
	group.VideoModelPrices = map[string]map[string]float64{"custom-video": {"720p": zero}}
	original := &ChannelModelPricing{BillingMode: BillingModeVideo, PerRequestPrice: &channel}
	got := plazaVideoDisplayPricing(original, "custom-video", group)
	if len(got.Intervals) != 3 {
		t.Fatalf("tiers: %#v", got.Intervals)
	}
	if *got.Intervals[0].PerRequestPrice != channel || *got.Intervals[1].PerRequestPrice != zero {
		t.Fatalf("prices: %#v", got.Intervals)
	}
	if len(original.Intervals) != 0 {
		t.Fatal("mutated shared channel pricing")
	}
}
