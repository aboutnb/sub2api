package requesttiming

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/util/transportdiag"
	"github.com/stretchr/testify/require"
)

func TestSmartProtocolTimingSnapshotCompatibility(t *testing.T) {
	c := New(time.Now(), 0)
	ctx := With(context.Background(), c)
	SetProtocolDecision(ctx, ProtocolDecision{Ingress: "ws", Upstream: "http", Candidate: "http", Mode: "auto", PredictionSource: "heuristic_cap"})
	SetProtocolDecision(ctx, ProtocolDecision{Upstream: "ws"})
	var first, second Snapshot
	c.WhenFinished(func(s Snapshot) { first = s })
	c.Finish(200, false)
	require.Equal(t, "http", first.ProtocolDecision.Upstream)
	first.ProtocolDecision.Upstream = "mutated"
	c.WhenFinished(func(s Snapshot) { second = s })
	require.Equal(t, "http", second.ProtocolDecision.Upstream)
	var legacy Snapshot
	require.NoError(t, json.Unmarshal([]byte(`{"version":1}`), &legacy))
	require.Nil(t, legacy.ProtocolDecision)
	raw, err := json.Marshal(legacy)
	require.NoError(t, err)
	require.NotContains(t, string(raw), "protocol_decision")
}

func TestSmartProtocolTurnTimingBoundAndOwnership(t *testing.T) {
	c := New(time.Now(), 0)
	ctx := With(context.Background(), c)
	event, content := 2, 30
	RecordWSTurn(ctx, WSTurnTiming{Turn: 1, Upstream: "ws", FirstUpstreamEventMS: &event, FirstActualContentMS: &content})
	event = 99
	content = 99
	for i := 2; i <= 130; i++ {
		RecordWSTurn(ctx, WSTurnTiming{Turn: i, Upstream: "http"})
	}
	var got Snapshot
	c.WhenFinished(func(s Snapshot) { got = s })
	c.Finish(200, false)
	require.Len(t, got.WSTurns, 128)
	require.True(t, got.Truncated)
	require.Equal(t, 2, *got.WSTurns[0].FirstUpstreamEventMS)
	require.Equal(t, 30, *got.WSTurns[0].FirstActualContentMS)
}

func TestRecordWSTurnFromTraceUsesObservedEventAndContent(t *testing.T) {
	started := time.Now()
	now := started
	c := newCollector(started, 0, func() time.Time { return now })
	ctx := With(context.Background(), c)
	ctx, trace := StartResponseAttempt(ctx, 7, 0, transportdiag.Route{Upstream: "websocket", Mode: "native"})
	now = now.Add(12 * time.Millisecond)
	Stage(ctx, "first_ws_event")
	now = now.Add(9 * time.Millisecond)
	Content(ctx, []byte(`{"type":"response.reasoning_text.delta","delta":"thinking"}`))
	now = now.Add(5 * time.Millisecond)
	Content(ctx, []byte(`{"type":"response.output_text.delta","delta":"hello"}`))
	RecordWSTurnFromTrace(ctx, 1, "native_websocket")
	trace.FinishResponseAttempt(nil, "completed")

	var got Snapshot
	c.WhenFinished(func(s Snapshot) { got = s })
	c.Finish(200, false)
	require.Len(t, got.WSTurns, 1)
	require.Equal(t, 12, *got.WSTurns[0].FirstUpstreamEventMS)
	require.Equal(t, 21, *got.WSTurns[0].FirstActualContentMS)
	require.Equal(t, "reasoning", got.WSTurns[0].FirstActualContentKind)
	require.Equal(t, "websocket_transport_not_observed", DeriveContentObservation(got).UpstreamSocket.Status)
}

func TestRecordWSTurnFromTraceRejectsMissingTraceAndInvalidTurn(t *testing.T) {
	c := New(time.Now(), 0)
	ctx := With(context.Background(), c)
	RecordWSTurnFromTrace(ctx, 1, "ws")
	ctx, _ = StartResponseAttempt(ctx, 1, 0, transportdiag.Route{})
	RecordWSTurnFromTrace(ctx, 0, "ws")
	var got Snapshot
	c.WhenFinished(func(s Snapshot) { got = s })
	c.Finish(200, false)
	require.Empty(t, got.WSTurns)
}

func BenchmarkContent(b *testing.B) {
	cases := []struct {
		name string
		data string
	}{
		{"openai_responses_text", `{"type":"response.output_text.delta","delta":"hello"}`},
		{"openai_chat_tool", `{"choices":[{"delta":{"tool_calls":[{"id":"call-1","type":"function"}]}}]}`},
		{"anthropic_text", `{"type":"content_block_delta","delta":{"type":"text_delta","text":"hello"}}`},
		{"gemini_text", `{"candidates":[{"content":{"parts":[{"text":"hello"}]}}]}`},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			c := New(time.Now(), 0)
			req := httptest.NewRequest("POST", "/", nil).WithContext(With(context.Background(), c))
			req, _ = StartAttempt(req, 1, 0)
			data := []byte(tc.data)
			b.ReportAllocs()
			b.SetBytes(int64(len(data)))
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				Content(req.Context(), data)
			}
		})
	}
}
