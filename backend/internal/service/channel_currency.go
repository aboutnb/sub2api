package service

const channelBillingCurrencyKey = "billing_currency"

// Currency is a denomination, not an exchange rate: one quoted unit is one
// platform balance unit before billing multipliers. Old channels stay USD.
func (c *Channel) BillingCurrency() string {
	if c != nil && c.FeaturesConfig[channelBillingCurrencyKey] == "CNY" {
		return "CNY"
	}
	return "USD"
}
