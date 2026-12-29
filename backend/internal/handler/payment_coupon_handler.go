package handler

import (
	"errors"

	"github.com/Wei-Shaw/sub2api/internal/coupon"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

// Keep checkout errors identical for missing, foreign, reserved and spent coupons.
func checkoutCouponError(err error) error {
	switch {
	case errors.Is(err, coupon.ErrUnavailable):
		return infraerrors.Conflict("COUPON_UNAVAILABLE", "Coupon unavailable for this order")
	case errors.Is(err, coupon.ErrInvalid), errors.Is(err, coupon.ErrCurrencyMismatch),
		errors.Is(err, coupon.ErrMinimumAmount), errors.Is(err, coupon.ErrNoBenefit):
		return infraerrors.BadRequest("COUPON_NOT_APPLICABLE", "Coupon does not apply to this order")
	default:
		return err
	}
}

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
		response.ErrorFrom(c, checkoutCouponError(err))
		return
	}
	response.Success(c, quote)
}
