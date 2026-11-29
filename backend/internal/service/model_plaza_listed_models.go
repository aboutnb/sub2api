package service

import (
	"context"
	"strings"
)

func ProvideModelPlazaService(channels ChannelRepository, groups GroupRepository, prices *PricingService, billing *BillingService, resolver *ModelPricingResolver, gateway *GatewayService) *ModelPlazaService {
	s := NewModelPlazaService(channels, groups, prices, billing, resolver)
	if gateway != nil {
		s.listedModels = gateway
	}
	return s
}

func (s *ModelPlazaService) appendListedModels(ctx context.Context, pg *PlazaGroup, group *Group) {
	if s.listedModels == nil || group == nil || pg == nil {
		return
	}
	seen := make(map[string]bool, len(pg.Models))
	for _, model := range pg.Models {
		seen[strings.ToLower(model.Name)] = true
	}
	for _, name := range s.listedModels.GetAvailableModels(ctx, &group.ID, group.Platform) {
		name = strings.TrimSpace(name)
		if name == "" || strings.Contains(name, "*") || seen[strings.ToLower(name)] {
			continue
		}
		if group.ModelAllowlistEnabled() && !group.ModelAllowlist.Allows(name) {
			continue
		}
		seen[strings.ToLower(name)] = true
		pg.Models = append(pg.Models, PlazaModel{Name: name, Platform: group.Platform})
	}
}
