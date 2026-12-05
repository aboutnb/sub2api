//go:build unit

package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/regional/ledger"
	coderws "github.com/coder/websocket"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestRegionalTextInputBounds(t *testing.T) {
	for _, input := range []string{
		`"hello"`,
		`[{"role":"user","content":"hello"}]`,
		`[{"type":"message","role":"developer","content":[{"type":"input_text","text":"hello"}]},{"role":"assistant","content":[{"type":"output_text","text":"answer"}]}]`,
	} {
		_, _, err := regionalTextOutputBound([]byte(`{"model":"gpt-5.1","max_output_tokens":100,"input":` + input + `}`))
		require.NoError(t, err, input)
	}
	for _, input := range []string{
		`null`, `[]`, `123`,
		`[{"type":"item_reference","id":"provider-history"}]`,
		`[{"type":"function_call","role":"assistant","content":"tool"}]`,
		`[{"role":"tool","content":"tool"}]`,
		`[{"role":"user","content":null}]`,
		`[{"role":"user","content":[{"type":"input_image","image_url":"https://example.invalid/image"}]}]`,
		`[{"role":"user","content":[{"type":"input_text","text":"hello","image_url":"hidden"}]}]`,
		`[{"role":"user","content":"hello","id":"provider-history"}]`,
	} {
		_, _, err := regionalTextOutputBound([]byte(`{"model":"gpt-5.1","max_output_tokens":100,"input":` + input + `}`))
		require.Error(t, err, input)
	}
}

func TestRegionalMeterWebSocketTurns(t *testing.T) {
	runOptionalWebSocketTurns(t, false, false, false, false)
}

func TestNativeWSReadableRecoveryTurns(t *testing.T) {
	runOptionalWebSocketTurns(t, true, false, false, false)
}

func TestNativeWSRecoveryRetainsDeliveredOwner(t *testing.T) {
	runOptionalWebSocketTurns(t, true, true, false, false)
}

func TestNativeWSHTTPBridgeRecoveryTurns(t *testing.T) {
	runOptionalWebSocketTurns(t, true, false, true, false)
}

func TestNativeWSRecoveryFailureDoesNotReplay(t *testing.T) {
	for _, bridge := range []bool{false, true} {
		t.Run(fmt.Sprint(bridge), func(t *testing.T) { runOptionalWebSocketTurns(t, true, false, bridge, true) })
	}
}

type wsAdmissionRuntimeRepository struct {
	AccountRepository
	mu     sync.Mutex
	latest *Account
	err    error
}

func (r *wsAdmissionRuntimeRepository) GetOpenAITurnAdmission(context.Context, int64) (*Account, *Account, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.latest, nil, r.err
}

func TestNativeWSAdmissionChangesBeforeNextSend(t *testing.T) {
	for _, bridge := range []bool{false, true} {
		for _, change := range []string{"disabled", "group", "route", "credential", "store"} {
			t.Run(fmt.Sprintf("bridge=%v/%s", bridge, change), func(t *testing.T) {
				runOptionalWebSocketTurns(t, true, false, bridge, false, change)
			})
		}
	}
}

func runOptionalWebSocketTurns(t *testing.T, recovery, owned, bridge, failed bool, admissionChange ...string) {
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.Enabled = true
	cfg.Gateway.OpenAIWS.APIKeyEnabled = true
	cfg.Gateway.OpenAIWS.ResponsesWebsocketsV2 = true
	cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 1
	cfg.Gateway.OpenAIWS.MaxIdlePerAccount = 1
	cfg.Gateway.OpenAIWS.DialTimeoutSeconds = 3
	cfg.Gateway.OpenAIWS.ReadTimeoutSeconds = 3
	cfg.Gateway.OpenAIWS.WriteTimeoutSeconds = 3
	capture := &openAIWSCaptureConn{events: [][]byte{
		[]byte(`{"type":"response.completed","response":{"id":"resp_one","model":"gpt-5.1","usage":{"input_tokens":12,"output_tokens":3}}}`),
		[]byte(`{"type":"response.completed","response":{"id":"resp_two","model":"gpt-5.1","usage":{"input_tokens":15,"output_tokens":4}}}`),
	}}
	const ownedItem = `{"type":"agent_message","role":"assistant","encrypted_content":"delivered-cipher","content":"delivered history"}`
	if owned {
		capture.events[0] = []byte(`{"type":"response.completed","response":{"id":"resp_one","status":"completed","model":"gpt-5.1","output":[` + ownedItem + `],"usage":{"input_tokens":12,"output_tokens":3}}}`)
	}
	if failed {
		capture.events = [][]byte{[]byte(`{"type":"error","status":500,"error":{"code":"server_error","type":"server_error","message":"unknown upstream result"}}`)}
	}
	pool := newOpenAIWSConnPool(cfg)
	defer pool.Close()
	pool.setClientDialerForTest(&openAIWSCaptureDialer{conn: capture})
	book := &optionalRuntimeLedger{}
	turns := 0
	svc := &OpenAIGatewayService{cfg: cfg, httpUpstream: &httpUpstreamRecorder{}, cache: &stubGatewayCache{},
		openaiWSResolver: NewOpenAIWSProtocolResolver(cfg), toolCorrector: NewCodexToolCorrector(), openaiWSPool: pool,
		regionalMetering: &RegionalMetering{Ledger: book, Admit: func(_ context.Context, key *APIKey, account *Account, _ []byte) (ledger.Reservation, ledger.Price, error) {
			turns++
			return ledger.Reservation{RequestID: fmt.Sprint("ws-turn-", turns), UserID: key.UserID, APIKeyID: key.ID, AccountID: account.ID},
				ledger.Price{Model: "gpt-5.1", Input: 1_000_000_000, Output: 2_000_000_000, MaxInput: 1000, MaxOutput: 100}, nil
		}}}
	account := &Account{ID: 114, Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Status: StatusActive, Schedulable: true, Concurrency: 1,
		Credentials: map[string]any{"api_key": "fixture"}, Extra: map[string]any{"responses_websockets_v2_enabled": true}}
	admissionRepo := &wsAdmissionRuntimeRepository{latest: account}
	if len(admissionChange) > 0 {
		svc.accountRepo = admissionRepo
		svc.requireLatestTurnAdmission = true
	}
	if recovery {
		svc.regionalMetering = nil
		svc.settingService = NewSettingService(&optionalRecoverySettings{enable409: true}, cfg)
	}
	if bridge {
		cfg.Gateway.OpenAIWS.ModeRouterV2Enabled = true
		account.Extra["openai_apikey_responses_websockets_v2_mode"] = OpenAIWSIngressModeHTTPBridge
		svc.httpUpstream = &safetyRuntimeUpstream{send: func(r *http.Request) (*http.Response, error) {
			raw, err := io.ReadAll(r.Body)
			if err != nil {
				return nil, err
			}
			var request map[string]any
			if err := json.Unmarshal(raw, &request); err != nil {
				return nil, err
			}
			capture.mu.Lock()
			event := capture.events[len(capture.writes)]
			capture.writes = append(capture.writes, request)
			capture.mu.Unlock()
			return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"text/event-stream"}}, Body: io.NopCloser(strings.NewReader("data: " + string(event) + "\n\n"))}, nil
		}}
	}
	done := make(chan error, 1)
	settled := make(chan error, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := coderws.Accept(w, r, nil)
		if err != nil {
			done <- err
			return
		}
		defer conn.CloseNow()
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
		_, first, err := conn.Read(ctx)
		if err != nil {
			done <- err
			return
		}
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = r
		c.Request.Header.Set("session_id", "ws-acceptance")
		c.Set("api_key", &APIKey{ID: 11, UserID: 22})
		done <- svc.ProxyResponsesWebSocketFromClient(ctx, c, conn, account, "fixture", first, &OpenAIWSIngressHooks{
			AfterTurn: func(_ int, result *OpenAIForwardResult, err error) {
				if len(admissionChange) > 0 {
					latest := *account
					admissionRepo.mu.Lock()
					switch admissionChange[0] {
					case "disabled":
						latest.Schedulable = false
					case "group":
						latest.GroupIDs = []int64{99}
					case "route":
						latest.Credentials = map[string]any{"api_key": "fixture", "base_url": "https://changed.invalid"}
					case "credential":
						latest.Credentials = map[string]any{"api_key": "rotated-fixture"}
					case "store":
						admissionRepo.err = errors.New("admission database unavailable")
					}
					admissionRepo.latest = &latest
					admissionRepo.mu.Unlock()
				}
				if !recovery && err == nil && (result == nil || !result.RegionalMetered) {
					err = fmt.Errorf("turn skipped regional settlement")
				}
				settled <- err
			},
		})
	}))
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	conn, _, err := coderws.Dial(ctx, "ws"+strings.TrimPrefix(server.URL, "http"), nil)
	require.NoError(t, err)
	defer conn.CloseNow()
	for i := 0; i < 2; i++ {
		body := `{"type":"response.create","model":"gpt-5.1","max_output_tokens":100,"input":[{"role":"user","content":[{"type":"input_text","text":"hello"}]}]}`
		if recovery {
			body = `{"type":"response.create","model":"gpt-5.1","input":[{"type":"agent_message","role":"assistant","encrypted_content":"old-cipher","content":"visible history"},{"role":"user","content":"current task"}]}`
		}
		if owned {
			body = `{"type":"response.create","model":"gpt-5.1","input":[{"role":"user","content":"first task"}]}`
			if i > 0 {
				body = `{"type":"response.create","model":"gpt-5.1","input":[` + ownedItem + `,{"role":"user","content":"next task"}]}`
			}
		}
		err = conn.Write(ctx, coderws.MessageText, []byte(body))
		require.NoError(t, err)
		if len(admissionChange) > 0 && i == 1 {
			select {
			case err := <-done:
				require.ErrorContains(t, err, "request admission denied")
				require.True(t, IsOpenAITurnAdmissionError(err), "local refusal must retain its attribution")
				var failover *UpstreamFailoverError
				require.False(t, errors.As(err, &failover))
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
			capture.mu.Lock()
			defer capture.mu.Unlock()
			require.Len(t, capture.writes, 1, "rejected next turn must never reach upstream")
			return
		}
		_, response, err := conn.Read(ctx)
		if failed {
			if err == nil {
				require.NotContains(t, string(response), "response.completed")
			}
			select {
			case err := <-done:
				require.ErrorContains(t, err, "refused automatic replay")
				var failover *UpstreamFailoverError
				require.False(t, errors.As(err, &failover))
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
			capture.mu.Lock()
			defer capture.mu.Unlock()
			require.Len(t, capture.writes, 1)
			return
		}
		require.NoError(t, err)
		require.Contains(t, string(response), "response.completed")
		select {
		case err := <-settled:
			require.NoError(t, err)
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
	_ = conn.Close(coderws.StatusNormalClosure, "done")
	select {
	case err := <-done:
		require.NoError(t, err)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if recovery {
		capture.mu.Lock()
		defer capture.mu.Unlock()
		require.Len(t, capture.writes, 2)
		if owned {
			encoded, err := json.Marshal(capture.writes[1])
			require.NoError(t, err)
			require.Contains(t, string(encoded), "delivered-cipher")
			require.Contains(t, string(encoded), "next task")
			return
		}
		for _, raw := range capture.writes {
			encoded, err := json.Marshal(raw)
			require.NoError(t, err)
			require.NotContains(t, string(encoded), "old-cipher")
			require.Contains(t, string(encoded), "visible history")
			require.Contains(t, string(encoded), "current task")
		}
		return
	}
	require.Equal(t, 2, book.starts)
	require.Equal(t, 2, book.completes)
	require.Zero(t, book.cancels)
	require.Equal(t, "ws-turn-2", book.event.Usage.EventID)
}
