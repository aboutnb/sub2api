package service

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/mihomo"
	"github.com/stretchr/testify/require"
)

func TestCleanupPreservesCodexProbeIsolation(t *testing.T) {
	ctx := context.Background()
	headers := http.Header{}
	headers.Set("Authorization", "Bearer test-token")
	headers.Set("session_id", "business-session")
	headers.Set("conversation_id", "business-conversation")
	headers.Set("x-codex-turn-metadata", "business-metadata")
	headers.Set(openAICodexTurnStateHeader, "business-state")
	headers.Set("Cookie", "business=cookie")
	headers.Set("Content-Encoding", "gzip")
	headers.Set("Content-Length", "123")
	headers.Set(responsesLiteHeaderKey, "true")
	before := headers.Clone()
	sentinel := errors.New("simulated transport stop")
	var sent *http.Request
	_, err := fireOpenAICodexPromptShotRequest(ctx, headers, "test-model", "probe-state", "probe=cookie", "test instructions", "test prompt", func(req *http.Request) (*http.Response, error) {
		sent = req
		require.True(t, IsOpenAICodexStateProbeRequest(req.Context()))
		require.False(t, IsOpenAICodexStateProbeRequest(ctx))
		require.NotEmpty(t, req.Header.Get("session_id"))
		require.NotEqual(t, "business-session", req.Header.Get("session_id"))
		require.Equal(t, "probe-state", req.Header.Get(openAICodexTurnStateHeader))
		require.Equal(t, "probe=cookie", req.Header.Get("Cookie"))
		require.Equal(t, "Bearer test-token", req.Header.Get("Authorization"))
		for _, name := range []string{"conversation_id", "x-codex-turn-metadata", "Content-Encoding", "Content-Length", responsesLiteHeaderKey} {
			require.Empty(t, req.Header.Get(name), name)
		}
		_, bounded := req.Context().Deadline()
		require.True(t, bounded)
		return nil, sentinel
	})
	require.ErrorIs(t, err, sentinel)
	require.NotNil(t, sent)
	require.ErrorIs(t, sent.Context().Err(), context.Canceled)
	require.Equal(t, before, headers)
}

type cleanupSchedulingRepo struct {
	AccountRepository
	paused []int64
}

func (r *cleanupSchedulingRepo) SetSchedulable(_ context.Context, id int64, schedulable bool) error {
	if !schedulable {
		r.paused = append(r.paused, id)
	}
	return nil
}

func TestCleanupPreservesBPSWeeklyResponseEvidence(t *testing.T) {
	for _, tc := range []struct {
		name    string
		used    string
		window  string
		enabled bool
		pause   bool
	}{
		{"above threshold", "99", "10080", true, true},
		{"at threshold", "98", "10080", true, false},
		{"below threshold", "5", "10080", true, false},
		{"invalid evidence", "NaN", "10080", true, false},
		{"nonweekly", "100", "300", true, false},
		{"opt out", "100", "10080", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &cleanupSchedulingRepo{}
			gateway := &OpenAIGatewayService{rateLimitService: &RateLimitService{accountRepo: repo}}
			account := &Account{ID: 42, Platform: PlatformOpenAI, Type: AccountTypeOAuth,
				Extra: map[string]any{OpenAIDisableSchedulingOn429ExtraKey: tc.enabled}}
			headers := http.Header{}
			headers.Set("x-codex-secondary-window-minutes", tc.window)
			headers.Set("x-codex-secondary-used-percent", tc.used)
			headers.Set("x-codex-secondary-reset-after-seconds", "60")
			before := headers.Clone()
			gateway.coolDownExcelBPS(context.Background(), account, "10", headers)
			if tc.pause {
				require.Equal(t, []int64{42}, repo.paused)
			} else {
				require.Empty(t, repo.paused)
			}
			require.Equal(t, before, headers)
			_, cooling := gateway.excelBPSCooldownUntil.Load(account.ID)
			require.True(t, cooling, "BPS route cooldown remains independent of permanent pause")
		})
	}
}

func TestCleanupPreservesHarvestAttemptEgress(t *testing.T) {
	for _, provider := range []string{"managed", "external"} {
		t.Run(provider, func(t *testing.T) {
			ticket := &openAICodexTicket{}
			attempt := codexHarvestAttempt{
				proxy: "http://127.0.0.1:45678",
				node:  mihomo.HarvestNode{ID: "node-id", Name: "node-name", Provider: provider},
			}
			bindCodexHarvestEgress(ticket, attempt, "session-id")
			require.Equal(t, "node-id", ticket.HarvestNodeID)
			require.Equal(t, "node-name", ticket.HarvestNodeName)
			require.Equal(t, provider, ticket.HarvestNodeProvider)
			require.Equal(t, "session-id", ticket.HarvestSessionID)
			if provider == "managed" {
				require.Equal(t, mihomo.Endpoint, ticket.HarvestProxyURL)
			} else {
				require.Equal(t, attempt.proxy, ticket.HarvestProxyURL)
			}
		})
	}
	// External proxy observation must not probe an unrelated local controller.
	require.Equal(t, "external", observeCodexHarvestProxy(context.Background(), "http://proxy.invalid:8080").Mode)
	require.Equal(t, "unconfigured", observeCodexHarvestProxy(context.Background(), "").Mode)
}

type cleanupCatalogRepo struct {
	AccountRepository
	accounts []Account
	err      error
}

func (r cleanupCatalogRepo) ListSchedulableByGroupID(context.Context, int64) ([]Account, error) {
	return r.accounts, r.err
}

func TestCleanupPreservesGroupModelCatalogRestrictions(t *testing.T) {
	account := Account{
		ID: 1, Platform: PlatformOpenAI, Type: AccountTypeAPIKey,
		Credentials:   map[string]any{"model_mapping": map[string]any{"allowed-model": "allowed-model", "denied-model": "denied-model"}},
		AccountGroups: []AccountGroup{{GroupID: 7, AllowedModels: []string{"allowed-*"}}},
	}
	svc := &GatewayService{accountRepo: cleanupCatalogRepo{accounts: []Account{account}}}
	models, err := svc.GetGroupModelCatalog(context.Background(), 7, PlatformOpenAI)
	require.NoError(t, err)
	require.Equal(t, []string{"allowed-model"}, models)
	group := int64(7)
	require.True(t, account.IsModelAllowedInGroup(&group, "allowed-model"))
	require.False(t, account.IsModelAllowedInGroup(&group, "denied-model"))

	account.AccountGroups[0].AllowedModels = []string{"not-advertised"}
	svc.accountRepo = cleanupCatalogRepo{accounts: []Account{account}}
	models, err = svc.GetGroupModelCatalog(context.Background(), 7, PlatformOpenAI)
	require.NoError(t, err)
	require.Empty(t, models, "an empty permitted catalog must not advertise defaults")

	svc.accountRepo = cleanupCatalogRepo{err: errors.New("catalog unavailable")}
	models, err = svc.GetGroupModelCatalog(context.Background(), 7, PlatformOpenAI)
	require.Error(t, err)
	require.Empty(t, models)
}

type cleanupAPIKeyRepo struct {
	APIKeyRepository
	key       *APIKey
	updateErr error
	fields    APIKeyUpdateFields
	events    *[]string
}

func (r *cleanupAPIKeyRepo) GetByID(context.Context, int64) (*APIKey, error) {
	copyKey := *r.key
	return &copyKey, nil
}

func (r *cleanupAPIKeyRepo) Update(_ context.Context, key *APIKey, fields APIKeyUpdateFields) error {
	*r.events = append(*r.events, "update")
	if r.updateErr != nil {
		return r.updateErr
	}
	r.key, r.fields = key, fields
	return nil
}

type cleanupAuthInvalidator struct {
	APIKeyAuthCacheInvalidator
	events *[]string
}

func (s cleanupAuthInvalidator) InvalidateAuthCacheByKey(_ context.Context, key string) {
	*s.events = append(*s.events, "auth:"+key)
}

type cleanupBillingCache struct {
	BillingCache
	events *[]string
}

func (s cleanupBillingCache) InvalidateAPIKeyRateLimit(context.Context, int64) error {
	*s.events = append(*s.events, "rate-limit")
	return nil
}

func TestCleanupPreservesAPIKeyResetCacheOrdering(t *testing.T) {
	for _, fail := range []bool{false, true} {
		t.Run(map[bool]string{false: "success", true: "write failure"}[fail], func(t *testing.T) {
			events := []string{}
			start := time.Now()
			repo := &cleanupAPIKeyRepo{events: &events, key: &APIKey{
				ID: 9, Key: "test-key", Usage5h: 1, Usage1d: 2, Usage7d: 3,
				Window5hStart: &start, Window1dStart: &start, Window7dStart: &start,
			}}
			if fail {
				repo.updateErr = errors.New("write failed")
			}
			svc := &adminServiceImpl{
				apiKeyRepo: repo, authCacheInvalidator: cleanupAuthInvalidator{events: &events},
				billingCacheService: &BillingCacheService{cache: cleanupBillingCache{events: &events}},
			}
			key, err := svc.AdminResetAPIKeyRateLimitUsage(context.Background(), 9)
			if fail {
				require.Error(t, err)
				require.Nil(t, key)
				require.Equal(t, []string{"update"}, events)
				return
			}
			require.NoError(t, err)
			require.Equal(t, []string{"update", "auth:test-key", "rate-limit"}, events)
			require.Equal(t, APIKeyUpdateFields{RateLimitUsage: true}, repo.fields)
			require.Zero(t, key.Usage5h)
			require.Zero(t, key.Usage1d)
			require.Zero(t, key.Usage7d)
			require.Nil(t, key.Window5hStart)
			require.Nil(t, key.Window1dStart)
			require.Nil(t, key.Window7dStart)
		})
	}
}
