package routes

import (
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/handler/admin"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestCouponRoutesRequireAuthentication(t *testing.T) {
	router := gin.New()
	deny := func(c *gin.Context) { c.AbortWithStatus(401) }
	noop := func(c *gin.Context) { c.Next() }
	RegisterPaymentRoutes(router.Group("/api/v1"), &handler.PaymentHandler{}, &handler.PaymentWebhookHandler{}, &admin.PaymentHandler{}, middleware.JWTAuthMiddleware(deny), middleware.AdminAuthMiddleware(deny), middleware.AuditLogMiddleware(noop), nil, nil, nil, nil, nil)
	for _, test := range []struct {
		method string
		path   string
	}{
		{method: "GET", path: "/payment/coupons"},
		{method: "POST", path: "/payment/coupons/quote"},
		{method: "GET", path: "/admin/payment/coupons/templates"},
		{method: "POST", path: "/admin/payment/coupons/issue"},
	} {
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest(test.method, "/api/v1"+test.path, nil))
		require.Equal(t, 401, response.Code, test.path)
	}
}
