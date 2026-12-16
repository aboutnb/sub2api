//go:build unit

package handler

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type sealTestRepo struct {
	service.APIKeyRepository
}

func (sealTestRepo) GetByID(context.Context, int64) (*service.APIKey, error) {
	return &service.APIKey{ID: 3, UserID: 7, Key: service.APIKeyStorageValue("sk-fixture-never-return"), SecretSeal: "v1.example"}, nil
}

func TestAPIKeySealOwner(t *testing.T) {
	repo := sealTestRepo{}
	h := NewAPIKeyHandler(service.NewAPIKeyService(repo, nil, nil, nil, nil, nil, nil))
	key, _ := repo.GetByID(context.Background(), 3)
	require.True(t, dto.APIKeyFromService(key).HasSecretSeal)
	for _, owner := range []int64{7, 8} {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("POST", "/keys/3/secret-seal", nil)
		c.Params = gin.Params{{Key: "id", Value: "3"}}
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: owner})
		h.SecretSeal(c)
		require.Equal(t, "no-store", w.Header().Get("Cache-Control"))
		require.NotContains(t, w.Body.String(), "sk-fixture-never-return")
		if owner == 7 {
			require.Equal(t, 200, w.Code)
			require.Contains(t, w.Body.String(), key.SecretSeal)
		} else {
			require.Equal(t, 404, w.Code)
			require.NotContains(t, w.Body.String(), key.SecretSeal)
		}
	}
}
