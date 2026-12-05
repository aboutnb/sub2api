package routes

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/handler"
	adminhandler "github.com/Wei-Shaw/sub2api/internal/handler/admin"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type safetyRouteSettings struct {
	service.SettingRepository
	values map[string]string
}

func (s *safetyRouteSettings) GetMultiple(context.Context, []string) (map[string]string, error) {
	return s.values, nil
}
func (s *safetyRouteSettings) SetMultiple(_ context.Context, v map[string]string) error {
	s.values = v
	return nil
}

func TestSafetyPromptAdminRoutesRoundTrip(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv("DATA_DIR", t.TempDir())
	settings := service.NewSettingService(&safetyRouteSettings{}, &config.Config{})
	store := service.NewSafetyPromptStore()
	h := &handler.Handlers{Admin: &handler.AdminHandlers{ContentModeration: adminhandler.NewContentModerationHandler(nil, settings, store)}}
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 1})
		c.Set(string(middleware.ContextKeyUserRole), c.GetHeader("X-Test-Role"))
		c.Next()
	})
	registerContentModerationRoutes(router.Group("/admin"), h)
	call := func(method, path, body, role string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, "/admin/risk-control/safety-prompt"+path, strings.NewReader(body))
		req.Header.Set("X-Test-Role", role)
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w
	}
	require.Equal(t, 403, call("GET", "/config", "", service.RoleUser).Code)
	require.Equal(t, 403, call("PUT", "/config", `{"enabled":true,"retention_days":30}`, service.RoleUser).Code)
	require.Equal(t, 400, call("PUT", "/config", `{"enabled":true,"retention_days":0}`, service.RoleAdmin).Code)
	require.Equal(t, 200, call("PUT", "/config", `{"enabled":true,"signal_enabled":true,"retention_days":30}`, service.RoleAdmin).Code)
	result := call("GET", "/config", "", service.RoleAdmin)
	require.Equal(t, 200, result.Code)
	require.Contains(t, result.Body.String(), `"enabled":true`)
	store.Record(service.SafetyPromptEvent{ID: "test-event", Time: time.Now(), Model: "test"}, 30)
	result = call("GET", "/events", "", service.RoleAdmin)
	require.Equal(t, 200, result.Code)
	require.Contains(t, result.Body.String(), "test-event")
	require.Equal(t, 403, call("GET", "/events", "", service.RoleUser).Code)
}
