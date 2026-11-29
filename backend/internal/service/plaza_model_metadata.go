package service

// ModelCapabilityMetadata carries catalogue facts only; absent values stay unknown.
// It is descriptive and never participates in billing or routing decisions.
type ModelCapabilityMetadata struct {
	MaxInputTokens          int64 `json:"max_input_tokens,omitempty"`
	MaxOutputTokens         int64 `json:"max_output_tokens,omitempty"`
	SupportsVision          *bool `json:"supports_vision,omitempty"`
	SupportsFunctionCalling *bool `json:"supports_function_calling,omitempty"`
	SupportsReasoning       *bool `json:"supports_reasoning,omitempty"`
}

func (s *ModelPlazaService) modelMetadata(name string) *ModelCapabilityMetadata {
	if s.pricingService == nil {
		return nil
	}
	p := s.pricingService.GetIdentifiedModelPricing(name)
	if p == nil {
		return nil
	}
	m := p.ModelCapabilityMetadata
	if m.MaxInputTokens == 0 && m.MaxOutputTokens == 0 && m.SupportsVision == nil && m.SupportsFunctionCalling == nil && m.SupportsReasoning == nil {
		return nil
	}
	return &m
}
