package admin

import (
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

func (h *ChannelHandler) GetGlobalModelPricing(c *gin.Context) {
	entries, err := h.billingService.GlobalModelPricing(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	out := make([]channelModelPricingResponse, 0, len(entries))
	for i := range entries {
		out = append(out, pricingToResponse(&entries[i]))
	}
	response.Success(c, gin.H{"pricing": out})
}

func (h *ChannelHandler) SaveGlobalModelPricing(c *gin.Context) {
	var req struct {
		Pricing *[]channelModelPricingRequest `json:"pricing" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "pricing is required")
		return
	}
	entries := pricingRequestToService(*req.Pricing, true)
	if err := h.billingService.SaveGlobalModelPricing(c.Request.Context(), entries); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	h.GetGlobalModelPricing(c)
}
