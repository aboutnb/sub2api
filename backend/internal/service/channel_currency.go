package service

import (
	"fmt"
	"math"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

const channelBillingCurrencyKey = "billing_currency"

// Currency is a denomination, not an exchange rate: one quoted unit is one
// platform balance unit before billing multipliers. Old channels stay USD.
func (c *Channel) BillingCurrency() string {
	if c != nil && c.FeaturesConfig[channelBillingCurrencyKey] == "CNY" {
		return "CNY"
	}
	return "USD"
}

func validateChannelCurrency(c *Channel) error {
	if value, ok := c.FeaturesConfig[channelBillingCurrencyKey]; ok && value != "USD" && value != "CNY" {
		return infraerrors.BadRequest("INVALID_BILLING_CURRENCY", "billing_currency must be USD or CNY")
	}
	if c.BillingCurrency() != "CNY" {
		return nil
	}
	for _, p := range c.ModelPricing {
		if p.BillingMode != "" && p.BillingMode != BillingModeToken {
			continue
		}
		// Missing USD catalog fields must never be silently relabelled as yuan.
		for name, price := range map[string]*float64{
			"input_price": p.InputPrice, "output_price": p.OutputPrice,
			"cache_write_price": p.CacheWritePrice, "cache_read_price": p.CacheReadPrice,
		} {
			if price == nil || math.IsNaN(*price) || math.IsInf(*price, 0) || *price < 0 {
				return infraerrors.BadRequest("CNY_PRICE_REQUIRED", fmt.Sprintf("CNY model %v requires an explicit non-negative %s (use 0 if not billed)", p.Models, name))
			}
		}
	}
	return nil
}
