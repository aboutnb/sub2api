package handler

import (
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestCanvasMetadataLimitsAndUnknownModels(t *testing.T) {
	h := &ModelPlazaHandler{plazaService: &service.ModelPlazaService{}}
	r := gin.New()
	r.GET("/metadata", h.CanvasMetadata)
	for _, tc := range []struct {
		names  []string
		status int
	}{
		{[]string{"deepseek-flash", "unknown-model"}, 200},
		{[]string{""}, 400},
		{make([]string, 201), 400},
	} {
		query := url.Values{"model": tc.names}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", "/metadata?"+query.Encode(), nil))
		require.Equal(t, tc.status, w.Code)
		if tc.status == 200 {
			require.Contains(t, w.Body.String(), "deepseek-flash")
			require.NotContains(t, w.Body.String(), "unknown-model")
			require.NotContains(t, w.Body.String(), "input_price")
			require.Equal(t, "no-store", w.Header().Get("Cache-Control"))
		}
	}
}
