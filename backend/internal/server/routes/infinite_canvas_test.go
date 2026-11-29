package routes

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type canvasKeysStub struct {
	users   []int64
	created int
}

func (s *canvasKeysStub) GetAvailableGroups(_ context.Context, user int64) ([]service.Group, error) {
	s.users = append(s.users, user)
	return []service.Group{{ID: 7, Name: "Allowed"}}, nil
}

func (s *canvasKeysStub) ImageStudioKey(_ context.Context, user, group int64, create bool) (*service.APIKey, error) {
	s.created++
	return &service.APIKey{Key: "studio-internal-test", UserID: user, GroupID: &group}, nil
}

func TestCanvasBridgeAuthorizationAndForwarding(t *testing.T) {
	for _, tc := range []struct {
		name, method, path string
		authenticated      bool
		status             int
	}{
		{"bootstrap", "GET", "/bootstrap", true, 200},
		{"missing session", "POST", "/groups/7/v1/images/generations", false, 401},
		{"other group", "POST", "/groups/8/v1/images/generations", true, 403},
		{"admin path", "GET", "/groups/7/api/v1/admin/users", true, 404},
		{"stream", "POST", "/groups/7/v1/chat/completions", true, 200},
		{"image", "POST", "/groups/7/v1/images/generations", true, 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			keys := &canvasKeysStub{}
			forwarded := false
			gateway := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				forwarded = true
				require.Equal(t, strings.TrimPrefix(tc.path, "/groups/7"), r.URL.Path)
				require.Equal(t, "Bearer studio-internal-test", r.Header.Get("Authorization"))
				require.Empty(t, r.Header.Get("X-API-Key"))
				require.Empty(t, r.Header.Get("X-Goog-API-Key"))
				body, err := io.ReadAll(r.Body)
				require.NoError(t, err)
				require.Equal(t, `{"model":"test"}`, string(body))
				w.Header().Set("Content-Type", "text/event-stream")
				_, _ = io.WriteString(w, "data: test\n\n")
			})
			router := gin.New()
			jwt := middleware.JWTAuthMiddleware(func(c *gin.Context) {
				if tc.authenticated {
					c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 42})
				}
				c.Next()
			})
			cfg := &config.Config{}
			cfg.Gateway.MaxBodySize = 1 << 20
			registerInfiniteCanvasRoutes(router.Group("/api/v1"), jwt, nil, keys, nil, gateway, cfg)
			request := httptest.NewRequest(tc.method, "/api/v1/infinite-canvas"+tc.path, strings.NewReader(`{"model":"test"}`))
			request.Header.Set("Authorization", "Bearer session")
			request.Header.Set("X-API-Key", "untrusted")
			request.Header.Set("X-Goog-API-Key", "untrusted")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, request)
			require.Equal(t, tc.status, w.Code)
			require.NotContains(t, w.Body.String(), "studio-internal-test")
			if tc.status == 200 && tc.name != "bootstrap" {
				require.True(t, forwarded)
				require.Equal(t, "data: test\n\n", w.Body.String())
				require.Equal(t, 1, keys.created)
			} else {
				require.False(t, forwarded)
				require.Zero(t, keys.created)
			}
			for _, user := range keys.users {
				require.EqualValues(t, 42, user)
			}
		})
	}
}

func TestCanvasGatewayPathAllowlist(t *testing.T) {
	for _, tc := range []struct {
		method, path string
		allowed      bool
	}{
		{"GET", "/v1/models", true},
		{"POST", "/v1/chat/completions", true},
		{"POST", "/v1/images/generations", true},
		{"GET", "/v1/videos/task_123", true},
		{"DELETE", "/v1/videos/task_123", false},
		{"GET", "/v1/videos/../models", false},
		{"POST", "/api/v1/admin/users", false},
		{"GET", "/v1/videos/task/content", true},
		{"POST", "/v1/videos/generations", true},
		{"POST", "/v1beta/models/gemini-3:generateContent", true},
		{"POST", "/v1beta/models/:generateContent", false},
		{"DELETE", "/v1beta/models/gemini-3:generateContent", false},
	} {
		if got := canvasGatewayPathAllowed(tc.method, tc.path); got != tc.allowed {
			t.Errorf("%s %s: got %v", tc.method, tc.path, got)
		}
	}
}
