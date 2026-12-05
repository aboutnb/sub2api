//go:build unit

package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/openai"
	"github.com/Wei-Shaw/sub2api/internal/regional/ledger"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

type optionalRecoverySettings struct {
	SettingRepository
	enable409 bool
}

func (s *optionalRecoverySettings) GetValue(_ context.Context, key string) (string, error) {
	if key == SettingKeyOpenAI400OmitEncryptedHistoryEnabled || key == SettingKeyOpenAI409OmitEncryptedHistoryEnabled && s.enable409 {
		return "true", nil
	}
	return "", nil
}

func TestNativeHTTPReadable409Continuation(t *testing.T) {
	for _, oauth := range []bool{false, true} {
		for _, stream := range []bool{false, true} {
			t.Run(fmt.Sprintf("oauth=%t/stream=%t", oauth, stream), func(t *testing.T) {
				svc := newOpenAIImageGenerationControlTestService(nil)
				svc.settingService = NewSettingService(&optionalRecoverySettings{enable409: true}, svc.cfg)
				calls := 0
				svc.httpUpstream = &safetyRuntimeUpstream{send: func(r *http.Request) (*http.Response, error) {
					calls++
					raw, err := io.ReadAll(r.Body)
					require.NoError(t, err)
					require.NotContains(t, string(raw), "cipher-old")
					require.False(t, gjson.GetBytes(raw, "conversation").Exists())
					require.Contains(t, string(raw), "visible history")
					require.Contains(t, string(raw), "current task")
					payload := "{\"id\":\"resp_readable\",\"status\":\"completed\",\"model\":\"gpt-5.6-sol\",\"output\":[{\"type\":\"message\",\"role\":\"assistant\",\"content\":[{\"type\":\"output_text\",\"text\":\"answer\"}]}],\"usage\":{\"input_tokens\":12,\"output_tokens\":3}}"
					contentType := "application/json"
					if stream {
						contentType = "text/event-stream"
						payload = "data: {\"type\":\"response.completed\",\"response\":" + payload + "}\n\n"
					}
					return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {contentType}}, Body: io.NopCloser(strings.NewReader(payload))}, nil
				}}
				account := newOpenAIImageGenerationControlTestAccount()
				if oauth {
					account.Type = AccountTypeOAuth
					account.Credentials = map[string]any{"access_token": "oauth-fixture"}
					account.Extra = map[string]any{"openai_passthrough": false}
				}
				c, w := newOpenAIImageGenerationControlTestContext(true, "test")
				c.Request.Header.Set("session_id", "readable-session")
				body := []byte(fmt.Sprintf("{\"model\":\"gpt-5.6-sol\",\"stream\":%t,\"conversation\":{\"id\":\"old-provider\"},\"input\":[{\"type\":\"agent_message\",\"role\":\"assistant\",\"encrypted_content\":\"cipher-old\",\"content\":\"visible history\"},{\"type\":\"message\",\"role\":\"user\",\"content\":\"current task\"}]}", stream))
				result, err := svc.Forward(context.Background(), c, account, body)
				require.NoError(t, err)
				require.NotNil(t, result)
				require.Equal(t, 1, calls)
				require.Contains(t, w.Body.String(), "answer")
			})
		}
	}
}
func (*optionalRecoverySettings) GetMultiple(context.Context, []string) (map[string]string, error) {
	return map[string]string{SettingKeyOpenAI400OmitEncryptedHistoryEnabled: "true"}, nil
}

func TestNativeHTTPRecoverySameRoute(t *testing.T) {
	for _, stream := range []bool{false, true} {
		t.Run(fmt.Sprint(stream), func(t *testing.T) {
			svc := newOpenAIImageGenerationControlTestService(nil)
			svc.settingService = NewSettingService(&optionalRecoverySettings{}, svc.cfg)
			calls := 0
			var firstAuth, firstURL string
			svc.httpUpstream = &safetyRuntimeUpstream{send: func(r *http.Request) (*http.Response, error) {
				calls++
				raw, err := io.ReadAll(r.Body)
				require.NoError(t, err)
				status, payload := http.StatusBadRequest, "{\"error\":{\"code\":\"invalid_encrypted_content\",\"message\":\"invalid encrypted content\"}}"
				if calls == 1 {
					firstAuth, firstURL = r.Header.Get("Authorization"), r.URL.String()
					require.Contains(t, string(raw), "cipher-old")
				} else {
					require.Equal(t, firstAuth, r.Header.Get("Authorization"))
					require.Equal(t, firstURL, r.URL.String())
					require.NotContains(t, string(raw), "cipher-old")
					require.Contains(t, string(raw), "current task")
					require.Contains(t, string(raw), "visible history")
					require.Equal(t, "gpt-5.6-sol", gjson.GetBytes(raw, "model").String())
					status, payload = http.StatusOK, "{\"id\":\"resp_recovered\",\"status\":\"completed\",\"model\":\"gpt-5.6-sol\",\"output\":[{\"type\":\"message\",\"role\":\"assistant\",\"content\":[{\"type\":\"output_text\",\"text\":\"answer\"}]}],\"usage\":{\"input_tokens\":12,\"output_tokens\":3}}"
				}
				contentType := "application/json"
				if stream && status == http.StatusOK {
					payload = "data: {\"type\":\"response.completed\",\"response\":" + payload + "}\n\n"
					contentType = "text/event-stream"
				}
				return &http.Response{StatusCode: status, Header: http.Header{"Content-Type": {contentType}}, Body: io.NopCloser(strings.NewReader(payload))}, nil
			}}
			account := newOpenAIImageGenerationControlTestAccount()
			c, w := newOpenAIImageGenerationControlTestContext(true, "test")
			c.Request.Header.Set("session_id", "recovery-session")
			result, err := svc.Forward(context.Background(), c, account, []byte(fmt.Sprintf("{\"model\":\"gpt-5.6-sol\",\"stream\":%t,\"input\":[{\"type\":\"agent_message\",\"role\":\"assistant\",\"encrypted_content\":\"cipher-old\",\"content\":\"visible history\"},{\"type\":\"message\",\"role\":\"user\",\"content\":\"current task\"}]}", stream)))
			require.NoError(t, err)
			require.NotNil(t, result)
			require.Equal(t, 2, calls)
			require.Contains(t, w.Body.String(), "answer")
		})
	}
}

func TestNativeHTTPRecoveryRejectsUnrelatedErrors(t *testing.T) {
	for _, status := range []int{http.StatusBadRequest, http.StatusInternalServerError} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			svc := newOpenAIImageGenerationControlTestService(nil)
			svc.settingService = NewSettingService(&optionalRecoverySettings{}, svc.cfg)
			calls := 0
			svc.httpUpstream = &safetyRuntimeUpstream{send: func(r *http.Request) (*http.Response, error) {
				calls++
				return &http.Response{StatusCode: status, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader("{\"error\":{\"code\":\"unrelated_error\",\"message\":\"rejected\"}}"))}, nil
			}}
			c, _ := newOpenAIImageGenerationControlTestContext(true, "test")
			c.Request.Header.Set("session_id", "recovery-negative")
			_, err := svc.Forward(context.Background(), c, newOpenAIImageGenerationControlTestAccount(), []byte("{\"model\":\"gpt-5.6-sol\",\"input\":[{\"type\":\"agent_message\",\"role\":\"assistant\",\"encrypted_content\":\"cipher-old\",\"content\":\"visible history\"},{\"type\":\"message\",\"role\":\"user\",\"content\":\"current task\"}]}"))
			require.Error(t, err)
			require.Equal(t, 1, calls)
		})
	}
}

func TestNativeHTTPRecoveryFailureCannotFailOver(t *testing.T) {
	for _, transportFailure := range []bool{false, true} {
		t.Run(fmt.Sprint(transportFailure), func(t *testing.T) {
			svc := newOpenAIImageGenerationControlTestService(nil)
			svc.settingService = NewSettingService(&optionalRecoverySettings{}, svc.cfg)
			calls := 0
			svc.httpUpstream = &safetyRuntimeUpstream{send: func(r *http.Request) (*http.Response, error) {
				calls++
				if calls > 1 && transportFailure {
					return nil, errors.New("connection interrupted after submission")
				}
				status := http.StatusBadRequest
				payload := `{"error":{"code":"invalid_encrypted_content","message":"invalid encrypted content"}}`
				if calls > 1 {
					status = http.StatusBadGateway
					payload = `{"error":{"code":"upstream_failure","message":"unknown result"}}`
				}
				return &http.Response{StatusCode: status, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(payload))}, nil
			}}
			c, _ := newOpenAIImageGenerationControlTestContext(true, "test")
			c.Request.Header.Set("session_id", "recovery-failed")
			_, err := svc.Forward(context.Background(), c, newOpenAIImageGenerationControlTestAccount(), []byte(`{"model":"gpt-5.6-sol","input":[{"type":"agent_message","role":"assistant","encrypted_content":"cipher-old","content":"visible history"},{"type":"message","role":"user","content":"current task"}]}`))
			require.ErrorContains(t, err, "automatic replay refused")
			var failover *UpstreamFailoverError
			require.False(t, errors.As(err, &failover))
			require.Equal(t, 2, calls)
		})
	}
}

func TestOptionalTransportBPSThroughForward(t *testing.T) {
	for _, stream := range []bool{false, true} {
		t.Run(fmt.Sprint(stream), func(t *testing.T) {
			wire := "event: response.completed\ndata: {\"type\":\"response.completed\",\"response\":{\"id\":\"resp_excel\",\"status\":\"completed\",\"model\":\"gpt-5.6-sol\",\"output\":[{\"type\":\"message\",\"role\":\"assistant\",\"content\":[{\"type\":\"output_text\",\"text\":\"21\"}]}],\"usage\":{\"input_tokens\":10,\"output_tokens\":2}}}\n\n"
			upstream := &httpUpstreamRecorder{resp: &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"text/event-stream"}}, Body: io.NopCloser(strings.NewReader(wire))}}
			svc := newOpenAIImageGenerationControlTestService(upstream)
			account := newOpenAIImageGenerationControlTestAccount()
			account.Type = AccountTypeOAuth
			account.Credentials = map[string]any{"client_id": openai.ExcelClientID, "access_token": "excel-token", "chatgpt_account_id": "workspace"}
			account.Extra = map[string]any{"openai_excel_bps": true, "openai_excel_bps_mihomo": false}
			c, w := newOpenAIImageGenerationControlTestContext(true, "test")
			c.Request.Header.Set("x-codex-turn-state", "must-not-leak")
			result, err := svc.Forward(context.Background(), c, account, []byte(fmt.Sprintf("{\"model\":\"gpt-5.6-sol\",\"input\":\"hello\",\"stream\":%t}", stream)))
			require.NoError(t, err)
			require.Equal(t, "bps.openai.com", upstream.lastReq.URL.Host)
			require.Equal(t, "Bearer excel-token", upstream.lastReq.Header.Get("Authorization"))
			require.Empty(t, upstream.lastReq.Header.Get("x-codex-turn-state"))
			require.Equal(t, 10, result.Usage.InputTokens)
			require.Equal(t, 2, result.Usage.OutputTokens)
			require.Contains(t, w.Body.String(), "21")
		})
	}
}

func TestOptionalTransportPrismThroughForward(t *testing.T) {
	for _, stream := range []bool{false, true} {
		t.Run(fmt.Sprint(stream), func(t *testing.T) {
			calls := 0
			adapter := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				require.Equal(t, "Bearer bridge-secret", r.Header.Get("Authorization"))
				require.Equal(t, "codex-token", r.Header.Get("X-Prism-OAuth-Token"))
				require.NotEmpty(t, r.Header.Get("X-Prism-Caller-ID"))
				payload := "{\"id\":\"resp_prism\",\"status\":\"completed\",\"model\":\"gpt-5.6-sol\",\"output\":[{\"type\":\"message\",\"content\":[{\"type\":\"output_text\",\"text\":\"answer\"}]}]}"
				if stream {
					payload = "data: {\"type\":\"response.completed\",\"response\":" + payload + "}\n\n"
				}
				_, _ = io.WriteString(w, payload)
			}))
			defer adapter.Close()
			native := &httpUpstreamRecorder{}
			svc := newOpenAIImageGenerationControlTestService(native)
			svc.cfg.Gateway.PrismBrowser.Enabled = true
			svc.cfg.Gateway.PrismBrowser.BaseURL = adapter.URL + "/v1"
			svc.cfg.Gateway.PrismBrowser.APIKey = "bridge-secret"
			account := newOpenAIImageGenerationControlTestAccount()
			account.Type = AccountTypeOAuth
			account.Credentials = map[string]any{"access_token": "codex-token"}
			account.Extra = map[string]any{"openai_prism_browser": true}
			c, w := newOpenAIImageGenerationControlTestContext(true, "test")
			ctx := context.WithValue(context.Background(), controlledExperimentContextKey{}, &controlledExperimentMode{channel: "prism"})
			result, err := svc.Forward(ctx, c, account, []byte(fmt.Sprintf("{\"model\":\"gpt-5.6-sol\",\"input\":\"hello\",\"stream\":%t}", stream)))
			require.NoError(t, err)
			require.Equal(t, 1, calls)
			require.Nil(t, native.lastReq)
			require.Contains(t, w.Body.String(), "answer")
			require.True(t, result.UsageUnavailable)
			require.ErrorContains(t, svc.RecordUsage(context.Background(), &OpenAIRecordUsageInput{Result: result}), "usage unavailable")
		})
	}
}

func TestOptionalTransportPrismRejectsUnbillableTrafficBeforeSend(t *testing.T) {
	for _, stream := range []bool{false, true} {
		t.Run(fmt.Sprint(stream), func(t *testing.T) {
			var calls atomic.Int32
			adapter := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls.Add(1) }))
			defer adapter.Close()
			native := &httpUpstreamRecorder{}
			svc := newOpenAIImageGenerationControlTestService(native)
			svc.cfg.Gateway.PrismBrowser.Enabled = true
			svc.cfg.Gateway.PrismBrowser.BaseURL = adapter.URL + "/v1"
			svc.cfg.Gateway.PrismBrowser.APIKey = "fixture"
			account := newOpenAIImageGenerationControlTestAccount()
			account.Type = AccountTypeOAuth
			account.Credentials = map[string]any{"access_token": "fixture"}
			account.Extra = map[string]any{"openai_prism_browser": true}
			c, w := newOpenAIImageGenerationControlTestContext(true, "test")
			c.Request.Header.Set("X-Prism-Usage", "trusted")
			c.Request.Header.Set("X-Controlled-Experiment", "true")
			result, err := svc.Forward(context.Background(), c, account, []byte(fmt.Sprintf(`{"model":"gpt-5.6-sol","input":"hello","stream":%t}`, stream)))
			require.ErrorContains(t, err, "paid forwarding disabled")
			require.Nil(t, result)
			require.Equal(t, http.StatusServiceUnavailable, w.Code)
			require.Contains(t, w.Body.String(), "prism_billing_unavailable")
			require.Zero(t, calls.Load())
			require.Nil(t, native.lastReq)
		})
	}
}

func TestRegionalMeterThroughForward(t *testing.T) {
	for _, stream := range []bool{false, true} {
		t.Run(fmt.Sprint(stream), func(t *testing.T) {
			payload := "{\"id\":\"resp_meter\",\"model\":\"gpt-5.6-sol\",\"status\":\"completed\",\"output\":[],\"usage\":{\"input_tokens\":12,\"output_tokens\":3}}"
			contentType := "application/json"
			if stream {
				payload = "data: {\"type\":\"response.completed\",\"response\":" + payload + "}\n\n"
				contentType = "text/event-stream"
			}
			native := &httpUpstreamRecorder{resp: &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {contentType}}, Body: io.NopCloser(strings.NewReader(payload))}}
			svc := newOpenAIImageGenerationControlTestService(native)
			l := &optionalRuntimeLedger{}
			svc.regionalMetering = &RegionalMetering{Ledger: l, Admit: func(_ context.Context, key *APIKey, account *Account, _ []byte) (ledger.Reservation, ledger.Price, error) {
				return ledger.Reservation{RequestID: "meter-full", UserID: key.UserID, APIKeyID: key.ID, AccountID: account.ID}, ledger.Price{Model: "gpt-5.6-sol", Input: 1_000_000_000, Output: 2_000_000_000, MaxInput: 1000, MaxOutput: 100}, nil
			}}
			c, _ := newOpenAIImageGenerationControlTestContext(true, "test")
			result, err := svc.Forward(context.Background(), c, newOpenAIImageGenerationControlTestAccount(), []byte(fmt.Sprintf("{\"model\":\"gpt-5.6-sol\",\"input\":\"hello\",\"max_output_tokens\":100,\"stream\":%t}", stream)))
			require.NoError(t, err)
			require.Equal(t, 1, l.starts)
			require.Equal(t, 1, l.completes)
			require.Zero(t, l.cancels)
			require.True(t, result.RegionalMetered)
		})
	}
}

type optionalRuntimeLedger struct {
	starts, cancels, completes int
	event                      ledger.Event
}

func (l *optionalRuntimeLedger) Reserve(context.Context, ledger.Reservation) (bool, error) {
	return true, nil
}
func (l *optionalRuntimeLedger) Start(context.Context, string) error { l.starts++; return nil }
func (l *optionalRuntimeLedger) CancelBeforeStart(context.Context, string) error {
	l.cancels++
	return nil
}
func (l *optionalRuntimeLedger) Complete(_ context.Context, event ledger.Event) error {
	l.completes++
	l.event = event
	return nil
}

func TestOptionalTransportExcelCredentialIsolation(t *testing.T) {
	svc := &OpenAIGatewayService{}
	account := &Account{Platform: PlatformOpenAI, Type: AccountTypeOAuth, Credentials: map[string]any{"access_token": "codex-token"}}
	token, err := svc.getExcelBPSAccessToken(context.Background(), account)
	require.ErrorContains(t, err, "independent Excel credential storage")
	require.Empty(t, token)
}

func TestRegionalMeterReserveSendAndSettle(t *testing.T) {
	keyID, groupID := int64(11), int64(9)
	c, _ := newOpenAIImageGenerationControlTestContext(true, "test")
	c.Set("api_key", &APIKey{ID: keyID, UserID: 22, GroupID: &groupID, Group: &Group{ID: groupID}})
	account := newOpenAIImageGenerationControlTestAccount()
	ledgerFake := &optionalRuntimeLedger{}
	svc := &OpenAIGatewayService{regionalMetering: &RegionalMetering{
		Ledger: ledgerFake,
		Admit: func(_ context.Context, key *APIKey, account *Account, _ []byte) (ledger.Reservation, ledger.Price, error) {
			return ledger.Reservation{RequestID: "meter-1", UserID: key.UserID, APIKeyID: key.ID, AccountID: account.ID}, ledger.Price{
				Model: "gpt-5.6-sol", Input: 1_000_000_000, Output: 2_000_000_000, MaxInput: 1000, MaxOutput: 100,
			}, nil
		},
	}}
	body := []byte("{\"model\":\"gpt-5.6-sol\",\"input\":\"hello\",\"max_output_tokens\":100}")
	ctx, finish, err := svc.beginRegionalMeter(context.Background(), c, account, body)
	require.NoError(t, err)
	require.NoError(t, regionalMeterHTTPRequest(mustRegionalRequest(t, ctx, body)))
	require.NoError(t, regionalMeterBeforeSend(ctx))
	terminal := []byte("{\"type\":\"response.completed\",\"response\":{\"usage\":{\"input_tokens\":12,\"output_tokens\":3}}}")
	regionalMeterObserveUsage(ctx, terminal, "response.completed")
	result := &OpenAIForwardResult{RequestID: "meter-1", Model: "gpt-5.6-sol", UpstreamModel: "gpt-5.6-sol", Usage: OpenAIUsage{InputTokens: 12, OutputTokens: 3}}
	require.NoError(t, regionalMeterFinishForward(ctx, result, nil, finish))
	require.Equal(t, 1, ledgerFake.starts)
	require.Equal(t, 1, ledgerFake.completes)
	require.Zero(t, ledgerFake.cancels)
	require.True(t, result.RegionalMetered)
	require.NoError(t, svc.RecordUsage(context.Background(), &OpenAIRecordUsageInput{Result: result}))
}

func TestRegionalMeterMissingTerminalRetainsReservation(t *testing.T) {
	keyID, groupID := int64(11), int64(9)
	c, _ := newOpenAIImageGenerationControlTestContext(true, "test")
	c.Set("api_key", &APIKey{ID: keyID, UserID: 22, GroupID: &groupID, Group: &Group{ID: groupID}})
	account := newOpenAIImageGenerationControlTestAccount()
	ledgerFake := &optionalRuntimeLedger{}
	svc := &OpenAIGatewayService{regionalMetering: &RegionalMetering{Ledger: ledgerFake, Admit: func(_ context.Context, key *APIKey, account *Account, _ []byte) (ledger.Reservation, ledger.Price, error) {
		return ledger.Reservation{RequestID: "meter-2", UserID: key.UserID, APIKeyID: key.ID, AccountID: account.ID}, ledger.Price{Model: "gpt-5.6-sol", Input: 1, Output: 1, MaxInput: 1000, MaxOutput: 100}, nil
	}}}
	ctx, finish, err := svc.beginRegionalMeter(context.Background(), c, account, []byte("{\"model\":\"gpt-5.6-sol\",\"input\":\"hello\",\"max_output_tokens\":100}"))
	require.NoError(t, err)
	require.NoError(t, regionalMeterBeforeSend(ctx))
	err = regionalMeterFinishForward(ctx, &OpenAIForwardResult{UsageUnavailable: true}, nil, finish)
	require.ErrorContains(t, err, "automatic retry refused")
	require.Equal(t, 1, ledgerFake.starts)
	require.Zero(t, ledgerFake.completes)
	require.Zero(t, ledgerFake.cancels)
}

func mustRegionalRequest(t *testing.T, ctx context.Context, body []byte) *http.Request {
	t.Helper()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://127.0.0.1/v1/responses", bytes.NewReader(body))
	require.NoError(t, err)
	return req
}

func TestRegionalMeterUnregisteredSendIsNotSuccess(t *testing.T) {
	c, _ := newOpenAIImageGenerationControlTestContext(true, "test")
	c.Set("api_key", &APIKey{ID: 11, UserID: 22})
	book := &optionalRuntimeLedger{}
	svc := &OpenAIGatewayService{regionalMetering: &RegionalMetering{Ledger: book,
		Admit: func(_ context.Context, key *APIKey, account *Account, _ []byte) (ledger.Reservation, ledger.Price, error) {
			return ledger.Reservation{RequestID: "unsent", UserID: key.UserID, APIKeyID: key.ID, AccountID: account.ID},
				ledger.Price{Model: "gpt-5.6-sol", Input: 1, Output: 1, MaxInput: 1000, MaxOutput: 100}, nil
		}}}
	ctx, finish, err := svc.beginRegionalMeter(context.Background(), c, newOpenAIImageGenerationControlTestAccount(),
		[]byte("{\"model\":\"gpt-5.6-sol\",\"input\":\"hello\",\"max_output_tokens\":100}"))
	require.NoError(t, err)
	require.ErrorContains(t, regionalMeterFinishForward(ctx, &OpenAIForwardResult{}, nil, finish), "automatic retry refused")
	require.Equal(t, 1, book.cancels)
	require.Zero(t, book.starts)
	require.Zero(t, book.completes)
}
