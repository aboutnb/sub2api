package service

import (
	"encoding/json"
	"testing"
)

func TestPlazaMetadataPreservesUnknownCapabilities(t *testing.T) {
	var entry LiteLLMRawEntry
	if err := json.Unmarshal([]byte(`{"max_input_tokens":128000,"supports_vision":false}`), &entry); err != nil {
		t.Fatal(err)
	}
	if entry.MaxInputTokens != 128000 || entry.SupportsVision == nil || *entry.SupportsVision || entry.SupportsReasoning != nil {
		t.Fatalf("metadata: %+v", entry.ModelCapabilityMetadata)
	}
}
