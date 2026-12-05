package service

import (
	_ "embed"
	"encoding/json"
	"strings"
	"sync"
)

//go:embed model_capabilities.json
var curatedCapabilitiesJSON []byte
var curatedCapabilitiesOnce sync.Once
var curatedCapabilities map[string]ModelCapabilityMetadata

func curatedModelMetadata(name string) *ModelCapabilityMetadata {
	curatedCapabilitiesOnce.Do(func() {
		var payload struct {
			Models map[string]ModelCapabilityMetadata `json:"models"`
		}
		if json.Unmarshal(curatedCapabilitiesJSON, &payload) == nil {
			curatedCapabilities = payload.Models
		}
	})
	id := strings.ToLower(strings.TrimSpace(name))
	m, ok := curatedCapabilities[id]
	if !ok {
		if slash := strings.LastIndexByte(id, '/'); slash >= 0 {
			m, ok = curatedCapabilities[id[slash+1:]]
		}
	}
	if !ok {
		return nil
	}
	m.InputModalities = append([]string(nil), m.InputModalities...)
	m.OutputModalities = append([]string(nil), m.OutputModalities...)
	return &m
}

// ModelCapabilityMetadata carries catalogue facts only; absent values stay unknown.
// It is descriptive and never participates in billing or routing decisions.
type ModelCapabilityMetadata struct {
	DisplayName              string   `json:"display_name,omitempty"`
	Description              string   `json:"description,omitempty"`
	InputModalities          []string `json:"input_modalities,omitempty"`
	OutputModalities         []string `json:"output_modalities,omitempty"`
	SupportsStructuredOutput *bool    `json:"supports_response_schema,omitempty"`
	MaxInputTokens           int64    `json:"max_input_tokens,omitempty"`
	MaxOutputTokens          int64    `json:"max_output_tokens,omitempty"`
	SupportsVision           *bool    `json:"supports_vision,omitempty"`
	SupportsFunctionCalling  *bool    `json:"supports_function_calling,omitempty"`
	SupportsReasoning        *bool    `json:"supports_reasoning,omitempty"`
}

// ModelMetadata is shared by the plaza and authenticated canvas discovery.
// An unknown model never borrows capabilities from a guessed family.
func (s *ModelPlazaService) ModelMetadata(name string) *ModelCapabilityMetadata {
	if s.pricingService == nil {
		return curatedModelMetadata(name)
	}
	p := s.pricingService.GetIdentifiedModelPricing(name)
	if p == nil {
		return curatedModelMetadata(name)
	}
	m := p.ModelCapabilityMetadata
	if curated := curatedModelMetadata(name); curated != nil {
		// The explicit local/price-catalog fields win; curated facts fill gaps only.
		if m.DisplayName == "" {
			m.DisplayName = curated.DisplayName
		}
		if m.Description == "" {
			m.Description = curated.Description
		}
		if m.MaxInputTokens == 0 {
			m.MaxInputTokens = curated.MaxInputTokens
		}
		if m.MaxOutputTokens == 0 {
			m.MaxOutputTokens = curated.MaxOutputTokens
		}
		if len(m.InputModalities) == 0 {
			m.InputModalities = curated.InputModalities
		}
		if len(m.OutputModalities) == 0 {
			m.OutputModalities = curated.OutputModalities
		}
		if m.SupportsReasoning == nil {
			m.SupportsReasoning = curated.SupportsReasoning
		}
		if m.SupportsVision == nil {
			m.SupportsVision = curated.SupportsVision
		}
		if m.SupportsFunctionCalling == nil {
			m.SupportsFunctionCalling = curated.SupportsFunctionCalling
		}
		if m.SupportsStructuredOutput == nil {
			m.SupportsStructuredOutput = curated.SupportsStructuredOutput
		}
	}
	if m.MaxInputTokens == 0 && m.MaxOutputTokens == 0 && m.SupportsVision == nil && m.SupportsFunctionCalling == nil && m.SupportsReasoning == nil && m.SupportsStructuredOutput == nil && m.DisplayName == "" && m.Description == "" && len(m.InputModalities) == 0 && len(m.OutputModalities) == 0 {
		return nil
	}
	m.InputModalities = append([]string(nil), m.InputModalities...)
	m.OutputModalities = append([]string(nil), m.OutputModalities...)
	return &m
}
