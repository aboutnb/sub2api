package admin

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type accountListConcurrencyCache struct {
	service.ConcurrencyCache
	ids []int64
}

func (c *accountListConcurrencyCache) GetAccountConcurrencyBatch(_ context.Context, ids []int64) (map[int64]int, error) {
	c.ids = append([]int64(nil), ids...)
	return map[int64]int{42: 3}, nil
}

func TestAccountHandlerListPreservesLiveConcurrency(t *testing.T) {
	for _, suffix := range []string{"", "?lite=1"} {
		t.Run(suffix, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			adminSvc := newStubAdminService()
			adminSvc.accounts = []service.Account{{ID: 42, Name: "account", Platform: service.PlatformOpenAI, Type: service.AccountTypeAPIKey}}
			cache := &accountListConcurrencyCache{}
			h := &AccountHandler{adminService: adminSvc, concurrencyService: service.NewConcurrencyService(cache)}
			router := gin.New()
			router.GET("/accounts", h.List)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/accounts"+suffix, nil))
			require.Equal(t, http.StatusOK, w.Code)
			require.Equal(t, []int64{42}, cache.ids)
			var body struct {
				Data struct {
					Items []struct {
						ID                 int64 `json:"id"`
						CurrentConcurrency int   `json:"current_concurrency"`
					} `json:"items"`
				} `json:"data"`
			}
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
			require.Len(t, body.Data.Items, 1)
			require.Equal(t, int64(42), body.Data.Items[0].ID)
			require.Equal(t, 3, body.Data.Items[0].CurrentConcurrency)
		})
	}
}
