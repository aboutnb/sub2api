package routes

import (
	"bytes"
	"context"
	"io"
	"mime/multipart"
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

func TestCanvasBridgePreservesMultipartAndGatewayErrors(t *testing.T) {
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	require.NoError(t, form.WriteField("model", "gpt-image-1"))
	file, err := form.CreateFormFile("image", "reference.png")
	require.NoError(t, err)
	_, err = file.Write([]byte{0x89, 'P', 'N', 'G', 0, 0xff})
	require.NoError(t, err)
	require.NoError(t, form.Close())
	keys := &canvasKeysStub{}
	gateway := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/v1/images/edits", r.URL.Path)
		require.NoError(t, r.ParseMultipartForm(1<<20))
		defer func() { _ = r.MultipartForm.RemoveAll() }()
		require.Equal(t, "gpt-image-1", r.FormValue("model"))
		image, header, err := r.FormFile("image")
		require.NoError(t, err)
		defer func() { _ = image.Close() }()
		require.Equal(t, "reference.png", header.Filename)
		data, err := io.ReadAll(image)
		require.NoError(t, err)
		require.Equal(t, []byte{0x89, 'P', 'N', 'G', 0, 0xff}, data)
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Retry-After", "5")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = io.WriteString(w, `{"error":{"message":"Concurrency limit reached"}}`)
	})
	router := gin.New()
	jwt := middleware.JWTAuthMiddleware(func(c *gin.Context) {
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 42})
		c.Next()
	})
	cfg := &config.Config{}
	cfg.Gateway.MaxBodySize = 1 << 20
	registerInfiniteCanvasRoutes(router.Group("/api/v1"), jwt, nil, keys, nil, gateway, cfg)
	request := httptest.NewRequest("POST", "/api/v1/infinite-canvas/groups/7/v1/images/edits", &body)
	request.Header.Set("Content-Type", form.FormDataContentType())
	w := httptest.NewRecorder()
	router.ServeHTTP(w, request)
	require.Equal(t, http.StatusTooManyRequests, w.Code)
	require.Equal(t, "5", w.Header().Get("Retry-After"))
	require.JSONEq(t, `{"error":{"message":"Concurrency limit reached"}}`, w.Body.String())
	require.Equal(t, 1, keys.created)
}

type canvasKeysStub struct {
	users     []int64
	created   int
	groups    []service.Group
	issued    []int64
	refreshes int
}

func (s *canvasKeysStub) RefreshCreativeSession(ctx context.Context, user int64) (*service.APIKey, []service.Group, error) {
	s.refreshes++
	groups, err := s.GetAvailableGroups(ctx, user)
	return &service.APIKey{ID: 10, UserID: user, Key: "studio-internal-refreshed"}, groups, err
}

func (s *canvasKeysStub) GetUserGroupRates(context.Context, int64) (map[int64]float64, error) {
	return map[int64]float64{7: 2.5}, nil
}

func (s *canvasKeysStub) GetAvailableGroups(_ context.Context, user int64) ([]service.Group, error) {
	s.users = append(s.users, user)
	if s.groups != nil {
		return s.groups, nil
	}
	return []service.Group{{ID: 7, Name: "Allowed"}}, nil
}

func (s *canvasKeysStub) ImageStudioKey(_ context.Context, user, group int64, create bool) (*service.APIKey, error) {
	s.created++
	s.issued = append(s.issued, group)
	return &service.APIKey{Key: "studio-internal-test", UserID: user, GroupID: &group}, nil
}

func TestCanvasBridgeRechecksSelectedGroupAfterBootstrap(t *testing.T) {
	keys := &canvasKeysStub{groups: []service.Group{{ID: 7}, {ID: 8}}}
	router := gin.New()
	jwt := middleware.JWTAuthMiddleware(func(c *gin.Context) {
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 42})
		c.Next()
	})
	forwarded := 0
	gateway := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		forwarded++
		w.WriteHeader(http.StatusOK)
	})
	cfg := &config.Config{}
	cfg.Gateway.MaxBodySize = 1 << 20
	registerInfiniteCanvasRoutes(router.Group("/api/v1"), jwt, nil, keys, nil, gateway, cfg)
	call := func(method, path string) int {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(method, "/api/v1/infinite-canvas"+path, nil))
		return w.Code
	}
	require.Equal(t, http.StatusOK, call("GET", "/bootstrap"))
	require.Empty(t, keys.issued)
	require.Equal(t, http.StatusOK, call("POST", "/groups/8/v1/images/generations"))
	keys.groups = keys.groups[:1]
	require.Equal(t, http.StatusOK, call("GET", "/bootstrap"))
	require.Equal(t, 2, keys.refreshes)
	require.Equal(t, http.StatusForbidden, call("POST", "/groups/8/v1/images/generations"))
	require.Equal(t, http.StatusOK, call("POST", "/groups/7/v1/images/generations"))
	require.Equal(t, []int64{8, 7}, keys.issued)
	require.Equal(t, 2, forwarded)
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
		{"Ark create", "POST", "/groups/7/api/v3/contents/generations/tasks", true, 200},
		{"Ark poll", "GET", "/groups/7/api/v3/contents/generations/tasks/cgt-1", true, 200},
		{"Ark cancel", "DELETE", "/groups/7/api/v3/contents/generations/tasks/cgt-1", true, 200},
		{"Ark other group", "GET", "/groups/8/api/v3/contents/generations/tasks/cgt-1", true, 403},
		{"Ark list", "GET", "/groups/7/api/v3/contents/generations/tasks", true, 404},
		{"H3 create", "POST", "/groups/7/v1/videos", true, 200},
		{"image", "POST", "/groups/7/v1/images/generations", true, 200},
		{"gemini stream", "POST", "/groups/7/v1beta/models/gemini-3:streamGenerateContent", true, 200},
		{"invalid group", "POST", "/groups/0/v1/images/generations", true, 400},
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
				require.Empty(t, r.URL.Query().Get("key"))
				require.Empty(t, r.URL.Query().Get("api_key"))
				require.Equal(t, "sse", r.URL.Query().Get("alt"))
				body, err := io.ReadAll(r.Body)
				require.NoError(t, err)
				require.Equal(t, `{"model":"test"}`, string(body))
				w.Header().Set("Content-Type", "text/event-stream")
				_, _ = io.WriteString(w, "data: test\n\n")
				if flusher, ok := w.(http.Flusher); ok {
					flusher.Flush()
				}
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
			request := httptest.NewRequest(tc.method, "/api/v1/infinite-canvas"+tc.path+"?key=untrusted&api_key=untrusted&alt=sse", strings.NewReader(`{"model":"test"}`))
			request.Header.Set("Authorization", "Bearer session")
			request.Header.Set("X-API-Key", "untrusted")
			request.Header.Set("X-Goog-API-Key", "untrusted")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, request)
			require.Equal(t, tc.status, w.Code)
			require.NotContains(t, w.Body.String(), "studio-internal-test")
			require.NotContains(t, w.Body.String(), "studio-internal-refreshed")
			if tc.name == "bootstrap" {
				require.Contains(t, w.Body.String(), `"rate_multiplier":2.5`)
			}
			if tc.status == 200 && tc.name != "bootstrap" {
				require.True(t, forwarded)
				require.Equal(t, "data: test\n\n", w.Body.String())
				require.True(t, w.Flushed)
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
		{"GET", canvasArkTasks + "/", false},
		{"POST", canvasArkTasks + "/task_123", false},
		{"GET", canvasArkTasks + "/nested/task", false},
		{"DELETE", canvasArkTasks + "/..", false},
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
