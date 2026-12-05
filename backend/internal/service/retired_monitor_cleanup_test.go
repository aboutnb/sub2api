package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCleanupPreservesStoredMonitorProbePlans(t *testing.T) {
	plan := &PelicanTestConfig{QuestionKind: "monitor_probe", Prompt: "2 + 3 = ?"}
	require.Equal(t, plan.Prompt, intelligenceTestPrompt(plan))
	require.Empty(t, intelligenceTestOutputError(plan, "5"))
	require.Equal(t, pelicanErrEmptyOutput, intelligenceTestOutputError(plan, "  "))

	// Ordinary legacy plans must still require an HTML/SVG response.
	plan.QuestionKind = ""
	require.Contains(t, intelligenceTestPrompt(plan), PelicanDeliveryContract)
	require.NotEmpty(t, intelligenceTestOutputError(plan, "5"))
	require.Empty(t, intelligenceTestOutputError(plan, "<svg></svg>"))
}
