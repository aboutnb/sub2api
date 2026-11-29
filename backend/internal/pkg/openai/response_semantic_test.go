package openai

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestResponseSemanticTimingIgnoresMetadataAndEmptyContent(t *testing.T) {
	for _, tc := range []struct {
		name, event, payload string
		want                 bool
	}{
		{"metadata", "response.created", `{"response":{"status":"in_progress"}}`, false},
		{"empty text", "response.output_text.delta", `{"delta":""}`, false},
		{"object delta", "response.output_text.delta", `{"delta":{}}`, false},
		{"text", "response.output_text.delta", `{"delta":"hello"}`, true},
		{"whitespace", "response.output_text.delta", `{"delta":" "}`, true},
		{"reasoning starts", "response.output_item.added", `{"item":{"type":"reasoning"}}`, true},
		{"reasoning text", "response.reasoning_text.delta", `{"delta":"thinking"}`, true},
		{"tool input", "response.function_call_arguments.delta", `{"delta":"{"}`, true},
		{"completed", "response.completed", `{"response":{"output":[{"type":"function_call","arguments":"{}"}]}}`, false},
		{"failure", "response.failed", `{"error":{"message":"failed"}}`, false},
		{"invalid JSON", "response.output_text.delta", `{"delta":"hello"`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, ResponseStartsSemanticOutput([]byte(tc.payload), tc.event))
		})
	}
}
