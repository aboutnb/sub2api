//go:build unit

package handler

import (
	"bytes"
	"context"
	"io"
	"mime/multipart"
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
				var upload bytes.Buffer
				writer := multipart.NewWriter(&upload)
				file, err := writer.CreateFormFile("file", "fixture.bin")
				require.NoError(t, err)
				_, err = file.Write([]byte("fixture bytes"))
				require.NoError(t, err)
				require.NoError(t, writer.Close())
				c.Request = httptest.NewRequest("POST", "/v1/tools/"+tool, &upload)
				c.Request.Header.Set("Content-Type", writer.FormDataContentType())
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

func TestDeepSeekNamedModelRequestUsesNativeEndpoint(t *testing.T) {
	for _, tool := range []string{"tts", "ocr", "asr", "search", "fetch"} {
		t.Run(tool, func(t *testing.T) {
			h, slots, _, upstream := newGrokMediaSlotHandler(t, false, false, service.PlatformDeepseek)
			c, w := grokMediaSlotContext(context.Background(), true)
			key, _ := middleware2.GetAPIKeyFromContext(c)
			key.Group.Platform = service.PlatformDeepseek
			c.Params = gin.Params{{Key: "tool", Value: tool}}
			body := `{"text":"hello","query":"hello","model":"deepseek-` + tool + `"}`
			c.Request = httptest.NewRequest("POST", "/v1/tools/"+tool+"?model=deepseek-"+tool, strings.NewReader(body))
			c.Request.Header.Set("Content-Type", "application/json")
			if tool == "ocr" || tool == "asr" {
				var upload bytes.Buffer
				writer := multipart.NewWriter(&upload)
				file, err := writer.CreateFormFile("file", "fixture.bin")
				require.NoError(t, err)
				_, err = file.Write([]byte("fixture bytes"))
				require.NoError(t, err)
				require.NoError(t, writer.Close())
				c.Request = httptest.NewRequest("POST", "/v1/tools/"+tool+"?model=deepseek-"+tool, &upload)
				c.Request.Header.Set("Content-Type", writer.FormDataContentType())
			}
			calls := 0
			upstream.call = func(r *http.Request, _ int64) (*http.Response, error) {
				calls++
				require.Equal(t, "/v1/tools/"+tool, r.URL.Path)
				data, err := io.ReadAll(r.Body)
				require.NoError(t, err)
				require.NotContains(t, string(data), `"model"`)
				if tool == "ocr" || tool == "asr" {
					require.Contains(t, string(data), "fixture bytes")
				}
				return &http.Response{StatusCode: 400, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(`{"error":{"message":"fixture"}}`))}, nil
			}
			h.DeepSeekTools(c)
			require.Equal(t, 1, calls, w.Body.String())
			require.Empty(t, slots.users)
			require.Empty(t, slots.accounts)
		})
	}
}

func TestDeepSeekNamedModelRejectsWrongEndpoint(t *testing.T) {
	h, _, _, upstream := newGrokMediaSlotHandler(t, false, false, service.PlatformDeepseek)
	c, w := grokMediaSlotContext(context.Background(), true)
	key, _ := middleware2.GetAPIKeyFromContext(c)
	key.Group.Platform = service.PlatformDeepseek
	c.Params = gin.Params{{Key: "tool", Value: "search"}}
	c.Request = httptest.NewRequest("POST", "/v1/tools/search?model=deepseek-tts", strings.NewReader(`{"query":"test"}`))
	c.Request.Header.Set("Content-Type", "application/json")
	upstream.call = func(*http.Request, int64) (*http.Response, error) {
		t.Fatal("mismatched model forwarded")
		return nil, nil
	}
	h.DeepSeekTools(c)
	require.Equal(t, http.StatusBadRequest, w.Code)
}
