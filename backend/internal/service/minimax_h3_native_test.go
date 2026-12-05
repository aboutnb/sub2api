//go:build unit

package service

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestMiniMaxH3NativeAndRelayCreate(t *testing.T) {
	const body = `{"model":"video","prompt":"waves","seconds":"6","size":"1280x720","metadata":{"ratio":"16:9","resolution":"720p","generate_audio":false,"content":[{"type":"image_url","role":"first_frame","image_url":{"url":"https://cdn.example/frame.png"}}]}}`
	for _, tc := range []struct {
		base, target string
		native       bool
	}{
		{"https://api.minimaxi.com/v1", "https://api.minimaxi.com/v2/video_generation", true},
		{"https://api.minimax.io/anthropic", "https://api.minimax.io/v2/video_generation", true},
		{"https://relay.example/proxy/v1", "https://relay.example/proxy/v1/videos", false},
	} {
		t.Run(tc.base, func(t *testing.T) {
			up := &grokMediaContentUpstreamStub{response: grokMediaContentStatusResponse(`{"task_id":"123"}`)}
			a := grokMediaContentTestAccount()
			a.Platform, a.Credentials["base_url"], a.Credentials["model_mapping"] = PlatformMiniMax, tc.base, map[string]any{"video": "MiniMax-H3"}
			c, w := grokMediaContentTestContext(http.MethodPost, "/v1/videos", nil)
			result, err := (&OpenAIGatewayService{httpUpstream: up}).ForwardMiniMaxH3(context.Background(), c, a, MiniMaxH3EndpointCreate, "", []byte(body))
			require.NoError(t, err)
			require.Equal(t, "minimax-h3:123", result.ResponseID)
			require.Zero(t, result.VideoCount)
			require.Equal(t, tc.target, up.request.URL.String())
			require.Equal(t, "Bearer upstream-key", up.request.Header.Get("Authorization"))
			payload, err := io.ReadAll(up.request.Body)
			require.NoError(t, err)
			require.Equal(t, "MiniMax-H3", gjson.GetBytes(payload, "model").String())
			if tc.native {
				require.Equal(t, int64(6), gjson.GetBytes(payload, "duration").Int())
				require.Equal(t, "768P", gjson.GetBytes(payload, "resolution").String())
				require.Equal(t, "waves", gjson.GetBytes(payload, "content.0.text").String())
				require.Equal(t, "first_frame", gjson.GetBytes(payload, "content.1.role").String())
				require.Equal(t, "false", gjson.GetBytes(payload, "generate_audio").Raw)
				require.JSONEq(t, `{"id":"123","status":"queued"}`, w.Body.String())
			} else {
				require.Equal(t, gjson.Get(body, "metadata").Raw, gjson.GetBytes(payload, "metadata").Raw)
				require.JSONEq(t, `{"task_id":"123"}`, w.Body.String())
			}
		})
	}
}

func TestMiniMaxH3NativeTaskDelivery(t *testing.T) {
	const link = "https://cdn.example/result.mp4"
	for _, tc := range []struct {
		endpoint     GrokMediaEndpoint
		task, status string
		count, code  int
		invalid      bool
	}{
		{MiniMaxH3EndpointStatus, `{"id":"123","status":"queued"}`, "queued", 0, 200, false},
		{MiniMaxH3EndpointStatus, `{"id":"123","status":"running"}`, "in_progress", 0, 200, false},
		{MiniMaxH3EndpointStatus, `{"id":"123","status":"cancelled"}`, "failed", 0, 200, false},
		{MiniMaxH3EndpointStatus, `{"id":"123","status":"failed"}`, "failed", 0, 200, false},
		{MiniMaxH3EndpointStatus, `{"id":"123","status":"succeeded","content":{"url":"` + link + `"}}`, "completed", 1, 200, false},
		{MiniMaxH3EndpointContent, `{"id":"123","status":"succeeded","content":{"url":"` + link + `"}}`, "", 1, 302, false},
		{MiniMaxH3EndpointContent, `{"id":"123","status":"running"}`, "", 0, 409, false},
		{MiniMaxH3EndpointStatus, `{"id":"other","status":"succeeded"}`, "", 0, 0, true},
		{MiniMaxH3EndpointStatus, `{"id":"123","status":"succeeded","content":{"url":"http://cdn.example/file"}}`, "", 0, 0, true},
	} {
		up := &grokMediaContentUpstreamStub{response: grokMediaContentStatusResponse(`{"task":` + tc.task + `}`)}
		a := grokMediaContentTestAccount()
		a.Platform, a.Credentials["base_url"] = PlatformMiniMax, "https://api.minimax.io"
		c, w := grokMediaContentTestContext(http.MethodGet, "/v1/videos/123", nil)
		result, err := (&OpenAIGatewayService{httpUpstream: up}).ForwardMiniMaxH3(context.Background(), c, a, tc.endpoint, "minimax-h3:123", nil)
		require.Len(t, up.requests, 1)
		require.Equal(t, "https://api.minimax.io/v2/query/video_generation/123", up.request.URL.String())
		if tc.invalid {
			require.Error(t, err)
			require.Nil(t, result)
			continue
		}
		require.NoError(t, err)
		require.Equal(t, tc.count, result.VideoCount)
		c.Writer.WriteHeaderNow()
		require.Equal(t, tc.code, w.Code)
		if tc.status != "" {
			require.Equal(t, tc.status, gjson.Get(w.Body.String(), "status").String())
		}
		if tc.status == "completed" {
			require.Equal(t, link, gjson.Get(w.Body.String(), "metadata.url").String())
		}
		if tc.code == 302 {
			require.Equal(t, link, w.Header().Get("Location"))
		}
	}
}

func TestMiniMaxH3NativeValidationAndResolution(t *testing.T) {
	for _, body := range []string{
		`{"model":"MiniMax-H3","prompt":"x","seconds":"3"}`,
		`{"model":"MiniMax-H3","prompt":"x","seconds":"5","metadata":{"resolution":"1080P"}}`,
		`{"model":"MiniMax-H3","prompt":"x","seconds":"5","metadata":{"content":[{"type":"text"}]}}`,
	} {
		info, err := ParseMiniMaxH3Request([]byte(body))
		require.NoError(t, err)
		_, _, err = miniMaxH3NativeCreate([]byte(body), info, "MiniMax-H3")
		require.ErrorAs(t, err, new(*GrokMediaInputValidationError))
	}
	var quote float64
	require.Equal(t, "2k", VideoUsageResolution("2K", &quote))
	require.Equal(t, "768p", VideoUsageResolution("768P", &quote))
	require.Equal(t, "480p", VideoUsageResolution("2K", nil))
}
