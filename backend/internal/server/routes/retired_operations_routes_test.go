package routes

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestRetiredOperationsRoutesAreUnavailable(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	auth := middleware.AdminAuthMiddleware(func(c *gin.Context) { c.AbortWithStatus(http.StatusUnauthorized) })
	audit := middleware.AuditLogMiddleware(func(c *gin.Context) { c.Next() })
	stepUp := middleware.StepUpAuthMiddleware(func(c *gin.Context) { c.Next() })
	RegisterAdminRoutes(router.Group("/api/v1"), &handler.Handlers{Admin: &handler.AdminHandlers{}}, auth, audit, stepUp, nil, nil)

	for _, path := range []string{
		"/priority-scheduling/snapshot", "/priority-scheduling/analysis",
		"/priority-scheduling/models", "/priority-scheduling/latency",
		"/priority-scheduling/recompute", "/priority-scheduling/sticky-bindings",
		"/priority-scheduling/sticky-bindings/clear", "/settings/priority-scheduling/config",
		"/profit-operations/snapshot", "/profit-operations/providers",
		"/providers/1/profit-channel", "/providers/1/profit-charges/sync", "/providers/1/profit-charges/sync/job",
		"/channels/1/operations", "/channels/1/supplier-costs",
	} {
		for _, method := range []string{http.MethodGet, http.MethodPost, http.MethodPut} {
			t.Run(method+path, func(t *testing.T) {
				w := httptest.NewRecorder()
				router.ServeHTTP(w, httptest.NewRequest(method, "/api/v1/admin"+path, nil))
				require.Equal(t, http.StatusNotFound, w.Code)
			})
		}
	}
	for _, path := range []string{"/channels", "/channels/model-pricing", "/channels/global-pricing", "/accounts", "/providers", "/upstream-channels"} {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/admin"+path, nil))
		require.Equal(t, http.StatusUnauthorized, w.Code, "shared route must remain registered: %s", path)
	}
}
