// Adapted from kiss-kedaya/sub2api (LGPL-3.0).
package handler

import (
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"mime"
	"net/http"
	"strings"
)

func (h *OpenAIGatewayHandler) MiniMaxH3Videos(c *gin.Context) {
	endpoint, taskID := service.MiniMaxH3EndpointCreate, ""
	if c.Request.Method != http.MethodPost {
		endpoint = service.MiniMaxH3EndpointStatus
		taskID = service.MiniMaxH3TaskKey(strings.TrimPrefix(c.Param("request_id"), "minimax-h3:"))
		if strings.HasSuffix(c.Request.URL.Path, "/content") {
			endpoint = service.MiniMaxH3EndpointContent
		}
	} else {
		mediaType, _, err := mime.ParseMediaType(c.GetHeader("Content-Type"))
		if err != nil || mediaType != "application/json" {
			h.errorResponse(c, http.StatusUnsupportedMediaType, "invalid_request_error", "MiniMax-H3 requires application/json")
			return
		}
	}
	h.handleGrokMedia(c, endpoint, taskID)
}
