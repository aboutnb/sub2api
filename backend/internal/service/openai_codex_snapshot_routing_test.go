package service

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type codexSnapshotWriteCall struct {
	path    string
	id      int64
	updates map[string]any
}

type codexSnapshotBasicRepository struct {
	AccountRepository
	calls chan codexSnapshotWriteCall
}

func (r *codexSnapshotBasicRepository) UpdateExtra(_ context.Context, id int64, updates map[string]any) error {
	r.calls <- codexSnapshotWriteCall{"basic", id, updates}
	return nil
}

type codexSnapshotAtomicRepository struct {
	*codexSnapshotBasicRepository
	applied bool
	err     error
}

func (r *codexSnapshotAtomicRepository) UpdateCodexUsageSnapshot(_ context.Context, id int64, updates map[string]any) (bool, error) {
	r.calls <- codexSnapshotWriteCall{"atomic", id, updates}
	return r.applied, r.err
}

func TestCodexHeaderSnapshotSelectsAtomicWriter(t *testing.T) {
	for _, tc := range []struct {
		name    string
		atomic  bool
		applied bool
		err     error
	}{
		{name: "persistent repository", atomic: true, applied: true},
		{name: "older observation rejected", atomic: true},
		{name: "persistent failure never falls back", atomic: true, err: errors.New("write failed")},
		{name: "legacy in-memory repository"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := make(chan codexSnapshotWriteCall, 2)
			basic := &codexSnapshotBasicRepository{calls: calls}
			var repo AccountRepository = basic
			want := "basic"
			if tc.atomic {
				repo = &codexSnapshotAtomicRepository{basic, tc.applied, tc.err}
				want = "atomic"
			}
			svc := &OpenAIGatewayService{accountRepo: repo, codexSnapshotThrottle: newAccountWriteThrottle(time.Hour)}
			headers := make(http.Header)
			headers.Set("X-Codex-Primary-Used-Percent", "12")
			headers.Set("X-Codex-Primary-Window-Minutes", "300")
			headers.Set("X-Codex-Primary-Reset-After-Seconds", "600")
			svc.UpdateCodexUsageSnapshotFromHeaders(context.Background(), 42, headers)
			select {
			case call := <-calls:
				require.Equal(t, want, call.path)
				require.Equal(t, int64(42), call.id)
				require.Equal(t, 12.0, call.updates["codex_5h_used_percent"])
				require.Equal(t, 600, call.updates["codex_5h_reset_after_seconds"])
				require.NotEmpty(t, call.updates["codex_usage_updated_at"])
			case <-time.After(2 * time.Second):
				t.Fatal("header snapshot was not persisted")
			}
			svc.UpdateCodexUsageSnapshotFromHeaders(context.Background(), 42, headers)
			select {
			case call := <-calls:
				t.Fatalf("unexpected fallback or duplicate throttled write: %s", call.path)
			case <-time.After(25 * time.Millisecond):
			}
		})
	}
}

func TestCodexSnapshotPreservesObservationPrecision(t *testing.T) {
	stamp := time.Date(2026, 12, 5, 12, 0, 0, 123456789, time.UTC)
	used := 12.0
	updates := buildCodexUsageExtraUpdates(&OpenAICodexUsageSnapshot{
		UpdatedAt: stamp.Format(time.RFC3339Nano), PrimaryUsedPercent: &used,
	}, stamp.Add(time.Second))
	require.Equal(t, stamp.Format(time.RFC3339Nano), updates["codex_usage_updated_at"],
		"observations in the same second must not share a truncated persistence version")
}

func TestCodexOtherObservationPathsSelectAtomicWriter(t *testing.T) {
	for _, path := range []string{"rate_limit", "probe", "quota"} {
		for _, fail := range []bool{false, true} {
			t.Run(path+map[bool]string{false: "/success", true: "/failure"}[fail], func(t *testing.T) {
				calls := make(chan codexSnapshotWriteCall, 2)
				repo := &codexSnapshotAtomicRepository{codexSnapshotBasicRepository: &codexSnapshotBasicRepository{calls: calls}, applied: true}
				if fail {
					repo.err = errors.New("snapshot unavailable")
				}
				updates := map[string]any{"codex_5h_used_percent": 12.0, "codex_usage_updated_at": time.Now().UTC().Format(time.RFC3339Nano)}
				switch path {
				case "rate_limit":
					svc := &RateLimitService{accountRepo: repo}
					headers := make(http.Header)
					headers.Set("X-Codex-Primary-Used-Percent", "12")
					headers.Set("X-Codex-Primary-Window-Minutes", "300")
					svc.persistOpenAICodexSnapshot(context.Background(), &Account{ID: 42}, headers)
				case "probe":
					svc := &AccountUsageService{accountRepo: repo}
					svc.persistOpenAICodexProbeSnapshotContext(context.Background(), 42, updates)
				case "quota":
					svc := &OpenAIQuotaService{accountRepo: repo}
					err := svc.cacheResetCreditsSnapshot(context.Background(), 42, &OpenAIRateLimitResetCredits{}, updates)
					if fail {
						require.Error(t, err)
					} else {
						require.NoError(t, err)
					}
				}
				select {
				case call := <-calls:
					require.Equal(t, "atomic", call.path)
					require.Equal(t, int64(42), call.id)
					require.Equal(t, 12.0, call.updates["codex_5h_used_percent"])
				case <-time.After(2 * time.Second):
					t.Fatal("observation was not persisted")
				}
				select {
				case <-calls:
					t.Fatal("unexpected unconditional fallback")
				case <-time.After(25 * time.Millisecond):
				}
			})
		}
	}
}

type codexSnapshotResetQuota struct {
	openAIAutoResetQuota
	cached bool
}

func (q *codexSnapshotResetQuota) CacheResetCreditsSnapshot(context.Context, int64, *OpenAIRateLimitResetCredits) error {
	q.cached = true
	return nil
}

func TestCodexAutoResetObservationSelectsAtomicWriter(t *testing.T) {
	for _, fail := range []bool{false, true} {
		t.Run(map[bool]string{false: "success", true: "failure"}[fail], func(t *testing.T) {
			calls := make(chan codexSnapshotWriteCall, 2)
			repo := &codexSnapshotAtomicRepository{codexSnapshotBasicRepository: &codexSnapshotBasicRepository{calls: calls}, applied: true}
			if fail {
				repo.err = errors.New("snapshot unavailable")
			}
			quota := &codexSnapshotResetQuota{}
			svc := &OpenAIQuotaAutoResetService{accountRepo: repo, quota: quota}
			stamp := time.Date(2026, 12, 5, 12, 0, 0, 123456789, time.UTC)
			err := svc.persistFreshUsage(context.Background(), 42, &OpenAIQuotaUsage{
				RateLimit: &OpenAIRateLimit{PrimaryWindow: &OpenAIRateLimitWindow{UsedPercent: 12, LimitWindowSeconds: 18000}},
			}, stamp)
			if fail {
				require.Error(t, err)
				require.False(t, quota.cached, "do not proceed after a failed observation write")
			} else {
				require.NoError(t, err)
				require.True(t, quota.cached)
			}
			select {
			case call := <-calls:
				require.Equal(t, "atomic", call.path)
				require.Equal(t, stamp.Format(time.RFC3339Nano), call.updates["codex_usage_updated_at"])
			default:
				t.Fatal("missing snapshot write")
			}
		})
	}
}
