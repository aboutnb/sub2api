package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type groupProtectionRequestSettings struct{ service.SettingRepository }

func (groupProtectionRequestSettings) GetValue(context.Context, string) (string, error) {
	return `{"enabled":true,"pause_minutes":120,"low_token_threshold":100}`, nil
}

type groupProtectionRequestGroups struct{ service.GroupRepository }

func (groupProtectionRequestGroups) GetByIDLite(context.Context, int64) (*service.Group, error) {
	return &service.Group{ID: 1, Platform: service.PlatformOpenAI}, nil
}

type groupProtectionRequestCache struct {
	service.GroupAntiDistillationCache
	err error
}

func (f groupProtectionRequestCache) PauseRemaining(context.Context, int64, int64) (time.Duration, error) {
	if f.err != nil {
		return 0, f.err
	}
	return 2 * time.Hour, nil
}

func TestOpenAIGroupAntiDistillationHTTPAdmission(t *testing.T) {
	for _, protocol := range []string{service.ContentModerationProtocolOpenAIResponses, service.ContentModerationProtocolOpenAIChat, service.ContentModerationProtocolAnthropicMessages} {
		for _, tc := range []struct {
			name  string
			text  string
			limit int
			err   error
			pass  bool
		}{
			{"both sides low", "ping", 20, nil, false},
			{"short input with long output", "ping", 1024, nil, true},
			{"normal input", strings.Repeat("normal context ", 200), 1024, nil, true},
			{"long input with short output", strings.Repeat("normal context ", 200), 20, nil, true},
			{"cache unavailable", "ping", 20, errors.New("redis unavailable"), true},
		} {
			t.Run(protocol+"/"+tc.name, func(t *testing.T) {
				svc := service.NewGroupAntiDistillationService(groupProtectionRequestSettings{}, groupProtectionRequestGroups{}, groupProtectionRequestCache{err: tc.err}, nil, nil)
				h := &OpenAIGatewayHandler{groupAntiDistillation: svc}
				key := &service.APIKey{ID: 10, UserID: 7, Group: &service.Group{ID: 1}}
				body := map[string]any{"model": "gpt-4o", "max_tokens": tc.limit}
				if protocol == service.ContentModerationProtocolOpenAIResponses {
					body["input"] = tc.text
					body["max_output_tokens"] = tc.limit
				} else {
					body["messages"] = []any{map[string]any{"role": "user", "content": tc.text}}
				}
				raw, err := json.Marshal(body)
				require.NoError(t, err)
				recorder := httptest.NewRecorder()
				c, _ := gin.CreateTestContext(recorder)
				c.Request = httptest.NewRequest(http.MethodPost, "/", nil)
				require.Equal(t, tc.pass, h.checkGroupAntiDistillation(c, key, raw, protocol))
				if tc.pass {
					require.Empty(t, recorder.Body.String())
					require.Empty(t, recorder.Header().Get("Retry-After"))
				} else {
					require.Equal(t, http.StatusTooManyRequests, recorder.Code)
					require.Equal(t, "7200", recorder.Header().Get("Retry-After"))
					require.Contains(t, recorder.Body.String(), "rate_limit_error")
					if protocol == service.ContentModerationProtocolAnthropicMessages {
						require.Contains(t, recorder.Body.String(), `"type":"error"`)
					}
				}
			})
		}
	}
}
