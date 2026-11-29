package service

import (
	"context"
	"fmt"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"time"
)

// APIKeySlotAdmissionCache adds atomic admission to the shared statistics set.
// A cache lacking admission support cannot admit a key with a configured limit.
type APIKeySlotAdmissionCache interface {
	APIKeyConcurrencyCache
	AcquireAPIKeySlot(context.Context, int64, int, string) (bool, error)
}

// AcquireAPIKeySlot never waits for capacity. The caller owns ReleaseFunc,
// including after cancellation: WS turns retain their slots while draining.
// HTTP callers bind release to their request context at the helper boundary.
func (s *ConcurrencyService) AcquireAPIKeySlot(ctx context.Context, apiKeyID int64, maxConcurrency int) (*AcquireResult, error) {
	if maxConcurrency == 0 {
		return &AcquireResult{Acquired: true, ReleaseFunc: s.TrackAPIKeySlot(context.WithoutCancel(ctx), apiKeyID)}, nil
	}
	if s == nil || s.cache == nil || apiKeyID <= 0 || maxConcurrency < 0 {
		return nil, fmt.Errorf("API key concurrency admission unavailable")
	}
	cache, ok := s.cache.(APIKeySlotAdmissionCache)
	if !ok {
		return nil, fmt.Errorf("API key concurrency admission unavailable")
	}
	requestID := generateRequestID()
	leaseCache, ok := s.cache.(APIKeySlotLeaseCache)
	owner, ownerOK := apiKeyAdmissionOwnerFromContext(ctx)
	if !ok || leaseCache.APIKeySlotTTL() <= 2*time.Second || leaseCache.APIKeySlotRefreshInterval() <= 0 || !ownerOK {
		return nil, fmt.Errorf("API key concurrency requires a renewable lease and cancellation owner")
	}
	started := time.Now()
	acquireCtx, cancel := context.WithTimeout(ctx, apiKeySlotTrackTimeout)
	acquired, err := cache.AcquireAPIKeySlot(acquireCtx, apiKeyID, maxConcurrency, requestID)
	cancel()
	if err != nil {
		// The write may have succeeded even if its response was lost.
		releaseAPIKeySlot(cache, apiKeyID, requestID)
		return nil, fmt.Errorf("acquire API key %d concurrency slot: %w", apiKeyID, err)
	}
	if !acquired {
		return &AcquireResult{Acquired: false}, nil
	}
	return &AcquireResult{Acquired: true, ReleaseFunc: keepEnforcedAPIKeySlot(owner, leaseCache, apiKeyID, requestID, started)}, nil
}

// TrackAPIKeySlot records one active request slot for an API key without
// applying key-level concurrency limits. It is fail-open: Redis errors are
// logged without blocking the request; even ambiguous writes retain cleanup.

// TrackAPIKeySlotOwned returns the exact stats member identity plus release and
// stop-only pause handles. The Live transfer needs the identity to move the
// stats member atomically into the Live lease without an orphan renewal worker.
func (s *ConcurrencyService) TrackAPIKeySlotOwned(ctx context.Context, apiKeyID int64) (string, func(), func()) {
	if s == nil || s.cache == nil || apiKeyID <= 0 {
		return "", func() {}, func() {}
	}
	cache, ok := s.cache.(APIKeyConcurrencyCache)
	if !ok {
		return "", func() {}, func() {}
	}

	requestID := generateRequestID()
	baseCtx := context.Background()
	if ctx != nil {
		baseCtx = context.WithoutCancel(ctx)
	}
	trackCtx, cancel := context.WithTimeout(baseCtx, apiKeySlotTrackTimeout)
	err := cache.TrackAPIKeySlot(trackCtx, apiKeyID, requestID)
	cancel()
	if err != nil {
		logger.LegacyPrintf("service.concurrency", "Warning: failed to track api key slot for %d (req=%s): %v", apiKeyID, requestID, err)
	}

	release, pause := keepAPIKeySlotState(ctx, cache, apiKeyID, requestID)
	return requestID, release, pause
}
