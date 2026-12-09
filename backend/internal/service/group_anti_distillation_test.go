package service

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type antiDistillationSettings struct {
	SettingRepository
	mu     sync.Mutex
	values map[string]string
	err    error
}

func (r *antiDistillationSettings) GetValue(_ context.Context, key string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.err != nil {
		return "", r.err
	}
	value, ok := r.values[key]
	if !ok {
		return "", ErrSettingNotFound
	}
	return value, nil
}

func (r *antiDistillationSettings) Set(_ context.Context, key, value string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.err != nil {
		return r.err
	}
	r.values[key] = value
	return nil
}

type antiDistillationGroups struct {
	GroupRepository
	groups map[int64]*Group
}

func (r *antiDistillationGroups) GetByIDLite(_ context.Context, id int64) (*Group, error) {
	if group := r.groups[id]; group != nil {
		return group, nil
	}
	return nil, ErrGroupNotFound
}

type antiDistillationObservation struct {
	userID    int64
	groupID   int64
	requestID string
	zero      bool
	pause     time.Duration
	startedAt time.Time
}

type antiDistillationLowObservation struct {
	requestID   string
	low         bool
	sampleCount int
	minSamples  int
	window      time.Duration
}

// The service fake records policy delegation. Atomic window/TTL/deduplication
// behavior is exercised against the real cache adapter in repository tests.
type antiDistillationCacheFake struct {
	mu              sync.Mutex
	observations    []antiDistillationObservation
	lowObservations []antiDistillationLowObservation
	remaining       map[[2]int64]time.Duration
	err             error
}

func (f *antiDistillationCacheFake) ObserveLowTokens(_ context.Context, _ int64, _ int64, requestID string, low bool, sampleCount, minSamples int, window, _ time.Duration, _ time.Time) (bool, time.Time, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return false, time.Time{}, f.err
	}
	f.lowObservations = append(f.lowObservations, antiDistillationLowObservation{requestID: requestID, low: low, sampleCount: sampleCount, minSamples: minSamples, window: window})
	return false, time.Time{}, nil
}

func (f *antiDistillationCacheFake) PauseRemaining(_ context.Context, userID, groupID int64) (time.Duration, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return 0, f.err
	}
	return f.remaining[[2]int64{userID, groupID}], nil
}

func (f *antiDistillationCacheFake) Observe(_ context.Context, userID, groupID int64, requestID string, zero bool, pause time.Duration, startedAt time.Time) (bool, time.Time, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return false, time.Time{}, f.err
	}
	f.observations = append(f.observations, antiDistillationObservation{
		userID: userID, groupID: groupID, requestID: requestID, zero: zero, pause: pause, startedAt: startedAt,
	})
	return false, time.Time{}, nil
}

func (f *antiDistillationCacheFake) Observations() []antiDistillationObservation {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]antiDistillationObservation(nil), f.observations...)
}

func (f *antiDistillationCacheFake) Keys() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	keys := make([]string, 0, len(f.observations))
	for _, observation := range f.observations {
		keys = append(keys, observation.requestID)
	}
	return keys
}

func antiDistillationTestService(t *testing.T) (*GroupAntiDistillationService, *antiDistillationCacheFake) {
	t.Helper()
	cache := &antiDistillationCacheFake{remaining: make(map[[2]int64]time.Duration)}
	settings := &antiDistillationSettings{values: make(map[string]string)}
	groups := &antiDistillationGroups{groups: map[int64]*Group{
		1: {ID: 1, Platform: PlatformOpenAI},
		2: {ID: 2, Platform: PlatformOpenAI},
		3: {ID: 3, Platform: PlatformAnthropic},
	}}
	return NewGroupAntiDistillationService(settings, groups, cache, nil, nil), cache
}

func antiDistillationTestSettings(t *testing.T, svc *GroupAntiDistillationService) *antiDistillationSettings {
	t.Helper()
	settings, ok := svc.settings.(*antiDistillationSettings)
	require.True(t, ok, "test service must use the settings fake")
	return settings
}

func TestGroupAntiDistillationConfigurationDefaultsAndValidation(t *testing.T) {
	svc, _ := antiDistillationTestService(t)
	ctx := context.Background()
	cfg, err := svc.GetConfig(ctx, 1)
	require.NoError(t, err)
	require.Equal(t, DefaultGroupAntiDistillationConfig(), *cfg)
	// Legacy saved settings without the new low-token fields remain readable.
	settings := antiDistillationTestSettings(t, svc)
	require.NoError(t, settings.Set(ctx, groupAntiDistillationSettingKey(2), `{"enabled":true,"pause_minutes":6}`))
	legacy, err := svc.GetConfig(ctx, 2)
	require.NoError(t, err)
	require.Equal(t, 100, legacy.LowTokenThreshold)
	require.Equal(t, 20, legacy.LowTokenSampleCount)
	require.Equal(t, 18, legacy.LowTokenMinSamples)
	require.Equal(t, 10, legacy.LowTokenWindowMinutes)
	require.Equal(t, 120, DefaultGroupAntiDistillationConfig().PauseMinutes)
	require.NoError(t, svc.SaveConfig(ctx, 1, GroupAntiDistillationConfig{Enabled: true, PauseMinutes: 5}))
	cfg, err = svc.GetConfig(ctx, 1)
	require.NoError(t, err)
	require.Equal(t, 5, cfg.PauseMinutes)
	require.True(t, cfg.Enabled)

	for _, minutes := range []int{-1, 0, 1441} {
		require.Error(t, svc.SaveConfig(ctx, 1, GroupAntiDistillationConfig{PauseMinutes: minutes}))
	}
	for _, minutes := range []int{1, 1440} {
		require.NoError(t, svc.SaveConfig(ctx, 1, GroupAntiDistillationConfig{PauseMinutes: minutes}))
	}
	require.Error(t, svc.SaveConfig(ctx, 3, GroupAntiDistillationConfig{Enabled: true, PauseMinutes: 5}))
	require.ErrorIs(t, svc.SaveConfig(ctx, 404, GroupAntiDistillationConfig{PauseMinutes: 5}), ErrGroupNotFound)

	// Returned values cannot mutate a cached setting without saving.
	cfg, err = svc.GetConfig(ctx, 1)
	require.NoError(t, err)
	cfg.Enabled = true
	stored, err := svc.GetConfig(ctx, 1)
	require.NoError(t, err)
	require.False(t, stored.Enabled)
}

func TestGroupAntiDistillationSharesKeysButIsolatesGroups(t *testing.T) {
	svc, cache := antiDistillationTestService(t)
	ctx := context.Background()
	require.NoError(t, svc.SaveConfig(ctx, 1, GroupAntiDistillationConfig{Enabled: true, PauseMinutes: 5}))
	require.NoError(t, svc.SaveConfig(ctx, 2, GroupAntiDistillationConfig{Enabled: true, PauseMinutes: 10}))
	startedAt := time.Unix(1700000000, 0)
	ctx = WithGroupAntiDistillationRequestStart(ctx, startedAt)
	for i := 0; i < 20; i++ {
		groupID := int64(i%2 + 1)
		svc.Observe(ctx, &APIKey{ID: int64(i + 100), UserID: 7, Group: &Group{ID: groupID, Platform: PlatformOpenAI}}, fmt.Sprint(i), i%2, true, 10, 2)
	}
	observations := cache.Observations()
	require.Len(t, observations, 20)
	for i, observation := range observations {
		require.EqualValues(t, 7, observation.userID)
		require.EqualValues(t, i%2+1, observation.groupID, "each group has an independent evidence window")
		require.Equal(t, fmt.Sprint(i), observation.requestID, "adapter owns hashing and deduplication")
		require.Equal(t, i%2 == 0, observation.zero)
		require.Equal(t, time.Duration(5+5*(i%2))*time.Minute, observation.pause, "the observing group supplies its duration")
		require.Equal(t, startedAt, observation.startedAt)
	}
	cache.mu.Lock()
	cache.remaining[[2]int64{7, 1}] = 10 * time.Minute
	cache.mu.Unlock()
	remaining, err := svc.Check(ctx, 7, 1)
	require.NoError(t, err)
	require.Equal(t, 10*time.Minute, remaining)
	remaining, err = svc.Check(ctx, 8, 1)
	require.NoError(t, err)
	require.Zero(t, remaining, "another user is isolated")
	remaining, err = svc.Check(ctx, 7, 2)
	require.NoError(t, err)
	require.Zero(t, remaining, "another group is isolated")

	require.NoError(t, svc.SaveConfig(ctx, 1, GroupAntiDistillationConfig{PauseMinutes: 5}))
	remaining, err = svc.Check(ctx, 7, 1)
	require.NoError(t, err)
	require.Zero(t, remaining, "disabled groups ignore their active pause")
	remaining, err = svc.Check(ctx, 7, 2)
	require.NoError(t, err)
	require.Zero(t, remaining, "other enabled groups remain available")
}

func TestGroupAntiDistillationInvalidSamplesAndFailuresDoNotPause(t *testing.T) {
	svc, cache := antiDistillationTestService(t)
	ctx := context.Background()
	key := &APIKey{UserID: 7, Group: &Group{ID: 1, Platform: PlatformOpenAI}}
	for i := 0; i < 21; i++ {
		svc.Observe(ctx, key, fmt.Sprint(i), 0, true, 10, 2)
	}
	require.Empty(t, cache.Keys(), "disabled groups never submit evidence")
	require.NoError(t, svc.SaveConfig(ctx, 1, GroupAntiDistillationConfig{Enabled: true, PauseMinutes: 5}))
	for i := 0; i < 21; i++ {
		svc.Observe(ctx, key, "", 0, true, 10, 2)
		svc.Observe(ctx, key, fmt.Sprint(i), -1, false, 10, 2)
		svc.Observe(ctx, nil, fmt.Sprint(i), 0, true, 10, 2)
	}
	require.Empty(t, cache.Keys(), "unknown/invalid samples have no effect")
	cache.mu.Lock()
	cache.err = errors.New("offline")
	cache.mu.Unlock()
	remaining, err := svc.Check(ctx, 7, 1)
	require.Error(t, err)
	require.Zero(t, remaining, "cache failure cannot establish a pause")

	settings := antiDistillationTestSettings(t, svc)
	settings.mu.Lock()
	settings.err = errors.New("offline")
	settings.mu.Unlock()
	svc.mu.Lock()
	svc.configs = nil
	svc.mu.Unlock()
	remaining, err = svc.Check(ctx, 7, 1)
	require.Error(t, err)
	require.Zero(t, remaining, "config failures cannot establish a pause")
}

func TestGroupLowTokenPolicyRecordsOnlyConfiguredFinalUsageSamples(t *testing.T) {
	svc, cache := antiDistillationTestService(t)
	ctx := context.Background()
	require.NoError(t, svc.SaveConfig(ctx, 1, GroupAntiDistillationConfig{
		PauseMinutes: 7, LowTokenEnabled: true, LowTokenThreshold: 100, LowTokenSampleCount: 10, LowTokenMinSamples: 8, LowTokenWindowMinutes: 5,
	}))
	key := &APIKey{UserID: 91, Group: &Group{ID: 1, Platform: PlatformOpenAI}}
	for i := 0; i < 10; i++ {
		// Unknown cache usage remains eligible for low-token detection; these
		// represent final HTTP, SSE or WS turn results from their shared callback.
		svc.Observe(ctx, key, fmt.Sprint(i), 0, false, 8, 4)
	}
	require.Len(t, cache.lowObservations, 10)
	for i, sample := range cache.lowObservations {
		require.Equal(t, fmt.Sprint(i), sample.requestID)
		require.True(t, sample.low, "both input and output must be below threshold")
		require.Equal(t, 10, sample.sampleCount)
		require.Equal(t, 8, sample.minSamples)
		require.Equal(t, 5*time.Minute, sample.window)
	}
	err := svc.SaveConfig(ctx, 1, GroupAntiDistillationConfig{PauseMinutes: 5, LowTokenEnabled: true, LowTokenThreshold: 16, LowTokenSampleCount: 5, LowTokenMinSamples: 6})
	require.Error(t, err, "trigger count cannot exceed the sample count")
	err = svc.SaveConfig(ctx, 1, GroupAntiDistillationConfig{PauseMinutes: 5, LowTokenEnabled: true, LowTokenThreshold: 16, LowTokenSampleCount: 5, LowTokenMinSamples: 2, LowTokenWindowMinutes: 1441})
	require.Error(t, err, "the sampling window is bounded")
}

func TestGroupLowTokenThresholdRequiresBothInputAndOutput(t *testing.T) {
	tests := []struct {
		input, output int
		low           bool
	}{
		{12, 28, true}, {76, 5, true}, {99, 99, true}, {100, 100, false}, {99, 140, false}, {140, 99, false},
		{100, 1, false}, {1, 100, false}, {-1, 1, false}, {1, -1, false},
	}
	for _, tc := range tests {
		require.Equal(t, tc.low, lowTokenUsage(tc.input, tc.output, 100))
	}
}

func TestGroupAntiDistillationProbeKeyBypassesPauseAndSampling(t *testing.T) {
	svc, cache := antiDistillationTestService(t)
	ctx := context.Background()
	cfg := DefaultGroupAntiDistillationConfig()
	cfg.Enabled, cfg.LowTokenEnabled, cfg.ProbeAPIKeyID = true, true, 501
	require.NoError(t, svc.SaveConfig(ctx, 1, cfg))
	key := &APIKey{ID: 501, UserID: 91, Group: &Group{ID: 1, Platform: PlatformOpenAI}}
	svc.Observe(ctx, key, "probe-request", 0, true, 12, 28)
	require.Empty(t, cache.lowObservations)
	cache.remaining[[2]int64{91, 1}] = time.Minute
	remaining, err := svc.Check(ctx, 91, 1, key.ID)
	require.NoError(t, err)
	require.Zero(t, remaining)
	remaining, err = svc.Check(ctx, 91, 1, int64(502))
	require.NoError(t, err)
	require.Equal(t, time.Minute, remaining)
}

func TestGroupAntiDistillationConfigCacheBoundedAndRefreshes(t *testing.T) {
	svc, _ := antiDistillationTestService(t)
	ctx := context.Background()
	_, err := svc.GetConfig(ctx, 1)
	require.NoError(t, err)
	settings := antiDistillationTestSettings(t, svc)
	require.NoError(t, settings.Set(ctx, groupAntiDistillationSettingKey(1), `{"enabled":true,"pause_minutes":12}`))
	svc.mu.Lock()
	cached := svc.configs[1]
	cached.expiresAt = time.Now().Add(-time.Second)
	svc.configs[1] = cached
	svc.mu.Unlock()
	cfg, err := svc.GetConfig(ctx, 1)
	require.NoError(t, err)
	require.True(t, cfg.Enabled)
	require.Equal(t, 12, cfg.PauseMinutes)
	svc.mu.Lock()
	for id := int64(2); id < 1000; id++ {
		svc.cacheConfigLocked(id, DefaultGroupAntiDistillationConfig(), time.Now())
	}
	require.LessOrEqual(t, len(svc.configs), groupAntiDistillationCacheLimit)
	svc.mu.Unlock()
}

type antiDistillationBlockedSettings struct {
	*antiDistillationSettings
	once    sync.Once
	started chan struct{}
	release chan struct{}
}

func (r *antiDistillationBlockedSettings) GetValue(ctx context.Context, key string) (string, error) {
	value, err := r.antiDistillationSettings.GetValue(ctx, key)
	if key == groupAntiDistillationSettingKey(1) {
		blocked := false
		r.once.Do(func() {
			blocked = true
			close(r.started)
		})
		if blocked {
			select {
			case <-r.release:
			case <-ctx.Done():
				return "", ctx.Err()
			}
		}
	}
	return value, err
}

func TestGroupAntiDistillationSlowConfigDoesNotBlockGroupsOrOverwriteSave(t *testing.T) {
	svc, _ := antiDistillationTestService(t)
	ctx := context.Background()
	blocked := &antiDistillationBlockedSettings{
		antiDistillationSettings: antiDistillationTestSettings(t, svc),
		started:                  make(chan struct{}), release: make(chan struct{}),
	}
	svc.settings = blocked
	finished := make(chan error, 1)
	go func() {
		_, err := svc.GetConfig(ctx, 1)
		finished <- err
	}()
	select {
	case <-blocked.started:
	case <-time.After(time.Second):
		t.Fatal("config read did not start")
	}
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(blocked.release) }) }
	defer release()
	otherCtx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	_, err := svc.GetConfig(otherCtx, 2)
	require.NoError(t, err, "one blocked SQL read must not hold the global cache mutex")

	waitCtx, stopWait := context.WithCancel(ctx)
	stopWait()
	_, err = svc.GetConfig(waitCtx, 1)
	require.ErrorIs(t, err, context.Canceled, "a waiter can stop without waiting for the owner SQL")
	require.NoError(t, svc.SaveConfig(otherCtx, 1, GroupAntiDistillationConfig{Enabled: true, PauseMinutes: 9}))
	cfg, err := svc.GetConfig(otherCtx, 1)
	require.NoError(t, err)
	require.True(t, cfg.Enabled)
	require.Equal(t, 9, cfg.PauseMinutes)
	release()
	select {
	case err := <-finished:
		require.NoError(t, err)
	case <-time.After(time.Second):
		t.Fatal("pre-save read did not finish")
	}
	cfg, err = svc.GetConfig(otherCtx, 1)
	require.NoError(t, err)
	require.True(t, cfg.Enabled, "pre-save read must not replace the newer cached value")
	require.Equal(t, 9, cfg.PauseMinutes)
}
