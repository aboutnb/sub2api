package handler

import (
	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/gin-gonic/gin"
)

func (h *PaymentWebhookHandler) BEpusdtNotify(c *gin.Context) {
	h.handleNotify(c, payment.TypeBEpusdt)
}
