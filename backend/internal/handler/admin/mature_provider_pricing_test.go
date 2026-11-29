package admin

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

type pricingRoundTripper func(*http.Request) (*http.Response, error)

func (f pricingRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestProviderPricingReadsPublicPricesWithoutCredentialsOrRateChanges(t *testing.T) {
	calls := 0
	h := &ChannelHandler{billingService: service.NewBillingService(&config.Config{}, nil), providerClient: &http.Client{Transport: pricingRoundTripper(func(req *http.Request) (*http.Response, error) {
		calls++
		require.Equal(t, "https://provider.example.com/api/provider/pricing", req.URL.String())
		require.Empty(t, req.Header.Get("Authorization"))
		require.Empty(t, req.Header.Get("Cookie"))
		require.Equal(t, http.MethodGet, req.Method)
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"schema_version":"1.1","success":true,"data":{"currency":"CNY","price_unit":"per_1m_tokens","models":[{"model_name":"claude-sonnet-4-5","enabled":true,"input_price":999,"output_price":999,"cache_input_price":999,"cache_create_price":999}]}}`)), Header: make(http.Header)}, nil
	})}}
	p := &service.MatureProvider{ID: 5, Revision: 3, BaseURL: "https://provider.example.com", HasCredential: true}
	out := h.checkMatureProviderPricing(context.Background(), p)
	require.Equal(t, 1, calls)
	require.Equal(t, "mismatch", out.Status)
	require.Equal(t, 1, out.Mismatched)
	require.Equal(t, int64(3), out.ProviderRevision)
	require.Empty(t, out.Reason)
	require.Equal(t, int64(3), p.Revision)
}

func TestProviderPricingRejectsRedirectsAndInvalidPayloads(t *testing.T) {
	for _, tc := range []struct {
		name         string
		status       int
		body, reason string
	}{
		{"redirect", 302, "", "unsupported"},
		{"not found", 404, "", "unsupported"},
		{"html", 200, "<html>Login</html>", "invalid_document"},
		{"too large", 200, strings.Repeat("x", providerPricingMaxBytes+1), "invalid_document"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			h := &ChannelHandler{billingService: service.NewBillingService(&config.Config{}, nil), providerClient: &http.Client{Transport: pricingRoundTripper(func(*http.Request) (*http.Response, error) {
				calls++
				return &http.Response{StatusCode: tc.status, Header: http.Header{"Location": []string{"https://other.example.com/"}}, Body: io.NopCloser(strings.NewReader(tc.body))}, nil
			})}}
			out := h.checkMatureProviderPricing(context.Background(), &service.MatureProvider{BaseURL: "https://provider.example.com"})
			require.Equal(t, 1, calls)
			require.Equal(t, "unknown", out.Status)
			require.Equal(t, tc.reason, out.Reason)
		})
	}
}
