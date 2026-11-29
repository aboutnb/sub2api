//go:build unit

package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func peakValleyTestSchedule() *ChannelTimePricing {
	return timeConfig(
		ChannelTimePricingPeriod{StartTime: "22:00:00", EndTime: "02:00:00", Multiplier: 1.2},
		ChannelTimePricingPeriod{StartTime: "02:00:00", EndTime: "22:00:00", Multiplier: 0.8},
	)
}

func TestPeakValleyScheduleBoundaries(t *testing.T) {
	cfg := peakValleyTestSchedule()
	require.NoError(t, validateChannelTimePricing(cfg))
	loc, err := time.LoadLocation(cfg.Timezone)
	require.NoError(t, err)
	start := time.Date(2026, 11, 27, 0, 0, 0, 0, loc) // Friday
	// Every second of a full day is assigned exactly once, including midnight.
	for second := 0; second < 86400; second++ {
		want := 0.8
		if second < 2*3600 || second >= 22*3600 {
			want = 1.2
		}
		require.Equal(t, want, cfg.MultiplierAt(start.Add(time.Duration(second)*time.Second)), "second %d", second)
	}
	cfg.WeekdaysOnly = true
	require.Equal(t, 1.2, cfg.MultiplierAt(start.Add(23*time.Hour)))
	require.Equal(t, 1.0, cfg.MultiplierAt(start.Add(24*time.Hour)), "Saturday midnight stops weekday pricing")
	require.Equal(t, 1.0, cfg.MultiplierAt(start.Add(36*time.Hour)))
	require.Equal(t, 1.2, cfg.MultiplierAt(start.Add(72*time.Hour)), "Monday resumes at local midnight")
}

func TestPeakValleyScheduleRejectsOvernightConflicts(t *testing.T) {
	for _, period := range []ChannelTimePricingPeriod{
		{StartTime: "01:59:59", EndTime: "03:00", Multiplier: 1},
		{StartTime: "21:00", EndTime: "22:00:01", Multiplier: 1},
		{StartTime: "23:00", EndTime: "01:00", Multiplier: 1},
	} {
		cfg := timeConfig(peakValleyTestSchedule().Periods[0], period)
		require.ErrorContains(t, validateChannelTimePricing(cfg), "overlap")
		require.Equal(t, 1.0, cfg.MultiplierAt(time.Now()))
	}
}

func TestPeakValleyDSTUsesLocalWallClock(t *testing.T) {
	cfg := peakValleyTestSchedule()
	cfg.Timezone = "America/New_York"
	for _, instant := range []string{"2026-11-01T05:30:00Z", "2026-11-01T06:30:00Z"} {
		at, err := time.Parse(time.RFC3339, instant)
		require.NoError(t, err)
		require.Equal(t, 1.2, cfg.MultiplierAt(at), "both occurrences of 01:30 are peak")
	}
	at, err := time.Parse(time.RFC3339, "2026-11-01T07:00:00Z")
	require.NoError(t, err)
	require.Equal(t, 0.8, cfg.MultiplierAt(at))
}

func TestPeakValleyPlazaScheduleMatchesBilling(t *testing.T) {
	bs, resolver := newTokenCostTestEnv(t, PlatformAnthropic, sonnetChannelWithTimePricing(peakValleyTestSchedule()), nil)
	group := enabledGroup(PlatformAnthropic)
	schedule, err := bs.ResolveContextPricingSchedule(context.Background(), resolver, ContextPricingScheduleInput{
		Model: "claude-sonnet-4", Group: group, Platform: PlatformAnthropic,
	})
	require.NoError(t, err)
	require.NotNil(t, schedule.TimePricing)
	require.Len(t, schedule.TimePricing.Periods, 2)
	loc, err := time.LoadLocation(schedule.TimePricing.Timezone)
	require.NoError(t, err)
	for _, hour := range []int{0, 1, 2, 21, 22, 23} {
		at := time.Date(2026, 11, 27, hour, 0, 0, 0, loc)
		cost, err := bs.CalculateTokenCostForRequest(TokenCostRequest{
			Ctx: context.Background(), Model: "claude-sonnet-4", Group: group,
			Tokens: UsageTokens{InputTokens: 1000}, RateMultiplier: 0.7, PricingAt: at, Resolver: resolver,
		})
		require.NoError(t, err)
		wantRate := 0.8
		if hour < 2 || hour >= 22 {
			wantRate = 1.2
		}
		require.InDelta(t, 1000**schedule.Tiers[0].Input*wantRate*0.7, cost.ActualCost, 1e-12)
	}
}

func TestPeakValleyInflightReservationUsesFrozenInstant(t *testing.T) {
	groupID := int64(16)
	resolver := newOpenAITokenImageChannelPricingResolverWithTimeForTest(t, groupID, "gpt-5.1", peakValleyTestSchedule())
	deps := inflightEstimateDeps{resolver: resolver}
	key := &APIKey{User: &User{ID: 1}, GroupID: &groupID, Group: &Group{ID: groupID, RateMultiplier: 0.7}}
	loc, err := time.LoadLocation("Asia/Shanghai")
	require.NoError(t, err)
	for _, hour := range []int{1, 2, 22} {
		at := time.Date(2024, 1, 2, hour, 0, 0, 0, loc)
		for _, contextKey := range []any{openAIPricingAtCtxKey{}, gatewayTokenRequestPricingAtCtxKey{}} {
			ctx := context.WithValue(context.Background(), contextKey, at)
			estimate, ok := deps.estimate(ctx, key, InflightEstimateRequest{Model: "gpt-5.1", BodyBytes: 4000, MaxTokens: 500})
			require.True(t, ok)
			wantRate := 1.2
			if hour == 2 {
				wantRate = 0.8
			}
			require.InDelta(t, (1000*3e-6+500*15e-6)*0.7*wantRate, estimate, 1e-12)
		}
	}
}

func TestPeakValleyRecordUsageStreamingAndSynchronous(t *testing.T) {
	loc, err := time.LoadLocation("Asia/Shanghai")
	require.NoError(t, err)
	for _, stream := range []bool{false, true} {
		for _, hour := range []int{1, 2, 22} {
			logs := &openAIRecordUsageLogRepoStub{inserted: true}
			users := &openAIRecordUsageUserRepoStub{}
			svc := newOpenAIRecordUsageServiceForTest(logs, users, &openAIRecordUsageSubRepoStub{}, nil)
			svc.resolver = newOpenAITokenImageChannelPricingResolverWithTimeForTest(t, 16, "gpt-5.1", peakValleyTestSchedule())
			err := svc.RecordUsage(context.Background(), &OpenAIRecordUsageInput{
				Result: &OpenAIForwardResult{RequestID: "peak-valley", Model: "gpt-5.1", Stream: stream, Usage: OpenAIUsage{InputTokens: 1000, OutputTokens: 500}},
				APIKey: &APIKey{ID: 1, GroupID: i64p(16), Group: &Group{ID: 16, RateMultiplier: 0.7}},
				User:   &User{ID: 2}, Account: &Account{ID: 3},
				PricingAt: time.Date(2024, 1, 2, hour, 0, 0, 0, loc),
			})
			require.NoError(t, err)
			wantRate := 1.2
			if hour == 2 {
				wantRate = 0.8
			}
			want := (1000*3e-6 + 500*15e-6) * 0.7 * wantRate
			require.NotNil(t, logs.lastLog)
			require.InDelta(t, want, logs.lastLog.ActualCost, 1e-12)
			require.InDelta(t, want, users.lastAmount, 1e-12)
		}
	}
}
