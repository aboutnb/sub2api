package service

import (
	"math"
	mrand "math/rand"
	"testing"
)

func TestLotteryUnitsPrecisionAndBounds(t *testing.T) {
	units, err := lotteryUnits(12.34567891)
	if err != nil || units != 1234567891 {
		t.Fatalf("lotteryUnits() = %d, %v", units, err)
	}
	for _, amount := range []float64{-1, math.NaN(), math.Inf(1), 1.000000001} {
		if _, err := lotteryUnits(amount); err == nil {
			t.Errorf("lotteryUnits(%v) expected error", amount)
		}
	}
}

func TestLotteryTicketDelta(t *testing.T) {
	tests := []struct {
		name                            string
		mode                            string
		threshold, total, before, after int64
		want                            int64
	}{
		{name: "cumulative crosses two thresholds", mode: "cumulative", threshold: 100, total: 150, after: 220, want: 2},
		{name: "cumulative refund removes one threshold", mode: "cumulative", threshold: 100, total: 240, before: 120, after: 20, want: -1},
		{name: "single threshold met", mode: "single", threshold: 100, after: 100, want: 1},
		{name: "single contribution does not stack", mode: "single", threshold: 100, total: 100, before: 100, after: 250, want: 0},
		{name: "single refund loses eligibility", mode: "single", threshold: 100, total: 100, before: 100, after: 99, want: -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := lotteryTicketDelta(tt.mode, tt.threshold, tt.total, tt.before, tt.after)
			if err != nil || got != tt.want {
				t.Fatalf("lotteryTicketDelta() = %d, %v; want %d", got, err, tt.want)
			}
		})
	}
}

func TestLotteryWeightedSelectionMatchesConfiguredProbabilities(t *testing.T) {
	prizes := []LotteryPrizeView{
		{ID: 1, Name: "common", Weight: 70, Available: true},
		{ID: 2, Name: "rare", Weight: 25, Available: true},
		{ID: 3, Name: "jackpot", Weight: 5, Available: true},
	}
	counts := map[int64]int{}
	// This seeded sample exercises the same integer ticket buckets used by Draw.
	rng := mrand.New(mrand.NewSource(20261123))
	const samples = 100_000
	for range samples {
		selected := selectLotteryPrize(prizes, rng.Int63n(100))
		if selected == nil {
			t.Fatal("selection returned no prize for a valid ticket")
		}
		counts[selected.ID]++
	}
	for _, tc := range []struct {
		id      int64
		want    float64
		allowed float64
	}{{1, .70, .01}, {2, .25, .01}, {3, .05, .005}} {
		got := float64(counts[tc.id]) / samples
		if math.Abs(got-tc.want) > tc.allowed {
			t.Errorf("prize %d frequency %.4f, want %.4f ± %.4f", tc.id, got, tc.want, tc.allowed)
		}
	}
}

func TestLotteryFiveTierBalanceBuckets(t *testing.T) {
	weights := []int64{700, 245, 45, 9, 1}
	cents := []int64{50, 100, 200, 500, 1000}
	prizes := make([]LotteryPrizeView, len(weights))
	for i, w := range weights {
		prizes[i] = LotteryPrizeView{ID: int64(i), Kind: "balance", Amount: float64(cents[i]) / 100, Weight: w, Available: true, Stock: -1}
	}
	counts := make([]int64, len(weights))
	var sum int64
	for n := range int64(1000) {
		p := selectLotteryPrize(prizes, n)
		if p == nil {
			t.Fatalf("unassigned ticket %d", n)
		}
		counts[p.ID]++
		sum += int64(math.Round(p.Amount * 100))
	}
	for i, weight := range weights {
		if counts[i] != weight {
			t.Fatalf("bucket %d: got %d want %d", i, counts[i], weight)
		}
	}
	if sum != 74000 {
		t.Fatalf("expected 74 cents per draw, got %d cents per 1000 draws", sum)
	}
}

func TestLotteryWeightedSelectionSkipsUnavailablePrizes(t *testing.T) {
	prizes := []LotteryPrizeView{
		{ID: 1, Weight: 70, Available: true},
		{ID: 2, Weight: 25, Available: false},
		{ID: 3, Weight: 5, Available: true},
	}
	if got := selectLotteryPrize(prizes, 69).ID; got != 1 {
		t.Fatalf("last ticket in first bucket selected prize %d, want 1", got)
	}
	if got := selectLotteryPrize(prizes, 70).ID; got != 3 {
		t.Fatalf("first ticket after unavailable bucket selected prize %d, want 3", got)
	}
}
