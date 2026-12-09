package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestGroupProtectionLowFlowRequest(t *testing.T) {
	longText := strings.Repeat("normal request with sufficient context. ", 100)
	for _, protocol := range []string{ContentModerationProtocolOpenAIResponses, ContentModerationProtocolOpenAIChat, ContentModerationProtocolAnthropicMessages} {
		for _, stream := range []bool{false, true} {
			for _, tc := range []struct {
				name      string
				text      string
				limit     int
				threshold int
				want      bool
			}{
				{"short input with long output allowed", "ping", 1024, 100, false},
				{"both sides short", "ping", 20, 100, true},
				{"normal request", longText, 1024, 100, false},
				{"long input with short output", longText, 99, 100, false},
				{"short input with output at threshold", "ping", 100, 100, false},
				{"invalid output cap", "ping", 0, 100, false},
				{"output cap at threshold", longText, 100, 100, false},
				{"custom threshold", "ping", 1024, 1, false},
			} {
				t.Run(protocol+"/"+tc.name+"/stream="+map[bool]string{false: "false", true: "true"}[stream], func(t *testing.T) {
					body := map[string]any{"model": "gpt-4o", "stream": stream}
					switch protocol {
					case ContentModerationProtocolOpenAIResponses:
						body["input"] = tc.text
						body["max_output_tokens"] = tc.limit
					case ContentModerationProtocolOpenAIChat:
						body["messages"] = []any{map[string]any{"role": "user", "content": tc.text}}
						body["max_completion_tokens"] = tc.limit
					case ContentModerationProtocolAnthropicMessages:
						body["messages"] = []any{map[string]any{"role": "user", "content": tc.text}}
						body["max_tokens"] = tc.limit
					}
					raw, err := json.Marshal(body)
					require.NoError(t, err)
					require.Equal(t, tc.want, groupProtectionLowFlowRequest(raw, protocol, tc.threshold, false))
				})
			}
		}
	}
}

func TestGroupProtectionUnknownInputAndHistoryFailOpen(t *testing.T) {
	for _, body := range []string{
		`{"model":"gpt-4o","input":"ping"}`,
		`{"model":"gpt-4o","input":"ping","max_output_tokens":20,"previous_response_id":"resp_123"}`,
		`{"model":"gpt-4o","input":"ping","max_output_tokens":20,"conversation":"conv_123"}`,
		`{"model":"gpt-4o","max_output_tokens":20,"input":[{"role":"user","content":[{"type":"input_image","image_url":"https://example.com/image.png"}]}]}`,
		`{"model":"gpt-4o","input":"ping","previous_response_id":"resp_123"}`,
		`{"model":"gpt-4o","input":"ping","conversation":"conv_123"}`,
		`{"model":"gpt-4o","input":[{"role":"user","content":[{"type":"input_image","image_url":"https://example.com/image.png"}]}]}`,
		`{"model":"gpt-4o","input":[{"type":"item_reference","id":"msg_123"}]}`,
		`{"model":"gpt-4o","input":[{"type":"unknown_content","text":"ping"}]}`,
		`{"model":"gpt-4o","input":`,
	} {
		require.False(t, groupProtectionLowFlowRequest([]byte(body), ContentModerationProtocolOpenAIResponses, 100, false), body)
	}
	short := []byte(`{"model":"gpt-4o","input":"ping"}`)
	require.False(t, groupProtectionLowFlowRequest(short, ContentModerationProtocolOpenAIResponses, 100, true), "WS follow-up may inherit large server-side history")
	require.False(t, groupProtectionLowFlowRequest([]byte(`{"model":"gpt-4o","input":"ping","max_output_tokens":20}`), ContentModerationProtocolOpenAIResponses, 100, true), "short output does not establish short server-side history")
	require.False(t, groupProtectionLowFlowRequest(short, "unknown", 100, false))
	// Instructions and tool definitions are part of the input, not just the user message.
	for _, field := range []string{"instructions", "tools"} {
		body := map[string]any{"model": "gpt-4o", "input": "ping", "max_output_tokens": 1}
		if field == "instructions" {
			body[field] = strings.Repeat("long system instructions ", 100)
		} else {
			body[field] = []any{map[string]any{"type": "function", "name": "lookup", "description": strings.Repeat("long tool description ", 100)}}
		}
		raw, err := json.Marshal(body)
		require.NoError(t, err)
		require.False(t, groupProtectionLowFlowRequest(raw, ContentModerationProtocolOpenAIResponses, 100, false), field)
	}
}

func TestGroupProtectionInputThresholdBoundary(t *testing.T) {
	input := json.RawMessage(`"test input"`)
	tokens, err := estimateOpenAIInputTokens(openAIInputTokensCountRequest{Model: "gpt-4o", Input: input})
	require.NoError(t, err)
	require.Positive(t, tokens)
	body := []byte(`{"model":"gpt-4o","input":"test input","max_output_tokens":1}`)
	require.False(t, groupProtectionLowFlowRequest(body, ContentModerationProtocolOpenAIResponses, tokens, false))
	require.True(t, groupProtectionLowFlowRequest(body, ContentModerationProtocolOpenAIResponses, tokens+1, false))
}

func TestGroupProtectionChatOutputLimitPrecedence(t *testing.T) {
	for _, tc := range []struct {
		body string
		low  bool
	}{
		{`{"model":"gpt-4o","messages":[{"role":"user","content":"ping"}],"max_tokens":20}`, true},
		{`{"model":"gpt-4o","messages":[{"role":"user","content":"ping"}],"max_tokens":20,"max_completion_tokens":1024}`, false},
		{`{"model":"gpt-4o","messages":[{"role":"user","content":"ping"}],"max_tokens":1024,"max_completion_tokens":20}`, true},
		{`{"model":"gpt-4o","messages":[{"role":"user","content":"ping"}]}`, false},
	} {
		require.Equal(t, tc.low, groupProtectionLowFlowRequest([]byte(tc.body), ContentModerationProtocolOpenAIChat, 100, false), tc.body)
	}
}

func TestGroupProtectionActiveCooldownOnlyBlocksLowFlow(t *testing.T) {
	svc, cache := antiDistillationTestService(t)
	ctx := context.Background()
	// A zero-cache cooldown also obeys the low-flow threshold, even when the
	// independent low-token trigger is disabled in existing configurations.
	cfg := GroupAntiDistillationConfig{Enabled: true, PauseMinutes: 120, LowTokenThreshold: 100, ProbeAPIKeyID: 99}
	require.NoError(t, svc.SaveConfig(ctx, 1, cfg))
	require.NoError(t, svc.SaveConfig(ctx, 2, cfg))
	cache.remaining[[2]int64{7, 1}] = 2 * time.Hour
	low := []byte(`{"model":"gpt-4o","input":"ping","max_output_tokens":20}`)
	normal, err := json.Marshal(map[string]any{"model": "gpt-4o", "input": strings.Repeat("normal request ", 200)})
	require.NoError(t, err)
	check := func(user, group, key int64, body []byte, want time.Duration) {
		t.Helper()
		remaining, err := svc.CheckRequest(ctx, user, group, key, body, ContentModerationProtocolOpenAIResponses, false)
		require.NoError(t, err)
		require.Equal(t, want, remaining)
	}
	check(7, 1, 10, low, 2*time.Hour)
	check(7, 1, 10, []byte(`{"model":"gpt-4o","input":"ping"}`), 0)
	check(7, 1, 11, normal, 0)
	check(7, 1, 99, low, 0)
	check(8, 1, 10, low, 0)
	check(7, 2, 10, low, 0)
	require.Equal(t, 2*time.Hour, cache.remaining[[2]int64{7, 1}], "normal traffic does not extend cooldown")
	cache.remaining[[2]int64{7, 1}] = 0
	check(7, 1, 10, low, 0)
	cache.remaining[[2]int64{7, 1}] = time.Hour
	cfg.Enabled = false
	cfg.LowTokenEnabled = true
	require.NoError(t, svc.SaveConfig(ctx, 1, cfg))
	check(7, 1, 10, low, time.Hour)
	check(7, 1, 10, normal, 0)
	cfg.LowTokenEnabled = false
	require.NoError(t, svc.SaveConfig(ctx, 1, cfg))
	check(7, 1, 10, low, 0)
	cfg.Enabled = true
	require.NoError(t, svc.SaveConfig(ctx, 1, cfg))
	cache.err = errors.New("redis unavailable")
	remaining, err := svc.CheckRequest(ctx, 7, 1, 10, low, ContentModerationProtocolOpenAIResponses, false)
	require.Error(t, err)
	require.Zero(t, remaining)
}
