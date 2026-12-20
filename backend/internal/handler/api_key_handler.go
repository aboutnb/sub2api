// Package handler provides HTTP request handlers for the application.
package handler

import (
	"context"
	"errors"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
)

// APIKeyHandler handles API key-related requests
type APIKeyHandler struct {
	apiKeyService     *service.APIKeyService
	smartRouteService *service.SmartRouteService
}

// SetSmartRouteService attaches the optional routing facade while preserving the
// legacy constructor used by focused handler tests.
func (h *APIKeyHandler) SetSmartRouteService(svc *service.SmartRouteService) {
	h.smartRouteService = svc
}

// NewAPIKeyHandler creates a new APIKeyHandler
func NewAPIKeyHandler(apiKeyService *service.APIKeyService) *APIKeyHandler {
	return &APIKeyHandler{
		apiKeyService: apiKeyService,
	}
}

// CreateAPIKeyRequest represents the create API key request payload
type CreateAPIKeyRequest struct {
	Name          string   `json:"name" binding:"required"`
	GroupIDs      []int64  `json:"group_ids"`
	GroupID       *int64   `json:"group_id"`        // nullable
	CustomKey     *string  `json:"custom_key"`      // 可选的自定义key
	IPWhitelist   []string `json:"ip_whitelist"`    // IP 白名单
	IPBlacklist   []string `json:"ip_blacklist"`    // IP 黑名单
	Quota         *float64 `json:"quota"`           // 配额限制 (USD)
	ExpiresInDays *int     `json:"expires_in_days"` // 过期天数

	// Rate limit fields (0 = unlimited)
	RateLimit5h *float64                 `json:"rate_limit_5h"`
	RateLimit1d *float64                 `json:"rate_limit_1d"`
	RateLimit7d *float64                 `json:"rate_limit_7d"`
	Routing     *service.SmartRouteInput `json:"routing"`
}

// UpdateAPIKeyRequest represents the update API key request payload
type UpdateAPIKeyRequest struct {
	Name        string    `json:"name"`
	GroupIDs    []int64   `json:"group_ids"`
	GroupID     *int64    `json:"group_id"`
	Status      string    `json:"status" binding:"omitempty,oneof=active inactive"`
	IPWhitelist *[]string `json:"ip_whitelist"` // IP 白名单（nil 不修改，空数组清空）
	IPBlacklist *[]string `json:"ip_blacklist"` // IP 黑名单（nil 不修改，空数组清空）
	Quota       *float64  `json:"quota"`        // 配额限制 (USD), 0=无限制
	ExpiresAt   *string   `json:"expires_at"`   // 过期时间 (ISO 8601)
	ResetQuota  *bool     `json:"reset_quota"`  // 重置已用配额

	// Rate limit fields (nil = no change, 0 = unlimited)
	RateLimit5h         *float64                 `json:"rate_limit_5h"`
	RateLimit1d         *float64                 `json:"rate_limit_1d"`
	RateLimit7d         *float64                 `json:"rate_limit_7d"`
	ResetRateLimitUsage *bool                    `json:"reset_rate_limit_usage"` // 重置限速用量
	Routing             *service.SmartRouteInput `json:"routing"`
}

func (h *APIKeyHandler) withRouting(ctx context.Context, key *service.APIKey, config *service.SmartRouteConfig, language string) (*dto.APIKey, error) {
	out := dto.APIKeyFromService(key).Localized(language)
	if out == nil || h.smartRouteService == nil {
		setAPIKeyRouting(out, nil)
		return out, nil
	}
	if config == nil {
		var err error
		config, err = h.smartRouteService.GetConfig(ctx, key.ID)
		if err != nil {
			return nil, err
		}
	}
	setAPIKeyRouting(out, config)
	return out, nil
}

func validAPIKeyLimit(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) && v >= 0 }

func validateAPIKeyCreateRequest(req CreateAPIKeyRequest) error {
	if req.Quota != nil && !validAPIKeyLimit(*req.Quota) {
		return errors.New("invalid quota")
	}
	if req.RateLimit5h != nil && !validAPIKeyLimit(*req.RateLimit5h) {
		return errors.New("invalid rate_limit_5h")
	}
	if req.RateLimit1d != nil && !validAPIKeyLimit(*req.RateLimit1d) {
		return errors.New("invalid rate_limit_1d")
	}
	if req.RateLimit7d != nil && !validAPIKeyLimit(*req.RateLimit7d) {
		return errors.New("invalid rate_limit_7d")
	}
	if req.ExpiresInDays != nil && *req.ExpiresInDays <= 0 {
		return errors.New("invalid expires_in_days")
	}
	return nil
}

func validateAPIKeyUpdateRequest(req UpdateAPIKeyRequest) error {
	if req.Quota != nil && !validAPIKeyLimit(*req.Quota) {
		return errors.New("invalid quota")
	}
	if req.RateLimit5h != nil && !validAPIKeyLimit(*req.RateLimit5h) {
		return errors.New("invalid rate_limit_5h")
	}
	if req.RateLimit1d != nil && !validAPIKeyLimit(*req.RateLimit1d) {
		return errors.New("invalid rate_limit_1d")
	}
	if req.RateLimit7d != nil && !validAPIKeyLimit(*req.RateLimit7d) {
		return errors.New("invalid rate_limit_7d")
	}
	return nil
}

// List handles listing user's API keys with pagination
// GET /api/v1/api-keys
func (h *APIKeyHandler) List(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}

	page, pageSize := response.ParsePagination(c)
	params := pagination.PaginationParams{
		Page:      page,
		PageSize:  pageSize,
		SortBy:    c.DefaultQuery("sort_by", "created_at"),
		SortOrder: c.DefaultQuery("sort_order", "desc"),
	}

	// Parse filter parameters
	var filters service.APIKeyListFilters
	if search := strings.TrimSpace(c.Query("search")); search != "" {
		if len(search) > 100 {
			search = search[:100]
		}
		filters.Search = search
	}
	filters.Status = c.Query("status")
	if groupIDStr := c.Query("group_id"); groupIDStr != "" {
		gid, err := strconv.ParseInt(groupIDStr, 10, 64)
		if err == nil {
			filters.GroupID = &gid
		}
	}

	keys, result, err := h.apiKeyService.List(c.Request.Context(), subject.UserID, params, filters)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	out := make([]dto.APIKey, 0, len(keys))
	ids := make([]int64, 0, len(keys))
	for i := range keys {
		ids = append(ids, keys[i].ID)
	}
	configs := map[int64]*service.SmartRouteConfig{}
	if h.smartRouteService != nil {
		loaded, loadErr := h.smartRouteService.GetConfigs(c.Request.Context(), ids)
		if loadErr != nil {
			response.ErrorFrom(c, loadErr)
			return
		}
		configs = loaded
	}
	for i := range keys {
		mapped := dto.APIKeyFromService(&keys[i]).Localized(c.GetHeader("Accept-Language"))
		setAPIKeyRouting(mapped, configs[keys[i].ID])
		out = append(out, *mapped)
	}
	response.Paginated(c, out, result.Total, page, pageSize)
}

// GetByID handles getting a single API key
// GET /api/v1/api-keys/:id
func (h *APIKeyHandler) GetByID(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}

	keyID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "Invalid key ID")
		return
	}

	key, err := h.apiKeyService.GetByID(c.Request.Context(), keyID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	// 验证所有权
	if key.UserID != subject.UserID {
		response.NotFound(c, "API key not found")
		return
	}

	out, routingErr := h.withRouting(c.Request.Context(), key, nil, c.GetHeader("Accept-Language"))
	if routingErr != nil {
		response.ErrorFrom(c, routingErr)
		return
	}
	response.Success(c, out.Localized(c.GetHeader("Accept-Language")))
}

// Create handles creating a new API key
// POST /api/v1/api-keys
func (h *APIKeyHandler) Create(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}

	var req CreateAPIKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	if err := validateAPIKeyCreateRequest(req); err != nil {
		response.BadRequest(c, "Invalid request: numeric limits must be finite and non-negative, and expires_in_days must be greater than zero")
		return
	}
	normalizedRouting, err := normalizeAPIKeyRouting(req.GroupID, req.GroupIDs, req.Routing)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	req.Routing = normalizedRouting
	if normalizedRouting != nil && h.smartRouteService == nil {
		response.ErrorFrom(c, service.ErrSmartRouteUnavailable)
		return
	}

	svcReq := service.CreateAPIKeyRequest{
		Name:          req.Name,
		GroupID:       req.GroupID,
		CustomKey:     req.CustomKey,
		IPWhitelist:   req.IPWhitelist,
		IPBlacklist:   req.IPBlacklist,
		ExpiresInDays: req.ExpiresInDays,
	}
	if req.Quota != nil {
		svcReq.Quota = *req.Quota
	}
	if req.RateLimit5h != nil {
		svcReq.RateLimit5h = *req.RateLimit5h
	}
	if req.RateLimit1d != nil {
		svcReq.RateLimit1d = *req.RateLimit1d
	}
	if req.RateLimit7d != nil {
		svcReq.RateLimit7d = *req.RateLimit7d
	}

	c.Header("Cache-Control", "no-store")
	var first *dto.APIKey
	executeUserIdempotentResponse(c, "user.api_keys.create.once", req, service.DefaultWriteIdempotencyTTL(), func(ctx context.Context) (any, error) {
		var key *service.APIKey
		var routing *service.SmartRouteConfig
		var err error
		if h.smartRouteService != nil && req.Routing != nil {
			key, routing, err = h.smartRouteService.CreateAPIKey(ctx, subject.UserID, svcReq, req.Routing)
		} else {
			key, err = h.apiKeyService.Create(ctx, subject.UserID, svcReq)
		}
		if err != nil {
			return nil, err
		}
		out, routingErr := h.withRouting(ctx, key, routing, c.GetHeader("Accept-Language"))
		if routingErr != nil {
			return nil, routingErr
		}
		fresh := *out
		fresh.Key = key.Key
		first = &fresh
		return out, nil
	}, func(data any) any {
		if first != nil {
			return first
		}
		return data
	})
}

func (h *APIKeyHandler) SaveSecretSeal(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if !ok || err != nil || id <= 0 || !c.GetBool("keyIdentityVerified") {
		response.Error(c, 403, "Verification required")
		return
	}
	if err := h.apiKeyService.SaveLoginSeal(c.Request.Context(), id, subject.UserID, c.GetString("keyToSeal")); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"has_secret_seal": true})
}

// SecretSeal is only registered behind interactive step-up verification.
func (h *APIKeyHandler) SecretSeal(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if !ok || err != nil || id <= 0 {
		response.NotFound(c, "Key backup unavailable")
		return
	}
	if !c.GetBool("keyIdentityVerified") {
		response.Error(c, 403, "Verification required")
		return
	}
	raw, err := h.apiKeyService.OpenLoginSeal(c.Request.Context(), id, subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"key": raw})
}

// Rotate replaces the credential while preserving configuration and usage.
func (h *APIKeyHandler) Rotate(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "Unauthorized")
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid key ID")
		return
	}
	c.Header("Cache-Control", "no-store")
	var first *dto.APIKey
	executeUserIdempotentResponse(c, "user.api_keys.rotate.once", gin.H{"id": id}, service.DefaultWriteIdempotencyTTL(), func(ctx context.Context) (any, error) {
		key, err := h.apiKeyService.Rotate(ctx, id, subject.UserID)
		if err != nil {
			return nil, err
		}
		out := dto.APIKeyFromService(key).Localized(c.GetHeader("Accept-Language"))
		fresh := *out
		fresh.Key = key.Key
		first = &fresh
		return out, nil
	}, func(data any) any {
		if first != nil {
			return first
		}
		return data
	})
}

// Update handles updating an API key
// PUT /api/v1/api-keys/:id
func (h *APIKeyHandler) Update(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}

	keyID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "Invalid key ID")
		return
	}

	var req UpdateAPIKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	if err := validateAPIKeyUpdateRequest(req); err != nil {
		response.BadRequest(c, "Invalid request: numeric limits must be finite and non-negative")
		return
	}
	normalizedRouting, err := normalizeAPIKeyRouting(req.GroupID, req.GroupIDs, req.Routing)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	req.Routing = normalizedRouting
	if normalizedRouting != nil && h.smartRouteService == nil {
		response.ErrorFrom(c, service.ErrSmartRouteUnavailable)
		return
	}

	svcReq := service.UpdateAPIKeyRequest{
		IPWhitelist:         req.IPWhitelist,
		IPBlacklist:         req.IPBlacklist,
		Quota:               req.Quota,
		ResetQuota:          req.ResetQuota,
		RateLimit5h:         req.RateLimit5h,
		RateLimit1d:         req.RateLimit1d,
		RateLimit7d:         req.RateLimit7d,
		ResetRateLimitUsage: req.ResetRateLimitUsage,
	}
	if req.Name != "" {
		svcReq.Name = &req.Name
	}
	svcReq.GroupID = req.GroupID
	if req.Status != "" {
		svcReq.Status = &req.Status
	}
	// Parse expires_at if provided
	if req.ExpiresAt != nil {
		if *req.ExpiresAt == "" {
			// Empty string means clear expiration
			svcReq.ExpiresAt = nil
			svcReq.ClearExpiration = true
		} else {
			t, err := time.Parse(time.RFC3339, *req.ExpiresAt)
			if err != nil {
				response.BadRequest(c, "Invalid expires_at format: "+err.Error())
				return
			}
			svcReq.ExpiresAt = &t
		}
	}

	var key *service.APIKey
	var routing *service.SmartRouteConfig
	useSmartRouteFacade := h.smartRouteService != nil && req.Routing != nil
	if h.smartRouteService != nil && req.Routing == nil && req.GroupID != nil {
		config, configErr := h.smartRouteService.GetConfig(c.Request.Context(), keyID)
		if configErr != nil {
			response.ErrorFrom(c, configErr)
			return
		}
		useSmartRouteFacade = config != nil
	}
	if useSmartRouteFacade {
		key, routing, err = h.smartRouteService.UpdateAPIKey(c.Request.Context(), keyID, subject.UserID, svcReq, req.Routing, req.GroupID != nil)
	} else {
		key, err = h.apiKeyService.Update(c.Request.Context(), keyID, subject.UserID, svcReq)
	}
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	out, routingErr := h.withRouting(c.Request.Context(), key, routing, c.GetHeader("Accept-Language"))
	if routingErr != nil {
		response.ErrorFrom(c, routingErr)
		return
	}
	response.Success(c, out.Localized(c.GetHeader("Accept-Language")))
}

// GetSmartRoutingStatus exposes the rollout switch to the API key form.
func (h *APIKeyHandler) GetSmartRoutingStatus(c *gin.Context) {
	enabled := h.smartRouteService != nil && h.smartRouteService.Enabled(c.Request.Context())
	c.Header("Cache-Control", "no-store")
	response.Success(c, gin.H{"enabled": enabled})
}

// Delete handles deleting an API key
// DELETE /api/v1/api-keys/:id
func (h *APIKeyHandler) Delete(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}

	keyID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "Invalid key ID")
		return
	}

	err = h.apiKeyService.Delete(c.Request.Context(), keyID, subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	response.Success(c, gin.H{"message": "API key deleted successfully"})
}

// GetAvailableGroups 获取用户可以绑定的分组列表
// GET /api/v1/groups/available
func (h *APIKeyHandler) GetAvailableGroups(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}

	groups, err := h.apiKeyService.GetAvailableGroups(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	out := make([]dto.Group, 0, len(groups))
	for i := range groups {
		out = append(out, *dto.GroupFromService(&groups[i]).Localized(c.GetHeader("Accept-Language")))
	}
	response.Success(c, out)
}

// GetUserGroupRates 获取当前用户的专属分组倍率配置
// GET /api/v1/groups/rates
func (h *APIKeyHandler) GetUserGroupRates(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}

	rates, err := h.apiKeyService.GetUserGroupRates(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	response.Success(c, rates)
}
