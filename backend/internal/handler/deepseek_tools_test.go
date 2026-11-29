//go:build unit

package handler

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestDeepSeekToolsHandlerAdmissionAndSlotRelease(t *testing.T) {
	for _, tool := range []string{"search", "fetch", "ocr", "asr", "tts"} {
		t.Run(tool, func(t *testing.T) {
			h, slots, _, upstream := newGrokMediaSlotHandler(t, false, false, service.PlatformDeepseek)
			c, w := grokMediaSlotContext(context.Background(), true)
			key, _ := middleware2.GetAPIKeyFromContext(c)
			key.Group.Platform = service.PlatformDeepseek
			c.Params = gin.Params{{Key: "tool", Value: tool}}
			c.Request = httptest.NewRequest("POST", "/v1/tools/"+tool, strings.NewReader(`{"text":"hello","query":"hello"}`))
			c.Request.Header.Set("Content-Type", "application/json")
			if tool == "ocr" || tool == "asr" {
				c.Request.Header.Set("Content-Type", "multipart/form-data; boundary=test")
			}
			calls := 0
			upstream.call = func(r *http.Request, _ int64) (*http.Response, error) {
				calls++
				require.Contains(t, r.URL.Path, "/tools/"+tool)
				return &http.Response{StatusCode: 400, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(`{"error":{"message":"invalid fixture"}}`))}, nil
			}
			h.DeepSeekTools(c)
			require.Equal(t, 1, calls, "admitted tool must reach provider once: %s", w.Body.String())
			require.Equal(t, 400, w.Code)
			require.Empty(t, slots.users)
			require.Empty(t, slots.accounts)
		})
	}
}

func TestDeepSeekToolsBodyValidation(t *testing.T) {
	for _, tc := range []struct{ body, contentType string }{
		{`{"text":"a","text":"b"}`, "application/json"},
		{`{"Text":"a","text":"b"}`, "application/json"},
		{`{"text":" "}`, "application/json"},
		{`{"text":"` + strings.Repeat("x", 10001) + `"}`, "application/json"},
		{`{"text":"a"}`, "text/plain"},
	} {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest("POST", service.DeepSeekToolsPathTTS, strings.NewReader(tc.body))
		c.Request.Header.Set("Content-Type", tc.contentType)
		_, err := readDeepSeekToolBody(c, service.DeepSeekToolsPathTTS)
		require.Error(t, err)
	}
}
