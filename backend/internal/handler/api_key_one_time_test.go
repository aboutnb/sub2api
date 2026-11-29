package handler

import (
	"context"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"net/http/httptest"
	"testing"
	"time"
)

func TestOneTimeResponseNeverJournalsOrReplaysSecret(t *testing.T) {
	repo := newUserMemoryIdempotencyRepoStub()
	service.SetDefaultIdempotencyCoordinator(service.NewIdempotencyCoordinator(repo, service.DefaultIdempotencyConfig()))
	t.Cleanup(func() { service.SetDefaultIdempotencyCoordinator(nil) })
	router := gin.New()
	router.Use(withUserSubject(1))
	calls := 0
	router.POST("/key", func(c *gin.Context) {
		var fresh any
		executeUserIdempotentResponse(c, "test.once", gin.H{}, time.Minute, func(context.Context) (any, error) {
			calls++
			fresh = gin.H{"key": "sk-once-only-secret"}
			return gin.H{"key": "sk-once****"}, nil
		}, func(data any) any {
			if fresh != nil {
				return fresh
			}
			return data
		})
	})
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest("POST", "/key", nil)
		req.Header.Set("Idempotency-Key", "same-key")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		require.Equal(t, 200, rec.Code)
		if i == 0 {
			require.Contains(t, rec.Body.String(), "sk-once-only-secret")
		} else {
			require.NotContains(t, rec.Body.String(), "sk-once-only-secret")
		}
	}
	require.Equal(t, 1, calls)
	for _, record := range repo.data {
		require.NotNil(t, record.ResponseBody)
		require.NotContains(t, *record.ResponseBody, "sk-once-only-secret")
	}
}
