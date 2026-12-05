package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPrioritySchedulerRejectsNegativeConcurrencyBeforeOtherChecks(t *testing.T) {
	scheduler := &defaultOpenAIAccountScheduler{}
	allowed, reason := scheduler.isAccountRequestCompatibleReason(context.Background(), &Account{Concurrency: -1}, OpenAIAccountScheduleRequest{})
	require.False(t, allowed)
	require.Equal(t, "negative_concurrency", reason)
}
