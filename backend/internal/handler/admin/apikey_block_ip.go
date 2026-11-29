package admin

import (
	"context"
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

func (h *AdminAPIKeyHandler) BlockIP(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid API key ID")
		return
	}
	var req struct {
		IP string `json:"ip" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "IP address is required")
		return
	}
	svc, ok := h.adminService.(interface {
		AdminBlockAPIKeyIP(context.Context, int64, string) (string, error)
	})
	if !ok {
		response.InternalError(c, "IP blocking is unavailable")
		return
	}
	address, err := svc.AdminBlockAPIKeyIP(c.Request.Context(), id, req.IP)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"ip": address, "api_key_id": id})
}
