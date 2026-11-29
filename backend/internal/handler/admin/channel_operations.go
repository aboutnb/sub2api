package admin

import (
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

func operationsInt(c *gin.Context, key string, fallback int64) (int64, error) {
	value := c.Query(key)
	if value == "" {
		return fallback, nil
	}
	return strconv.ParseInt(value, 10, 64)
}

func (h *ChannelHandler) OperationsCatalog(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	page, pageErr := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, sizeErr := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if err != nil || pageErr != nil || sizeErr != nil {
		response.ErrorFrom(c, service.ErrChannelOperationsValidation)
		return
	}
	result, err := h.channelService.OperationsCatalog(c.Request.Context(), id, c.Query("search"), page, pageSize)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, result)
}

func (h *ChannelHandler) SupplierCosts(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	rows, err := h.channelService.SupplierCosts(c.Request.Context(), id, c.Query("day"))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, rows)
}

func (h *ChannelHandler) MutateOperations(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	var mutation service.ChannelOperationsMutation
	if err != nil || c.ShouldBindJSON(&mutation) != nil {
		response.ErrorFrom(c, service.ErrChannelOperationsValidation)
		return
	}
	if err := service.ValidateChannelOperationsMutation(&mutation); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	middleware.SetAuditAction(c, "channel_operations."+mutation.Action)
	middleware.SetAuditExtra(c, map[string]any{"source": "channel_operations", "config_version": *mutation.Revision, "confirm": mutation.Confirm})
	revision, err := h.channelService.MutateOperations(c.Request.Context(), id, mutation)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"revision": revision})
}
