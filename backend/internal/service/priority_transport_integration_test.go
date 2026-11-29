package service

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type priorityTransportFixture struct {
	HTTPUpstream
	response *http.Response
	calls    int
}

func (f *priorityTransportFixture) Do(*http.Request, string, int64, int) (*http.Response, error) {
	f.calls++
	return f.response, nil
}

func TestPriorityNativeTransportRecordsCompletedAttempt(t *testing.T) {
	for _, tc := range []struct {
		name, body, contentType string
		status                  int
		disconnected            bool
		successes, failures     int64
	}{
		{"json success", `{"status":"completed","output":[]}`, "application/json", 200, false, 1, 0},
		{"upstream failure", `{"error":{"message":"unavailable"}}`, "application/json", 503, false, 0, 1},
		{"stream success", "data: {\"type\":\"response.completed\",\"response\":{\"status\":\"completed\"}}\n\n", "text/event-stream", 200, false, 1, 0},
		{"incomplete stream", "data: {\"type\":\"response.created\"}\n\n", "text/event-stream", 200, false, 0, 1},
		{"client disconnect excluded", `{"status":"completed","output":[]}`, "application/json", 200, true, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := &priorityTransportFixture{response: &http.Response{StatusCode: tc.status, Header: http.Header{"Content-Type": []string{tc.contentType}}, Body: io.NopCloser(strings.NewReader(tc.body))}}
			s := &OpenAIGatewayService{httpUpstream: f}
			group := int64(7)
			ctx := WithPrioritySchedulingObservation(context.Background(), &group, "public-model", "/v1/responses")
			ctx, scope := withPriorityAttemptScope(ctx, "mapped-model", "/v1/responses")
			req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://example.invalid/v1/responses", nil)
			require.NoError(t, err)
			resp, err := s.doOpenAIUpstream(req, "", &Account{ID: 5, Platform: PlatformOpenAI})
			require.NoError(t, err)
			_, err = io.ReadAll(resp.Body)
			require.NoError(t, err)
			require.NoError(t, resp.Body.Close())
			scope.finish(&OpenAIForwardResult{ClientDisconnect: tc.disconnected})
			scope.finish(nil)
			evidence := s.openaiAccountStats.attempts.snapshot(priorityAttemptKey{accountID: 5, model: "public-model", endpoint: "/v1/responses", groupID: group, hasGroup: true}, time.Now(), 10, 0)
			require.Equal(t, 1, f.calls)
			require.Equal(t, tc.successes, evidence.Successes)
			require.Equal(t, tc.failures, evidence.Failures)
		})
	}
}
