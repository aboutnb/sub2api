package service

import "testing"

func TestMiniMaxH3EndpointClassification(t *testing.T) {
	for _, endpoint := range []GrokMediaEndpoint{MiniMaxH3EndpointStatus, MiniMaxH3EndpointContent} {
		if !endpoint.IsVideoLookupRequest() || endpoint.RequiresRequestBody() || endpoint.IsGenerationRequest() {
			t.Fatalf("incorrect lookup classification: %s", endpoint)
		}
	}
	if !MiniMaxH3EndpointCreate.RequiresRequestBody() || !MiniMaxH3EndpointCreate.IsGenerationRequest() {
		t.Fatal("create must enforce generation validation")
	}
}

func TestMiniMaxH3QuoteRejectsAmbiguousTariffs(t *testing.T) {
	for _, tariff := range []map[string]float64{
		{}, {"per_second": 1, "request_6s": 2}, {"request_6s": -1}, {"unknown": 1},
	} {
		if _, err := QuoteMiniMaxH3Video(map[string]map[string]float64{MiniMaxH3PriceFamily: tariff}, 6); err == nil {
			t.Fatalf("accepted invalid tariff: %v", tariff)
		}
	}
	if _, err := QuoteMiniMaxH3Video(map[string]map[string]float64{MiniMaxH3PriceFamily: {"request_6s": 1}}, 5); err == nil {
		t.Fatal("accepted duration different from fixed-price tariff")
	}
}
