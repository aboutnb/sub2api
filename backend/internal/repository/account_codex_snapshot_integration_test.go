//go:build integration

package repository

import (
	"context"
	"testing"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestCodexUsageSurvivesStaleAccountEdit(t *testing.T) {
	for _, mode := range []string{"stale", "omitted", "forged-newer"} {
		t.Run(mode, func(t *testing.T) {
			tx := testEntTx(t)
			ctx := dbent.NewTxContext(context.Background(), tx)
			repo := newAccountRepositoryWithSQL(tx.Client(), tx, nil)
			account := mustCreateAccount(t, tx.Client(), &service.Account{
				Name: "codex-stale-edit", Platform: service.PlatformOpenAI, Type: service.AccountTypeOAuth,
				Credentials: map[string]any{"access_token": "fixture-token"},
				Extra:       map[string]any{"codex_5h_used_percent": 10.0},
			})
			stale, err := repo.GetByID(ctx, account.ID)
			require.NoError(t, err)
			stamp := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
			applied, err := repo.UpdateCodexUsageSnapshot(ctx, account.ID, map[string]any{
				"codex_5h_used_percent": 85.0, "codex_7d_used_percent": 70.0,
				"codex_usage_updated_at": stamp.Format(time.RFC3339Nano),
			})
			require.NoError(t, err)
			require.True(t, applied)
			committed, err := repo.GetByID(ctx, account.ID)
			require.NoError(t, err)
			if mode == "omitted" {
				stale.Extra = make(map[string]any)
			} else if mode == "forged-newer" {
				stale.Extra[service.CodexUsageObservationVersionKey] = "9223372036854775807"
			}
			stale.Name = "renamed"
			stale.Extra["note"] = "edited"
			require.NoError(t, repo.Update(ctx, stale))
			got, err := repo.GetByID(ctx, account.ID)
			require.NoError(t, err)
			require.Equal(t, "renamed", got.Name)
			require.Equal(t, "edited", got.Extra["note"])
			for key, value := range committed.Extra {
				if service.IsCodexUsageExtraKey(key) {
					require.Equal(t, value, got.Extra[key], key)
				}
			}
			// A later real observation still updates normally after the form save.
			applied, err = repo.UpdateCodexUsageSnapshot(ctx, account.ID, map[string]any{
				"codex_5h_used_percent":  90.0,
				"codex_usage_updated_at": stamp.Add(time.Second).Format(time.RFC3339Nano),
			})
			require.NoError(t, err)
			require.True(t, applied)
			got, err = repo.GetByID(ctx, account.ID)
			require.NoError(t, err)
			require.Equal(t, 90.0, got.Extra["codex_5h_used_percent"])
			require.Equal(t, 70.0, got.Extra["codex_7d_used_percent"])
		})
	}
}

func TestCodexUsageSnapshotKeepsNewestObservationPerWindow(t *testing.T) {
	tx := testEntTx(t)
	ctx := dbent.NewTxContext(context.Background(), tx)
	repo := newAccountRepositoryWithSQL(tx.Client(), tx, nil)
	account := mustCreateAccount(t, tx.Client(), &service.Account{
		Name: "codex-window-order", Platform: service.PlatformOpenAI, Type: service.AccountTypeOAuth,
		Credentials: map[string]any{"access_token": "fixture-token"},
	})
	stamp := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
	for _, observation := range []struct {
		after   time.Duration
		values  map[string]any
		applied bool
	}{
		{0, map[string]any{"codex_5h_used_percent": 10.0, "codex_7d_used_percent": 20.0}, true},
		{200 * time.Millisecond, map[string]any{"codex_5h_used_percent": 90.0}, true},
		{100 * time.Millisecond, map[string]any{"codex_5h_used_percent": 30.0, "codex_7d_used_percent": 40.0}, false},
	} {
		observation.values["codex_usage_updated_at"] = stamp.Add(observation.after).Format(time.RFC3339Nano)
		applied, err := repo.UpdateCodexUsageSnapshot(ctx, account.ID, observation.values)
		require.NoError(t, err)
		require.Equal(t, observation.applied, applied)
	}
	got, err := repo.GetByID(ctx, account.ID)
	require.NoError(t, err)
	require.Equal(t, 90.0, got.Extra["codex_5h_used_percent"])
	require.Equal(t, 40.0, got.Extra["codex_7d_used_percent"], "a newer 7-day observation survives rejection of its older 5-hour companion")
	require.Equal(t, stamp.Add(200*time.Millisecond).Format(time.RFC3339Nano), got.Extra["codex_usage_updated_at"])
}
