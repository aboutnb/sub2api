package routes

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestCreativeImageDeliveryKeepsGatewaySemantics(t *testing.T) {
	for _, test := range []struct {
		name, path, contentType, body string
		status                        int
		flush                         bool
	}{
		{"json", "/v1/images/generations", "application/json", `{"data":[{"b64_json":"YWJj"}]}`, 200, false},
		{"paid source unavailable", "/v1/images/generations", "application/json", `{"data":[{"url":"http://127.0.0.1/image"}]}`, 200, false},
		{"async", "/v1/images/tasks/task-1", "application/json", `{"status":"pending"}`, 200, false},
		{"error", "/v1/images/generations", "application/json", `{"error":"denied"}`, 403, false},
		{"stream", "/v1/images/generations", "text/event-stream", "data: {}\n\n", 200, true},
		{"other endpoint", "/v1/videos", "application/json", `{"id":"video-1"}`, 200, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			calls := 0
			gateway := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				w.Header().Set("Content-Type", test.contentType)
				w.Header().Set("X-Request-ID", "request-1")
				w.WriteHeader(test.status)
				_, _ = fmt.Fprint(w, test.body)
				if test.flush {
					flusher, ok := w.(http.Flusher)
					require.True(t, ok)
					flusher.Flush()
				}
			})
			recorder := httptest.NewRecorder()
			serveCreativeGateway(gateway, recorder, httptest.NewRequest(http.MethodPost, test.path, nil))
			require.Equal(t, 1, calls, "never repeat a potentially billed generation")
			require.Equal(t, test.status, recorder.Code)
			require.Equal(t, test.body, recorder.Body.String())
			require.Equal(t, "request-1", recorder.Header().Get("X-Request-ID"))
			if test.name == "paid source unavailable" {
				require.Equal(t, "source-only", recorder.Header().Get("X-Image-Persistence"))
			}
		})
	}
}

func TestCreativeImageDeliveryRetainsConversionAfterJSONHeartbeat(t *testing.T) {
	recorder := httptest.NewRecorder()
	w := &creativeImageWriter{ResponseWriter: recorder}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Length", "100")
	w.WriteHeader(http.StatusOK)
	_, err := w.Write([]byte(" \n"))
	require.NoError(t, err)
	w.Flush()
	require.True(t, recorder.Flushed)
	require.False(t, w.passthrough)
	require.Empty(t, recorder.Result().Header.Get("Content-Length"))
	_, err = w.Write([]byte(`{"data":[{"url":"https://example.com/image"}]}`))
	require.NoError(t, err)
	w.Flush()
	require.False(t, w.passthrough, "a JSON flush must not skip persistence")
	require.Contains(t, w.body.String(), "example.com/image")
	require.Equal(t, " \n", recorder.Body.String(), "only heartbeat bytes may be sent before conversion")
}

func TestCreativeImageDeliveryConvertsFinalJSONAfterHeartbeat(t *testing.T) {
	const image = "iVBORw0KGgo="
	gateway := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, " \n")
		flusher, ok := w.(http.Flusher)
		require.True(t, ok)
		flusher.Flush()
		_, _ = fmt.Fprintf(w, `{"data":[{"url":"data:image/png;base64,%s"}],"usage":{"total_tokens":42}}`, image)
		flusher.Flush()
	})
	recorder := httptest.NewRecorder()
	serveCreativeGateway(gateway, recorder, httptest.NewRequest(http.MethodPost, "/v1/images/generations", nil))
	require.Equal(t, http.StatusOK, recorder.Code)
	require.Equal(t, "no-store", recorder.Result().Header.Get("Cache-Control"))
	require.Equal(t, image, gjson.Get(recorder.Body.String(), "data.0.b64_json").String())
	require.False(t, gjson.Get(recorder.Body.String(), "data.0.url").Exists())
	require.Equal(t, int64(42), gjson.Get(recorder.Body.String(), "usage.total_tokens").Int())
}

func TestCreativeImageDeliveryKeepsPartialOriginals(t *testing.T) {
	const image = "iVBORw0KGgo="
	calls := 0
	gateway := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"data":[{"url":"data:image/png;base64,%s"},{"url":"http://127.0.0.1/unavailable"}],"usage":{"total_tokens":42}}`, image)
	})
	recorder := httptest.NewRecorder()
	serveCreativeGateway(gateway, recorder, httptest.NewRequest(http.MethodPost, "/v1/images/generations", nil))
	require.Equal(t, 1, calls)
	require.Equal(t, http.StatusOK, recorder.Code)
	require.Equal(t, "source-only", recorder.Result().Header.Get("X-Image-Persistence"))
	require.Equal(t, image, gjson.Get(recorder.Body.String(), "data.0.b64_json").String())
	require.Equal(t, "http://127.0.0.1/unavailable", gjson.Get(recorder.Body.String(), "data.1.url").String())
	require.Equal(t, int64(42), gjson.Get(recorder.Body.String(), "usage.total_tokens").Int())
}
