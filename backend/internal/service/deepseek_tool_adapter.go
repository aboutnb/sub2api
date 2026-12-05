package service

import (
	"context"
	"github.com/tidwall/gjson"
)

func sanitizeClientUpstreamErrorBody(status int, body []byte) []byte {
	if status >= 400 || (gjson.ValidBytes(body) && gjson.GetBytes(body, "error").Exists()) {
		return []byte(`{"error":{"type":"upstream_error","message":"Tool provider request failed"}}`)
	}
	return body
}

const (
	defaultOCRPricePer1kPages              = 1.5
	defaultDeepSeekTTSPricePerMillionChars = 300.0
	defaultDeepSeekASRPricePerHour         = 0.78
)

func (r *ModelPricingResolver) resolveChannelToolPricing(ctx context.Context, group *Group, model string) *ChannelModelPricing {
	if r == nil || group == nil || group.ID <= 0 {
		return nil
	}
	p := r.lookupChannelPricingNormalized(ctx, group.ID, model)
	if p == nil || p.BillingMode != BillingModePerRequest {
		return nil
	}
	for _, pattern := range p.Models {
		if normalizeChannelPricingModelName(pattern) == normalizeChannelPricingModelName(model) {
			if _, ok := validNonNegativeFinitePrice(p.PerRequestPrice); ok {
				return p
			}
		}
	}
	return nil
}
