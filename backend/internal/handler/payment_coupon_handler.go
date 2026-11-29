package handler

import (
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

func (h *PaymentHandler) ListMyCoupons(c *gin.Context) {
	subject, ok := requireAuth(c)
	if !ok {
		return
	}
	items, err := h.paymentService.ListCoupons(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, items)
}

func (h *PaymentHandler) QuoteCoupon(c *gin.Context) {
	subject, ok := requireAuth(c)
	if !ok {
		return
	}
	var req struct {
		CouponID    int64   `json:"coupon_id" binding:"required,gt=0"`
		Amount      float64 `json:"amount" binding:"required,gt=0"`
		PaymentType string  `json:"payment_type" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	quote, err := h.paymentService.QuoteCoupon(c.Request.Context(), subject.UserID, req.CouponID, req.Amount, req.PaymentType)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, quote)
}
