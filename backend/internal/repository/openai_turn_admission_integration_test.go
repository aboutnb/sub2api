//go:build integration

package repository

import (
	"context"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestOpenAITurnAdmissionReadsCommittedChanges(t *testing.T) {
	client := testEntClient(t)
	ctx := context.Background()
	account := mustCreateAccount(t, client, &service.Account{Name: uuid.NewString(), Platform: service.PlatformOpenAI, Type: service.AccountTypeAPIKey, Credentials: map[string]any{"api_key": "fixture"}})
	group := mustCreateGroup(t, client, &service.Group{Name: uuid.NewString(), Platform: service.PlatformOpenAI, RateMultiplier: 1})
	repo := NewAccountRepository(client, integrationDB, nil)
	require.NoError(t, repo.BindGroups(ctx, account.ID, []int64{group.ID}))
	reader := repo.(service.OpenAITurnAdmissionReader)
	before, parent, err := reader.GetOpenAITurnAdmission(ctx, account.ID)
	require.NoError(t, err)
	require.Nil(t, parent)
	require.Equal(t, []int64{group.ID}, before.GroupIDs)
	require.True(t, before.IsSchedulable())
	_, err = client.Account.UpdateOneID(account.ID).SetSchedulable(false).SetCredentials(map[string]any{"api_key": "rotated-fixture"}).Save(ctx)
	require.NoError(t, err)
	require.NoError(t, repo.BindGroups(ctx, account.ID, nil))
	after, _, err := reader.GetOpenAITurnAdmission(ctx, account.ID)
	require.NoError(t, err)
	require.False(t, after.IsSchedulable())
	require.Empty(t, after.GroupIDs)
	require.Equal(t, "rotated-fixture", after.GetCredential("api_key"))
	require.True(t, before.IsSchedulable(), "old snapshot must remain immutable")
}
