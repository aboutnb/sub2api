package service

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestCreativeImagesPersistBytesBeforeTemporaryURLExpires(t *testing.T) {
	image := []byte("\x89PNG\r\n\x1a\nimage")
	expired := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if expired {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		require.Empty(t, r.Header.Get("Authorization"))
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(image)
	}))
	defer server.Close()
	uploader := NewImageResultUploader(nil, "", 1024, server.Client())
	for _, async := range []bool{false, true} {
		expired = false
		body := []byte(fmt.Sprintf(`{"data":[{"url":%q,"revised_prompt":"kept"}],"usage":{"total_tokens":42}}`, server.URL))
		if async {
			body = []byte(fmt.Sprintf(`{"status":"completed","image_url":%q,"result":%s}`, server.URL, body))
		}
		result, err := uploader.inlineCreativeImages(context.Background(), body)
		require.NoError(t, err)
		prefix := ""
		if async {
			prefix = "result."
			require.False(t, gjson.GetBytes(result, "image_url").Exists())
		}
		require.Equal(t, base64.StdEncoding.EncodeToString(image), gjson.GetBytes(result, prefix+"data.0.b64_json").String())
		require.False(t, gjson.GetBytes(result, prefix+"data.0.url").Exists())
		require.Equal(t, int64(42), gjson.GetBytes(result, prefix+"usage.total_tokens").Int())
		require.Equal(t, "kept", gjson.GetBytes(result, prefix+"data.0.revised_prompt").String())
		expired = true
		require.True(t, json.Valid(result), "saved bytes remain usable without source URL")
		unchanged, err := uploader.inlineCreativeImages(context.Background(), body)
		require.Error(t, err)
		require.Equal(t, body, unchanged, "failed persistence must retain paid result, never retry generation")
	}
}

func TestCreativeImagesRejectPrivateDestinations(t *testing.T) {
	for _, target := range []string{"http://127.0.0.1/image", "http://[::1]/image", "http://169.254.169.254/image"} {
		body := []byte(fmt.Sprintf(`{"data":[{"url":%q}]}`, target))
		result, err := InlineCreativeImages(context.Background(), body)
		require.Error(t, err)
		require.Equal(t, body, result)
	}
}

func TestCreativeImagesUnchangedOtherResponses(t *testing.T) {
	for _, body := range []string{`{"data":[{"b64_json":"YWJj"}]}`, `{"error":{"message":"upstream failed"}}`, `{"choices":[]}`} {
		result, err := InlineCreativeImages(context.Background(), []byte(body))
		require.NoError(t, err)
		require.Equal(t, body, string(result))
	}
}

func TestCreativeImagesRetainPartialOriginalsAndBoundBatchBytes(t *testing.T) {
	const image = "iVBORw0KGgo="
	for _, test := range []struct {
		name, second string
		limit        int64
	}{
		{"expired source", "http://127.0.0.1/expired", 1024},
		{"aggregate limit", "data:image/png;base64," + image, 12},
	} {
		t.Run(test.name, func(t *testing.T) {
			uploader := NewImageResultUploader(nil, "", test.limit, newImageDownloadHTTPClient(nil))
			body := []byte(fmt.Sprintf(`{"data":[{"url":"data:image/png;base64,%s"},{"url":%q}],"usage":{"total_tokens":42}}`, image, test.second))
			result, err := uploader.inlineCreativeImages(context.Background(), body)
			require.Error(t, err)
			require.Equal(t, image, gjson.GetBytes(result, "data.0.b64_json").String())
			require.False(t, gjson.GetBytes(result, "data.0.url").Exists())
			require.Equal(t, test.second, gjson.GetBytes(result, "data.1.url").String())
			require.False(t, gjson.GetBytes(result, "data.1.b64_json").Exists())
			require.Equal(t, int64(42), gjson.GetBytes(result, "usage.total_tokens").Int())
		})
	}
}
