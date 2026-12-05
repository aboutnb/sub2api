package service

import (
	"context"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

func TestRetiredPriorityConfigCannotEnableSchedulerOrDenyRequests(t *testing.T) {
	resetOpenAIAdvancedSchedulerSettingCacheForTest()
	t.Cleanup(resetOpenAIAdvancedSchedulerSettingCacheForTest)
	settings := &openAIAdvancedSchedulerSettingRepoStub{values: map[string]string{
		"priority_scheduling_v1":          `{"enabled":true,"latency_penalty_mode":"stop","min_samples":1,"target_ttft_ms":1}`,
		openAIAdvancedSchedulerSettingKey: "false",
	}}
	svc := &OpenAIGatewayService{
		cfg:              &config.Config{},
		settingService:   &SettingService{settingRepo: settings},
		rateLimitService: &RateLimitService{settingService: NewSettingService(settings, &config.Config{})},
		accountRepo: schedulerTestOpenAIAccountRepo{accounts: []Account{
			{ID: 1, Name: "primary", Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Status: StatusActive, Schedulable: true, Concurrency: 10, Priority: 1},
			{ID: 2, Name: "backup", Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Status: StatusActive, Schedulable: true, Concurrency: 10, Priority: 10},
			{ID: 3, Name: "denied", Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Status: StatusActive, Schedulable: true, Concurrency: -1, Priority: 0},
		}},
		cache:              &schedulerTestGatewayCache{},
		concurrencyService: NewConcurrencyService(schedulerTestConcurrencyCache{}),
	}
	ctx := context.Background()
	require.Nil(t, svc.getOpenAIAccountScheduler(ctx))
	selected, _, err := svc.SelectAccountWithScheduler(ctx, nil, "", "", "test-model", nil, OpenAIUpstreamTransportAny, false)
	require.NoError(t, err)
	require.NotNil(t, selected)
	require.Equal(t, int64(1), selected.Account.ID)
	if selected.ReleaseFunc != nil {
		selected.ReleaseFunc()
	}
}
