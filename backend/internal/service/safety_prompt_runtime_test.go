package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

type safetyRuntimeSettings struct {
	SettingRepository
	values map[string]string
}

func (r *safetyRuntimeSettings) GetMultiple(context.Context, []string) (map[string]string, error) {
	return r.values, nil
}
func (r *safetyRuntimeSettings) SetMultiple(_ context.Context, v map[string]string) error {
	r.values = v
	return nil
}

type safetyRuntimeUpstream struct {
	HTTPUpstream
	send func(*http.Request) (*http.Response, error)
}

func (u *safetyRuntimeUpstream) Do(r *http.Request, _ string, _ int64, _ int) (*http.Response, error) {
	return u.send(r)
}

func TestSafetyPromptProductionRoundTrip(t *testing.T) {
	for _, stream := range []bool{false, true} {
		t.Run(fmt.Sprintf("stream=%v", stream), func(t *testing.T) {
			t.Setenv("DATA_DIR", t.TempDir())
			cfg := &config.Config{}
			settings := NewSettingService(&safetyRuntimeSettings{}, cfg)
			require.NoError(t, settings.UpdateSafetyPromptConfig(context.Background(), SafetyPromptConfig{Enabled: true, SignalEnabled: true, RetentionDays: 30}))
			store := NewSafetyPromptStore()
			var marker string
			upstream := &safetyRuntimeUpstream{send: func(r *http.Request) (*http.Response, error) {
				raw, err := io.ReadAll(r.Body)
				require.NoError(t, err)
				require.Contains(t, gjson.GetBytes(raw, "instructions").String(), safetyPromptPolicy)
				inputs := gjson.GetBytes(raw, "input").Array()
				marker = strings.TrimPrefix(inputs[len(inputs)-1].Get("content.0.text").String(), safetyPromptMarkerPrefix+"\n")
				require.NotEmpty(t, marker)
				response := map[string]any{"output": []any{map[string]any{"type": "message", "role": "assistant", "content": []any{map[string]any{"type": "output_text", "text": marker}}}}, "usage": map[string]int{"input_tokens": 10, "output_tokens": 5}}
				encoded, err := json.Marshal(response)
				require.NoError(t, err)
				body, contentType := string(encoded), "application/json"
				if stream {
					delta, _ := json.Marshal(map[string]any{"type": "response.output_text.delta", "delta": marker})
					done, _ := json.Marshal(map[string]any{"type": "response.completed", "response": response})
					body = "data: " + string(delta) + "\n\ndata: " + string(done) + "\n\n"
					contentType = "text/event-stream"
				}
				return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": []string{contentType}}, Body: io.NopCloser(strings.NewReader(body))}, nil
			}}
			gateway := ProvideProductionOpenAIGatewayService(nil, nil, nil, nil, nil, nil, nil, cfg, nil, nil, nil, nil, nil, upstream, nil, nil, nil, nil, nil, nil, settings, nil, nil, nil, store, nil, nil)
			req, err := http.NewRequest(http.MethodPost, "https://example.test/responses", strings.NewReader(`{"model":"test-model","input":"hello"}`))
			require.NoError(t, err)
			resp, err := gateway.doOpenAIUpstream(req, "", &Account{ID: 1, Platform: PlatformOpenAI, Type: AccountTypeOAuth})
			require.NoError(t, err)
			raw, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			require.NoError(t, resp.Body.Close())
			require.Contains(t, string(raw), safetyPromptRefusal+marker)
			require.Contains(t, string(raw), `"input_tokens":10`)
			events := store.List(time.Time{}, time.Time{}, "", 30)
			require.Len(t, events, 1)
			require.Equal(t, int64(1), events[0].UpstreamAccountID)
			require.Len(t, NewSafetyPromptStore().List(time.Time{}, time.Time{}, "", 30), 1, "audit survives restart")
		})
	}
}

func TestSafetyPromptDisabledAndAPIKeyPreservePayload(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		t.Run(fmt.Sprint(enabled), func(t *testing.T) {
			settings := NewSettingService(&safetyRuntimeSettings{}, &config.Config{})
			require.NoError(t, settings.UpdateSafetyPromptConfig(context.Background(), SafetyPromptConfig{Enabled: enabled, SignalEnabled: true, RetentionDays: 30}))
			original := `{"model":"test","input":"hello"}`
			gateway := &OpenAIGatewayService{settingService: settings, safetyPromptStore: &SafetyPromptStore{}, httpUpstream: &safetyRuntimeUpstream{send: func(r *http.Request) (*http.Response, error) {
				raw, err := io.ReadAll(r.Body)
				require.NoError(t, err)
				require.Equal(t, original, string(raw))
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("unchanged"))}, nil
			}}}
			accountType := AccountTypeOAuth
			if enabled {
				accountType = AccountTypeAPIKey
			}
			req, err := http.NewRequest(http.MethodPost, "https://example.test/responses", strings.NewReader(original))
			require.NoError(t, err)
			resp, err := gateway.doOpenAIUpstream(req, "", &Account{ID: 1, Platform: PlatformOpenAI, Type: accountType})
			require.NoError(t, err)
			raw, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			require.NoError(t, resp.Body.Close())
			require.Equal(t, "unchanged", string(raw))
		})
	}
}
