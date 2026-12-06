//go:build unit

package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestCreativeModelsOnlyListCurrentConfiguredGroups(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &gatewayModelsAccountRepoStub{byGroup: map[int64][]service.Account{
		1: {{ID: 1, Platform: service.PlatformOpenAI, Type: service.AccountTypeAPIKey, Credentials: map[string]any{"model_mapping": map[string]any{"site-image": "upstream-image", "wild-*": "upstream"}}}, {ID: 2, Platform: service.PlatformOpenAI}},
		2: {{ID: 3, Platform: service.PlatformOpenAI, Type: service.AccountTypeAPIKey, Credentials: map[string]any{"model_mapping": map[string]any{"other-image": "upstream-image"}}}},
	}}
	h := newGatewayModelsHandlerForTest(repo)
	group := &service.Group{ID: 1, Platform: service.PlatformOpenAI}
	list := func(groups []*service.Group) []string {
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest(http.MethodGet, "/v1/models", nil)
		c.Set(string(middleware2.ContextKeyAPIKey), &service.APIKey{Purpose: service.ImageStudioKeyPurpose, Group: group})
		if groups != nil {
			c.Set(string(middleware2.ContextKeySmartRoute), &service.SmartRouteConfig{RuntimeGroups: groups})
		}
		h.Models(c)
		require.Equal(t, http.StatusOK, rec.Code)
		require.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
		var body struct {
			Data []struct {
				ID string `json:"id"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		require.NotNil(t, body.Data)
		ids := make([]string, 0, len(body.Data))
		for _, model := range body.Data {
			ids = append(ids, model.ID)
		}
		return ids
	}
	require.Equal(t, []string{"site-image"}, list(nil))
	require.ElementsMatch(t, []string{"site-image", "other-image"}, list([]*service.Group{group, {ID: 2, Platform: service.PlatformOpenAI}}))
	group.ModelAllowlist = service.GroupModelAllowlist{Enabled: true, Models: []string{"site-*"}}
	require.Equal(t, []string{"site-image"}, list(nil))
	delete(repo.byGroup, 1)
	require.Empty(t, list(nil), "removed group accounts must not use cached or default models")
	require.Empty(t, list([]*service.Group{}), "empty smart routing must not fall back to the key group")
}
