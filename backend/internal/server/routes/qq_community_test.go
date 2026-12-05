package routes

import (
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func TestQQCommunityRoutesRegisteredBehindAdminAuth(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	rdb := redis.NewClient(&redis.Options{Addr: "127.0.0.1:1"})
	defer func() { _ = rdb.Close() }()
	panelLimiter := middleware.NewPanelRateLimiter(rdb, nil)
	admin := middleware.AdminAuthMiddleware(func(c *gin.Context) { c.Next() })
	audit := middleware.AuditLogMiddleware(func(c *gin.Context) { c.Next() })
	h := &handler.Handlers{QQCommunity: handler.NewQQCommunityHandler(nil)}
	RegisterQQCommunityRoutes(r.Group("/api/v1"), h)
	registerQQCommunityAdminRoutes(r.Group("/api/v1/admin", gin.HandlerFunc(admin), panelLimiter.Global(), gin.HandlerFunc(audit)), h)
	paths := make(map[string]string)
	for _, route := range r.Routes() {
		paths[route.Method+" "+route.Path] = route.Handler
	}
	require.Contains(t, paths, "POST /api/v1/qqbot/webhook")
	require.Contains(t, paths, "GET /api/v1/admin/qq-community/app")
	require.Contains(t, paths, "PUT /api/v1/admin/qq-community/app")
	require.Contains(t, paths, "GET /api/v1/admin/qq-community/groups/settings")
	require.Contains(t, paths, "PUT /api/v1/admin/qq-community/groups/settings")
	_ = r
}
