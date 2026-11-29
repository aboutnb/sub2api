//go:build integration

package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/handler/admin"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// Opt-in browser fixture: real handlers and a disposable migrated database,
// with only the remote supplier transport replaced. Never linked into server.
func TestOperationsBrowserFixture(t *testing.T) {
	if os.Getenv("OPERATIONS_BROWSER_QA") != "1" {
		t.Skip("interactive local browser fixture")
	}
	cfg := &config.Config{}
	cfg.Totp.EncryptionKey = strings.Repeat("ab", 32)
	encryptor, err := NewAESEncryptor(cfg)
	require.NoError(t, err)
	repo := &channelRepository{db: integrationDB}
	h := admin.NewChannelHandler(service.NewChannelService(repo, nil, nil, nil, nil), service.NewBillingService(cfg, nil), nil)
	var spendCents atomic.Int64
	spendCents.Store(70)
	h.SetMatureProviderDependencies(encryptor, &http.Client{Transport: operationsPricingTransport(func(req *http.Request) (*http.Response, error) {
		var body string
		switch req.URL.Path {
		case "/api/v1/user/profile":
			body = `{"code":0,"data":{"balance":15.79,"total_recharged":20}}`
		case "/api/v1/usage/dashboard/stats":
			body = fmt.Sprintf(`{"code":0,"data":{"today_actual_cost":%g,"total_actual_cost":9.21}}`, float64(spendCents.Load())/100)
		case "/api/provider/pricing":
			body = `{"schema_version":"1.1","success":true,"data":{"currency":"CNY","price_unit":"per_1m_tokens","models":[{"model_name":"claude-sonnet-4-5","enabled":true,"input_price":999,"output_price":999}]}}`
		default:
			return nil, fmt.Errorf("unexpected fixture upstream path: %s", req.URL.Path)
		}
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}, nil
	})})
	r := gin.New()
	a := r.Group("/api/v1/admin")
	a.GET("/profit-operations/snapshot", h.ProfitOperations)
	a.GET("/profit-operations/providers", h.ListProviderProfitLinks)
	a.GET("/providers", h.ListMatureProviders)
	a.POST("/providers", h.MutateMatureProvider)
	a.GET("/providers/:id", h.GetMatureProvider)
	a.PUT("/providers/:id/profit-channel", h.SetProviderProfitLink)
	a.POST("/providers/:id/refresh", h.RefreshMatureProvider)
	a.POST("/providers/:id/pricing-check", h.CheckMatureProviderPricing)
	a.GET("/upstream-channels", h.ListUpstreamChannels)
	a.GET("/upstream-channels/:id/members", h.UpstreamChannelMembers)
	a.GET("/upstream-channel-bindings", h.ReadUpstreamChannelBindings)
	a.PUT("/upstream-channel-bindings", h.BindUpstreamChannelAccounts)
	w := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/v1/admin/providers", strings.NewReader(`{"name":"QA Wallet Browser","site_type":"sub2api","base_url":"https://wallet.example.com","auth_mode":"token","access_token":"synthetic-browser-wallet"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	require.Equal(t, 200, w.Code, w.Body.String())
	var created struct{ Data service.MatureProvider }
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &created))
	user := mustCreateUser(t, integrationEntClient, &service.User{Email: "browser-profit@test.invalid"})
	key := mustCreateApiKey(t, integrationEntClient, &service.APIKey{UserID: user.ID, Key: "synthetic-browser-profit", Name: "fixture"})
	account := mustCreateAccount(t, integrationEntClient, &service.Account{Name: "QA Wallet Account", Platform: service.PlatformOpenAI, Type: service.AccountTypeAPIKey, Credentials: map[string]any{"base_url": "https://wallet.example.com/v1", "api_key": "synthetic"}})
	_, err = integrationDB.Exec(`INSERT INTO usage_logs(user_id,api_key_id,account_id,request_id,model,total_cost,actual_cost,input_tokens,created_at) VALUES($1,$2,$3,'qa-browser-profit','gpt-4.1',10,4,100,$4)`, user.ID, key.ID, account.ID, time.Now().Add(-time.Minute))
	require.NoError(t, err)
	stop := make(chan struct{})
	var once sync.Once
	r.POST("/__qa/spend", func(c *gin.Context) { spendCents.Store(120); c.JSON(200, gin.H{"spend": 1.2}) })
	r.POST("/__qa/stop", func(c *gin.Context) { c.Status(204); once.Do(func() { close(stop) }) })
	listener, err := net.Listen("tcp", "127.0.0.1:18085")
	require.NoError(t, err)
	server := &http.Server{Handler: r, ReadHeaderTimeout: 5 * time.Second}
	go func() { _ = server.Serve(listener) }()
	t.Logf("browser fixture ready on 127.0.0.1:18085, provider=%d", created.Data.ID)
	select {
	case <-stop:
	case <-time.After(10 * time.Minute):
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	require.NoError(t, server.Shutdown(ctx))
}
