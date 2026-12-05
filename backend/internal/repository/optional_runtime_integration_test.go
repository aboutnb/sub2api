//go:build integration

package repository

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/openai"
	"github.com/Wei-Shaw/sub2api/internal/regional"
	"github.com/Wei-Shaw/sub2api/internal/regional/ledger"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestExcelGrantImportEncryptedRuntimeRoundTrip(t *testing.T) {
	client := testEntClient(t)
	ctx := context.Background()
	account := mustCreateAccount(t, client, &service.Account{Name: uuid.NewString(), Platform: service.PlatformOpenAI, Type: service.AccountTypeOAuth,
		Credentials: map[string]any{"access_token": "primary-codex", "chatgpt_account_id": "test-workspace"}})
	cfg := &config.Config{Totp: config.TotpConfig{EncryptionKeyConfigured: true, EncryptionKey: strings.Repeat("1", 64)}}
	aes, err := NewAESEncryptor(cfg)
	require.NoError(t, err)
	cipher := NewOpenAICredentialEncryptor(cfg, aes, integrationDB)
	repo := NewOpenAIOAuthReauthRepository(integrationDB)
	runtime := service.ProvideExcelOAuthRuntime(repo, NewAccountRepository(client, integrationDB, nil), NewProxyRepository(client, integrationDB), &service.OpenAIOAuthService{}, cipher, cfg)
	token := func(claims map[string]any) string {
		raw, err := json.Marshal(claims)
		require.NoError(t, err)
		return "e30." + base64.RawURLEncoding.EncodeToString(raw) + ".fixture"
	}
	access := token(map[string]any{"client_id": openai.ExcelClientID, "exp": time.Now().Add(time.Hour).Unix(), "https://api.openai.com/auth": map[string]string{"chatgpt_account_id": "test-workspace"}})
	grant := map[string]any{"client_id": openai.ExcelClientID, "access_token": access, "refresh_token": "excel-refresh-fixture",
		"id_token": token(map[string]any{"aud": []string{openai.ExcelClientID}})}
	require.NoError(t, runtime.ImportExcelGrant(ctx, account.ID, grant))
	stored, err := repo.(service.OpenAIExcelOAuthRepository).GetExcelCredentials(ctx, account.ID)
	require.NoError(t, err)
	require.NotContains(t, stored, "excel-refresh-fixture")
	require.NotContains(t, stored, access)
	got, err := runtime.ExcelAccessToken(ctx, account, nil)
	require.NoError(t, err)
	require.Equal(t, access, got)
	fresh, err := NewAccountRepository(client, integrationDB, nil).GetByID(ctx, account.ID)
	require.NoError(t, err)
	require.Equal(t, "primary-codex", fresh.GetCredential("access_token"))
	grant["access_token"] = token(map[string]any{"client_id": openai.ExcelClientID, "exp": time.Now().Add(time.Hour).Unix(), "https://api.openai.com/auth": map[string]string{"chatgpt_account_id": "other-workspace"}})
	require.Error(t, runtime.ImportExcelGrant(ctx, account.ID, grant))
	unchanged, err := repo.(service.OpenAIExcelOAuthRepository).GetExcelCredentials(ctx, account.ID)
	require.NoError(t, err)
	require.Equal(t, stored, unchanged)
	t.Setenv("DATA_DIR", t.TempDir())
	lostKey := NewOpenAICredentialEncryptor(&config.Config{}, nil, integrationDB)
	_, err = lostKey.InitializeEncryption()
	require.ErrorContains(t, err, "restore the original")
}

func TestRegionalAuthPublisherSupportsHashedKeys(t *testing.T) {
	client := testEntClient(t)
	ctx := context.Background()
	user := mustCreateUser(t, client, &service.User{Email: uuid.NewString() + "@test.example"})
	group := mustCreateGroup(t, client, &service.Group{Name: uuid.NewString(), Platform: service.PlatformOpenAI, RateMultiplier: 1})
	key := &service.APIKey{Name: "regional-test", UserID: user.ID, GroupID: &group.ID, Key: service.APIKeyStorageValue("sk-regional-" + uuid.NewString()), Status: service.StatusActive}
	require.NoError(t, NewAPIKeyRepository(client, integrationDB).Create(ctx, key))
	authority := NewRegionalAuthAuthority(integrationDB)
	region := uuid.NewString()
	_, err := authority.Restore(ctx, region, true)
	require.NoError(t, err)
	wire, err := authority.Publish(ctx, region, func(ctx context.Context, revision uint64, source service.RegionalAuthSource) ([]byte, error) {
		require.EqualValues(t, 1, revision)
		return service.ExportRegionalAuth(ctx, source, []int64{user.ID}, []byte(strings.Repeat("a", 32)))
	})
	require.NoError(t, err)
	require.NotContains(t, string(wire), key.Key)
	var document service.RegionalAuthDocument
	require.NoError(t, json.Unmarshal(wire, &document))
	require.Len(t, document.Entries, 1)
	require.Equal(t, key.ID, document.Entries[0].Snapshot.APIKeyID)
	restored, err := authority.Restore(ctx, region, false)
	require.NoError(t, err)
	require.Equal(t, wire, restored)
	_, err = integrationDB.ExecContext(ctx, `INSERT INTO api_key_smart_routes (api_key_id, platform, subscription_type, strategy, price_weight, speed_weight, success_weight) VALUES ($1, 'openai', 'standard', 'auto', 40, 30, 30)`, key.ID)
	require.NoError(t, err)
	_, err = authority.Publish(ctx, region, func(ctx context.Context, _ uint64, source service.RegionalAuthSource) ([]byte, error) {
		return service.ExportRegionalAuth(ctx, source, []int64{user.ID}, []byte(strings.Repeat("a", 32)))
	})
	require.ErrorContains(t, err, "smart routing keys")
	restored, err = authority.Restore(ctx, region, false)
	require.NoError(t, err)
	require.Equal(t, wire, restored, "failed publication must not partially replace authorization")
}

func TestRegionalLocalLedgerConcurrentRestart(t *testing.T) {
	testEntClient(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Microsecond)
	lease := regional.Lease{SchemaVersion: regional.SchemaVersion, LeaseID: uuid.NewString(), RegionID: "test-region", UserID: 1, APIKeyID: 2, AccountID: 3, Granted: 1_000_000_000, IssuedAt: now.Add(-time.Minute), ExpiresAt: now.Add(time.Hour)}
	local := &ledger.Local{DB: integrationDB, Region: lease.RegionID}
	require.NoError(t, local.Install(ctx, lease))
	reservation := ledger.Reservation{RequestID: uuid.NewString(), LeaseID: lease.LeaseID, RegionID: lease.RegionID, UserID: lease.UserID, APIKeyID: lease.APIKeyID, AccountID: lease.AccountID, AdmittedAt: now, Maximum: 100_000_000, PayloadSHA256: strings.Repeat("a", 64), PricingVersion: strings.Repeat("b", 64), Model: "test-model"}
	fresh, err := local.Reserve(ctx, reservation)
	require.NoError(t, err)
	require.True(t, fresh)
	var starts atomic.Int32
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			restarted := &ledger.Local{DB: integrationDB, Region: lease.RegionID}
			err := restarted.Start(ctx, reservation.RequestID)
			if err == nil {
				starts.Add(1)
			} else {
				require.ErrorIs(t, err, ledger.ErrAlreadyDispatched)
			}
		}()
	}
	wg.Wait()
	require.EqualValues(t, 1, starts.Load())
	require.ErrorIs(t, local.CancelBeforeStart(ctx, reservation.RequestID), ledger.ErrAlreadyDispatched)
	event := ledger.Event{Usage: regional.UsageEvent{SchemaVersion: regional.SchemaVersion, EventID: reservation.RequestID, LeaseID: lease.LeaseID, RegionID: lease.RegionID, UserID: lease.UserID, APIKeyID: lease.APIKeyID, AccountID: lease.AccountID, AdmittedAt: now, CompletedAt: now.Add(time.Second), Charge: 20_000_000}, Model: reservation.Model, PricingVersion: reservation.PricingVersion, PayloadSHA256: reservation.PayloadSHA256, InputTokens: 12, OutputTokens: 3}
	require.NoError(t, local.Complete(ctx, event))
	restarted := &ledger.Local{DB: integrationDB, Region: lease.RegionID}
	require.NoError(t, restarted.Complete(ctx, event))
	var spent, held int64
	require.NoError(t, integrationDB.QueryRowContext(ctx, "SELECT spent,reserved FROM regional_local_leases WHERE lease_id=$1", lease.LeaseID).Scan(&spent, &held))
	require.EqualValues(t, event.Usage.Charge, spent)
	require.Zero(t, held)
	pending, err := restarted.Pending(ctx, 100)
	require.NoError(t, err)
	require.Contains(t, pending, event)
	require.NoError(t, restarted.Acknowledge(ctx, event))
	pending, err = restarted.Pending(ctx, 100)
	require.NoError(t, err)
	require.NotContains(t, pending, event)
}

func TestExcelGrantIndependentStorageCAS(t *testing.T) {
	client := testEntClient(t)
	ctx := context.Background()
	account := mustCreateAccount(t, client, &service.Account{Name: uuid.NewString(), Platform: service.PlatformOpenAI, Type: service.AccountTypeOAuth, Credentials: map[string]any{"access_token": "primary-codex"}})
	repo := NewOpenAIOAuthReauthRepository(integrationDB).(service.OpenAIExcelOAuthRepository)
	importer := repo.(service.ExcelGrantImporter)
	imported, err := importer.ImportExcelCredentials(ctx, account.ID, account.Credentials, "", "encrypted-excel-v1", service.ExcelBPSGrantState(time.Now().Add(time.Hour).Unix()))
	require.NoError(t, err)
	require.True(t, imported)
	imported, err = importer.ImportExcelCredentials(ctx, account.ID, account.Credentials, "", "stale-import", service.ExcelBPSGrantState(time.Now().Add(time.Hour).Unix()))
	require.NoError(t, err)
	require.False(t, imported)
	current, err := repo.GetExcelCredentials(ctx, account.ID)
	require.NoError(t, err)
	require.Equal(t, "encrypted-excel-v1", current)
	changed, err := repo.ReplaceExcelCredentials(ctx, account.ID, current, "encrypted-excel-v2")
	require.NoError(t, err)
	require.True(t, changed)
	changed, err = repo.ReplaceExcelCredentials(ctx, account.ID, current, "stale-token")
	require.NoError(t, err)
	require.False(t, changed)
	require.NoError(t, repo.DeleteExcelCredentials(ctx, account.ID, current))
	current, err = repo.GetExcelCredentials(ctx, account.ID)
	require.NoError(t, err)
	require.Equal(t, "encrypted-excel-v2", current)
	var primary string
	require.NoError(t, integrationDB.QueryRowContext(ctx, "SELECT credentials->>'access_token' FROM accounts WHERE id=$1", account.ID).Scan(&primary))
	require.Equal(t, "primary-codex", primary)
}
