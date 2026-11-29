package service

import (
	"encoding/json"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestLatencyExperimentAssignment(t *testing.T) {
	id := int64(2)
	req := OpenAIAccountScheduleRequest{GroupID: &id, SessionHash: "stable"}
	require.Empty(t, latencyExperimentArm(req, 1, 100))
	require.Empty(t, latencyExperimentArm(req, id, 0))
	require.Equal(t, "treatment", latencyExperimentArm(req, id, 100))
	arms := map[string]int{}
	for i := range 100 {
		req.SessionHash = strconv.Itoa(i)
		arm := latencyExperimentArm(req, id, 50)
		arms[arm]++
		req.PreviousResponseID = strconv.Itoa(i + 1)
		require.Equal(t, arm, latencyExperimentArm(req, id, 50))
	}
	require.Positive(t, arms["control"])
	require.Positive(t, arms["treatment"])
}

func TestOpenAIQualityPrompt(t *testing.T) {
	for _, oauth := range []bool{false, true} {
		for _, prompt := range []string{"", "Calculate 20 + 25."} {
			payload, err := json.Marshal(createOpenAITestPayload("model", oauth, prompt))
			require.NoError(t, err)
			want := prompt
			if want == "" {
				want = "hi"
			}
			require.Equal(t, want, gjson.GetBytes(payload, "input.0.content.0.text").String())
		}
	}
}
