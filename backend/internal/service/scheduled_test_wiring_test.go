package service

import (
	"context"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

func TestScheduledQualityWiringAndRuntimeRole(t *testing.T) {
	tests := &AccountTestService{}
	scheduled := ProvideScheduledTestService(nil, nil, tests)
	require.Same(t, tests, scheduled.accountTests)
	require.NotNil(t, scheduled.qualityModels)
	judge := NewQualityJudgeService(nil, nil, nil, tests, nil)
	for _, role := range []string{config.RuntimeRoleGateway, config.RuntimeRoleFull} {
		t.Run(role, func(t *testing.T) {
			cfg := &config.Config{Runtime: config.RuntimeConfig{Role: role}}
			runner := ProvideScheduledTestRunnerService(nil, scheduled, tests, nil, nil, nil, cfg, judge)
			t.Cleanup(runner.Stop)
			require.NotNil(t, runner.runPelican)
			require.NotNil(t, runner.judgeQuality)
			result := runner.judgeQuality(context.Background(), 1, &PelicanTestConfig{}, "fixture")
			require.Equal(t, "unknown", result.Verdict)
			require.Equal(t, "judge_not_configured", result.Reason)
			if role == config.RuntimeRoleGateway {
				require.Nil(t, runner.cron)
			} else {
				require.NotNil(t, runner.cron)
			}
		})
	}
}
