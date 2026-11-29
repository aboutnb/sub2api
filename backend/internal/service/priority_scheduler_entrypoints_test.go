package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPriorityLoadPlanUsesHealthOrderBeforeStickyPreference(t *testing.T) {
	scheduler := &defaultOpenAIAccountScheduler{}
	bad := openAIAccountCandidateScore{
		account: &Account{ID: 1, Priority: 1, Concurrency: 10},
		score:   500, priorityUnhealthy: true,
	}
	good := openAIAccountCandidateScore{
		account: &Account{ID: 2, Priority: 1, Concurrency: 10},
		score:   400,
	}
	req := OpenAIAccountScheduleRequest{SessionHash: "fixed-session", StickyWeighted: true, StickyAccountID: 1}
	pool := []openAIAccountCandidateScore{bad, good}
	order := scheduler.buildOpenAISelectionOrder(req, openAIAccountLoadPlan{
		candidates: pool, topK: len(pool), priorityScheduling: true,
	})
	require.Len(t, order, 2)
	require.Equal(t, int64(2), order[0].account.ID)
	require.Equal(t, int64(1), pool[0].account.ID, "shared pool must not be reordered")
}

func TestPrioritySchedulerRejectsNegativeConcurrencyBeforeOtherChecks(t *testing.T) {
	scheduler := &defaultOpenAIAccountScheduler{}
	allowed, reason := scheduler.isAccountRequestCompatibleReason(context.Background(), &Account{Concurrency: -1}, OpenAIAccountScheduleRequest{})
	require.False(t, allowed)
	require.Equal(t, "negative_concurrency", reason)
}

func TestSelectionAdmissionContextRetainsPriorityWithoutProfitGate(t *testing.T) {
	group := int64(7)
	req := OpenAIAccountScheduleRequest{GroupID: &group, RequestedModel: "upstream-model", HistoryModel: "public-model", InboundEndpoint: "/v1/responses"}
	ctx := ContextWithSelectionProfitGate(context.Background(), &AccountSelectionResult{priorityRequest: &req})
	actual, ok := ctx.Value(prioritySelectionRequestKey{}).(OpenAIAccountScheduleRequest)
	require.True(t, ok)
	require.Equal(t, req, actual)
}
