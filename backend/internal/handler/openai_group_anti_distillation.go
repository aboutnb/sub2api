package handler

import (
	"context"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

func (h *OpenAIGatewayHandler) checkGroupAntiDistillation(c *gin.Context, key *service.APIKey, body []byte, protocol string) bool {
	if h == nil || h.groupAntiDistillation == nil || key == nil || key.Group == nil {
		return true
	}
	remaining, err := h.groupAntiDistillation.CheckRequest(c.Request.Context(), key.UserID, key.Group.ID, key.ID, body, protocol, false)
	if err != nil {
		slog.Warn("group zero-cache protection check unavailable", "group_id", key.Group.ID)
		return true
	}
	if remaining <= 0 {
		return true
	}
	h.setGroupAntiDistillationRetryAfter(c, remaining)
	if protocol == service.ContentModerationProtocolAnthropicMessages {
		h.anthropicErrorResponse(c, http.StatusTooManyRequests, "rate_limit_error", "用量保护冷却中，仅暂停低流请求，请稍后重试")
	} else {
		h.errorResponse(c, http.StatusTooManyRequests, "rate_limit_error", "用量保护冷却中，仅暂停低流请求，请稍后重试")
	}
	return false
}

func (h *OpenAIGatewayHandler) setGroupAntiDistillationRetryAfter(c *gin.Context, remaining time.Duration) {
	retryAfter := int((remaining + time.Second - 1) / time.Second)
	if retryAfter < 1 {
		retryAfter = 1
	}
	c.Header("Retry-After", strconv.Itoa(retryAfter))
}

func (h *OpenAIGatewayHandler) observeGroupAntiDistillation(ctx context.Context, key *service.APIKey, account *service.Account, result *service.OpenAIForwardResult, startedAt time.Time, body []byte) {
	if h == nil || h.gatewayService == nil {
		return
	}
	h.gatewayService.ObserveGroupAntiDistillationUsage(ctx, key, account, result, startedAt, body)
}
