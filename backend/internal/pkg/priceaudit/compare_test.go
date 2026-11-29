package priceaudit

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

func number(v float64) *float64 { return &v }

func TestComparePublishedPrices(t *testing.T) {
	for _, tc := range []struct {
		name, currency, unit string
		input, output        any
		local                Prices
		found                bool
		status, reason       string
	}{
		{"equal", "CNY", "per_1m_tokens", 1.0, 2.0, Prices{Input: number(1e-6), Output: number(2e-6)}, true, "match", ""},
		{"unit normalization", "CNY", "per_1k_tokens", .001, .002, Prices{Input: number(1e-6), Output: number(2e-6)}, true, "match", ""},
		{"per token", "CNY", "per_token", 1e-6, 2e-6, Prices{Input: number(1e-6), Output: number(2e-6)}, true, "match", ""},
		{"higher", "CNY", "per_1m_tokens", 2.0, 2.0, Prices{Input: number(1e-6), Output: number(2e-6)}, true, "mismatch", ""},
		{"lower", "CNY", "per_1m_tokens", .5, 2.0, Prices{Input: number(1e-6), Output: number(2e-6)}, true, "mismatch", ""},
		{"free", "CNY", "per_1m_tokens", 0.0, 0.0, Prices{Input: number(0), Output: number(0)}, true, "match", ""},
		{"tiny nonzero", "CNY", "per_1m_tokens", 1e-20, 0.0, Prices{Input: number(0), Output: number(0)}, true, "mismatch", ""},
		{"different currencies", "USD", "per_1m_tokens", 1.0, 2.0, Prices{}, true, "unknown", "currency_mismatch"},
		{"missing currency", "", "per_1m_tokens", 1.0, 2.0, Prices{}, true, "unknown", "currency_mismatch"},
		{"different basis", "CNY", "per_image", 1.0, 2.0, Prices{}, true, "unknown", "unsupported_unit"},
		{"no default", "CNY", "per_1m_tokens", 1.0, 2.0, Prices{}, false, "unknown", "default_unavailable"},
		{"missing upstream", "CNY", "per_1m_tokens", nil, 2.0, Prices{Input: number(1e-6), Output: number(2e-6)}, true, "unknown", "missing_price"},
		{"missing default", "CNY", "per_1m_tokens", 1.0, 2.0, Prices{Input: number(1e-6)}, true, "unknown", "missing_price"},
		{"invalid local", "CNY", "per_1m_tokens", 1.0, 2.0, Prices{Input: number(math.NaN()), Output: number(2e-6)}, true, "unknown", "invalid_price"},
		{"negative", "CNY", "per_1m_tokens", -1.0, 2.0, Prices{Input: number(1e-6), Output: number(2e-6)}, true, "unknown", "invalid_price"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body, err := json.Marshal(map[string]any{"schema_version": "1.1", "success": true, "data": map[string]any{"currency": tc.currency, "price_unit": tc.unit, "models": []any{map[string]any{"model_name": "model-a", "enabled": true, "input_price": tc.input, "output_price": tc.output}}}})
			require.NoError(t, err)
			r, err := Compare(body, "CNY", func(model string) (Prices, bool) { require.Equal(t, "model-a", model); return tc.local, tc.found })
			require.NoError(t, err)
			require.Equal(t, tc.status, r.Status)
			require.Equal(t, tc.reason, r.Models[0].Reason)
			if tc.status == "mismatch" {
				require.Len(t, r.Models[0].Differences, 1)
			}
		})
	}
}

func TestCompareCacheDimensionsAndPartialMismatch(t *testing.T) {
	body := []byte(`{"schema_version":"1.1","success":true,"data":{"currency":"CNY","price_unit":"per_1m_tokens","models":[{"model_name":"model-a","group_name":"retail","enabled":true,"input_price":1,"output_price":2,"cache_input_price":0.5,"cache_create_price":3,"cache_create_price_1h":4}]}}`)
	r, err := Compare(body, "CNY", func(string) (Prices, bool) {
		return Prices{Input: number(1e-6), Output: number(2e-6), CacheRead: number(.1e-6), CacheWrite: number(1e-6)}, true
	})
	require.NoError(t, err)
	require.Equal(t, "mismatch", r.Status)
	require.Equal(t, "missing_price", r.Models[0].Reason)
	require.Equal(t, "retail", r.Models[0].Group)
	require.Len(t, r.Models[0].Differences, 2)
	require.Equal(t, "cache_read", r.Models[0].Differences[0].Field)
	require.InDelta(t, .1, r.Models[0].Differences[0].Default, 1e-15)
	require.Equal(t, .5, r.Models[0].Differences[0].Upstream)
	require.Equal(t, Difference{Field: "cache_write", Default: 1, Upstream: 3}, r.Models[0].Differences[1])
}

func TestCompareRejectsUnsupportedAndDuplicateDocuments(t *testing.T) {
	lookup := func(string) (Prices, bool) { return Prices{}, false }
	for _, raw := range []string{
		`{}`,
		`{"schema_version":"9","success":true}`,
		`{"schema_version":"1.1","success":false}`,
		`{"schema_version":"1.1","success":true,"data":{"models":[{"model_name":"a"},{"model_name":"a"}]}}`,
		`{"schema_version":"1.1","success":true,"data":{"models":[{}]}}`,
	} {
		_, err := Compare([]byte(raw), "CNY", lookup)
		require.Error(t, err)
	}
	models := make([]map[string]any, MaxModels+1)
	body, _ := json.Marshal(map[string]any{"schema_version": "1.1", "success": true, "data": map[string]any{"models": models}})
	_, err := Compare(body, "CNY", lookup)
	require.Error(t, err)
	for _, raw := range []string{
		`{"schema_version":"1.1","success":true,"data":{"models":[]}}`,
		`{"schema_version":"1.1","success":true,"data":{"models":[{"model_name":"a","enabled":false}]}}`,
		`{"schema_version":"1.1","success":true,"data":{"models":[{"model_name":"a"}]}}`,
	} {
		r, err := Compare([]byte(raw), "CNY", lookup)
		require.NoError(t, err)
		require.Equal(t, "unknown", r.Status)
	}
}
