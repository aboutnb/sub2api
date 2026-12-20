//go:build unit

package handler

import (
	"context"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/pquerna/otp/totp"

	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type loginSealRepo struct {
	service.APIKeyRepository
	key service.APIKey
}

func (r *loginSealRepo) GetByID(context.Context, int64) (*service.APIKey, error) {
	k := r.key
	return &k, nil
}

func (r *loginSealRepo) Update(_ context.Context, k *service.APIKey, fields service.APIKeyUpdateFields) error {
	if !fields.Seal || fields.PreviousKey != r.key.Key {
		return service.ErrAPIKeyNotFound
	}
	r.key = *k
	return nil
}

type loginSealUsers struct {
	service.UserRepository
	user *service.User
}

func (r loginSealUsers) GetByID(context.Context, int64) (*service.User, error) { return r.user, nil }
func (loginSealUsers) GetUserAvatar(context.Context, int64) (*service.UserAvatar, error) {
	return nil, nil
}

type loginSealCache struct {
	service.APIKeyCache
	used string
}

func (c *loginSealCache) ConsumeAPIKeyRotationCode(_ context.Context, _ int64, code string) (bool, error) {
	if c.used == code {
		return false, nil
	}
	c.used = code
	return true, nil
}

type sealOTP struct {
	service.TotpCache
	service.SecretEncryptor
}

func (sealOTP) GetVerifyAttempts(context.Context, int64) (int, error)       { return 0, nil }
func (sealOTP) IncrementVerifyAttempts(context.Context, int64) (int, error) { return 1, nil }
func (sealOTP) ClearVerifyAttempts(context.Context, int64) error            { return nil }
func (sealOTP) Decrypt(s string) (string, error)                            { return s, nil }

func (loginSealCache) AllowAPIKeyRotationAttempt(context.Context, int64) (bool, error) {
	return true, nil
}
func (loginSealCache) DeleteAuthCache(context.Context, string) error              { return nil }
func (loginSealCache) PublishAuthCacheInvalidation(context.Context, string) error { return nil }

func TestAPIKeyLoginSeal(t *testing.T) {
	const raw = "sk-fixture-never-return"
	user := &service.User{ID: 7, Role: "user"}
	require.NoError(t, user.SetPassword("fixture8"))
	users := &UserHandler{userService: service.NewUserService(loginSealUsers{user: user}, nil, nil, nil)}
	repo := &loginSealRepo{key: service.APIKey{ID: 3, UserID: 7, Key: raw}}
	cfg := &config.Config{}
	cfg.Totp.EncryptionKeyConfigured = true
	cfg.Totp.EncryptionKey = strings.Repeat("42", 32)
	h := NewAPIKeyHandler(service.NewAPIKeyService(repo, nil, nil, nil, nil, &loginSealCache{}, cfg))
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: user.ID})
	})
	otpHandler := &TotpHandler{}
	var code string
	router.PUT("/keys/:id/secret-seal", h.RequireRotationVerification(users, otpHandler), h.SaveSecretSeal)
	router.POST("/keys/:id/secret-seal", h.RequireRotationVerification(users, otpHandler), h.SecretSeal)
	call := func(method, password, key string, status int) {
		t.Helper()
		w := httptest.NewRecorder()
		body := fmt.Sprintf(`{"password":%q,"api_key":%q,"totp_code":%q}`, password, key, code)
		router.ServeHTTP(w, httptest.NewRequest(method, "/keys/3/secret-seal", strings.NewReader(body)))
		require.Equal(t, status, w.Code, w.Body.String())
		if method == "POST" && status == 200 {
			require.Contains(t, w.Body.String(), raw)
			require.Equal(t, "no-store", w.Header().Get("Cache-Control"))
		} else {
			require.NotContains(t, w.Body.String(), raw)
		}
	}
	call("PUT", "wrong", raw, 403)
	call("PUT", "fixture8", "previous-key", 400)
	require.Empty(t, repo.key.SecretSeal)
	call("PUT", "fixture8", raw, 200)
	require.Equal(t, service.APIKeyStorageValue(raw), repo.key.Key)
	require.True(t, dto.APIKeyFromService(&repo.key).HasSecretSeal)
	require.NotContains(t, repo.key.SecretSeal, raw)
	call("POST", "wrong", "", 403)
	call("POST", "fixture8", "", 200)
	call("PUT", "fixture8", raw, 404)
	user.ID = 8
	call("POST", "fixture8", "", 404)
	user.ID = 7
	seal := repo.key.SecretSeal
	repo.key.SecretSeal += "x"
	call("POST", "fixture8", "", 404)
	repo.key.SecretSeal = seal
	user.TotpEnabled = true
	call("POST", "", "", 503)
	call("PUT", "", raw, 503)
	secret := "JBSWY3DPEHPK3PXP"
	user.TotpSecretEncrypted = &secret
	otpHandler.totpService = service.NewTotpService(loginSealUsers{user: user}, sealOTP{}, sealOTP{}, nil, nil, nil)
	call("POST", "fixture8", "", 400)
	var err error
	code, err = totp.GenerateCode(secret, time.Now())
	require.NoError(t, err)
	call("POST", "", "", 200)
	call("POST", "", "", 403)
}
