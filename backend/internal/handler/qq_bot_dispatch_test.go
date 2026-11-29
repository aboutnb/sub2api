package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/qqbot"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestQQBotDispatchUsesExactlyOneEngine(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, enabled := range []bool{false, true} {
		t.Run(map[bool]string{false: "legacy", true: "full"}[enabled], func(t *testing.T) {
			db, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer db.Close()
			cfg := qqbot.DefaultConfig()
			cfg.Enabled = enabled
			cfg.AppID = "app"
			cfg.AppSecret = "test-secret"
			raw, err := json.Marshal(cfg)
			require.NoError(t, err)
			mock.ExpectQuery("SELECT value FROM settings").WithArgs("qq_bot_config").WillReturnRows(sqlmock.NewRows([]string{"value"}).AddRow(string(raw)))
			if enabled {
				mock.ExpectQuery("SELECT value FROM settings").WithArgs("qq_bot_config").WillReturnRows(sqlmock.NewRows([]string{"value"}).AddRow(string(raw)))
			} else {
				mock.ExpectQuery("SELECT encrypted_app_secret,enabled FROM qq_community_apps").WithArgs("app").WillReturnRows(sqlmock.NewRows([]string{"secret", "enabled"}).AddRow("test-secret", true))
			}
			full := NewQQBotHandler(qqbot.New(db, qqTestEncryptor{}, true, nil))
			legacy := NewQQCommunityHandler(service.NewQQCommunityIngress(db, qqTestEncryptor{}))
			r := gin.New()
			r.POST("/webhook", full.DispatchWebhook(legacy))
			req := httptest.NewRequest(http.MethodPost, "/webhook", strings.NewReader(`{"op":13,"d":{"plain_token":"challenge","event_ts":"1800000000"}}`))
			req.Header.Set("X-Bot-Appid", "app")
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			require.Equal(t, http.StatusOK, w.Code, w.Body.String())
			require.Contains(t, w.Body.String(), "signature")
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestQQBotDispatchDoesNotFallBackOnConfigurationFailure(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()
	mock.ExpectQuery("SELECT value FROM settings").WillReturnError(errors.New("database unavailable"))
	h := NewQQBotHandler(qqbot.New(db, qqTestEncryptor{}, true, nil))
	r := gin.New()
	r.POST("/webhook", h.DispatchWebhook(NewQQCommunityHandler(service.NewQQCommunityIngress(db, qqTestEncryptor{}))))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/webhook", strings.NewReader("{}")))
	require.Equal(t, http.StatusServiceUnavailable, w.Code)
	require.NoError(t, mock.ExpectationsWereMet())
}
