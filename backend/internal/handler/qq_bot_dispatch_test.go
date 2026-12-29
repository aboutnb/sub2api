package handler

import (
	"bytes"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/qqbot"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestQQBotDispatchPreservesLegacyUntilActivation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range []struct {
		name           string
		botEnabled     bool
		botAppID       string
		botAppSecret   string
		requestAppID   string
		wantFullEngine bool
		noActiveLegacy bool
	}{
		{name: "configured but not activated", botAppID: "app", botAppSecret: "test-secret", requestAppID: "app"},
		{name: "draft without active legacy", botAppID: "app", botAppSecret: "test-secret", requestAppID: "app", noActiveLegacy: true},
		{name: "configured and activated", botEnabled: true, botAppID: "app", botAppSecret: "test-secret", requestAppID: "app", wantFullEngine: true},
		{name: "different app remains legacy", botAppID: "new-app", botAppSecret: "test-secret", requestAppID: "legacy-app"},
		{name: "missing credentials remains legacy", botAppID: "app", requestAppID: "app"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer func() { _ = db.Close() }()
			cfg := qqbot.DefaultConfig()
			cfg.Enabled = tc.botEnabled
			cfg.AppID = tc.botAppID
			cfg.AppSecret = tc.botAppSecret
			raw, err := json.Marshal(cfg)
			require.NoError(t, err)
			mock.ExpectQuery("SELECT value FROM settings").WithArgs("qq_bot_config").WillReturnRows(sqlmock.NewRows([]string{"value"}).AddRow(string(raw)))
			if !tc.botEnabled && tc.botAppID == tc.requestAppID && tc.botAppSecret != "" {
				mock.ExpectQuery("SELECT EXISTS.*FROM qq_community_apps").WithArgs(tc.requestAppID).WillReturnRows(sqlmock.NewRows([]string{"active"}).AddRow(!tc.noActiveLegacy))
			}
			if tc.wantFullEngine {
				mock.ExpectQuery("SELECT value FROM settings").WithArgs("qq_bot_config").WillReturnRows(sqlmock.NewRows([]string{"value"}).AddRow(string(raw)))
			} else if !tc.noActiveLegacy {
				mock.ExpectQuery("SELECT encrypted_app_secret,enabled FROM qq_community_apps").WithArgs(tc.requestAppID).WillReturnRows(sqlmock.NewRows([]string{"secret", "enabled"}).AddRow("test-secret", true))
			}
			full := NewQQBotHandler(qqbot.New(db, qqTestEncryptor{}, true, nil))
			legacy := NewQQCommunityHandler(service.NewQQCommunityIngress(db, qqTestEncryptor{}))
			r := gin.New()
			r.POST("/webhook", full.DispatchWebhook(legacy))
			req := httptest.NewRequest(http.MethodPost, "/webhook", strings.NewReader(`{"op":13,"d":{"plain_token":"challenge","event_ts":"1800000000"}}`))
			req.Header.Set("X-Bot-Appid", tc.requestAppID)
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
	defer func() { _ = db.Close() }()
	mock.ExpectQuery("SELECT value FROM settings").WillReturnError(errors.New("database unavailable"))
	h := NewQQBotHandler(qqbot.New(db, qqTestEncryptor{}, true, nil))
	r := gin.New()
	r.POST("/webhook", h.DispatchWebhook(NewQQCommunityHandler(service.NewQQCommunityIngress(db, qqTestEncryptor{}))))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/webhook", strings.NewReader("{}")))
	require.Equal(t, http.StatusServiceUnavailable, w.Code)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestQQBotDisabledPushCallbacksRemainAuthenticatedAndDurable(t *testing.T) {
	for _, kind := range []string{"GROUP_MSG_RECEIVE", "GROUP_MSG_REJECT", "SUBSCRIBE_MESSAGE_STATUS"} {
		for _, mode := range []string{"accepted", "unsigned", "storage-failed"} {
			t.Run(kind+"/"+mode, func(t *testing.T) {
				db, mock, err := sqlmock.New()
				require.NoError(t, err)
				defer func() {
					mock.ExpectClose()
					require.NoError(t, db.Close())
				}()
				cfg := qqbot.DefaultConfig()
				cfg.Enabled, cfg.AppID, cfg.AppSecret = false, "app", "test-secret"
				raw, err := json.Marshal(cfg)
				require.NoError(t, err)
				for range 2 {
					mock.ExpectQuery("SELECT value FROM settings").WithArgs("qq_bot_config").WillReturnRows(sqlmock.NewRows([]string{"value"}).AddRow(string(raw)))
				}
				want := http.StatusOK
				if mode == "unsigned" {
					want = http.StatusUnauthorized
				} else {
					expect := mock.ExpectExec("INSERT INTO qq_bot_push_events")
					if mode == "storage-failed" {
						expect.WillReturnError(errors.New("unavailable"))
						want = http.StatusServiceUnavailable
					} else {
						expect.WillReturnResult(sqlmock.NewResult(0, 1))
					}
				}
				payload, err := json.Marshal(map[string]any{"op": 0, "id": "push-event", "t": kind, "d": map[string]any{"group_openid": "group", "timestamp": time.Now().Unix()}})
				require.NoError(t, err)
				req := httptest.NewRequest(http.MethodPost, "/webhook", bytes.NewReader(payload))
				req.Header.Set("X-Bot-Appid", "app")
				if mode != "unsigned" {
					timestamp := strconv.FormatInt(time.Now().Unix(), 10)
					seed := strings.Repeat("test-secret", 4)[:ed25519.SeedSize]
					key := ed25519.NewKeyFromSeed([]byte(seed))
					req.Header.Set("X-Signature-Timestamp", timestamp)
					req.Header.Set("X-Signature-Ed25519", hex.EncodeToString(ed25519.Sign(key, append([]byte(timestamp), payload...))))
				}
				h := NewQQBotHandler(qqbot.New(db, qqTestEncryptor{}, true, nil))
				r := gin.New()
				r.POST("/webhook", h.DispatchWebhook(NewQQCommunityHandler(service.NewQQCommunityIngress(db, qqTestEncryptor{}))))
				w := httptest.NewRecorder()
				r.ServeHTTP(w, req)
				require.Equal(t, want, w.Code, w.Body.String())
				require.NoError(t, mock.ExpectationsWereMet())
			})
		}
	}
}

func TestQQBotDraftOnlyDiscoversSignedGroups(t *testing.T) {
	for _, mode := range []string{"accepted", "unsigned", "storage-failed", "ownership-failed"} {
		t.Run(mode, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer func() { _ = db.Close() }()
			cfg := qqbot.DefaultConfig()
			cfg.AppID, cfg.AppSecret = "app", "test-secret"
			raw, err := json.Marshal(cfg)
			require.NoError(t, err)
			mock.ExpectQuery("SELECT value FROM settings").WithArgs("qq_bot_config").WillReturnRows(sqlmock.NewRows([]string{"value"}).AddRow(string(raw)))
			check := mock.ExpectQuery("SELECT EXISTS.*FROM qq_community_apps").WithArgs("app")
			want := http.StatusOK
			if mode == "ownership-failed" {
				check.WillReturnError(errors.New("unavailable"))
				want = http.StatusServiceUnavailable
			} else {
				check.WillReturnRows(sqlmock.NewRows([]string{"active"}).AddRow(false))
				if mode == "unsigned" {
					want = http.StatusUnauthorized
				} else {
					update := mock.ExpectExec("INSERT INTO qq_bot_groups").WithArgs("app", "group", "GROUP_MESSAGE_CREATE")
					if mode == "storage-failed" {
						update.WillReturnError(errors.New("unavailable"))
						want = http.StatusServiceUnavailable
					} else {
						update.WillReturnResult(sqlmock.NewResult(0, 1))
					}
				}
			}
			payload := []byte(`{"op":0,"t":"GROUP_MESSAGE_CREATE","d":{"group_openid":"group","content":"hello"}}`)
			req := httptest.NewRequest(http.MethodPost, "/webhook", bytes.NewReader(payload))
			req.Header.Set("X-Bot-Appid", cfg.AppID)
			if mode != "unsigned" {
				timestamp := strconv.FormatInt(time.Now().Unix(), 10)
				key := ed25519.NewKeyFromSeed([]byte(strings.Repeat(cfg.AppSecret, 4)[:ed25519.SeedSize]))
				req.Header.Set("X-Signature-Timestamp", timestamp)
				req.Header.Set("X-Signature-Ed25519", hex.EncodeToString(ed25519.Sign(key, append([]byte(timestamp), payload...))))
			}
			h := NewQQBotHandler(qqbot.New(db, qqTestEncryptor{}, true, nil))
			r := gin.New()
			r.POST("/webhook", h.DispatchWebhook(NewQQCommunityHandler(service.NewQQCommunityIngress(db, qqTestEncryptor{}))))
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			require.Equal(t, want, w.Code, w.Body.String())
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestQQBotSetupObservationRecordsSignedGroupAndReplaysBody(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = db.Close() }()
	cfg := qqbot.DefaultConfig()
	cfg.AppID, cfg.AppSecret = "app", "test-secret"
	payload := []byte(`{"op":0,"t":"GROUP_AT_MESSAGE_CREATE","d":{"group_openid":"group-openid"}}`)
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	seed := "test-secret"
	for len(seed) < ed25519.SeedSize {
		seed += seed
	}
	privateKey := ed25519.NewKeyFromSeed([]byte(seed[:ed25519.SeedSize]))
	signature := hex.EncodeToString(ed25519.Sign(privateKey, append([]byte(timestamp), payload...)))
	mock.ExpectQuery("SELECT EXISTS.*FROM qq_community_apps").WithArgs("app").WillReturnRows(sqlmock.NewRows([]string{"active"}).AddRow(true))
	mock.ExpectExec("INSERT INTO qq_bot_groups\\(app_id,group_id,last_event\\)").
		WithArgs("app", "group-openid", "GROUP_AT_MESSAGE_CREATE").
		WillReturnResult(sqlmock.NewResult(0, 1))

	h := NewQQBotHandler(qqbot.New(db, qqTestEncryptor{}, true, nil))
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/webhook", bytes.NewReader(payload))
	ctx.Request.Header.Set("X-Signature-Timestamp", timestamp)
	ctx.Request.Header.Set("X-Signature-Ed25519", signature)
	legacy := NewQQCommunityHandler(service.NewQQCommunityIngress(db, qqTestEncryptor{}))
	require.False(t, h.observeSetupGroupEvent(ctx, cfg, legacy))

	remaining, err := io.ReadAll(ctx.Request.Body)
	require.NoError(t, err)
	require.Equal(t, payload, remaining, "legacy callback handler must receive the original body")
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestQQBotSetupObservationReplaysOversizedBodyForLegacyHandler(t *testing.T) {
	db, _, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = db.Close() }()

	cfg := qqbot.DefaultConfig()
	cfg.AppID, cfg.AppSecret = "app", "test-secret"
	payload := bytes.Repeat([]byte("x"), (2<<20)+64)
	h := NewQQBotHandler(qqbot.New(db, qqTestEncryptor{}, true, nil))
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/webhook", bytes.NewReader(payload))

	legacy := NewQQCommunityHandler(service.NewQQCommunityIngress(db, qqTestEncryptor{}))
	require.False(t, h.observeSetupGroupEvent(ctx, cfg, legacy))

	remaining, err := io.ReadAll(ctx.Request.Body)
	require.NoError(t, err)
	require.True(t, bytes.Equal(payload, remaining), "legacy callback handler must receive the complete original body (expected %d bytes, got %d)", len(payload), len(remaining))
}
