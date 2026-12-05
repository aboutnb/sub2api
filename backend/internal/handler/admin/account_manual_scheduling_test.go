package admin

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/accounttimer"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type manualSchedulingService struct {
	service.AdminService
	actor int64
}

func (s *manualSchedulingService) SetAccountSchedulable(ctx context.Context, id int64, enabled bool) (*service.Account, error) {
	s.actor = accounttimer.ManualActor(ctx)
	return &service.Account{ID: id, Schedulable: enabled}, nil
}

func (s *manualSchedulingService) BulkUpdateAccounts(ctx context.Context, _ *service.BulkUpdateAccountsInput) (*service.BulkUpdateAccountsResult, error) {
	s.actor = accounttimer.ManualActor(ctx)
	return &service.BulkUpdateAccountsResult{}, nil
}

func TestAccountHandlerManualSchedulingIntent(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range []struct {
		name, path, body string
		actor            int64
	}{
		{"disable", "/accounts/7/schedulable", `{"schedulable":false}`, 19},
		{"enable", "/accounts/7/schedulable", `{"schedulable":true}`, 19},
		{"bulk_disable", "/accounts/bulk-update", `{"account_ids":[7],"schedulable":false}`, 19},
		{"bulk_enable", "/accounts/bulk-update", `{"account_ids":[7],"schedulable":true}`, 19},
		{"bulk_unrelated", "/accounts/bulk-update", `{"account_ids":[7],"name":"renamed"}`, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc := &manualSchedulingService{}
			h := &AccountHandler{adminService: svc}
			r := gin.New()
			r.Use(func(c *gin.Context) {
				c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 19})
			})
			r.POST("/accounts/:id/schedulable", h.SetSchedulable)
			r.POST("/accounts/bulk-update", h.BulkUpdate)
			req := httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			require.Equal(t, http.StatusOK, w.Code, w.Body.String())
			require.Equal(t, tc.actor, svc.actor)
		})
	}
}

func TestAccountHandlerSchedulingRequiresExplicitBoolean(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, body := range []string{`{}`, `{"schedulable":null}`, `{"schedulable":"false"}`} {
		t.Run(body, func(t *testing.T) {
			svc := &manualSchedulingService{actor: -1}
			h := &AccountHandler{adminService: svc}
			r := gin.New()
			r.POST("/accounts/:id/schedulable", h.SetSchedulable)
			req := httptest.NewRequest(http.MethodPost, "/accounts/7/schedulable", strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			require.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())
			require.EqualValues(t, -1, svc.actor, "invalid input must not reach the mutation")
		})
	}
}
