package handler

import (
	"errors"
	"math"
	"strconv"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

func (h *OpenAIGatewayHandler) handleOpenAIRPMForwardError(c *gin.Context, err error, streamStarted, anthropic bool) bool {
	if !isOpenAIRPMError(err) {
		return false
	}
	setOpenAIRPMRetryAfter(c, err)
	cls := classifySelectionFailureError(err, noAccountErrorClassification{})
	if anthropic {
		h.anthropicStreamingAwareError(c, cls.Status, cls.ErrType, cls.Message, streamStarted)
	} else {
		h.handleStreamingAwareError(c, cls.Status, cls.ErrType, cls.Message, streamStarted)
	}
	return true
}

func isOpenAIRPMError(err error) bool {
	return errors.Is(err, service.ErrOpenAIRPMExhausted) || errors.Is(err, service.ErrOpenAIRPMUnavailable)
}

// Admission is enforced immediately before each actual send in the service.
// The handler only translates that result, without reserving a second slot.
func setOpenAIRPMRetryAfter(c *gin.Context, err error) {
	if !errors.Is(err, service.ErrOpenAIRPMExhausted) {
		return
	}
	resetAt := time.Now().Truncate(time.Minute).Add(time.Minute)
	seconds := max(1, int(math.Ceil(time.Until(resetAt).Seconds())))
	c.Header("Retry-After", strconv.Itoa(seconds))
}
