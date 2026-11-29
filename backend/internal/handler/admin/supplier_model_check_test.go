package admin

import (
	"context"
	"github.com/stretchr/testify/require"
	"io"
	"net/http"
	"strings"
	"testing"
)

type supplierCheckRoundTrip func(*http.Request) (*http.Response, error)

func (fn supplierCheckRoundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return fn(r) }
func TestSupplierModelCheckRequiresGeneration(t *testing.T) {
	for _, body := range []string{`{"output":[{"type":"message"}]}`, `{"error":"invalid key"}`, `{}`} {
		h := &ChannelHandler{providerClient: &http.Client{Transport: supplierCheckRoundTrip(func(r *http.Request) (*http.Response, error) {
			require.Equal(t, "/v1/responses", r.URL.Path)
			require.Equal(t, "Bearer test-key", r.Header.Get("Authorization"))
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}}, nil
		})}}
		err := h.verifySupplierModel(context.Background(), "openai", "test-model", map[string]any{"base_url": "https://supplier.example.org/v1", "api_key": "test-key"})
		if strings.Contains(body, "message") {
			require.NoError(t, err)
		} else {
			require.Error(t, err)
		}
	}
}
