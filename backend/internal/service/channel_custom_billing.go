package service

import (
	"context"
)

const channelCustomBillingKey = "custom_billing_enabled"

// Retain legacy metadata on unrelated edits; it no longer resolves public prices.
const plazaShowOriginal = "plaza_show_original_price"
const plazaOriginalPrices = "plaza_original_prices"

type publicModelPricingKey struct{}

// QQ and supplier exports use catalog quotes independently of Model Plaza.
func publicModelPricingContext(ctx context.Context) context.Context {
	return context.WithValue(ctx, publicModelPricingKey{}, true)
}

func isPublicModelPricing(ctx context.Context) bool {
	return ctx != nil && ctx.Value(publicModelPricingKey{}) == true
}

// Read legacy feature metadata for compatibility checks, not price resolution.
func (c *Channel) CustomBillingEnabled() bool {
	if c == nil {
		return false
	}
	if enabled, ok := c.FeaturesConfig[channelCustomBillingKey].(bool); ok {
		return enabled
	}
	return true
}

// Known non-token catalog units must not be replaced by an administrator's
// per-request prices or by a guessed token price.
func (s *BillingService) catalogUnitPricing(model string) *ChannelModelPricing {
	if price, ok := DeepSeekToolOfficialUnitPrice(model); ok {
		return &ChannelModelPricing{BillingMode: BillingModePerRequest, PerRequestPrice: &price}
	}
	card := &ChannelModelPricing{}
	for i, size := range []string{"1K", "2K", "4K"} {
		if price, ok := getDefaultGrokImagineImagePrice(model, size); ok {
			card.BillingMode = BillingModeImage
			card.Intervals = append(card.Intervals, PricingInterval{TierLabel: size, PerRequestPrice: &price, SortOrder: i})
		}
	}
	if len(card.Intervals) > 0 {
		return card
	}
	for i, resolution := range []string{"480p", "720p", "1080p"} {
		if price, ok := getDefaultGrokImagineVideoPrice(model, resolution); ok {
			card.BillingMode = BillingModeVideo
			card.Intervals = append(card.Intervals, PricingInterval{TierLabel: resolution, PerRequestPrice: &price, SortOrder: i})
		}
	}
	if len(card.Intervals) > 0 {
		return card
	}
	if s.pricingService != nil {
		if lp := s.pricingService.GetModelPricing(model); lp != nil && lp.Mode == "image_generation" && lp.OutputCostPerImage > 0 {
			return synthesizePricingFromLiteLLM(lp, nil)
		}
	}
	return nil
}
