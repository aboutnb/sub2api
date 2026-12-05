package handler

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestAPIKeyGroupIDsUseSmartRouting(t *testing.T) {
	primary := int64(4)
	input, err := normalizeAPIKeyRouting(&primary, []int64{4, 9}, nil)
	require.NoError(t, err)
	require.Equal(t, service.SmartRouteModeSmart, input.Mode)
	require.Equal(t, []int64{4, 9}, input.CandidateGroupIDs)
	require.Equal(t, service.SmartRouteStrategyAuto, input.Strategy)
	require.True(t, input.RateGuard.Enabled)
	input, err = normalizeAPIKeyRouting(nil, []int64{4}, nil)
	require.NoError(t, err)
	require.Equal(t, service.SmartRouteModeSingle, input.Mode)
	require.Equal(t, primary, *input.GroupID)
	for _, ids := range [][]int64{{}, {4, 4}, {0, 4}, {-1, 4}, {9, 4}} {
		_, err := normalizeAPIKeyRouting(&primary, ids, nil)
		require.Error(t, err)
	}
	_, err = normalizeAPIKeyRouting(nil, []int64{4, 9}, &service.SmartRouteInput{})
	require.Error(t, err)
	_, err = normalizeAPIKeyRouting(&primary, nil, &service.SmartRouteInput{})
	require.Error(t, err)
	input, err = normalizeAPIKeyRouting(&primary, nil, nil)
	require.NoError(t, err)
	require.Nil(t, input, "legacy single-group requests keep their existing path")
}

func TestAPIKeyRoutingUnavailableFailsClosed(t *testing.T) {
	router := gin.New()
	router.Use(withUserSubject(1))
	h := NewAPIKeyHandler(nil)
	router.POST("/keys", h.Create)
	router.PUT("/keys/:id", h.Update)
	for _, method := range []string{"POST", "PUT"} {
		path := "/keys"
		if method == "PUT" {
			path += "/1"
		}
		for _, body := range []string{
			`{"name":"route","group_ids":[4,9]}`,
			`{"name":"route","routing":{"mode":"smart","candidate_group_ids":[4,9]}}`,
		} {
			req := httptest.NewRequest(method, path, strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			require.Equal(t, 503, w.Code, w.Body.String())
		}
	}
}

func TestAPIKeyRoutingReadback(t *testing.T) {
	id := int64(4)
	key := &dto.APIKey{GroupID: &id}
	setAPIKeyRouting(key, nil)
	require.Equal(t, []int64{4}, key.GroupIDs)
	route := &service.SmartRouteConfig{CandidateGroupIDs: []int64{9, 4}}
	setAPIKeyRouting(key, route)
	require.Equal(t, []int64{9, 4}, key.GroupIDs)
	key.GroupIDs[0] = 99
	require.Equal(t, int64(9), route.CandidateGroupIDs[0])
}
