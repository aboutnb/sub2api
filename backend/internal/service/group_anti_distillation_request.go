package service

import (
	"context"
	"encoding/json"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/apicompat"
)

// CheckRequest narrows an active cooldown to low-flow requests. A cooldown is
// evidence about a user/group, not a reason to reject every request they make.
func (s *GroupAntiDistillationService) CheckRequest(ctx context.Context, userID, groupID, keyID int64, body []byte, protocol string, hasPriorTurn bool) (time.Duration, error) {
	remaining, err := s.Check(ctx, userID, groupID, keyID)
	if err != nil || remaining <= 0 {
		return remaining, err
	}
	cfg, err := s.GetConfig(ctx, groupID)
	if err != nil {
		return 0, err
	}
	if !groupProtectionLowFlowRequest(body, protocol, cfg.LowTokenThreshold, hasPriorTurn) {
		return 0, nil
	}
	return remaining, nil
}

func groupProtectionLowFlowRequest(body []byte, protocol string, threshold int, hasPriorTurn bool) bool {
	var fields map[string]json.RawMessage
	if threshold <= 0 || json.Unmarshal(body, &fields) != nil || fields == nil {
		return false
	}
	var req *apicompat.ResponsesRequest
	var err error
	var outputLimit *int
	switch protocol {
	case ContentModerationProtocolOpenAIResponses:
		req = &apicompat.ResponsesRequest{}
		err = json.Unmarshal(body, req)
		outputLimit = req.MaxOutputTokens
	case ContentModerationProtocolOpenAIChat:
		var chat apicompat.ChatCompletionsRequest
		if json.Unmarshal(body, &chat) != nil {
			return false
		}
		outputLimit = chat.MaxCompletionTokens
		if outputLimit == nil {
			outputLimit = chat.MaxTokens
		}
		req, err = apicompat.ChatCompletionsToResponses(&chat)
	case ContentModerationProtocolAnthropicMessages:
		var messages apicompat.AnthropicRequest
		if json.Unmarshal(body, &messages) != nil {
			return false
		}
		outputLimit = &messages.MaxTokens
		req, err = apicompat.AnthropicToResponses(&messages)
	default:
		return false
	}
	if err != nil || req == nil {
		return false
	}
	// A short prompt can legitimately request a long response, and a short
	// response can process a large prompt. Require both sides to be low-flow.
	// Without an explicit output cap, actual output is unknown: fail open.
	if outputLimit == nil || *outputLimit <= 0 || *outputLimit >= threshold {
		return false
	}
	// Server-side history, media and unknown input types cannot be accurately
	// counted here. Fail open rather than classify a normal request as low-flow.
	if hasPriorTurn || len(fields["previous_response_id"]) > 0 || len(fields["conversation"]) > 0 || !groupProtectionTextOnly(fields) {
		return false
	}
	tokens, err := estimateOpenAIInputTokens(openAIInputTokensCountRequest{
		Model: req.Model, Instructions: req.Instructions, Input: req.Input,
		Tools: req.Tools, ToolChoice: req.ToolChoice,
	})
	return err == nil && tokens > 0 && tokens < threshold
}

func groupProtectionTextOnly(fields map[string]json.RawMessage) bool {
	var value any
	for _, name := range []string{"input", "messages", "system"} {
		if raw := fields[name]; len(raw) > 0 {
			if json.Unmarshal(raw, &value) != nil || !groupProtectionTextValue(value) {
				return false
			}
		}
	}
	return true
}

func groupProtectionTextValue(value any) bool {
	switch v := value.(type) {
	case map[string]any:
		if kind, ok := v["type"].(string); ok {
			switch kind {
			case "message", "text", "input_text", "output_text", "function_call", "function_call_output", "tool_use", "tool_result", "thinking", "redacted_thinking":
			default:
				return false
			}
		}
		for key, child := range v {
			switch key {
			case "image_url", "input_audio", "file", "file_id", "item_reference":
				return false
			}
			if !groupProtectionTextValue(child) {
				return false
			}
		}
	case []any:
		for _, child := range v {
			if !groupProtectionTextValue(child) {
				return false
			}
		}
	}
	return true
}
