package admin

import (
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type ExcelGrantHandler struct {
	runtime *service.OpenAIOAuthReauthService
}

func NewExcelGrantHandler(runtime *service.OpenAIOAuthReauthService) *ExcelGrantHandler {
	return &ExcelGrantHandler{runtime: runtime}
}

func (h *ExcelGrantHandler) Import(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid account ID")
		return
	}
	var request struct {
		Credentials map[string]any `json:"credentials" binding:"required"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		response.BadRequest(c, "Invalid Excel authorization")
		return
	}
	if err := h.runtime.ImportExcelGrant(c.Request.Context(), id, request.Credentials); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"configured": true})
}
