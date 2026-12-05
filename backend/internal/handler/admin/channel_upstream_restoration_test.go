//go:build unit

package admin

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestChannelDefaultPricingIsUnmultipliedAndHasNoTimeTemplate(t *testing.T) {
	router := setupModelDefaultPricingRouter()
	for _, query := range []string{"", "&group_id=10&rate_multiplier=0.3"} {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/channels/model-pricing?model=gpt-6-astra"+query, nil))
		require.Equal(t, http.StatusOK, w.Code)
		var body struct {
			Data map[string]any `json:"data"`
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
		require.Equal(t, true, body.Data["found"])
		require.InDelta(t, 10e-6, body.Data["input_price"], 1e-15)
		require.NotContains(t, body.Data, "time_pricing")
	}
}

func TestChannelAdminResponseRetainsRawPriceAndSeparateTiers(t *testing.T) {
	channel := &service.Channel{ID: 10, GroupIDs: []int64{1},
		ModelPricing: []service.ChannelModelPricing{{
			Models: []string{"example"}, BillingMode: service.BillingModeToken, InputPrice: float64Ptr(.6e-6),
			Intervals: []service.PricingInterval{{MinTokens: 272000, InputPrice: float64Ptr(1.2e-6)}},
			TimePricing: &service.ChannelTimePricing{Timezone: "UTC", Periods: []service.ChannelTimePricingPeriod{
				{StartTime: "01:00", EndTime: "02:00", Multiplier: 2},
				{StartTime: "03:00", EndTime: "04:00", Multiplier: 3},
				{StartTime: "05:00", EndTime: "06:00", Multiplier: .5},
			}},
		}},
	}
	response := channelToResponse(channel)
	require.Equal(t, .6e-6, *response.ModelPricing[0].InputPrice)
	require.Len(t, response.ModelPricing[0].Intervals, 1)
	require.Len(t, response.ModelPricing[0].TimePricing.Periods, 3)
}

func TestChannelDefaultDeepSeekPlatformBalanceRates(t *testing.T) {
	router := setupModelDefaultPricingRouter()
	for _, model := range []string{"deepseek-flash", "deepseek-v4.1-flash", "deepseek-v4-flash"} {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/channels/model-pricing?model="+model+"&rate_multiplier=0.3", nil))
		require.Equal(t, http.StatusOK, w.Code)
		var body struct {
			Data map[string]any `json:"data"`
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
		require.Equal(t, true, body.Data["found"])
		require.InDelta(t, 1e-6, body.Data["input_price"], 1e-15)
		require.InDelta(t, 4e-6, body.Data["output_price"], 1e-15)
		require.InDelta(t, 2e-8, body.Data["cache_read_price"], 1e-15)
		require.NotContains(t, body.Data, "time_pricing")
	}
}
