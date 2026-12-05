package service

import (
	"context"

	"github.com/Wei-Shaw/sub2api/internal/config"
)

func (s *APIKeyService) RegionalAuthReadiness(ctx context.Context) error {
	if s == nil || s.regionalAuthRuntime == nil {
		return nil
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	_, _, err := s.regionalAuthRuntime.snapshot()
	return err
}

func (s *OpenAIGatewayService) RegionalSchedulerReadiness(ctx context.Context) error {
	if s == nil || s.schedulerSnapshot == nil || s.schedulerSnapshot.regionalRuntime == nil {
		return nil
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	_, _, err := s.schedulerSnapshot.regionalRuntime.snapshot()
	return err
}

func ProvideRegionalAPIKeyService(apiKeys APIKeyRepository, users UserRepository, groups GroupRepository,
	subscriptions UserSubscriptionRepository, rates UserGroupRateRepository, cache APIKeyCache,
	cfg *config.Config, billing *BillingCacheService, concurrency *ConcurrencyService,
	authority RegionalAuthAuthority) (*APIKeyService, error) {
	svc := ProvideAPIKeyService(apiKeys, users, groups, subscriptions, rates, cache, cfg, billing, concurrency)
	if cfg == nil || cfg.Runtime.RegionalAuthFile == "" {
		return svc, nil
	}
	runtime, err := startRegionalAuthRuntime(cfg, authority)
	if err != nil {
		svc.StopAuthCacheInvalidationSubscriber()
		return nil, err
	}
	svc.regionalAuthRuntime = runtime
	if runtime.replica != nil {
		svc.localAuth, err = NewRegionalAuthReader(runtime.replica, runtime.cfg.AuthLookupKey)
		if err != nil {
			svc.StopAuthCacheInvalidationSubscriber()
			return nil, err
		}
	}
	return svc, nil
}

func ProvideRegionalSchedulerSnapshotService(cache SchedulerCache, outbox SchedulerOutboxRepository,
	accounts AccountRepository, groups GroupRepository, cfg *config.Config,
	authority RegionalSchedulerAuthority) (*SchedulerSnapshotService, error) {
	svc := NewSchedulerSnapshotService(cache, outbox, accounts, groups, cfg)
	if cfg != nil && cfg.Runtime.RegionalSchedulerFile != "" {
		runtime, err := startRegionalSchedulerRuntime(cfg, authority)
		if err != nil {
			return nil, err
		}
		svc.regionalRuntime = runtime
		if runtime.replica != nil {
			reader, err := NewRegionalSchedulerReader(runtime.replica)
			if err != nil {
				runtime.stop()
				return nil, err
			}
			svc.localSnapshotReader = reader
		}
	}
	svc.Start()
	return svc, nil
}
