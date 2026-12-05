package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type cleanupThresholdAccounts struct {
	AccountRepository
	accounts []Account
	err      error
}

func (r cleanupThresholdAccounts) ListAccountOpsSnapshots(context.Context, []int64) ([]Account, error) {
	return r.accounts, r.err
}

type cleanupThresholdObservation struct {
	event           AccountOpsEvent
	state           string
	alert, recovery bool
}

type cleanupThresholdStore struct {
	AccountOpsRepository
	observations []cleanupThresholdObservation
}

func (r *cleanupThresholdStore) ObserveThreshold(_ context.Context, event AccountOpsEvent, state string, _ time.Time, alert, recovery bool) error {
	r.observations = append(r.observations, cleanupThresholdObservation{event, state, alert, recovery})
	return nil
}

func (*cleanupThresholdStore) ThresholdEventEligible(context.Context, *AccountOpsEvent) (bool, error) {
	return true, nil
}

func TestCleanupPreservesGroupedThresholdScan(t *testing.T) {
	for _, tc := range []struct {
		name    string
		used    float64
		stale   bool
		disable bool
		readErr error
		state   string
	}{
		{name: "alert", used: 95, state: "active"},
		{name: "recovery", used: 20, state: "resolved"},
		{name: "expired is not recovery", used: 0, stale: true, state: "unknown"},
		{name: "disabled invalidates episode", used: 95, disable: true, state: "invalid"},
		{name: "partial read failure is not recovery", used: 0, readErr: errors.New("read failed"), state: "unknown"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now := time.Now().UTC()
			observed, reset := now.Add(-time.Minute), now.Add(time.Hour)
			if tc.stale {
				reset = now.Add(-time.Second)
			}
			account := Account{ID: 1, Name: "first key", Platform: PlatformOpenAI, Type: AccountTypeOAuth,
				Extra: map[string]any{
					"codex_usage_updated_at": observed.Format(time.RFC3339),
					"codex_7d_used_percent":  tc.used, "codex_7d_reset_at": reset.Format(time.RFC3339),
				}}
			other := account
			other.ID, other.Name = 2, "second key"
			cfg := AccountOpsConfig{Enabled: true,
				Groups: []AccountOpsGroup{{ID: "shared-wallet", Name: "shared", AccountIDs: []int64{1, 2}}},
				QuotaThresholds: []AccountOpsQuotaRule{
					{AccountID: 1, Enabled: !tc.disable, ThresholdPercent: 90, Window: "7d", NotifyAlert: opsBool(true), NotifyRecovery: opsBool(false)},
					{AccountID: 2, Enabled: !tc.disable, ThresholdPercent: 90, Window: "7d", NotifyAlert: opsBool(false), NotifyRecovery: opsBool(true)},
				}}
			store := &cleanupThresholdStore{}
			svc := NewAccountOpsService(nil, store, nil)
			svc.accounts = cleanupThresholdAccounts{accounts: []Account{account, other}, err: tc.readErr}
			svc.config.Store(cfg)
			svc.scanBalances(context.Background())
			require.Len(t, store.observations, 1, "one episode per configured group, not per key")
			got := store.observations[0]
			require.Equal(t, tc.state, got.state)
			require.Equal(t, "shared-wallet", got.event.GroupID)
			require.Equal(t, "shared-wallet", got.event.Identity)
			require.Equal(t, "quota_threshold", got.event.Kind)
			if !tc.disable {
				require.NotEmpty(t, got.event.Criteria)
				require.True(t, got.alert)
				require.False(t, got.recovery, "one opted-out member prevents group recovery notification")
			}
			cfg.Enabled = false
			svc.config.Store(cfg)
			svc.scanBalances(context.Background())
			require.Len(t, store.observations, 1, "disabled monitoring must not create observations")
		})
	}
}
