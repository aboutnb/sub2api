package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

const globalModelPricingKey = "global_default_model_pricing"

// A single shared default price list. Group/channel overrides remain separate.
type globalModelPricingStore struct {
	mu       sync.Mutex
	repo     SettingRepository
	entries  []ChannelModelPricing
	loadedAt time.Time
}

func ProvideBillingService(cfg *config.Config, pricing *PricingService, repo SettingRepository) (*BillingService, error) {
	s := NewBillingService(cfg, pricing)
	s.globalPricing = &globalModelPricingStore{repo: repo}
	_, err := s.GlobalModelPricing(context.Background())
	return s, err
}

func (s *BillingService) GlobalModelPricing(ctx context.Context) ([]ChannelModelPricing, error) {
	if s.globalPricing == nil {
		return []ChannelModelPricing{}, nil
	}
	g := s.globalPricing
	g.mu.Lock()
	defer g.mu.Unlock()
	entries, err := g.load(ctx, true)
	if err != nil {
		return nil, err
	}
	out := make([]ChannelModelPricing, len(entries))
	for i := range entries {
		out[i] = cloneGlobalPrice(entries[i])
	}
	return out, nil
}

func (g *globalModelPricingStore) load(ctx context.Context, force bool) ([]ChannelModelPricing, error) {
	if force || time.Since(g.loadedAt) > 3*time.Second {
		ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		value, err := g.repo.GetValue(ctx, globalModelPricingKey)
		if err != nil && !errors.Is(err, ErrSettingNotFound) {
			return nil, err
		}
		entries := []ChannelModelPricing{}
		if value != "" {
			if err := json.Unmarshal([]byte(value), &entries); err != nil {
				return nil, err
			}
			if err := validatePricingEntries(entries); err != nil {
				return nil, err
			}
			for _, p := range entries {
				if !p.BillingMode.IsValid() || len(p.Models) == 0 ||
					((p.BillingMode == BillingModeToken || p.BillingMode == "") && (p.InputPrice == nil || p.OutputPrice == nil)) {
					return nil, fmt.Errorf("invalid persisted global model price")
				}
			}
		}
		g.entries, g.loadedAt = entries, time.Now()
	}
	return g.entries, nil
}

func (s *BillingService) globalModelPrice(model string) *ChannelModelPricing {
	if s == nil || s.globalPricing == nil {
		return nil
	}
	g := s.globalPricing
	g.mu.Lock()
	defer g.mu.Unlock()
	// A transient database outage retains the last successfully loaded prices.
	entries, err := g.load(context.Background(), false)
	if err != nil {
		entries = g.entries
		g.loadedAt = time.Now()
	}
	p := matchGroupModelPricing(&Group{ModelPricing: entries}, model)
	if p == nil {
		return nil
	}
	copy := cloneGlobalPrice(*p)
	return &copy
}

func cloneGlobalPrice(p ChannelModelPricing) ChannelModelPricing {
	// These entries have already passed JSON/finite-number validation.
	data, _ := json.Marshal(p)
	var copy ChannelModelPricing
	_ = json.Unmarshal(data, &copy)
	return copy
}

func (s *BillingService) SaveGlobalModelPricing(ctx context.Context, entries []ChannelModelPricing) error {
	if s.globalPricing == nil {
		return fmt.Errorf("global pricing storage is unavailable")
	}
	// Round-trip also rejects non-finite numbers and detaches all caller pointers.
	data, err := json.Marshal(entries)
	if err != nil {
		return infraerrors.BadRequest("INVALID_GLOBAL_PRICING", "invalid prices")
	}
	var clean []ChannelModelPricing
	if err := json.Unmarshal(data, &clean); err != nil {
		return err
	}
	if len(clean) > 500 {
		return infraerrors.BadRequest("INVALID_GLOBAL_PRICING", "at most 500 price entries are allowed")
	}
	for i := range clean {
		p := &clean[i]
		p.ID, p.ChannelID, p.Platform = 0, 0, ""
		if len(p.Models) == 0 {
			return infraerrors.BadRequest("INVALID_GLOBAL_PRICING", "model name is required")
		}
		for j, model := range p.Models {
			p.Models[j] = normalizeChannelPricingModelName(model)
			if p.Models[j] == "" || strings.Contains(p.Models[j], "*") {
				return infraerrors.BadRequest("INVALID_GLOBAL_PRICING", "global prices require exact model names; wildcards are not allowed")
			}
		}
		if !p.BillingMode.IsValid() {
			return infraerrors.BadRequest("INVALID_GLOBAL_PRICING", "invalid billing mode")
		}
		if len(p.Intervals) > 0 || p.TimePricing != nil {
			return infraerrors.BadRequest("INVALID_GLOBAL_PRICING", "global defaults use flat prices; configure tiers and schedules on channels")
		}
		if p.BillingMode == "" {
			p.BillingMode = BillingModeToken
		}
		if p.BillingMode == BillingModeToken && (p.InputPrice == nil || p.OutputPrice == nil) {
			return infraerrors.BadRequest("INVALID_GLOBAL_PRICING", "token prices require both input and output prices")
		}
	}
	if err := validatePricingEntries(clean); err != nil {
		return err
	}
	data, err = json.Marshal(clean)
	if err != nil {
		return err
	}
	g := s.globalPricing
	g.mu.Lock()
	defer g.mu.Unlock()
	if err := g.repo.Set(ctx, globalModelPricingKey, string(data)); err != nil {
		return err
	}
	g.entries, g.loadedAt = clean, time.Now()
	return nil
}
