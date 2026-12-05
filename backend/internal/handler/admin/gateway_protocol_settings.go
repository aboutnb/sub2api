package admin

import (
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

func (h *SettingHandler) GetGatewayProtocols(c *gin.Context) {
	settings, err := h.settingService.GetGatewayProtocolSettings(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, settings)
}

func (h *SettingHandler) SaveGatewayProtocols(c *gin.Context) {
	var settings service.GatewayProtocolSettings
	if err := c.ShouldBindJSON(&settings); err != nil {
		response.BadRequest(c, "Invalid protocol settings")
		return
	}
	if err := h.settingService.SaveGatewayProtocolSettings(c.Request.Context(), settings); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	h.GetGatewayProtocols(c)
}
