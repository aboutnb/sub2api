package service

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestDeepSeekToolForwardToUsageBilling(t *testing.T) {
	for _, prefix := range []string{"deepseek-tools-", "deepseek-"} {
		for _, tc := range []struct {
			tool, request, response, contentType string
			cost                                 float64
		}{
			{"search", `{"query":"hello"}`, `{"results":[{"title":"hello"}]}`, "application/json", .005},
			{"fetch", `{"url":"https://example.com"}`, `{"content":"hello"}`, "application/json", .005},
			{"ocr", "file-data", `{"object":"ocr.result","page_count":2,"pages":[]}`, "application/json", .003},
			{"asr", "audio-data", `{"text":"hello","duration_ms":3200}`, "application/json", 4.0 / 3600 * .78},
			{"tts", `{"text":"hello"}`, "audio-data", "audio/pcm", .0015},
		} {
			t.Run(prefix+tc.tool, func(t *testing.T) {
				path, label := "/v1/tools/"+tc.tool, prefix+tc.tool
				upstream := &httpUpstreamRecorder{resp: &http.Response{StatusCode: 200,
					Header: http.Header{"Content-Type": {tc.contentType}, "X-Request-Id": {"tool-" + tc.tool}},
					Body:   io.NopCloser(strings.NewReader(tc.response))}}
				svc := &OpenAIGatewayService{cfg: &config.Config{}, httpUpstream: upstream}
				account := &Account{ID: 7, Platform: PlatformDeepseek, Type: AccountTypeAPIKey,
					Credentials: map[string]any{"api_key": "fixture-key", "base_url": "https://api.deepseek.com"}}
				recorder := httptest.NewRecorder()
				c, _ := gin.CreateTestContext(recorder)
				c.Request = httptest.NewRequest("POST", path, bytes.NewBufferString(tc.request))
				c.Request.Header.Set("Content-Type", "application/json")
				var result *OpenAIForwardResult
				var err error
				if tc.tool == "search" || tc.tool == "fetch" {
					result, err = svc.ForwardDeepSeekTools(context.Background(), c, account, nil, path, label, []byte(tc.request))
				} else {
					result, err = svc.ForwardDeepSeekMedia(context.Background(), c, account, path, label, []byte(tc.request))
				}
				require.NoError(t, err)
				require.NotNil(t, result)
				require.Equal(t, tc.response, recorder.Body.String())
				require.Equal(t, path, upstream.lastReq.URL.Path)
				require.Equal(t, "Bearer fixture-key", upstream.lastReq.Header.Get("Authorization"))
				require.Equal(t, tc.request, string(upstream.lastBody))
				logs := &openAIRecordUsageLogRepoStub{inserted: true}
				bills := &openAIRecordUsageBillingRepoStub{}
				billing := newOpenAIRecordUsageServiceWithBillingRepoForTest(logs, bills, nil, nil, nil)
				group := &Group{ID: 36, Platform: PlatformDeepseek, RateMultiplier: .3}
				key := &APIKey{ID: 1, Group: group, GroupID: &group.ID, User: &User{ID: 2}}
				require.NoError(t, billing.RecordUsage(context.Background(), &OpenAIRecordUsageInput{Result: result, APIKey: key, User: key.User, Account: account}))
				require.InDelta(t, QuantizeUsageBillingAmount(tc.cost*.3), bills.lastCmd.BalanceCost, 1e-10)
				require.InDelta(t, bills.lastCmd.BalanceCost, logs.lastLog.ActualCost, 1e-10)
				require.Equal(t, label, logs.lastLog.Model)
			})
		}
	}
}

func TestDeepSeekToolErrorAndEmptyResultsAreFree(t *testing.T) {
	for _, body := range []string{`{"results":[]}`, `{"error":{"message":"secret"},"results":[{}]}`, `not json`} {
		require.False(t, deepSeekToolsHasBillableResult(DeepSeekToolsPathSearch, []byte(body)))
	}
	require.False(t, deepSeekToolsHasBillableResult(DeepSeekToolsPathFetch, []byte(`{"content":"  "}`)))
	require.NotContains(t, string(sanitizeClientUpstreamErrorBody(500, []byte("provider-secret"))), "provider-secret")
}

func TestDeepSeekGlobalPriceSharedByPlazaReservationAndSettlement(t *testing.T) {
	price := .02
	bs := NewBillingService(&config.Config{}, nil)
	bs.globalPricing = &globalModelPricingStore{loadedAt: time.Now(), entries: []ChannelModelPricing{
		{Models: []string{DeepSeekToolsLabelSearch}, BillingMode: BillingModePerRequest, PerRequestPrice: &price},
	}}
	resolver := NewModelPricingResolver(nil, bs)
	group := &Group{ID: 1, RateMultiplier: 1, SearchPricePer1k: f64p(90)}
	key := &APIKey{Group: group, GroupID: &group.ID, User: &User{DefaultModelPricing: true}}
	d := inflightEstimateDeps{resolver: resolver}
	estimate, priced := d.estimate(context.Background(), key, InflightEstimateRequest{Model: DeepSeekToolsLabelSearch, Kind: InflightEstimatePerRequest, Units: 1})
	require.True(t, priced)
	require.InDelta(t, price, estimate, 1e-12)
	plaza := &ModelPlazaService{resolver: resolver, billingService: bs}
	model := &PlazaModel{Name: DeepSeekToolsLabelSearch}
	plaza.fillDefaultPricing(context.Background(), model)
	require.Equal(t, price, *model.DefaultPricing.PerRequestPrice)
	require.Equal(t, price, CalculateDeepSeekToolCost(context.Background(), resolver, nil, model.Name, 1, 1).ActualCost)
	key.User.DefaultModelPricing = false
	group.SearchPricePer1k = f64p(0)
	estimate, priced = d.estimate(context.Background(), key, InflightEstimateRequest{Model: model.Name, Kind: InflightEstimatePerRequest, Units: 1})
	require.True(t, priced)
	require.Zero(t, estimate)
}
