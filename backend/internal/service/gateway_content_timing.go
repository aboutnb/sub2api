package service

import (
	"context"
	"net/http"

	"github.com/Wei-Shaw/sub2api/internal/pkg/requesttiming"
	"github.com/gin-gonic/gin"
)

// Bind once per response, preserving physical-attempt ownership across retries.
func upstreamContentTimingContext(c *gin.Context, resp *http.Response) context.Context {
	ctx := context.Background()
	if c != nil && c.Request != nil {
		ctx = c.Request.Context()
	}
	return requesttiming.ResponseContext(ctx, resp)
}
