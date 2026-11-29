package middleware

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/requesttiming"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestRequestTimingCompletedResponseEvidence(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(RequestTiming())
	var snapshot requesttiming.Snapshot
	r.POST("/v1/responses", func(c *gin.Context) {
		_, err := io.ReadAll(c.Request.Body)
		require.NoError(t, err)
		ctx := c.Request.Context()
		requesttiming.From(ctx).WhenFinished(func(s requesttiming.Snapshot) { snapshot = s })
		requesttiming.Output(ctx, true, true, "completed")
		requesttiming.Outcome(ctx, "success", false)
		c.String(http.StatusOK, "data: {\"type\":\"response.completed\"}\n\n")
		c.Writer.Flush()
	})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/v1/responses", strings.NewReader(`{"model":"test"}`)))
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, "success", snapshot.Outcome)
	require.Equal(t, "completed", snapshot.Terminal)
	require.True(t, snapshot.BodyComplete)
	require.False(t, snapshot.DownstreamError)
	require.NotEmpty(t, snapshot.TraceID)
}

func TestRequestTimingSkipsNonGenerationRequests(t *testing.T) {
	r := gin.New()
	r.Use(RequestTiming())
	r.GET("/v1/models", func(c *gin.Context) {
		require.Nil(t, requesttiming.From(c.Request.Context()))
		c.Status(http.StatusOK)
	})
	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/v1/models", nil))
}
