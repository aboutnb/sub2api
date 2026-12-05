package handler

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestOpenAIRPMForwardErrorTranslation(t *testing.T) {
	for _, anthropic := range []bool{false, true} {
		for _, exhausted := range []bool{false, true} {
			t.Run(fmt.Sprintf("anthropic=%t/exhausted=%t", anthropic, exhausted), func(t *testing.T) {
				recorder := httptest.NewRecorder()
				c, _ := gin.CreateTestContext(recorder)
				c.Request = httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil)
				h := &OpenAIGatewayHandler{}
				err := service.ErrOpenAIRPMUnavailable
				if exhausted {
					err = service.ErrOpenAIRPMExhausted
				}
				require.True(t, h.handleOpenAIRPMForwardError(c, fmt.Errorf("send: %w", err), false, anthropic))
				if exhausted {
					require.Equal(t, http.StatusTooManyRequests, recorder.Code)
					seconds, parseErr := strconv.Atoi(recorder.Header().Get("Retry-After"))
					require.NoError(t, parseErr)
					require.GreaterOrEqual(t, seconds, 1)
					require.LessOrEqual(t, seconds, 60)
				} else {
					require.Equal(t, http.StatusServiceUnavailable, recorder.Code)
					require.Empty(t, recorder.Header().Get("Retry-After"))
				}
			})
		}
	}
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	require.False(t, (&OpenAIGatewayHandler{}).handleOpenAIRPMForwardError(c, errors.New("unrelated"), false, false))
}
