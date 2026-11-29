package service

import (
	"fmt"
	"strings"
)

func plazaMiniMaxH3DisplayPricing(group *Group) *ChannelModelPricing {
	if group == nil {
		return nil
	}
	tariff := group.VideoModelPrices[MiniMaxH3PriceFamily]
	if len(tariff) != 1 {
		return nil
	}
	for key := range tariff {
		seconds := 1
		mode := BillingModeVideo
		if key != MiniMaxH3PerSecond {
			duration, ok := miniMaxH3RequestSeconds(key)
			if !ok {
				return nil
			}
			seconds, mode = duration, BillingModePerRequest
		}
		price, err := QuoteMiniMaxH3Video(group.VideoModelPrices, seconds)
		if err != nil {
			return nil
		}
		result := &ChannelModelPricing{BillingMode: mode, PerRequestPrice: &price}
		if mode == BillingModePerRequest {
			result.Intervals = []PricingInterval{{TierLabel: fmt.Sprintf("%ds", seconds), PerRequestPrice: &price}}
		}
		return result
	}
	return nil
}

// Use the same group lookup as video billing; missing tiers retain channel prices.
func plazaVideoDisplayPricing(p *ChannelModelPricing, model string, group *Group) *ChannelModelPricing {
	if p == nil || group == nil {
		return p
	}
	out := p.Clone()
	out.Intervals = nil
	for i, resolution := range []string{"480p", "720p", "1080p"} {
		price := group.GetVideoPriceForModel(model, resolution)
		if price == nil {
			for _, tier := range p.Intervals {
				if strings.EqualFold(tier.TierLabel, resolution) {
					price = tier.PerRequestPrice
					break
				}
			}
		}
		if price == nil {
			price = p.PerRequestPrice
		}
		if price != nil {
			value := *price
			out.Intervals = append(out.Intervals, PricingInterval{TierLabel: resolution, PerRequestPrice: &value, SortOrder: i})
		}
	}
	if len(out.Intervals) == 0 {
		return p
	}
	return &out
}
