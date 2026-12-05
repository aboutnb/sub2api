//go:build integration

package repository

import (
	"context"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestOAuthRefreshMergeKeepsConcurrentConfiguration(t *testing.T) {
	for _, platform := range []string{service.PlatformAnthropic, service.PlatformGemini, service.PlatformAntigravity} {
		t.Run(platform, func(t *testing.T) {
			ctx := context.Background()
			tx := testEntTx(t)
			repo := newAccountRepositoryWithSQL(tx.Client(), tx, nil)
			account := mustCreateAccount(t, tx.Client(), &service.Account{
				Name: "refresh-merge", Platform: platform, Type: service.AccountTypeOAuth,
				Credentials: map[string]any{"access_token": "old", "refresh_token": "refresh-old", "model_mapping": map[string]any{"public": "old-model"}},
			})
			attempted, err := repo.GetByID(ctx, account.ID)
			require.NoError(t, err)
			_, err = tx.Client().Account.UpdateOneID(account.ID).SetStatus(service.StatusDisabled).SetCredentials(map[string]any{
				"access_token": "old", "refresh_token": "refresh-old", "model_mapping": map[string]any{"public": "admin-model"}, "admin_extra": "preserve",
			}).Save(ctx)
			require.NoError(t, err)
			credentials := map[string]any{"access_token": "rotated", "refresh_token": "refresh-rotated", "_token_version": 1234, "model_mapping": map[string]any{"public": "old-model"}}
			applied, err := repo.MergeOAuthRefreshCredentialsIfTokensUnchanged(ctx, attempted, credentials)
			require.NoError(t, err)
			require.True(t, applied)
			current, err := repo.GetByID(ctx, account.ID)
			require.NoError(t, err)
			require.Equal(t, "rotated", current.GetCredential("access_token"))
			require.Equal(t, "admin-model", current.GetMappedModel("public"))
			require.Equal(t, "preserve", current.GetCredential("admin_extra"))
			require.Equal(t, service.StatusDisabled, current.Status)
			// Replaying the old provider result cannot overwrite the new identity.
			credentials["access_token"] = "stale-result"
			applied, err = repo.MergeOAuthRefreshCredentialsIfTokensUnchanged(ctx, attempted, credentials)
			require.NoError(t, err)
			require.False(t, applied)
			current, err = repo.GetByID(ctx, account.ID)
			require.NoError(t, err)
			require.Equal(t, "rotated", current.GetCredential("access_token"))
		})
	}
}
