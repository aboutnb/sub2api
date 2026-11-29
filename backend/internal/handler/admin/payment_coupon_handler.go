package admin

import (
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/coupon"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

func (h *PaymentHandler) ListCouponTemplates(c *gin.Context) {
	items, err := h.paymentService.ListCouponTemplates(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, items)
}

func (h *PaymentHandler) SaveCouponTemplate(c *gin.Context) {
	id := int64(0)
	if rawID := c.Param("id"); rawID != "" {
		parsedID, err := strconv.ParseInt(rawID, 10, 64)
		if err != nil || parsedID <= 0 {
			response.BadRequest(c, "Invalid template ID")
			return
		}
		id = parsedID
	}
	var item coupon.Template
	if err := c.ShouldBindJSON(&item); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	saved, err := h.paymentService.SaveCouponTemplate(c.Request.Context(), id, item)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, saved)
}

func (h *PaymentHandler) IssueCoupons(c *gin.Context) {
	var req service.CouponIssueRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	ids, err := h.paymentService.IssueCoupons(c.Request.Context(), req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"coupon_ids": ids})
}

func (h *PaymentHandler) RevokeCoupon(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid coupon ID")
		return
	}
	if err := h.paymentService.RevokeCoupon(c.Request.Context(), id); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"revoked": true})
}
