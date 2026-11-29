package routes

import (
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/handler/admin"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestGroupAntiDistillationAdminRoutesRegistered(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	registerGroupRoutes(router.Group("/admin"), &handler.Handlers{
		Admin: &handler.AdminHandlers{Group: &admin.GroupHandler{}},
	})

	paths := make(map[string]bool)
	for _, route := range router.Routes() {
		paths[route.Method+" "+route.Path] = true
	}
	require.True(t, paths["GET /admin/groups/:id/anti-distillation"])
	require.True(t, paths["PUT /admin/groups/:id/anti-distillation"])
}
