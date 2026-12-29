package routes

import (
	"encoding/json/v2"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

const (
	walletPolicyDefault = "/run/aivoza/security/wallet-admins.json"
	walletPolicyMaxSize = 16 << 10
	walletPolicyUnset   = "WALLET_ADMIN_ALLOWLIST_UNSET"
	walletPolicyInvalid = "WALLET_ADMIN_ALLOWLIST_INVALID"
)

// The admin group already verifies the site role. Never use a cached grant or
// fall back to the former environment allowlist, including on read errors.
func cryptoAdminSession() gin.HandlerFunc {
	path, configured := os.LookupEnv("CRYPTO_ADMIN_FILE")
	if !configured {
		path = walletPolicyDefault
	}
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		sub, ok := middleware.GetAuthSubjectFromContext(c)
		reason := "WALLET_ADMIN_SESSION_REQUIRED"
		if ok && sub.UserID > 0 && c.GetString("auth_method") == service.AuditAuthMethodJWT {
			reason = walletAdminDenial(path, sub.UserID)
			if reason == "" {
				c.Next()
				return
			}
		}
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
			"code": http.StatusForbidden, "reason": reason, "message": "Wallet administrator session required",
		})
	}
}

func walletAdminDenial(path string, userID int64) string {
	if !filepath.IsAbs(path) {
		return walletPolicyInvalid
	}
	dir, err := os.Lstat(filepath.Dir(path))
	if errors.Is(err, os.ErrNotExist) {
		return walletPolicyUnset
	}
	if err != nil || !dir.IsDir() || dir.Mode().Perm()&0022 != 0 {
		return walletPolicyInvalid
	}
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return walletPolicyUnset
	}
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0027 != 0 || info.Size() > walletPolicyMaxSize {
		return walletPolicyInvalid
	}
	file, err := os.Open(path)
	if err != nil {
		return walletPolicyInvalid
	}
	defer func() { _ = file.Close() }()
	opened, err := file.Stat()
	if err != nil || !os.SameFile(info, opened) {
		return walletPolicyInvalid
	}
	data, err := io.ReadAll(io.LimitReader(file, walletPolicyMaxSize+1))
	if err != nil || len(data) > walletPolicyMaxSize {
		return walletPolicyInvalid
	}
	var policy struct {
		Enabled  *bool   `json:"enabled"`
		AdminIDs []int64 `json:"admin_ids"`
	}
	if json.Unmarshal(data, &policy, json.RejectUnknownMembers(true)) != nil || policy.Enabled == nil || policy.AdminIDs == nil {
		return walletPolicyInvalid
	}
	ids := make(map[int64]bool, len(policy.AdminIDs))
	for _, id := range policy.AdminIDs {
		if id <= 0 || ids[id] {
			return walletPolicyInvalid
		}
		ids[id] = true
	}
	if !*policy.Enabled || len(ids) == 0 {
		return walletPolicyUnset
	}
	if !ids[userID] {
		return "WALLET_ADMIN_NOT_ALLOWED"
	}
	return ""
}
