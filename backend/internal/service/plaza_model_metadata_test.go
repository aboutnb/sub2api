package service

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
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

func TestSharedModelMetadataPreservesPricingAndCopiesModalities(t *testing.T) {
	pricing := newPricingServiceWithOverride(t, `{"custom-image":{"description":"Image editing","output_modalities":["image"],"supports_response_schema":false}}`)
	data, err := pricing.parsePricingData([]byte(`{"custom-image":{"input_cost_per_token":0.000002,"max_input_tokens":16000}}`))
	require.NoError(t, err)
	pricing.pricingData = data
	svc := &ModelPlazaService{pricingService: pricing}
	metadata := svc.ModelMetadata("custom-image")
	require.NotNil(t, metadata)
	require.Equal(t, "Image editing", metadata.Description)
	require.Equal(t, []string{"image"}, metadata.OutputModalities)
	require.NotNil(t, metadata.SupportsStructuredOutput)
	require.False(t, *metadata.SupportsStructuredOutput)
	metadata.OutputModalities[0] = "video"
	require.Equal(t, []string{"image"}, svc.ModelMetadata("custom-image").OutputModalities)
	require.Equal(t, 0.000002, data["custom-image"].InputCostPerToken)
	require.Nil(t, svc.ModelMetadata("unknown-custom-image"))
}

func TestCuratedMetadataWithoutPriceDoesNotEnableBilling(t *testing.T) {
	pricing := &PricingService{pricingData: map[string]*LiteLLMModelPricing{}}
	svc := &ModelPlazaService{pricingService: pricing}
	m := svc.ModelMetadata("deepseek-flash")
	require.NotNil(t, m)
	require.NotEmpty(t, m.OutputModalities)
	require.Nil(t, pricing.GetIdentifiedModelPricing("deepseek-flash"))
	require.Nil(t, svc.ModelMetadata("unknown-model"))
	require.NotNil(t, svc.ModelMetadata("provider/deepseek-flash"))
}
