//go:build integration

package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestAPIKeyMultiGroupHTTPRoundTrip(t *testing.T) {
	ctx := context.Background()
	client := testEntClient(t)
	suffix := time.Now().UnixNano()
	user := mustCreateUser(t, client, &service.User{Email: fmt.Sprintf("route-%d@test.com", suffix), Balance: 100})
	first := mustCreateGroup(t, client, &service.Group{Name: fmt.Sprintf("route-a-%d", suffix), RateMultiplier: 1})
	second := mustCreateGroup(t, client, &service.Group{Name: fmt.Sprintf("route-b-%d", suffix), RateMultiplier: 0.5})
	locked := mustCreateGroup(t, client, &service.Group{Name: fmt.Sprintf("route-private-%d", suffix), RateMultiplier: 1, IsExclusive: true})
	t.Cleanup(func() {
		_, _ = integrationDB.Exec("DELETE FROM api_keys WHERE user_id=$1", user.ID)
		_, _ = integrationDB.Exec("DELETE FROM users WHERE id=$1", user.ID)
		for _, id := range []int64{first.ID, second.ID, locked.ID} {
			_, _ = integrationDB.Exec("DELETE FROM groups WHERE id=$1", id)
		}
	})
	cfg := &config.Config{}
	keys := NewAPIKeyRepository(client, integrationDB)
	groups := NewGroupRepository(client, integrationDB)
	rates := NewUserGroupRateRepository(integrationDB)
	keyService := service.NewAPIKeyService(keys, NewUserRepository(client, integrationDB), groups,
		NewUserSubscriptionRepository(client), rates, nil, cfg)
	settingsRepo := NewSettingRepository(client)
	previous, err := settingsRepo.GetMultiple(ctx, []string{service.SettingKeySmartRoutingEnabled})
	require.NoError(t, err)
	require.NoError(t, settingsRepo.Set(ctx, service.SettingKeySmartRoutingEnabled, "true"))
	t.Cleanup(func() {
		_ = settingsRepo.Set(ctx, service.SettingKeySmartRoutingEnabled, previous[service.SettingKeySmartRoutingEnabled])
	})
	routes := NewSmartRouteRepository(client, nil)
	smart := service.NewSmartRouteService(routes, keyService, groups, rates, nil, service.NewSettingService(settingsRepo, cfg), nil)
	h := handler.NewAPIKeyHandler(keyService)
	h.SetSmartRouteService(smart)
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: user.ID})
		c.Next()
	})
	router.POST("/keys", h.Create)
	router.PUT("/keys/:id", h.Update)
	router.GET("/keys/:id", h.GetByID)
	router.GET("/keys", h.List)
	call := func(method, path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w
	}
	decode := func(w *httptest.ResponseRecorder) dto.APIKey {
		t.Helper()
		require.Equal(t, 200, w.Code, w.Body.String())
		var body struct {
			Data dto.APIKey `json:"data"`
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
		return body.Data
	}
	created := decode(call("POST", "/keys", fmt.Sprintf(`{"name":"multi","group_ids":[%d,%d]}`, first.ID, second.ID)))
	require.Equal(t, []int64{first.ID, second.ID}, created.GroupIDs)
	require.Nil(t, created.GroupID)
	secret := created.Key
	path := fmt.Sprintf("/keys/%d", created.ID)
	read := decode(call("GET", path, ""))
	require.NotEqual(t, secret, read.Key, "reading configuration must not reveal the original key")
	require.Equal(t, created.GroupIDs, read.GroupIDs)
	filtered := call("GET", fmt.Sprintf("/keys?group_id=%d", second.ID), "")
	require.Equal(t, 200, filtered.Code, filtered.Body.String())
	require.Contains(t, filtered.Body.String(), `"name":"multi"`)
	unbound := call("GET", "/keys?group_id=0", "")
	require.Equal(t, 200, unbound.Code, unbound.Body.String())
	require.NotContains(t, unbound.Body.String(), `"name":"multi"`)
	count, err := keys.CountByGroupID(ctx, second.ID)
	require.NoError(t, err)
	require.EqualValues(t, 1, count)
	authKeys, err := keys.ListKeysByGroupID(ctx, second.ID)
	require.NoError(t, err)
	require.Len(t, authKeys, 1, "group security changes must invalidate multi-group keys")

	rpm := 7
	require.NoError(t, rates.SyncGroupRPMOverrides(ctx, second.ID, []service.GroupRPMOverrideInput{{UserID: user.ID, RPMOverride: &rpm}}))
	key, err := keyService.GetByID(ctx, created.ID)
	require.NoError(t, err)
	resolver := middleware.NewSmartRouteGroupResolver(smart, nil)
	for _, streaming := range []bool{false, true} {
		ginCtx, _ := gin.CreateTestContext(httptest.NewRecorder())
		ginCtx.Request = httptest.NewRequest("POST", "/v1/messages", strings.NewReader(fmt.Sprintf(`{"stream":%t}`, streaming)))
		ginCtx.Request.Header.Set("Content-Type", "application/json")
		selected, err := resolver.Resolve(ginCtx, key)
		require.NoError(t, err)
		_, configured := middleware.GetSmartRouteFromContext(ginCtx)
		require.True(t, configured)
		require.Equal(t, second.ID, *selected.GroupID)
		require.Equal(t, 0.5, selected.Group.RateMultiplier)
		require.Equal(t, rpm, *selected.User.UserGroupRPMOverride)
		require.Nil(t, key.GroupID, "routing must not mutate the cached key")
		require.Nil(t, key.User.UserGroupRPMOverride)
	}
	denied := call("PUT", path, fmt.Sprintf(`{"group_ids":[%d,%d]}`, first.ID, locked.ID))
	require.Equal(t, 403, denied.Code, denied.Body.String())
	require.Equal(t, created.GroupIDs, decode(call("GET", path, "")).GroupIDs)
	updated := decode(call("PUT", path, fmt.Sprintf(`{"group_ids":[%d]}`, first.ID)))
	require.Nil(t, updated.Routing)
	require.Equal(t, first.ID, *updated.GroupID)
	require.Equal(t, []int64{first.ID}, updated.GroupIDs)
	saved, err := routes.Get(ctx, created.ID)
	require.NoError(t, err)
	require.Nil(t, saved)
	_, page, err := keys.ListByGroupID(ctx, second.ID, pagination.PaginationParams{Page: 1, PageSize: 10})
	require.NoError(t, err)
	require.Zero(t, page.Total)
	// The already-issued credential remains valid after changing group bindings.
	authenticated, _, err := keyService.ValidateKey(ctx, secret)
	require.NoError(t, err)
	require.Equal(t, created.ID, authenticated.ID)
}
