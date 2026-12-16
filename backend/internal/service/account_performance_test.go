package service

import (
	"math"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/upstreamstats"
	"github.com/stretchr/testify/require"
)

func TestPerformanceRequiresIndependentSamples(t *testing.T) {
	value := 10.0
	min := 20.0
	m := AccountPerformance{AvgTPS: &value, AvgTTFTMs: &value, TPSSamples: 2, TTFTSamples: 1,
		Config: PerformanceConfig{MinSamples: 2, TPS: PerformanceBounds{Min: &min}, TTFT: PerformanceBounds{Min: &min}}}
	require.Equal(t, []string{"tps"}, m.Breaches())
	m.TPSSamples = 0
	require.Empty(t, m.Breaches())
	m.Config.MinSamples = 0
	require.Equal(t, []string{"ttft"}, m.Breaches())
}

func TestGenerationTPSDoesNotAffectExistingPauseThresholds(t *testing.T) {
	maxTPS := 50.0
	avgTPS, generationTPS := 20.0, 500.0
	m := AccountPerformance{
		AvgTPS:               &avgTPS,
		TPSSamples:           3,
		AvgGenerationTPS:     &generationTPS,
		GenerationTPSSamples: 3,
		Config: PerformanceConfig{
			TPS: PerformanceBounds{Max: &maxTPS},
		},
	}
	require.Empty(t, m.Breaches())
}

func TestPerformanceRejectsInvalidMeasurements(t *testing.T) {
	max := 5.0
	for _, value := range []float64{math.NaN(), math.Inf(1), -1} {
		m := AccountPerformance{AvgTPS: &value, TPSSamples: 5, Config: PerformanceConfig{TPS: PerformanceBounds{Max: &max}}}
		require.Empty(t, m.Breaches())
	}
	value := 101.0
	m := AccountPerformance{DegradationPercent: &value, QualitySamples: 5, Config: PerformanceConfig{Degradation: PerformanceBounds{Max: &max}}}
	require.Empty(t, m.Breaches())
}

func TestPerformanceUpstreamEvidence(t *testing.T) {
	max, reported := 50.0, 100.0
	m := AccountPerformance{Config: PerformanceConfig{MinSamples: 2, UpstreamError: PerformanceBounds{Max: &max}},
		UpstreamError: upstreamstats.Evidence{Source: "process_local_http_responses", Total: 2, Failures: 1, Percent: &reported}}
	// Counters are authoritative; equality does not breach the bound.
	require.Empty(t, m.Breaches())
	m.UpstreamError.Failures = 2
	require.Equal(t, []string{"upstream_error"}, m.Breaches())
	m.Config.MinSamples = 3
	require.Empty(t, m.Breaches())
	m.Config.MinSamples = 1
	m.UpstreamError.Source = "unknown"
	require.Empty(t, m.Breaches())
	m.UpstreamError.Source = "process_local_http_responses"
	m.UpstreamError.Failures = 3
	require.Empty(t, m.Breaches())
}

func TestPerformanceMinimumSamplesValidation(t *testing.T) {
	for _, samples := range []int{0, 1, 1000000} {
		require.NoError(t, (PerformanceConfig{MinSamples: samples}).Validate())
	}
	for _, samples := range []int{-1, 1000001} {
		require.Error(t, (PerformanceConfig{MinSamples: samples}).Validate())
	}
}
