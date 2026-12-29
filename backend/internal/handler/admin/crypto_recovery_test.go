package admin

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestCryptoMutationStepUp(t *testing.T) {
	for _, tc := range []struct {
		method   string
		user     int64
		expected int
	}{
		{service.AuditAuthMethodAdminAPIKey, 12, 403},
		{service.AuditAuthMethodMCPOAuth, 12, 403},
		{service.AuditAuthMethodJWT, 0, 401},
		{service.AuditAuthMethodJWT, 12, 503},
	} {
		h := &PaymentHandler{}
		for _, handle := range []gin.HandlerFunc{h.UpdateCryptoDepositConfig, h.ResumeCryptoRecovery} {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Set("auth_method", tc.method)
			c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: tc.user})
			c.Request = httptest.NewRequest("POST", "/", strings.NewReader(`{"enabled":true,"kind":"sweep","totp_code":"123456"}`))
			handle(c)
			require.Equal(t, tc.expected, w.Code)
			require.NotContains(t, w.Body.String(), "123456")
		}
	}
}
