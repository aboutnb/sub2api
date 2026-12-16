package requesttiming

import (
	"context"
	"encoding/json"
	"strings"
)

// Content records typed protocol observations without retaining generated text.
// The legacy first_semantic/first_visible meanings remain unchanged.
func Content(ctx context.Context, data []byte, eventTypes ...string) string {
	if From(ctx) == nil {
		return ""
	}
	var event struct {
		Type    string          `json:"type"`
		Delta   json.RawMessage `json:"delta"`
		Text    string          `json:"text"`
		Choices []struct {
			Delta struct {
				Content          json.RawMessage   `json:"content"`
				Reasoning        string            `json:"reasoning"`
				ReasoningContent string            `json:"reasoning_content"`
				ToolCalls        []json.RawMessage `json:"tool_calls"`
				FunctionCall     json.RawMessage   `json:"function_call"`
				Audio            json.RawMessage   `json:"audio"`
			} `json:"delta"`
		} `json:"choices"`
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text         string          `json:"text"`
					Thought      bool            `json:"thought"`
					FunctionCall json.RawMessage `json:"functionCall"`
					InlineData   struct {
						MimeType string `json:"mimeType"`
						Data     string `json:"data"`
					} `json:"inlineData"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
		Item struct {
			Type    string `json:"type"`
			Content []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
		} `json:"item"`
		ContentBlock struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content_block"`
	}
	if json.Unmarshal(data, &event) != nil {
		return ""
	}
	if event.Type == "" && len(eventTypes) > 0 {
		event.Type = strings.TrimSpace(eventTypes[0])
	}

	reasoning, visibleText, toolCall, audio, image := false, false, false, false, false
	switch event.Type {
	case "response.output_item.added", "response.output_item.done":
		switch event.Item.Type {
		case "reasoning":
			reasoning = true
		case "message":
			for _, part := range event.Item.Content {
				visibleText = visibleText || (part.Type == "output_text" && hasText(part.Text))
				audio = audio || part.Type == "output_audio"
				image = image || part.Type == "output_image"
			}
		case "function_call", "custom_tool_call", "web_search_call", "file_search_call", "computer_call", "code_interpreter_call", "mcp_call":
			toolCall = true
		}
	case "response.reasoning_text.delta", "response.reasoning_summary_text.delta":
		reasoning = rawMessageHasText(event.Delta)
	case "response.reasoning_text.done", "response.reasoning_summary_text.done":
		reasoning = hasText(event.Text)
	case "response.reasoning_summary_part.added", "response.reasoning_summary_part.done":
		reasoning = true
	case "response.output_text.delta":
		visibleText = rawMessageHasText(event.Delta)
	case "response.output_text.done":
		visibleText = hasText(event.Text)
	case "response.output_audio.delta", "response.audio.delta":
		audio = rawMessageHasText(event.Delta)
	case "response.image_generation_call.completed", "response.output_image.delta":
		image = true
	case "content_block_start":
		visibleText = event.ContentBlock.Type == "text" && hasText(event.ContentBlock.Text)
		switch event.ContentBlock.Type {
		case "tool_use", "server_tool_use":
			toolCall = true
		case "image":
			image = true
		case "audio":
			audio = true
		}
	case "content_block_delta":
		var delta struct {
			Type     string `json:"type"`
			Text     string `json:"text"`
			Thinking string `json:"thinking"`
			Audio    string `json:"audio"`
		}
		if json.Unmarshal(event.Delta, &delta) == nil {
			reasoning = delta.Type == "thinking_delta" && hasText(delta.Thinking)
			visibleText = delta.Type == "text_delta" && hasText(delta.Text)
			audio = strings.Contains(delta.Type, "audio") && hasText(delta.Audio)
		}
	}

	for _, choice := range event.Choices {
		delta := choice.Delta
		reasoning = reasoning || hasText(delta.Reasoning) || hasText(delta.ReasoningContent)
		visibleText = visibleText || rawMessageHasText(delta.Content)
		toolCall = toolCall || len(delta.ToolCalls) > 0 || hasJSONValue(delta.FunctionCall)
		audio = audio || hasJSONValue(delta.Audio)
		image = image || rawMessageHasImage(delta.Content)
	}
	for _, candidate := range event.Candidates {
		for _, part := range candidate.Content.Parts {
			if hasText(part.Text) {
				if part.Thought {
					reasoning = true
				} else {
					visibleText = true
				}
			}
			toolCall = toolCall || hasJSONValue(part.FunctionCall)
			if hasText(part.InlineData.Data) {
				mimeType := strings.ToLower(part.InlineData.MimeType)
				audio = audio || strings.HasPrefix(mimeType, "audio/")
				image = image || strings.HasPrefix(mimeType, "image/")
			}
		}
	}

	if reasoning {
		Stage(ctx, "first_reasoning")
	}
	if visibleText {
		Stage(ctx, "first_visible_text")
	}
	if toolCall {
		Stage(ctx, "first_tool_call")
	}
	if audio {
		Stage(ctx, "first_audio_output")
	}
	if image {
		Stage(ctx, "first_image_output")
	}
	switch {
	case visibleText:
		return "text"
	case toolCall:
		return "tool"
	case audio:
		return "audio"
	case image:
		return "image"
	case reasoning:
		return "reasoning"
	default:
		return ""
	}
}

func hasText(value string) bool { return strings.TrimSpace(value) != "" }

func hasJSONValue(raw json.RawMessage) bool {
	return len(raw) > 0 && string(raw) != "null" && string(raw) != "{}" && string(raw) != `""`
}

func rawMessageHasText(raw json.RawMessage) bool {
	if len(raw) == 0 || string(raw) == "null" {
		return false
	}
	var text string
	if json.Unmarshal(raw, &text) == nil {
		return hasText(text)
	}
	var parts []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	if json.Unmarshal(raw, &parts) == nil {
		for _, part := range parts {
			if (part.Type == "text" || part.Type == "output_text") && hasText(part.Text) {
				return true
			}
		}
	}
	return false
}

func rawMessageHasImage(raw json.RawMessage) bool {
	var parts []struct {
		Type     string          `json:"type"`
		ImageURL json.RawMessage `json:"image_url"`
	}
	if json.Unmarshal(raw, &parts) != nil {
		return false
	}
	for _, part := range parts {
		if part.Type == "image" || (part.Type == "image_url" && hasJSONValue(part.ImageURL)) {
			return true
		}
	}
	return false
}

type SocketEvidence struct {
	MinRTTMS        *float64 `json:"min_rtt_ms"`
	Retransmissions *uint64  `json:"retransmissions"`
	Status          string   `json:"status"`
	Source          string   `json:"source"`
	Scope           string   `json:"scope"`
}
type ContentObservation struct {
	SSEEventFirstMS              *float64       `json:"sse_event_first_ms"`
	SemanticFirstMS              *float64       `json:"semantic_first_ms"`
	ReasoningFirstMS             *float64       `json:"reasoning_first_ms"`
	VisibleTextFirstMS           *float64       `json:"visible_text_first_ms"`
	ToolCallFirstMS              *float64       `json:"tool_call_first_ms"`
	AudioOutputFirstMS           *float64       `json:"audio_output_first_ms"`
	ImageOutputFirstMS           *float64       `json:"image_output_first_ms"`
	ResponseByteFirstMS          *float64       `json:"response_byte_first_ms"`
	Status                       string         `json:"status"`
	Source                       string         `json:"source"`
	Scope                        string         `json:"scope"`
	ReasoningStreamingCapability string         `json:"reasoning_streaming_capability"`
	CapabilitySource             string         `json:"capability_source"`
	ClientSocket                 SocketEvidence `json:"client_socket"`
	UpstreamSocket               SocketEvidence `json:"upstream_socket"`
}

func UnknownContentObservation() ContentObservation {
	return ContentObservation{Status: "not_collected", Source: "none", Scope: "final_physical_http_attempt_offsets_from_application_entry", ReasoningStreamingCapability: "unknown", CapabilitySource: "none",
		ClientSocket:   SocketEvidence{Status: "not_collected_or_reverse_proxy_obscured", Source: "none", Scope: "client_to_server; application_direct_peer_may_be_reverse_proxy"},
		UpstreamSocket: SocketEvidence{Status: "not_collected", Source: "none", Scope: "server_to_upstream"}}
}
func DeriveContentObservation(s Snapshot) ContentObservation {
	out := UnknownContentObservation()
	if s.Truncated || len(s.Attempts) == 0 {
		return out
	}
	a, ok := finalContentAttempt(s)
	if !ok {
		return out
	}
	plugin := a.Kind == "egress" && a.Route.Mode == "plugin" && a.Route.Upstream == "plugin"
	websocket := a.Kind == "egress" && a.Route.Upstream == "websocket"
	if a.Kind != "http" && !plugin && !websocket {
		return out
	}
	out.Status = "partial"
	out.Source = "httptrace_and_typed_sse"
	if plugin {
		out.Source = "host_plugin_body_parser"
		out.Scope = "final_plugin_egress_attempt_offsets_from_application_entry"
		out.UpstreamSocket.Status = "plugin_transport_not_observed"
	} else if websocket {
		out.Source = "native_websocket_events"
		out.Scope = "final_websocket_egress_attempt_offsets_from_application_entry"
		out.UpstreamSocket.Status = "websocket_transport_not_observed"
	} else if a.ProxyConfigured || a.ProxyID > 0 {
		out.UpstreamSocket.Status = "proxy_obscured"
		out.UpstreamSocket.Scope = "server_to_configured_proxy; upstream_origin_socket_not_observed"
	}
	read := func(key string) *float64 {
		v, ok := a.Events[key]
		if a.EndMS == nil || !finite(*a.EndMS) {
			return nil
		}
		upper := *a.EndMS
		if !websocket && key != "first_byte" && finite(s.TotalMS) && s.TotalMS > upper {
			upper = s.TotalMS
		}
		if !ok || !finite(v) || !finite(a.StartMS) || a.StartMS < 0 || v < a.StartMS || v > upper {
			return nil
		}
		return &v
	}
	out.ReasoningFirstMS = read("first_reasoning")
	out.VisibleTextFirstMS = read("first_visible_text")
	out.ToolCallFirstMS = read("first_tool_call")
	out.AudioOutputFirstMS = read("first_audio_output")
	out.ImageOutputFirstMS = read("first_image_output")
	out.SSEEventFirstMS = read("first_sse_event_flush")
	out.SemanticFirstMS = read("first_semantic")
	if !plugin && !websocket {
		out.ResponseByteFirstMS = read("first_byte")
	}
	if out.ReasoningFirstMS != nil || out.VisibleTextFirstMS != nil || out.ToolCallFirstMS != nil || out.AudioOutputFirstMS != nil || out.ImageOutputFirstMS != nil || out.ResponseByteFirstMS != nil || out.SSEEventFirstMS != nil || out.SemanticFirstMS != nil {
		out.Status = "observed"
	}
	return out
}

// New snapshots identify the logical response owner explicitly. Physical HTTP
// retries are children of that owner; a native WS handshake is not the response.
// Historical snapshots keep their original last-attempt projection.
func finalContentAttempt(s Snapshot) (Attempt, bool) {
	if s.FinalResponseAttempt == 0 {
		return s.Attempts[len(s.Attempts)-1], true
	}
	root := s.FinalResponseAttempt - 1
	if root < 0 || root >= len(s.Attempts) || s.Attempts[root].Number != s.FinalResponseAttempt || s.Attempts[root].Parent != 0 {
		return Attempt{}, false
	}
	a := s.Attempts[root]
	if a.Route.Upstream == "websocket" || (a.Route.Upstream == "plugin" && a.Route.Mode == "plugin") {
		return a, true
	}
	for i := len(s.Attempts) - 1; i > root; i-- {
		if s.Attempts[i].Kind != "http" {
			continue
		}
		for parent := s.Attempts[i].Parent; parent > 0; {
			if parent == s.FinalResponseAttempt {
				return s.Attempts[i], true
			}
			index := parent - 1
			if index < 0 || index >= i || index >= len(s.Attempts) || s.Attempts[index].Parent >= parent {
				break
			}
			parent = s.Attempts[index].Parent
		}
	}
	return a, true
}

func NormalizeObservationEffort(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	if len(value) > 32 {
		return ""
	}
	return value
}
