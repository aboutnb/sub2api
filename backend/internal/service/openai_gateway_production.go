package service

import "github.com/Wei-Shaw/sub2api/internal/config"

// ProvideProductionOpenAIGatewayService keeps optional constructor options out
// of Wire while attaching the shared counter before the service starts.
func ProvideProductionOpenAIGatewayService(
	accounts AccountRepository, logs UsageLogRepository, billingRepo UsageBillingRepository,
	users UserRepository, subscriptions UserSubscriptionRepository, rates UserGroupRateRepository,
	cache GatewayCache, cfg *config.Config, scheduler *SchedulerSnapshotService,
	concurrency *ConcurrencyService, billing *BillingService, limits *RateLimitService,
	billingCache *BillingCacheService, upstream HTTPUpstream, deferred *DeferredService,
	tokens *OpenAITokenProvider, grok *GrokTokenProvider, resolver *ModelPricingResolver,
	channels *ChannelService, notifications *BalanceNotifyService, settings *SettingService,
	quotas UserPlatformQuotaRepository, rpm RPMCache, proxies ProxyRepository,
) *OpenAIGatewayService {
	return NewOpenAIGatewayService(accounts, logs, billingRepo, users, subscriptions,
		rates, cache, cfg, scheduler, concurrency, billing, limits, billingCache,
		upstream, deferred, tokens, grok, resolver, channels, notifications, settings,
		quotas, WithOpenAIRPMCache(rpm), func(s *OpenAIGatewayService) { s.proxyRepo = proxies })
}
