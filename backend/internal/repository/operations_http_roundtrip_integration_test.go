//go:build integration

package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/handler/admin"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type operationsPricingTransport func(*http.Request) (*http.Response, error)

func (f operationsPricingTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestScheduledQualityHTTPConfigurationRoundTrip(t *testing.T) {
	account := mustCreateAccount(t, integrationEntClient, &service.Account{Name: "quality-config-http", Platform: service.PlatformOpenAI})
	plans := NewScheduledTestPlanRepository(integrationDB)
	h := admin.NewScheduledTestHandler(service.NewScheduledTestService(plans, NewScheduledTestResultRepository(integrationDB)))
	r := gin.New()
	r.POST("/plans", h.Create)
	r.PUT("/plans/:id", h.Update)
	t.Cleanup(func() {
		_, _ = integrationDB.Exec(`DELETE FROM scheduled_test_plans WHERE account_id=$1`, account.ID)
		_, _ = integrationDB.Exec(`DELETE FROM accounts WHERE id=$1`, account.ID)
	})
	call := func(method, path, body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)
		return w
	}
	quality := `{"question_kind":"candy","prompt_mode":"custom","prompt":"What is 2+2?","reasoning_effort":"medium","parallel_count":1,"quality":{"expected_answer":"4","action":"observe_only","judge":{"kind":"llm","group_id":3,"model_id":"judge-model","prompt":"Compare answers"}}}`
	w := call("POST", "/plans", fmt.Sprintf(`{"account_id":%d,"model_id":"tested-model","cron_expression":"*/5 * * * *","pelican_config":%s}`, account.ID, quality))
	require.Equal(t, 200, w.Code, w.Body.String())
	var created service.ScheduledTestPlan
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &created))
	stored, err := plans.GetByID(context.Background(), created.ID)
	require.NoError(t, err)
	require.Equal(t, "4", stored.PelicanConfig.Quality.ExpectedAnswer)
	require.Equal(t, "judge-model", stored.PelicanConfig.Quality.Judge.ModelID)
	w = call("POST", "/plans", fmt.Sprintf(`{"account_id":%d,"model_id":"tested-model","cron_expression":"*/5 * * * *","pelican_config":%s}`, account.ID, quality))
	require.Equal(t, 400, w.Code, w.Body.String())
	require.Contains(t, w.Body.String(), "edit the existing rule")
	require.NotContains(t, w.Body.String(), "scheduled_test_quality_account_unique")
	path := fmt.Sprintf("/plans/%d", created.ID)
	w = call("PUT", path, `{"pelican_config":`+strings.Replace(quality, `"expected_answer":"4"`, `"expected_answer":"four"`, 1)+`}`)
	require.Equal(t, 200, w.Code, w.Body.String())
	w = call("PUT", path, `{"pelican_config":`+strings.Replace(quality, `"group_id":3`, `"group_id":0`, 1)+`}`)
	require.Equal(t, 400, w.Code, w.Body.String())
	stored, err = plans.GetByID(context.Background(), created.ID)
	require.NoError(t, err)
	require.Equal(t, "four", stored.PelicanConfig.Quality.ExpectedAnswer, "invalid updates must preserve the saved rule")
	require.Equal(t, int64(3), stored.PelicanConfig.Quality.Judge.GroupID)
}

func TestProviderHTTPWalletRefreshPersistsEncryptedCredentialAndSpend(t *testing.T) {
	cfg := &config.Config{}
	cfg.Totp.EncryptionKey = strings.Repeat("ab", 32)
	encryptor, err := NewAESEncryptor(cfg)
	require.NoError(t, err)
	repo := &channelRepository{db: integrationDB}
	h := admin.NewChannelHandler(service.NewChannelService(repo, nil, nil, nil, nil), nil, nil)
	calls := 0
	walletSpend := 0.7
	h.SetMatureProviderDependencies(encryptor, &http.Client{Transport: operationsPricingTransport(func(req *http.Request) (*http.Response, error) {
		calls++
		require.Equal(t, "Bearer synthetic-wallet-token", req.Header.Get("Authorization"))
		body := ""
		switch req.URL.Path {
		case "/api/v1/user/profile":
			body = `{"code":0,"data":{"balance":15.79,"total_recharged":20}}`
		case "/api/v1/usage/dashboard/stats":
			body = fmt.Sprintf(`{"code":0,"data":{"today_actual_cost":%g,"total_actual_cost":9.21}}`, walletSpend)
		default:
			t.Fatalf("unexpected wallet endpoint %s", req.URL.Path)
		}
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}, nil
	})})
	r := gin.New()
	r.POST("/providers", h.MutateMatureProvider)
	r.POST("/providers/:id/refresh", h.RefreshMatureProvider)
	r.GET("/profit", h.ProfitOperations)
	r.PUT("/providers/:id/profit-channel", h.SetProviderProfitLink)
	call := func(path, body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		req := httptest.NewRequest("POST", path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)
		return w
	}
	w := call("/providers", `{"name":"HTTP wallet fixture","site_type":"sub2api","base_url":"https://wallet.example.com","auth_mode":"token","access_token":"synthetic-wallet-token"}`)
	require.Equal(t, 200, w.Code, w.Body.String())
	require.NotContains(t, w.Body.String(), "synthetic-wallet-token")
	var created struct{ Data service.MatureProvider }
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &created))
	p := created.Data
	t.Cleanup(func() {
		_, _ = integrationDB.Exec(`DELETE FROM supplier_daily_spend WHERE provider_id=$1`, p.ID)
		_, _ = integrationDB.Exec(`DELETE FROM mature_providers WHERE id=$1`, p.ID)
	})
	require.True(t, p.HasCredential)
	w = call(fmt.Sprintf("/providers/%d/refresh", p.ID), fmt.Sprintf(`{"revision":%d}`, p.Revision))
	require.Equal(t, 200, w.Code, w.Body.String())
	require.NotContains(t, w.Body.String(), "synthetic-wallet-token")
	require.Equal(t, 2, calls)
	stored, err := repo.GetMatureProvider(context.Background(), p.ID)
	require.NoError(t, err)
	require.Equal(t, "connected", stored.Status)
	require.NotNil(t, stored.Metrics.Balance)
	require.InDelta(t, 15.79, *stored.Metrics.Balance, 1e-9)
	var spend float64
	require.NoError(t, integrationDB.QueryRow(`SELECT spend FROM supplier_daily_spend WHERE provider_id=$1 ORDER BY observed_at DESC LIMIT 1`, p.ID).Scan(&spend))
	require.InDelta(t, 0.7, spend, 1e-9)
	_, err = repo.WithMatureProviderSession(context.Background(), p.ID, stored.Revision, func(_ context.Context, _ *service.MatureProvider, cipher string) (service.ProviderSessionUpdate, error) {
		require.NotContains(t, cipher, "synthetic-wallet-token")
		plain, err := encryptor.Decrypt(cipher)
		require.NoError(t, err)
		require.Contains(t, plain, "synthetic-wallet-token")
		return service.ProviderSessionUpdate{}, nil
	})
	require.NoError(t, err)

	// Exercise the same wallet refresh/report path used by the profit page,
	// including current provider attribution and its automatic channel link.
	user := mustCreateUser(t, integrationEntClient, &service.User{Email: fmt.Sprintf("wallet-profit-%d@test.invalid", p.ID)})
	key := mustCreateApiKey(t, integrationEntClient, &service.APIKey{UserID: user.ID, Key: fmt.Sprintf("wallet-profit-fixture-%d", p.ID), Name: "fixture"})
	account := mustCreateAccount(t, integrationEntClient, &service.Account{Name: "wallet-profit", Platform: service.PlatformOpenAI, Type: service.AccountTypeAPIKey,
		Credentials: map[string]any{"base_url": "https://wallet.example.com/v1", "api_key": "synthetic"}})
	t.Cleanup(func() {
		_, _ = integrationDB.Exec(`DELETE FROM usage_logs WHERE account_id=$1`, account.ID)
		_, _ = integrationDB.Exec(`DELETE FROM accounts WHERE id=$1`, account.ID)
		_, _ = integrationDB.Exec(`DELETE FROM users WHERE id=$1`, user.ID)
	})
	now := time.Now().UTC()
	from, _ := service.ProfitConsumptionDay(now)
	_, err = integrationDB.Exec(`INSERT INTO usage_logs(user_id,api_key_id,account_id,request_id,model,total_cost,actual_cost,input_tokens,created_at) VALUES($1,$2,$3,$4,'test-model',10,4,100,$5)`, user.ID, key.ID, account.ID, fmt.Sprintf("wallet-profit-%d", p.ID), now.Add(-time.Second))
	require.NoError(t, err)
	var channelID, linkRevision int64
	require.NoError(t, integrationDB.QueryRow(`SELECT channel_id,revision FROM provider_profit_links WHERE provider_id=$1`, p.ID).Scan(&channelID, &linkRevision))
	link := func(revision int64) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		req := httptest.NewRequest("PUT", fmt.Sprintf("/providers/%d/profit-channel", p.ID), strings.NewReader(fmt.Sprintf(`{"channel_id":%d,"revision":%d,"confirm":true}`, channelID, revision)))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)
		return w
	}
	require.Equal(t, 200, link(linkRevision).Code)
	require.Equal(t, 409, link(linkRevision+1).Code)
	query := "/profit?from=" + url.QueryEscape(from.Format(time.RFC3339Nano)) + "&until=" + url.QueryEscape(now.Format(time.RFC3339Nano)) + fmt.Sprintf("&channel_id=%d&dimension=upstream", channelID)
	readProfit := func(force bool, expectedSpend float64) {
		w := httptest.NewRecorder()
		path := query
		if force {
			path += "&refresh_spend=1"
		}
		r.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		require.Equal(t, 200, w.Code, w.Body.String())
		var report struct {
			Data struct {
				Usage struct {
					Summary struct {
						Income float64  `json:"request_income"`
						Cost   *float64 `json:"upstream_cost"`
						Profit *float64 `json:"gross_profit"`
					} `json:"summary"`
				} `json:"usage"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &report))
		require.Equal(t, 4.0, report.Data.Usage.Summary.Income)
		require.NotNil(t, report.Data.Usage.Summary.Cost)
		require.NotNil(t, report.Data.Usage.Summary.Profit)
		require.InDelta(t, expectedSpend, *report.Data.Usage.Summary.Cost, 1e-9)
		require.InDelta(t, 4-expectedSpend, *report.Data.Usage.Summary.Profit, 1e-9)
	}
	readProfit(false, 0.7)
	cachedCalls := calls
	walletSpend = 1.2
	readProfit(false, 0.7)
	require.Equal(t, cachedCalls, calls, "same-window fresh wallet snapshot should be reused")
	readProfit(true, 1.2)
	require.Greater(t, calls, cachedCalls, "explicit refresh must fetch the upstream wallet again")
}

func TestProviderHTTPPriceAuditPersistenceAndConflict(t *testing.T) {
	repo := &channelRepository{db: integrationDB}
	h := admin.NewChannelHandler(service.NewChannelService(repo, nil, nil, nil, nil), service.NewBillingService(&config.Config{}, nil), nil)
	r := gin.New()
	r.POST("/providers", h.MutateMatureProvider)
	r.PUT("/providers/:id", h.MutateMatureProvider)
	r.DELETE("/providers/:id", h.MutateMatureProvider)
	r.GET("/providers/:id", h.GetMatureProvider)
	r.POST("/providers/:id/pricing-check", h.CheckMatureProviderPricing)
	call := func(method, path, body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)
		return w
	}
	w := call("POST", "/providers", `{"name":"HTTP price audit fixture","site_type":"sub2api","base_url":"https://pricing.example.com","auth_mode":"token","cost_multiplier":0.25}`)
	require.Equal(t, 200, w.Code, w.Body.String())
	var created struct{ Data service.MatureProvider }
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &created))
	p := created.Data
	t.Cleanup(func() { _, _ = integrationDB.Exec(`DELETE FROM mature_providers WHERE id=$1`, p.ID) })
	path := fmt.Sprintf("/providers/%d", p.ID)
	changeRevision := false
	h.SetMatureProviderDependencies(nil, &http.Client{Transport: operationsPricingTransport(func(req *http.Request) (*http.Response, error) {
		require.Equal(t, "/api/provider/pricing", req.URL.Path)
		require.Empty(t, req.Header.Get("Authorization"))
		if changeRevision {
			_, err := integrationDB.Exec(`UPDATE mature_providers SET revision=revision+1 WHERE id=$1`, p.ID)
			require.NoError(t, err)
		}
		body := `{"schema_version":"1.1","success":true,"data":{"currency":"CNY","price_unit":"per_1m_tokens","models":[{"model_name":"claude-sonnet-4-5","enabled":true,"input_price":999,"output_price":999}]}}`
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}, nil
	})})
	w = call("POST", path+"/pricing-check", "")
	require.Equal(t, 200, w.Code, w.Body.String())
	require.Equal(t, "no-store", w.Header().Get("Cache-Control"))
	var audit struct {
		Data struct {
			Status           string
			Mismatched       int
			ProviderRevision int64 `json:"provider_revision"`
		}
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &audit))
	require.Equal(t, "mismatch", audit.Data.Status)
	require.Equal(t, 1, audit.Data.Mismatched)
	require.Equal(t, p.Revision, audit.Data.ProviderRevision)
	stored, err := repo.GetMatureProvider(context.Background(), p.ID)
	require.NoError(t, err)
	require.Equal(t, p.CostMultiplier, stored.CostMultiplier, "audit must not change the supplier cost")
	require.Equal(t, p.Revision, stored.Revision)
	changeRevision = true
	w = call("POST", path+"/pricing-check", "")
	require.Equal(t, 409, w.Code, w.Body.String())
	w = call("DELETE", path, fmt.Sprintf(`{"revision":%d,"confirm":true}`, p.Revision))
	require.Equal(t, 409, w.Code, w.Body.String())
	w = call("DELETE", path, fmt.Sprintf(`{"revision":%d,"confirm":true}`, p.Revision+1))
	require.Equal(t, 200, w.Code, w.Body.String())
	w = call("GET", path, "")
	require.Equal(t, 404, w.Code, w.Body.String())
}
