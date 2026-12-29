package routes

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestCryptoAdminIsolation(t *testing.T) {
	const (
		valid = `{"admin_ids":[5,7],"enabled":true}`
		jwt   = service.AuditAuthMethodJWT
	)
	path := filepath.Join(t.TempDir(), "wallet-admins.json")
	t.Setenv("CRYPTO_ADMIN_FILE", path)
	t.Setenv("CRYPTO_ADMIN_USER_IDS", "7") // Never a fallback, even for missing/malformed policy.
	auth := jwt
	g := gin.New()
	g.Use(func(c *gin.Context) {
		c.Set("auth_method", auth)
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 7})
	})
	g.Any("/wallet", cryptoAdminSession(), func(c *gin.Context) { c.Status(200) })
	// Exercise one running router across grant, revoke, disable and deletion.
	for _, tc := range []struct {
		policy, method string
		reason         string
	}{
		{"", jwt, "WALLET_ADMIN_ALLOWLIST_UNSET"},
		{"", service.AuditAuthMethodAdminAPIKey, "WALLET_ADMIN_SESSION_REQUIRED"},
		{valid, service.AuditAuthMethodAdminAPIKey, "WALLET_ADMIN_SESSION_REQUIRED"},
		{valid, service.AuditAuthMethodMCPOAuth, "WALLET_ADMIN_SESSION_REQUIRED"},
		{valid, "", "WALLET_ADMIN_SESSION_REQUIRED"},
		{valid, jwt, ""},
		{`{"admin_ids":[5],"enabled":true}`, jwt, "WALLET_ADMIN_NOT_ALLOWED"},
		{`{"admin_ids":[7],"enabled":false}`, jwt, "WALLET_ADMIN_ALLOWLIST_UNSET"},
		{`{"admin_ids":[],"enabled":true}`, jwt, "WALLET_ADMIN_ALLOWLIST_UNSET"},
		{valid, jwt, ""},
		{`{"admin_ids":[7,0],"enabled":true}`, jwt, "WALLET_ADMIN_ALLOWLIST_INVALID"},
		{valid, jwt, ""},
		{"", jwt, "WALLET_ADMIN_ALLOWLIST_UNSET"},
	} {
		auth = tc.method
		if tc.policy != "" {
			require.NoError(t, os.WriteFile(path+".new", []byte(tc.policy), 0600))
			require.NoError(t, os.Rename(path+".new", path))
		} else if err := os.Remove(path); !os.IsNotExist(err) {
			require.NoError(t, err)
		}
		for _, method := range []string{"GET", "POST", "PUT"} {
			w := httptest.NewRecorder()
			g.ServeHTTP(w, httptest.NewRequest(method, "/wallet", nil))
			require.Equal(t, "no-store", w.Header().Get("Cache-Control"))
			if tc.reason == "" {
				require.Equal(t, 200, w.Code)
				continue
			}
			require.Equal(t, 403, w.Code)
			require.JSONEq(t, `{"code":403,"message":"Wallet administrator session required","reason":"`+tc.reason+`"}`, w.Body.String())
		}
	}
}

func TestCryptoAdminPolicyFailsClosed(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "wallet-admins.json")
	const valid = `{"enabled":true,"admin_ids":[7]}`
	for _, raw := range []string{
		"", "{", "null", valid + "{}", strings.Repeat(" ", walletPolicyMaxSize) + valid,
		`{"admin_ids":[7]}`, `{"enabled":true}`, `{"enabled":true,"admin_ids":null}`,
		`{"enabled":true,"admin_ids":[7,9223372036854775808]}`,
		`{"enabled":true,"admin_ids":[7,7]}`, `{"enabled":true,"admin_ids":[7,-1]}`,
		`{"enabled":true,"admin_ids":[7,null]}`, `{"enabled":true,"admin_ids":["7"]}`,
		`{"enabled":true,"admin_ids":[7],"extra":1}`, `{"Enabled":true,"admin_ids":[7]}`,
		`{"enabled":false,"enabled":true,"admin_ids":[7]}`,
		`{"enabled":true,"admin_ids":[],"admin_ids":[7]}`,
	} {
		require.NoError(t, os.WriteFile(path, []byte(raw), 0600))
		require.Equal(t, walletPolicyInvalid, walletAdminDenial(path, 7), "%.100s", raw)
	}
	require.NoError(t, os.WriteFile(path, []byte(valid), 0600))
	require.Equal(t, "", walletAdminDenial(path, 7))
	require.Equal(t, walletPolicyInvalid, walletAdminDenial("", 7))
	require.Equal(t, walletPolicyInvalid, walletAdminDenial("wallet-admins.json", 7))
	require.Equal(t, walletPolicyInvalid, walletAdminDenial(dir, 7))
	require.NoError(t, os.Symlink(path, path+".link"))
	require.Equal(t, walletPolicyInvalid, walletAdminDenial(path+".link", 7))
	require.NoError(t, os.Chmod(path, 0660))
	require.Equal(t, walletPolicyInvalid, walletAdminDenial(path, 7))
	require.NoError(t, os.Chmod(path, 0640))
	require.Equal(t, "", walletAdminDenial(path, 7))
	require.NoError(t, os.Chmod(dir, 0770))
	require.Equal(t, walletPolicyInvalid, walletAdminDenial(path, 7))
}
