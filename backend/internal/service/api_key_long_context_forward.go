package service

import (
	"context"

	"github.com/gin-gonic/gin"
)

const apiKeyLongContextForwardCheckerKey = "api_key_long_context_forward_checker"

type apiKeyLongContextForwardChecker func(context.Context, *APIKey, []byte, ...string) error

// SetAPIKeyLongContextForwardChecker shares the ingress pricing service with
// protocol adapters without adding a billing dependency to every adapter.
func SetAPIKeyLongContextForwardChecker(c *gin.Context, check func(context.Context, *APIKey, []byte, ...string) error) {
	if c != nil && check != nil {
		c.Set(apiKeyLongContextForwardCheckerKey, apiKeyLongContextForwardChecker(check))
	}
}
