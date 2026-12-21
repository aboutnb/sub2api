package routes

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestRegionalHealthReflectsFundsReadiness(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ready := false
	r := gin.New()
	RegisterCommonRoutes(r, func(ctx context.Context) error {
		_, hasDeadline := ctx.Deadline()
		require.True(t, hasDeadline)
		if !ready {
			return errors.New("private database diagnostic")
		}
		return nil
	})
	for _, status := range []int{http.StatusServiceUnavailable, http.StatusOK} {
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(method, "/health", nil))
			require.Equal(t, status, w.Code)
			require.NotContains(t, w.Body.String(), "private database diagnostic")
			if !ready {
				require.JSONEq(t, `{"status":"not_ready"}`, w.Body.String())
			}
		}
		ready = true
	}
}

func TestRegionalMeteredRoutesRejectUnboundedEndpoints(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		cfg := &config.Config{}
		if enabled {
			cfg.Runtime.RegionalFundsFile = "configured"
		}
		r := gin.New()
		r.Use(regionalMeteredRouteGuard(cfg, func(c *gin.Context) { c.Next() }))
		for _, path := range []string{"/v1/responses", "/v1/messages", "/v1/images/generations", "/v1/responses/compact"} {
			r.POST(path, func(c *gin.Context) { c.Status(http.StatusNoContent) })
		}
		for _, path := range []string{"/v1/responses", "/v1/messages", "/v1/images/generations", "/v1/responses/compact"} {
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, path, nil))
			expected := http.StatusNoContent
			if enabled && path != "/v1/responses" {
				expected = http.StatusBadRequest
			}
			require.Equal(t, expected, w.Code, path)
		}
	}
}

func TestBPSImageRoutesDoNotRequireCallerAPIKey(t *testing.T) {
	r := newGatewayRoutesTestRouter()
	for _, method := range []string{http.MethodGet, http.MethodHead} {
		found := false
		for _, route := range r.Routes() {
			if route.Method == method && route.Path == "/api/bps-images/:token" {
				found = true
			}
		}
		require.True(t, found)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(method, "/api/bps-images/invalid-token", nil))
		require.Equal(t, http.StatusNotFound, w.Code)
	}
}
