//go:build unit

package service

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/openai_compat"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestDiagnosticPayloadReachesUpstream(t *testing.T) {
	for _, platform := range []string{PlatformAnthropic, PlatformOpenAI} {
		for _, oauth := range []bool{false, true} {
			for _, mode := range []string{"ordinary", "pelican", "modeltrace"} {
				t.Run(platform+map[bool]string{false: "/key/", true: "/oauth/"}[oauth]+mode, func(t *testing.T) {
					account := &Account{ID: 31, Platform: platform, Type: AccountTypeAPIKey,
						Credentials: map[string]any{"api_key": "test-key", "access_token": "test-token"},
						Extra:       map[string]any{openai_compat.ExtraKeyResponsesMode: string(openai_compat.ResponsesSupportModeForceResponses)}}
					if oauth {
						account.Type = AccountTypeOAuth
					}
					model := "gpt-6.1-sol"
					if platform == PlatformAnthropic {
						model = "claude-sonnet-4-6"
					}
					response := "data: {\"type\":\"message_stop\"}\n\n"
					if platform == PlatformOpenAI {
						response = "data: {\"type\":\"response.completed\",\"response\":{\"status\":\"completed\",\"output_text\":\"ok\"}}\n\n"
					}
					upstream := &httpUpstreamRecorder{resp: newJSONResponse(http.StatusOK, response)}
					svc := &AccountTestService{accountRepo: &mockAccountRepoForGemini{accountsByID: map[int64]*Account{31: account}},
						httpUpstream: upstream, cfg: &config.Config{}}
					c, _ := newTestContext()
					if mode == "modeltrace" {
						env, err := modelTraceEnvironmentForAccount(account, model)
						require.NoError(t, err)
						c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), modelTraceContextKey{}, env))
					}
					if mode == "ordinary" {
						require.NoError(t, svc.TestAccountConnection(c, 31, model, "", AccountTestModeDefault))
					} else {
						require.NoError(t, svc.TestPelicanAccountConnection(c, 31, model, "diagnostic challenge", "high"))
					}
					require.NotNil(t, upstream.lastReq)
					body := upstream.lastBody
					path, system := "input.0.content.0.text", "instructions"
					if platform == PlatformAnthropic {
						path, system = "messages.0.content.0.text", "system"
					}
					want := "diagnostic challenge"
					if mode == "ordinary" {
						want = "hi"
						if platform == PlatformAnthropic && !oauth {
							path = "messages.0.content"
						}
					}
					require.Equal(t, want, gjson.GetBytes(body, path).String())
					require.Equal(t, mode == "pelican" || oauth, gjson.GetBytes(body, system).Exists())
					if mode != "ordinary" {
						effort := "reasoning.effort"
						if platform == PlatformAnthropic {
							effort = "output_config.effort"
						}
						require.Equal(t, "high", gjson.GetBytes(body, effort).String())
					}
					if platform == PlatformAnthropic {
						limit := int64(1024)
						if mode == "ordinary" && !oauth {
							limit = 128
						}
						if mode == "pelican" {
							limit = 32000
						}
						if mode == "modeltrace" {
							limit = 4096
						}
						require.Equal(t, limit, gjson.GetBytes(body, "max_tokens").Int())
					}
				})
			}
		}
	}
}

func TestDiagnosticClaudeIncompleteStream(t *testing.T) {
	for _, diagnostic := range []bool{false, true} {
		for _, reason := range []string{"end_turn", "max_tokens", "refusal", "eof"} {
			t.Run(map[bool]string{false: "ordinary/", true: "pelican/"}[diagnostic]+reason, func(t *testing.T) {
				c, recorder := newTestContext()
				if diagnostic {
					c.Request = c.Request.WithContext(withPelicanTestOptions(c.Request.Context(), pelicanTestOptions{}))
				}
				stream := "data: {\"type\":\"message_delta\",\"delta\":{\"stop_reason\":\"" + reason + "\"}}\n\ndata: {\"type\":\"message_stop\"}\n\n"
				if reason == "eof" {
					stream = "data: {\"type\":\"content_block_delta\",\"delta\":{\"text\":\"partial\"}}\n\n"
				}
				err := (&AccountTestService{}).processClaudeStream(c, strings.NewReader(stream))
				if diagnostic && reason != "end_turn" {
					require.Error(t, err)
					require.NotContains(t, recorder.Body.String(), `"success":true`)
				} else {
					require.NoError(t, err)
					require.Contains(t, recorder.Body.String(), `"success":true`)
				}
			})
		}
	}
}

func TestDiagnosticChatCompletionsPayloadReachesUpstream(t *testing.T) {
	for _, mode := range []string{"ordinary", "pelican", "modeltrace"} {
		t.Run(mode, func(t *testing.T) {
			account := &Account{ID: 31, Platform: PlatformOpenAI, Type: AccountTypeAPIKey,
				Credentials: map[string]any{"api_key": "test-key"},
				Extra:       map[string]any{openai_compat.ExtraKeyResponsesMode: string(openai_compat.ResponsesSupportModeForceChatCompletions)}}
			upstream := &httpUpstreamRecorder{resp: newJSONResponse(http.StatusOK,
				"data: {\"choices\":[{\"delta\":{\"content\":\"ok\"},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n")}
			svc := &AccountTestService{accountRepo: &mockAccountRepoForGemini{accountsByID: map[int64]*Account{31: account}},
				httpUpstream: upstream, cfg: &config.Config{}}
			c, _ := newTestContext()
			if mode == "modeltrace" {
				env, err := modelTraceEnvironmentForAccount(account, "gpt-6.1-sol")
				require.NoError(t, err)
				require.Equal(t, "chat_completions", env.Protocol)
				c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), modelTraceContextKey{}, env))
			}
			want := "diagnostic challenge"
			if mode == "ordinary" {
				want = "hi"
				require.NoError(t, svc.TestAccountConnection(c, 31, "gpt-6.1-sol", "", AccountTestModeDefault))
			} else {
				require.NoError(t, svc.TestPelicanAccountConnection(c, 31, "gpt-6.1-sol", want, "high"))
			}
			require.Equal(t, "/v1/chat/completions", upstream.lastReq.URL.Path)
			require.Equal(t, want, gjson.GetBytes(upstream.lastBody, "messages.0.content").String())
			require.Equal(t, int64(1), gjson.GetBytes(upstream.lastBody, "messages.#").Int())
			effort := gjson.GetBytes(upstream.lastBody, "reasoning_effort")
			if mode == "ordinary" {
				require.False(t, effort.Exists())
			} else {
				require.Equal(t, "high", effort.String())
			}
		})
	}
}

func TestDiagnosticEmptyResponsesRetainsUsageWithoutSuccess(t *testing.T) {
	c, recorder := newTestContext()
	collector := &pelicanTestUsageCollector{model: "gpt-5.4"}
	c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), pelicanTestUsageKey{}, collector))
	stream := "data: {\"type\":\"response.completed\",\"response\":{\"status\":\"completed\",\"usage\":{\"input_tokens\":10,\"output_tokens\":5}}}\n\n"
	err := (&AccountTestService{}).processOpenAIStream(c, strings.NewReader(stream))
	require.ErrorContains(t, err, "without text output")
	require.NotContains(t, recorder.Body.String(), "\"success\":true")
	require.Len(t, collector.requests, 1)
	require.Equal(t, 10, collector.requests[0].tokens.InputTokens)
	require.Equal(t, 5, collector.requests[0].tokens.OutputTokens)
}

func TestDiagnosticStreamUsageIsCollected(t *testing.T) {
	tests := []struct {
		name                 string
		stream               string
		process              func(*AccountTestService, *gin.Context, io.Reader) error
		input, output, cache int
	}{
		{"anthropic", "data: {\"type\":\"message_start\",\"message\":{\"model\":\"test-model\",\"usage\":{\"input_tokens\":10,\"output_tokens\":1,\"cache_read_input_tokens\":2}}}\n\ndata: {\"type\":\"message_delta\",\"delta\":{\"stop_reason\":\"end_turn\"},\"usage\":{\"output_tokens\":5}}\n\ndata: {\"type\":\"message_stop\"}\n\n", (*AccountTestService).processClaudeStream, 10, 5, 2},
		{"responses", "data: {\"type\":\"response.output_text.delta\",\"delta\":\"ok\"}\n\ndata: {\"type\":\"response.completed\",\"response\":{\"model\":\"test-model\",\"usage\":{\"input_tokens\":10,\"output_tokens\":5,\"input_tokens_details\":{\"cached_tokens\":2}}}}\n\n", (*AccountTestService).processOpenAIStream, 8, 5, 2},
		{"chat", "data: {\"model\":\"test-model\",\"choices\":[{\"delta\":{\"content\":\"ok\"},\"finish_reason\":\"stop\"}]}\n\ndata: {\"choices\":[],\"usage\":{\"prompt_tokens\":10,\"completion_tokens\":5,\"prompt_tokens_details\":{\"cached_tokens\":2}}}\n\ndata: [DONE]\n\n", (*AccountTestService).processOpenAIChatCompletionsStream, 8, 5, 2},
		{"gemini", "data: {\"response\":{\"model\":\"test-model\",\"candidates\":[{\"content\":{\"parts\":[{\"text\":\"ok\"}]},\"finishReason\":\"STOP\"}],\"usageMetadata\":{\"promptTokenCount\":10,\"candidatesTokenCount\":5,\"thoughtsTokenCount\":3,\"cachedContentTokenCount\":2}}}\n\n", (*AccountTestService).processGeminiStream, 8, 8, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stream := strings.ReplaceAll(tt.stream, "test-model", "gpt-5.4")
			c, _ := newTestContext()
			collector := &pelicanTestUsageCollector{model: "requested-model"}
			c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), pelicanTestUsageKey{}, collector))
			svc := &AccountTestService{}
			require.NoError(t, tt.process(svc, c, strings.NewReader(stream)))
			require.Len(t, collector.requests, 1)
			u := collector.requests[0]
			require.Equal(t, "gpt-5.4", u.model)
			require.Equal(t, tt.input, u.tokens.InputTokens)
			require.Equal(t, tt.output, u.tokens.OutputTokens)
			require.Equal(t, tt.cache, u.tokens.CacheReadTokens)
			require.True(t, u.complete && u.inputSeen && u.outputSeen)
			// A second upstream attempt must retain its own snapshot.
			require.NoError(t, tt.process(svc, c, strings.NewReader(stream)))
			require.Len(t, collector.requests, 2)
			require.NotSame(t, collector.requests[0], collector.requests[1])
			billing := NewBillingService(&config.Config{}, nil)
			billing.fallbackPrices["gpt-5.4"] = &ModelPricing{
				InputPricePerToken: 1, OutputPricePerToken: 2, CacheReadPricePerToken: 0.5,
			}
			account := &Account{RateMultiplier: ptrFloat64(9), Extra: map[string]any{AccountCostMultiplierExtraKey: 0.25}}
			cost, incomplete := collector.cost(billing, account)
			require.False(t, incomplete)
			require.NotNil(t, cost)
			require.InDelta(t, 2*0.25*(float64(tt.input)+2*float64(tt.output)+0.5*float64(tt.cache)), *cost, 1e-9)
			// Missing usage stays unknown, never a zero-cost successful observation.
			collector.requests = append(collector.requests, &pelicanTestUsage{})
			partialCost, incomplete := collector.cost(billing, account)
			require.True(t, incomplete)
			require.Equal(t, cost, partialCost)
		})
	}
}
