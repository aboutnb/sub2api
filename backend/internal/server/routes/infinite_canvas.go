package routes

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type canvasKeys interface {
	GetUserGroupRates(context.Context, int64) (map[int64]float64, error)
	GetAvailableGroups(context.Context, int64) ([]service.Group, error)
	ImageStudioKey(context.Context, int64, int64, bool) (*service.APIKey, error)
	RefreshCreativeSession(context.Context, int64) (*service.APIKey, []service.Group, error)
}

type canvasBridgeOptions struct {
	routes   imageStudioPromptRouter
	videoKey func(context.Context, *service.APIKey, string) (*service.APIKey, error)
}

func registerInfiniteCanvasRoutes(v1 *gin.RouterGroup, jwt middleware.JWTAuthMiddleware, limiter *middleware.PanelRateLimiter, keys canvasKeys, settings *service.SettingService, gateway http.Handler, cfg *config.Config, options ...canvasBridgeOptions) {
	routes := v1.Group("/infinite-canvas", gin.HandlerFunc(jwt), middleware.BackendModeUserGuard(settings), limiter.Global())
	routes.GET("/bootstrap", func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		subject, ok := middleware.GetAuthSubjectFromContext(c)
		if !ok {
			response.Unauthorized(c, "User not authenticated")
			return
		}
		key, groups, err := keys.RefreshCreativeSession(c.Request.Context(), subject.UserID)
		if err != nil {
			response.ErrorFrom(c, err)
			return
		}
		for _, option := range options {
			invalidateCreativeSession(c.Request.Context(), option.routes, key.ID)
		}
		rates, err := keys.GetUserGroupRates(c.Request.Context(), subject.UserID)
		if err != nil {
			response.ErrorFrom(c, err)
			return
		}
		result := []gin.H{}
		for _, group := range groups {
			rate, ok := rates[group.ID]
			if !ok {
				rate = group.RateMultiplier
			}
			result = append(result, gin.H{"id": group.ID, "name": group.Name, "platform": group.Platform, "rate_multiplier": rate})
		}
		response.Success(c, gin.H{"user_id": subject.UserID, "groups": result})
	})
	routes.Any("/groups/:group_id/*path", middleware.RequestBodyLimit(cfg.Gateway.MaxBodySize), func(c *gin.Context) {
		subject, ok := middleware.GetAuthSubjectFromContext(c)
		if !ok {
			response.Unauthorized(c, "User not authenticated")
			return
		}
		path := c.Param("path")
		if !canvasGatewayPathAllowed(c.Request.Method, path) {
			response.NotFound(c, "Unknown canvas endpoint")
			return
		}
		groupID, err := strconv.ParseInt(c.Param("group_id"), 10, 64)
		if err != nil || groupID <= 0 {
			response.BadRequest(c, "Invalid group")
			return
		}
		groups, err := keys.GetAvailableGroups(c.Request.Context(), subject.UserID)
		if err != nil {
			response.ErrorFrom(c, err)
			return
		}
		allowed := false
		for _, group := range groups {
			if group.ID == groupID {
				allowed = true
				break
			}
		}
		if !allowed {
			response.Forbidden(c, "Group is not available")
			return
		}
		// Credentials remain server-side; the normal gateway enforces user/group billing and limits.
		key, err := keys.ImageStudioKey(c.Request.Context(), subject.UserID, groupID, true)
		if err == nil && c.Request.Method != http.MethodPost {
			for _, option := range options {
				if option.videoKey != nil {
					key, err = option.videoKey(c.Request.Context(), key, path)
					if err != nil {
						break
					}
				}
			}
		}
		if err != nil {
			response.ErrorFrom(c, err)
			return
		}
		req := c.Request.Clone(service.WithCreativeRequest(c.Request.Context(), key))
		req.URL.Path, req.URL.RawPath = path, ""
		query := req.URL.Query()
		query.Del("key")
		query.Del("api_key")
		req.URL.RawQuery = query.Encode()
		req.Header.Del("X-API-Key")
		req.Header.Del("X-Goog-API-Key")
		req.Header.Set("Authorization", "Bearer "+key.Key)
		serveCreativeGateway(gateway, c.Writer, req)
	})
}

const canvasArkTasks = "/api/v3/contents/generations/tasks"

func canvasGatewayPathAllowed(method, path string) bool {
	if path == canvasArkTasks {
		return method == http.MethodPost
	}
	if id, ok := strings.CutPrefix(path, canvasArkTasks+"/"); ok {
		return (method == http.MethodGet || method == http.MethodDelete) && service.ValidSeedanceTaskID(id)
	}
	if method == http.MethodPost {
		switch path {
		case "/v1/chat/completions", "/v1/responses", "/v1/messages", "/v1/images/generations", "/v1/images/edits", "/v1/audio/speech", "/v1/videos", "/v1/videos/generations":
			return true
		}
		if strings.HasPrefix(path, "/v1beta/models/") {
			model := strings.TrimPrefix(path, "/v1beta/models/")
			return (strings.HasSuffix(model, ":generateContent") || strings.HasSuffix(model, ":streamGenerateContent")) && !strings.ContainsAny(model, "/\\") && !strings.Contains(model, "..") && !strings.HasPrefix(model, ":")
		}
	}
	if method == http.MethodGet {
		if path == "/v1/models" {
			return true
		}
		if strings.HasPrefix(path, "/v1/videos/") {
			id := strings.TrimSuffix(strings.TrimPrefix(path, "/v1/videos/"), "/content")
			return id != "" && !strings.ContainsAny(id, "/.\\")
		}
	}
	return false
}
