//go:build unit

package handler

import (
	"fmt"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestWSAdmissionDoesNotPenalizeUpstream(t *testing.T) {
	for _, reason := range []string{"account_ineligible", "account_binding_changed", "group_membership_changed", "latest_state_unavailable"} {
		err := fmt.Errorf("send boundary: %w", &service.OpenAITurnAdmissionError{Reason: reason})
		require.False(t, shouldReportOpenAIWSProxyAccountFailure(err), reason)
	}
	require.True(t, shouldReportOpenAIWSProxyAccountFailure(fmt.Errorf("upstream disconnected")))
}
