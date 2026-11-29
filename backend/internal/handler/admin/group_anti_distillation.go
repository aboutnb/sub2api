package admin

import (
	"net/http"
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

func ProvideGroupHandlerWithProtection(adminService service.AdminService, dashboard *service.DashboardService, capacity *service.GroupCapacityService, cfg *config.Config, protection *service.GroupAntiDistillationService) *GroupHandler {
	h := NewGroupHandlerWithConfig(adminService, dashboard, capacity, cfg)
	h.antiDistillation = protection
	return h
}

func (h *GroupHandler) antiDistillationGroupID(c *gin.Context) (int64, bool) {
	if h.rejectUnsupportedSimpleModeOperation(c, "anti_distillation") {
		return 0, false
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "分组 ID 无效")
		return 0, false
	}
	if h.antiDistillation == nil {
		response.Error(c, http.StatusServiceUnavailable, "分组保护服务暂时不可用")
		return 0, false
	}
	return id, true
}

func (h *GroupHandler) GetAntiDistillation(c *gin.Context) {
	id, ok := h.antiDistillationGroupID(c)
	if !ok {
		return
	}
	cfg, err := h.antiDistillation.GetConfig(c.Request.Context(), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, cfg)
}

func (h *GroupHandler) SaveAntiDistillation(c *gin.Context) {
	id, ok := h.antiDistillationGroupID(c)
	if !ok {
		return
	}
	// Require a complete policy so a partial update cannot reset another control.
	var input struct {
		Enabled               *bool  `json:"enabled"`
		PauseMinutes          *int   `json:"pause_minutes"`
		LowTokenEnabled       *bool  `json:"low_token_enabled"`
		LowTokenThreshold     *int   `json:"low_token_threshold"`
		LowTokenSampleCount   *int   `json:"low_token_sample_count"`
		LowTokenMinSamples    *int   `json:"low_token_min_samples"`
		LowTokenWindowMinutes *int   `json:"low_token_window_minutes"`
		ProbeAPIKeyID         *int64 `json:"probe_api_key_id"`
	}
	if err := c.ShouldBindJSON(&input); err != nil || input.Enabled == nil || input.PauseMinutes == nil || input.LowTokenEnabled == nil || input.LowTokenThreshold == nil || input.LowTokenSampleCount == nil || input.LowTokenMinSamples == nil || input.LowTokenWindowMinutes == nil {
		response.BadRequest(c, "请完整提供分组保护配置")
		return
	}
	cfg := service.GroupAntiDistillationConfig{
		Enabled: *input.Enabled, PauseMinutes: *input.PauseMinutes, LowTokenEnabled: *input.LowTokenEnabled,
		LowTokenThreshold: *input.LowTokenThreshold, LowTokenSampleCount: *input.LowTokenSampleCount, LowTokenMinSamples: *input.LowTokenMinSamples, LowTokenWindowMinutes: *input.LowTokenWindowMinutes,
	}
	if input.ProbeAPIKeyID != nil {
		cfg.ProbeAPIKeyID = *input.ProbeAPIKeyID
	}
	if err := h.antiDistillation.SaveConfig(c.Request.Context(), id, cfg); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	savedCfg, err := h.antiDistillation.GetConfig(c.Request.Context(), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, savedCfg)
}
