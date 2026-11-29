package routes

import (
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/gin-gonic/gin"
)

func RegisterQQCommunityRoutes(v1 *gin.RouterGroup, h *handler.Handlers) {
	if h == nil {
		return
	}
	if h.QQBot != nil {
		v1.POST("/qqbot/webhook", h.QQBot.DispatchWebhook(h.QQCommunity))
	} else if h.QQCommunity != nil {
		v1.POST("/qqbot/webhook", h.QQCommunity.Webhook)
	}
}

func registerQQCommunityAdminRoutes(parent *gin.RouterGroup, h *handler.Handlers) {
	if h.QQCommunity == nil {
		return
	}
	admin := parent.Group("/qq-community")
	{
		admin.GET("/app", h.QQCommunity.GetAppConfig)
		admin.PUT("/app", h.QQCommunity.SaveAppConfig)
		admin.GET("/groups/settings", h.QQCommunity.GetGroupSettings)
		admin.PUT("/groups/settings", h.QQCommunity.SaveGroupSettings)
		admin.GET("/groups/history", h.QQCommunity.GroupHistory)
		admin.POST("/groups/ranking", h.QQCommunity.Ranking)
		admin.POST("/groups/ranking/notify", h.QQCommunity.NotifyRanking)
	}
}
