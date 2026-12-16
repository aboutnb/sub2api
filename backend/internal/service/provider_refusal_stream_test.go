//go:build unit

package service

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

const grokFailedFrame = `{"type":"response.failed","response":{"status":"failed","error":{"code":"SAFETY_CHECK_TYPE"},"usage":{"input_tokens":123,"output_tokens":4,"input_tokens_details":{"cached_tokens":20}}}}`

func TestStreamRefusalEvidence(t *testing.T) {
	account := &Account{Platform: PlatformGrok}
	for _, data := range []string{
		`{"type":"response.output_text.delta","delta":"Failed check: SAFETY_CHECK_TYPE"}`,
		`{"choices":[{"delta":{"content":"Content Exists Risk"}}]}`,
		`{"type":"response.failed","response":{"status":"completed","error":{"code":"SAFETY_CHECK_TYPE"}}}`,
		`{"type":"error","error":{"code":"rate_limit_exceeded","message":"Failed check: SAFETY_CHECK_TYPE"}}`,
		`{"type":"error","status_code":429,"error":{"code":"SAFETY_CHECK_TYPE"}}`,
		`{"type":"error","code":"invalid_api_key","error":{"code":"SAFETY_CHECK_TYPE"}}`,
		`{"type":"error","error":{"type":"rate_limit_error","code":"SAFETY_CHECK_TYPE"}}`,
		`{"type":"error","error":{"message":"Failed check: SAFETY_CHECK_TYPE"}} trailing`,
	} {
		require.Nil(t, detectStreamRefusal(account, []byte(data), "", "req", "grok"), data)
	}
	ds := detectStreamRefusal(&Account{Platform: PlatformDeepseek}, []byte(`{"error":{"message":"Content Exists Risk"},"usage":{"prompt_tokens":300}}`), "", "req", "ds")
	require.NotNil(t, ds)
	require.Equal(t, 300, ds.usage.CacheReadInputTokens)
	require.Nil(t, detectStreamRefusal(&Account{Platform: PlatformOpenAI}, []byte(grokFailedFrame), "", "req", "grok"))
}

func TestChatStreamRefusalSingleTerminal(t *testing.T) {
	body := []byte(`{"model":"grok","messages":[{"role":"user","content":"hi"}],"stream":true}`)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest("POST", "/v1/chat/completions", strings.NewReader(string(body)))
	account := &Account{ID: 706, Platform: PlatformGrok, Type: AccountTypeAPIKey, Concurrency: 1, Credentials: map[string]any{"api_key": "test", "base_url": "https://grok.example.test/v1"}}
	stream := "data: " + `{"choices":[{"delta":{"content":"hello world"}}]}` + "\n\ndata: " + grokFailedFrame + "\n\ndata: " + grokFailedFrame + "\n\n"
	repo := &grokQuotaAccountRepo{}
	svc := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig(), accountRepo: repo, httpUpstream: &httpUpstreamRecorder{resp: &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"text/event-stream"}}, Body: io.NopCloser(strings.NewReader(stream))}}}
	result, err := svc.ForwardAsChatCompletions(context.Background(), c, account, body, "", "")
	require.ErrorIs(t, err, errProviderRefusal)
	require.True(t, result.ProviderRefusal)
	require.Equal(t, 123, result.Usage.InputTokens)
	require.Equal(t, 20, result.Usage.CacheReadInputTokens)
	require.Equal(t, 1, strings.Count(recorder.Body.String(), "content_policy_violation"))
	require.Zero(t, repo.rateLimitedCalls)
	require.Zero(t, repo.tempUnschedCalls)
}

func TestWSRefusalPerTurn(t *testing.T) {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/v1/responses", nil)
	repo := &grokQuotaAccountRepo{}
	account := &Account{ID: 68, Platform: PlatformGrok, Type: AccountTypeOAuth, Concurrency: 1}
	payload := []byte(`{"type":"response.create","model":"grok-4.3","input":"hi"}`)
	ids := map[string]bool{}
	for i, status := range []int{403, 200, 200, 200, 200} {
		body := `{"error":{"code":"SAFETY_CHECK_TYPE"}}`
		if status == 200 {
			body = "data: " + grokFailedFrame + "\n\ndata: " + grokFailedFrame + "\n\n"
			if i >= 3 {
				body = strings.ReplaceAll(body, `"response":{`, `"response":{"id":"resp_duplicate",`)
			}
		}
		svc := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig(), accountRepo: repo, httpUpstream: &httpUpstreamRecorder{resp: &http.Response{StatusCode: status, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body))}}}
		writes := 0
		result, err := svc.proxyOpenAIWSHTTPBridgeTurn(context.Background(), c, account, "test", payload, len(payload), "grok-4.3", "", "", "", "cache-id", i+1, nil, func(data []byte) error {
			writes++
			require.Equal(t, "response.failed", gjson.GetBytes(data, "type").String())
			return nil
		})
		require.NoError(t, err)
		require.NotNil(t, result)
		require.True(t, result.ProviderRefusal && result.OpenAIWSMode)
		require.Equal(t, 1, writes)
		require.NotEmpty(t, result.RequestID)
		if i >= 3 {
			require.Equal(t, "resp_duplicate", result.RequestID)
		}
		require.Equal(t, i == 4, ids[result.RequestID])
		ids[result.RequestID] = true
		require.False(t, svc.isOpenAIAccountRuntimeBlocked(account))
	}
	require.Zero(t, repo.rateLimitedCalls)
	require.Zero(t, repo.tempUnschedCalls)
}
