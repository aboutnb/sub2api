package requesttiming

import (
	"context"
	"math"
)

// ProtocolDecision is optional in existing timing JSON. Old rows remain absent.
// Values originate from server enums and bounded numeric aggregates only.
type ProtocolDecision struct {
	Ingress          string `json:"ingress"`
	Upstream         string `json:"upstream"`
	Candidate        string `json:"candidate"`
	Mode             string `json:"mode"`
	Reason           string `json:"reason"`
	PredictionSource string `json:"prediction_source"`
	PredictedOutput  int    `json:"predicted_output,omitempty"`
	Samples          int    `json:"samples"`
}

func SetProtocolDecision(ctx context.Context, d ProtocolDecision) {
	c := From(ctx)
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.finished && c.data.ProtocolDecision == nil {
		c.data.ProtocolDecision = &d
	}
}

// WSTurnTiming separates arrival of any upstream event from actual content.
// Nil means not observed. The existing timing row bounds the session to 128 turns.
type WSTurnTiming struct {
	Turn                   int    `json:"turn"`
	Upstream               string `json:"upstream"`
	FirstUpstreamEventMS   *int   `json:"first_upstream_event_ms,omitempty"`
	FirstActualContentKind string `json:"first_actual_content_kind,omitempty"`
	FirstActualContentMS   *int   `json:"first_actual_content_ms,omitempty"`
	UsageAvailable         *bool  `json:"usage_available"`
}

func cloneTurnTiming(t WSTurnTiming) WSTurnTiming {
	if t.UsageAvailable != nil {
		v := *t.UsageAvailable
		t.UsageAvailable = &v
	}
	if t.FirstUpstreamEventMS != nil {
		v := *t.FirstUpstreamEventMS
		t.FirstUpstreamEventMS = &v
	}
	if t.FirstActualContentMS != nil {
		v := *t.FirstActualContentMS
		t.FirstActualContentMS = &v
	}
	return t
}
func RecordWSTurn(ctx context.Context, t WSTurnTiming) {
	c := From(ctx)
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.finished {
		return
	}
	if len(c.data.WSTurns) >= 128 {
		c.data.Truncated = true
		return
	}
	c.data.WSTurns = append(c.data.WSTurns, cloneTurnTiming(t))
}

// RecordWSTurnFromTrace projects bounded first-event and first-content offsets
// from the logical WebSocket attempt. It deliberately records no handshake,
// socket, or upstream usage evidence that the pool does not expose.
func RecordWSTurnFromTrace(ctx context.Context, turn int, upstream string) {
	c := From(ctx)
	t, _ := ctx.Value(attemptKey{}).(*Trace)
	if c == nil || t == nil || t.c != c || turn < 1 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.finished || t.index < 0 || t.index >= len(c.data.Attempts) || len(c.data.WSTurns) >= 128 {
		if !c.finished && len(c.data.WSTurns) >= 128 {
			c.data.Truncated = true
		}
		return
	}
	a := c.data.Attempts[t.index]
	toMS := func(value float64, ok bool) *int {
		if !ok || !finite(value) || value < a.StartMS || (a.EndMS != nil && value > *a.EndMS) {
			return nil
		}
		ms := int(math.Round(value))
		return &ms
	}
	out := WSTurnTiming{Turn: turn, Upstream: upstream}
	out.FirstUpstreamEventMS = toMS(a.Events["first_ws_event"], hasEvent(a.Events, "first_ws_event"))
	for _, candidate := range []struct{ key, kind string }{
		{"first_reasoning", "reasoning"},
		{"first_visible_text", "text"},
		{"first_tool_call", "tool"},
		{"first_audio_output", "audio"},
		{"first_image_output", "image"},
	} {
		ms := toMS(a.Events[candidate.key], hasEvent(a.Events, candidate.key))
		if ms != nil && (out.FirstActualContentMS == nil || *ms < *out.FirstActualContentMS) {
			out.FirstActualContentMS = ms
			out.FirstActualContentKind = candidate.kind
		}
	}
	c.data.WSTurns = append(c.data.WSTurns, out)
}

func hasEvent(events map[string]float64, name string) bool {
	_, ok := events[name]
	return ok
}
