package service

import (
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/config"
)

func ProvideAdminService(
	cfg *config.Config, users UserRepository, groups AdminGroupRepository, accounts AdminAccountRepository,
	proxies ProxyRepository, keys APIKeyRepository, codes RedeemCodeRepository, rates UserGroupRateRepository,
	rpm UserRPMCache, billing *BillingCacheService, prober ProxyExitInfoProber, latency ProxyLatencyCache,
	auth APIKeyAuthCacheInvalidator, client *dbent.Client, settings *SettingService, assigner DefaultSubscriptionAssigner,
	subs UserSubscriptionRepository, privacy PrivacyClientFactory, blocker AccountRuntimeBlocker, affiliate *AffiliateService,
	routes CompositeModelRouteRepository, resolver *CompositeRouteResolver, channels ChannelCacheInvalidator, lottery *LotteryService,
	smartRoutes SmartRouteRepository, billingService *BillingService, quotas UserPlatformQuotaRepository,
) AdminService {
	s := NewAdminService(cfg, users, groups, accounts, proxies, keys, codes, rates, rpm, billing, prober, latency, auth, client, settings, assigner, subs, privacy, blocker, affiliate, routes, resolver, channels, smartRoutes, billingService, quotas)
	impl, ok := s.(*adminServiceImpl)
	if !ok {
		panic("unexpected AdminService implementation")
	}
	impl.lottery = lottery
	return s
}
