package service

import "context"

// DefaultChannelPricing exposes the same default card as Model Plaza, without
// inheriting a group's or a channel's override.
func (s *BillingService) DefaultChannelPricing(ctx context.Context, model string) *ChannelModelPricing {
	ctx = publicModelPricingContext(ctx)
	resolver := NewModelPricingResolver(nil, s)
	plaza := &ModelPlazaService{billingService: s, resolver: resolver}
	m := &PlazaModel{Name: model}
	plaza.fillDefaultPricing(ctx, m)
	if card, schedule := m.DefaultPricing, m.DefaultTimePricing; card != nil && schedule != nil {
		// Channel schedules multiply the entire bill. Copy a default schedule
		// only when every nonzero component has that same multiplier.
		prices := map[string][]*float64{"input": {card.InputPrice}, "output": {card.OutputPrice},
			"cache_read": {card.CacheReadPrice}, "cache_write": {card.CacheWritePrice, card.CacheWrite1hPrice, card.CacheWrite12hPrice}}
		config := &ChannelTimePricing{Timezone: schedule.Timezone, WeekdaysOnly: schedule.WeekdaysOnly}
		for _, period := range schedule.Periods {
			for field, values := range prices {
				if multiplier, ok := period.FieldMultipliers[field]; ok && multiplier != period.Multiplier {
					for _, value := range values {
						if value != nil && *value != 0 {
							return card
						}
					}
				}
			}
			config.Periods = append(config.Periods, ChannelTimePricingPeriod{StartTime: period.StartTime, EndTime: period.EndTime, Multiplier: period.Multiplier})
		}
		card.TimePricing = config
	}
	return m.DefaultPricing
}
