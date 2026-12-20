package handler

import (
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/gin-gonic/gin"
)

// RequireRotationVerification is deliberately independent of the optional
// site-wide step-up setting: replacing a user's secret always needs proof.
func (h *APIKeyHandler) RequireRotationVerification(users *UserHandler, totp *TotpHandler) gin.HandlerFunc {
	return func(c *gin.Context) {
		action := "user.api_keys.rotate"
		if strings.HasSuffix(c.FullPath(), "/secret-seal") {
			action = "user.api_keys.secret_seal"
		}
		middleware.SetAuditAction(c, action)
		subject, ok := middleware.GetAuthSubjectFromContext(c)
		_, machineCredential := middleware.MachineCredentialReason(c)
		if !ok || machineCredential {
			response.Error(c, 403, "Browser login required to replace API keys")
			c.Abort()
			return
		}
		if users == nil || users.userService == nil {
			response.Error(c, 503, "Key verification unavailable")
			c.Abort()
			return
		}
		if err := h.apiKeyService.CheckRotationVerificationBudget(c.Request.Context(), subject.UserID); err != nil {
			response.ErrorFrom(c, err)
			c.Abort()
			return
		}
		var in struct {
			Key      string `json:"api_key"`
			Password string `json:"password"`
			TotpCode string `json:"totp_code"`
		}
		if err := c.ShouldBindJSON(&in); err != nil || len(in.Password) > 1024 || len(in.TotpCode) > 16 {
			response.BadRequest(c, "Invalid verification input")
			c.Abort()
			return
		}
		user, err := users.userService.GetByID(c.Request.Context(), subject.UserID)
		if err != nil {
			response.ErrorFrom(c, err)
			c.Abort()
			return
		}
		saving := c.Request.Method == "PUT" && strings.HasSuffix(c.FullPath(), "/secret-seal")
		if user.TotpEnabled {
			if totp == nil || totp.totpService == nil {
				response.Error(c, 503, "Key verification unavailable")
				c.Abort()
				return
			}
			err = totp.totpService.VerifyCode(c.Request.Context(), subject.UserID, in.TotpCode)
			if err == nil {
				err = h.apiKeyService.ConsumeRotationCode(c.Request.Context(), subject.UserID, in.TotpCode)
			}
			if err != nil {
				response.ErrorFrom(c, err)
				c.Abort()
				return
			}
		} else if in.Password == "" || !user.CheckPassword(in.Password) {
			response.Error(c, 403, "Login password verification failed")
			c.Abort()
			return
		}
		c.Set("keyIdentityVerified", true)
		if saving {
			c.Set("keyToSeal", in.Key)
		}
		c.Next()
	}
}
