package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	servermiddleware "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

const maxQQCommunityWebhookBody = 2 << 20

type QQCommunityHandler struct {
	ingress *service.QQCommunityIngress
}

func NewQQCommunityHandler(ingress *service.QQCommunityIngress) *QQCommunityHandler {
	return &QQCommunityHandler{ingress: ingress}
}

func (h *QQCommunityHandler) Webhook(c *gin.Context) {
	if h == nil || h.ingress == nil {
		c.Status(http.StatusServiceUnavailable)
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxQQCommunityWebhookBody)
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.Status(http.StatusRequestEntityTooLarge)
		return
	}
	var envelope struct {
		Op   int             `json:"op"`
		Data json.RawMessage `json:"d"`
	}
	if json.Unmarshal(body, &envelope) != nil {
		c.Status(http.StatusBadRequest)
		return
	}
	appID := strings.TrimSpace(c.GetHeader("X-Bot-Appid"))
	if appID == "" {
		c.Status(http.StatusUnauthorized)
		return
	}
	if envelope.Op == 13 {
		challenge, err := h.ingress.Challenge(c.Request.Context(), appID, envelope.Data)
		if err != nil {
			c.Status(http.StatusUnauthorized)
			return
		}
		c.JSON(http.StatusOK, challenge)
		return
	}
	result, err := h.ingress.Receive(c.Request.Context(), appID, c.GetHeader("X-Signature-Timestamp"), c.GetHeader("X-Signature-Ed25519"), body, time.Now())
	if err != nil {
		if err == service.ErrQQCommunityDisabled {
			c.Status(http.StatusServiceUnavailable)
			return
		}
		c.Status(http.StatusUnauthorized)
		return
	}
	if result.Duplicate {
		c.JSON(http.StatusOK, gin.H{"op": 12, "duplicate": true})
		return
	}
	c.JSON(http.StatusOK, gin.H{"op": 12})
}

func (h *QQCommunityHandler) GetAppConfig(c *gin.Context) {
	cfg, err := h.ingress.PublicAppConfig(c.Request.Context())
	if err != nil {
		response.InternalError(c, "读取 QQ 群运营配置失败")
		return
	}
	c.Header("Cache-Control", "no-store")
	response.Success(c, cfg)
}

func qqCommunityConfigError(c *gin.Context, err error, fallback string) {
	switch {
	case errors.Is(err, service.ErrQQCommunityManagedByBot):
		response.BadRequest(c, "此应用已由 QQ 机器人接管，请在机器人设置或群管理中修改")
	case errors.Is(err, service.ErrQQCommunityLegacyOnly):
		response.BadRequest(c, "仅可维护已有群应用，新应用请使用 QQ 机器人接入向导")
	default:
		response.BadRequest(c, fallback)
	}
}

func (h *QQCommunityHandler) SaveAppConfig(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	var input struct {
		AppID           string   `json:"app_id" binding:"required"`
		AppSecret       string   `json:"app_secret"`
		Enabled         bool     `json:"enabled"`
		AllowedGroupIDs []string `json:"allowed_group_ids"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, "请提供有效的 QQ App ID、App Secret 和群白名单")
		return
	}
	cfg, err := h.ingress.UpdateExistingApp(c.Request.Context(), service.QQCommunityAppConfig{
		AppID: input.AppID, AppSecret: input.AppSecret, Enabled: input.Enabled, AllowedGroupIDs: input.AllowedGroupIDs,
	})
	if err != nil {
		qqCommunityConfigError(c, err, "QQ 群运营配置无效或保存失败")
		return
	}
	c.Header("Cache-Control", "no-store")
	response.Success(c, cfg)
}

func (h *QQCommunityHandler) GroupHistory(c *gin.Context) {
	entries, err := h.ingress.GroupHistory(c.Request.Context(), c.Query("app_id"), c.Query("group_id"))
	if err != nil {
		response.InternalError(c, "读取群记录失败")
		return
	}
	c.Header("Cache-Control", "no-store")
	response.Success(c, entries)
}

func (h *QQCommunityHandler) Ranking(c *gin.Context) {
	var input service.QQRankingInput
	if c.ShouldBindJSON(&input) != nil {
		response.BadRequest(c, "无效的排行榜参数")
		return
	}
	receipt, err := h.ingress.Ranking(c.Request.Context(), input, time.Now())
	if err != nil {
		response.BadRequest(c, "排行榜读取或结算失败，请重新预览")
		return
	}
	response.Success(c, receipt)
}

func (h *QQCommunityHandler) NotifyRanking(c *gin.Context) {
	var input service.QQRankingInput
	if c.ShouldBindJSON(&input) != nil {
		response.BadRequest(c, "无效的通知参数")
		return
	}
	if err := h.ingress.NotifyRanking(c.Request.Context(), input.App, input.Group, input.Day); err != nil {
		response.BadRequest(c, "发送失败或送达状态未知，请核对群消息后重试")
		return
	}
	response.Success(c, true)
}

func (h *QQCommunityHandler) GetGroupSettings(c *gin.Context) {
	settings, err := h.ingress.GetGroupSettings(c.Request.Context(), c.Query("app_id"), c.Query("group_id"))
	if err != nil {
		response.InternalError(c, "读取 QQ 群奖励配置失败")
		return
	}
	response.Success(c, settings)
}

func (h *QQCommunityHandler) SaveGroupSettings(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16<<10)
	var settings service.QQCommunityGroupSettings
	if err := c.ShouldBindJSON(&settings); err != nil {
		response.BadRequest(c, "请提供有效的 QQ 群签到配置")
		return
	}
	if err := h.ingress.SaveGroupSettings(c.Request.Context(), settings); err != nil {
		qqCommunityConfigError(c, err, "QQ 群不在启用的白名单中，或奖励配置无效")
		return
	}
	response.Success(c, settings)
}

func (h *QQCommunityHandler) CreateBindCode(c *gin.Context) {
	subject, ok := servermiddleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	result, err := h.ingress.CreateBindCode(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, result)
}

func (h *QQCommunityHandler) ConfirmBinding(c *gin.Context) {
	subject, ok := servermiddleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	var input struct {
		Code string `json:"code" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, "请提供有效的 QQ 绑定码")
		return
	}
	binding, err := h.ingress.ConfirmBinding(c.Request.Context(), subject.UserID, input.Code)
	if err != nil {
		response.BadRequest(c, "QQ 绑定码无效、过期或已被使用")
		return
	}
	response.Success(c, binding)
}

func (h *QQCommunityHandler) CreateTransfer(c *gin.Context) {
	subject, ok := servermiddleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 8<<10)
	var input struct {
		ToEmail string `json:"to_email" binding:"required"`
		Amount  string `json:"amount" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, "请提供收款账号和有效转账金额")
		return
	}
	result, err := h.ingress.CreateTransferRequest(c.Request.Context(), subject.UserID, input.ToEmail, input.Amount)
	if err != nil {
		response.BadRequest(c, "无法创建转账，请检查 QQ 绑定、收款账号和金额")
		return
	}
	response.Success(c, result)
}

func (h *QQCommunityHandler) ConfirmTransfer(c *gin.Context) {
	subject, ok := servermiddleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	var input struct {
		Token string `json:"token" binding:"required,len=64"`
	}
	if c.ShouldBindJSON(&input) != nil {
		response.BadRequest(c, "Invalid transfer confirmation")
		return
	}
	receipt, err := h.ingress.ConfirmTransfer(c.Request.Context(), subject.UserID, input.Token)
	if err != nil {
		response.BadRequest(c, "转账确认失败：请求已过期、余额不足或账号不可用")
		return
	}
	response.Success(c, receipt)
}

func (h *QQCommunityHandler) ReviewTransfer(c *gin.Context) {
	subject, ok := servermiddleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	result, err := h.ingress.ReviewPendingTransfer(c.Request.Context(), subject.UserID)
	if err != nil {
		response.InternalError(c, "读取待确认转账失败")
		return
	}
	c.Header("Cache-Control", "no-store")
	response.Success(c, result)
}
