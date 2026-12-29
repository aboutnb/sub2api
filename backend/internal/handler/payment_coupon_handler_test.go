package handler

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/coupon"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/stretchr/testify/require"
)

func TestCheckoutCouponError(t *testing.T) {
	unavailable := checkoutCouponError(fmt.Errorf("reserve: %w", coupon.ErrUnavailable))
	require.Equal(t, http.StatusConflict, infraerrors.Code(unavailable))
	require.Equal(t, "COUPON_UNAVAILABLE", infraerrors.Reason(unavailable))
	for _, err := range []error{coupon.ErrMinimumAmount, coupon.ErrCurrencyMismatch, coupon.ErrInvalid, coupon.ErrNoBenefit} {
		require.Equal(t, http.StatusBadRequest, infraerrors.Code(checkoutCouponError(err)))
		require.Equal(t, "COUPON_NOT_APPLICABLE", infraerrors.Reason(checkoutCouponError(err)))
	}
	other := errors.New("unrelated payment failure")
	require.Same(t, other, checkoutCouponError(other))
}
