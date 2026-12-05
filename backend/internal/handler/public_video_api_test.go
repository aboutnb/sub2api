//go:build unit

package handler_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/server/routes"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

type videoAPIKeys struct {
	service.APIKeyRepository
	group *service.Group
}

func (r videoAPIKeys) GetByKeyForAuth(_ context.Context, key string) (*service.APIKey, error) {
	id, ok := map[string]int64{"site-owner-key": 20, "site-other-key": 21}[key]
	if !ok {
		return nil, service.ErrAPIKeyNotFound
	}
	user := &service.User{ID: 10, Role: service.RoleUser, Status: service.StatusActive, Balance: 100, Concurrency: 5}
	return &service.APIKey{ID: id, Key: key, Status: service.StatusActive, Group: r.group, GroupID: &r.group.ID, UserID: user.ID, User: user}, nil
}

func (videoAPIKeys) UpdateLastUsed(context.Context, int64, time.Time) error { return nil }

func TestPublicVideoAPI(t *testing.T) {
	const link = "https://cdn.example/video.mp4"
	for _, tc := range []struct {
		name, platform, path, body, createPath, statusPath, created, pending, completed, initialState, finalState, linkField string
	}{
		{"Seedance", service.PlatformOpenAI, "/api/v3/contents/generations/tasks", `{"model":"doubao-seedance","content":[{"type":"text","text":"waves"}]}`,
			"/api/v3/contents/generations/tasks", "/api/v3/contents/generations/tasks/job-123", `{"id":"job-123"}`, `{"id":"job-123","status":"running"}`,
			`{"id":"job-123","status":"succeeded","content":{"video_url":"` + link + `"},"usage":{"completion_tokens":123}}`, "running", "succeeded", "content.video_url"},
		{"H3", service.PlatformMiniMax, "/v1/videos", `{"model":"MiniMax-H3","prompt":"waves","seconds":"6"}`,
			"/v2/video_generation", "/v2/query/video_generation/job-123", `{"task_id":"job-123"}`, `{"task":{"id":"job-123","status":"running"}}`,
			`{"task":{"id":"job-123","status":"succeeded","content":{"url":"` + link + `"}}}`, "in_progress", "completed", "metadata.url"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var polls, calls atomic.Int32
			video := handler.NewPublicVideoHandlerForTest(t, tc.platform, func(req *http.Request, _ int64) (*http.Response, error) {
				calls.Add(1)
				if req.Header.Get("Authorization") != "Bearer test-key" {
					return nil, fmt.Errorf("upstream did not receive its account credential")
				}
				var body string
				code := http.StatusOK
				switch {
				case req.Method == http.MethodPost && req.URL.Path == tc.createPath:
					body = tc.created
				case req.Method == http.MethodGet && req.URL.Path == tc.statusPath:
					body = tc.completed
					if polls.Add(1) == 1 {
						body = tc.pending
					}
				case req.Method == http.MethodDelete && req.URL.Path == tc.statusPath:
					code = http.StatusNoContent
				default:
					return nil, fmt.Errorf("unexpected upstream route %s %s", req.Method, req.URL.Path)
				}
				return &http.Response{StatusCode: code, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body))}, nil
			})
			cfg := &config.Config{RunMode: config.RunModeStandard}
			cfg.Gateway.MaxBodySize = 1 << 20
			model := gjson.Get(tc.body, "model").String()
			group := &service.Group{ID: 24, Platform: tc.platform, Status: service.StatusActive, Hydrated: true, SubscriptionType: service.SubscriptionTypeStandard,
				ModelAllowlist:       service.GroupModelAllowlist{Enabled: true, Models: []string{model}},
				AllowImageGeneration: tc.platform == service.PlatformOpenAI, VideoModelPrices: map[string]map[string]float64{service.MiniMaxH3PriceFamily: {service.MiniMaxH3PerSecond: 0.1}}}
			keys := service.NewAPIKeyService(videoAPIKeys{group: group}, nil, nil, nil, nil, nil, cfg)
			router := gin.New()
			routes.RegisterGatewayRoutes(router, &handler.Handlers{OpenAIGateway: video}, middleware.NewAPIKeyAuthMiddleware(keys, nil, cfg), nil, keys, nil, nil, nil, nil, cfg)
			server := httptest.NewServer(router)
			t.Cleanup(server.Close)
			client := server.Client()
			client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
			request := func(method, path, key, body string, want int) (string, http.Header) {
				t.Helper()
				req, err := http.NewRequest(method, server.URL+path, strings.NewReader(body))
				require.NoError(t, err)
				req.Header.Set("Content-Type", "application/json")
				if key != "" {
					req.Header.Set("Authorization", "Bearer "+key)
				}
				resp, err := client.Do(req)
				require.NoError(t, err)
				defer resp.Body.Close()
				data, err := io.ReadAll(resp.Body)
				require.NoError(t, err)
				require.Equal(t, want, resp.StatusCode, "%s %s: %s", method, path, data)
				return string(data), resp.Header
			}
			request(http.MethodPost, tc.path, "", tc.body, http.StatusUnauthorized)
			request(http.MethodPost, tc.path, "site-owner-key", strings.Replace(tc.body, model, "unlisted-video", 1), http.StatusNotFound)
			require.Zero(t, calls.Load())
			created, _ := request(http.MethodPost, tc.path, "site-owner-key", tc.body, http.StatusOK)
			id := gjson.Get(created, "id").String()
			require.Equal(t, "job-123", id)
			path := tc.path + "/" + id
			request(http.MethodGet, path, "site-other-key", "", http.StatusNotFound)
			if tc.platform == service.PlatformMiniMax {
				request(http.MethodGet, path+"/content", "site-other-key", "", http.StatusNotFound)
			} else {
				request(http.MethodDelete, path, "site-other-key", "", http.StatusNotFound)
			}
			require.EqualValues(t, 1, calls.Load())
			pending, _ := request(http.MethodGet, path, "site-owner-key", "", http.StatusOK)
			require.Equal(t, tc.initialState, gjson.Get(pending, "status").String())
			completed, _ := request(http.MethodGet, path, "site-owner-key", "", http.StatusOK)
			require.Equal(t, tc.finalState, gjson.Get(completed, "status").String())
			require.Equal(t, link, gjson.Get(completed, tc.linkField).String())
			if tc.platform == service.PlatformMiniMax {
				_, header := request(http.MethodGet, path+"/content", "site-owner-key", "", http.StatusFound)
				require.Equal(t, link, header.Get("Location"))
			} else {
				request(http.MethodDelete, path, "site-owner-key", "", http.StatusNoContent)
			}
		})
	}
}
