package service

import (
	"context"
	"testing"
)

type plazaListedFixture []string

func (f plazaListedFixture) GetAvailableModels(context.Context, *int64, string) []string { return f }

func TestPlazaListedModelsPreservesConfiguredAndUnpricedModels(t *testing.T) {
	s := &ModelPlazaService{listedModels: plazaListedFixture{"configured", "UNPRICED", "unpriced", "*", " "}}
	pricing := &ChannelModelPricing{BillingMode: BillingModeToken}
	pg := &PlazaGroup{Models: []PlazaModel{{Name: "configured", Pricing: pricing}}}
	s.appendListedModels(context.Background(), pg, &Group{ID: 1, Platform: "openai"})
	if len(pg.Models) != 2 {
		t.Fatalf("models: %#v", pg.Models)
	}
	if pg.Models[0].Pricing != pricing {
		t.Fatal("configured pricing overwritten")
	}
	if pg.Models[1].Pricing != nil {
		t.Fatal("unpriced model given fabricated price")
	}
}
