package routes

import (
	"net/http"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/gin-gonic/gin"
)

// Coordinated funds currently have a proven cost bound only for native text
// Responses. Other billable endpoints must not fall through to legacy billing.
func regionalMeteredRouteGuard(cfg *config.Config, next gin.HandlerFunc) gin.HandlerFunc {
	if cfg == nil || cfg.Runtime.RegionalFundsFile == "" && cfg.Runtime.RegionalAuthFile == "" {
		return next
	}
	return func(c *gin.Context) {
		path := c.FullPath()
		responses := path == "/v1/responses" || path == "/responses" || path == "/backend-api/codex/responses"
		if (responses && (c.Request.Method == http.MethodPost || c.Request.Method == http.MethodGet)) ||
			(c.Request.Method == http.MethodGet && strings.HasSuffix(path, "/models")) {
			next(c)
			return
		}
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": gin.H{
			"type": "invalid_request_error", "code": "regional_endpoint_unsupported",
			"message": "This endpoint is not available with coordinated regional metering",
		}})
	}
}
