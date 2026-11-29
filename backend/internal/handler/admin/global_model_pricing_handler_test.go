//go:build unit

package admin

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type globalPricingSettingRepo struct {
	service.SettingRepository
	value string
}

func (r *globalPricingSettingRepo) GetValue(context.Context, string) (string, error) {
	return r.value, nil
}
func (r *globalPricingSettingRepo) Set(_ context.Context, _, value string) error {
	r.value = value
	return nil
}

func TestGlobalModelPricingAdminAPI(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &globalPricingSettingRepo{}
	bs, err := service.ProvideBillingService(&config.Config{}, nil, repo)
	require.NoError(t, err)
	h := NewChannelHandler(nil, bs, nil)
	router := gin.New()
	router.GET("/global", h.GetGlobalModelPricing)
	router.PUT("/global", h.SaveGlobalModelPricing)
	request := func(method, body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(method, "/global", strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, r)
		return w
	}
	valid := `{"pricing":[{"models":["private-model"],"billing_mode":"token","input_price":0.000002,"output_price":0.000008,"cache_read_price":0}]}`
	require.Equal(t, http.StatusOK, request("PUT", valid).Code)
	require.Contains(t, request("GET", "").Body.String(), "private-model")
	stored := repo.value
	for _, body := range []string{`{}`, `{"pricing":null}`, `{"pricing":[{"models":["private-model"],"input_price":-1,"output_price":2}]}`, `{"pricing":[{"models":["private-model"],"input_price":1}]}`} {
		require.Equal(t, http.StatusBadRequest, request("PUT", body).Code)
		require.Equal(t, stored, repo.value, "invalid requests must not replace existing prices")
	}
	require.Equal(t, http.StatusOK, request("PUT", `{"pricing":[]}`).Code)
	require.Contains(t, request("GET", "").Body.String(), `"pricing":[]`)
}
