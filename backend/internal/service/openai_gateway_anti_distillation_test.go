package service

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestAntiDistillationRequiresSuccessfulTextUsage(t *testing.T) {
	base := OpenAIForwardResult{Usage: OpenAIUsage{InputTokens: 2000, CacheReadKnown: true}}
	require.True(t, openAIGroupAntiDistillationUsageEligible(&base))

	tests := []struct {
		name string
		edit func(*OpenAIForwardResult)
	}{
		{"cache usage omitted but total usage known", func(r *OpenAIForwardResult) { r.Usage.CacheReadKnown = false }},
		{"empty input", func(r *OpenAIForwardResult) { r.Usage.InputTokens = 0 }},
		{"disconnected client", func(r *OpenAIForwardResult) { r.ClientDisconnect = true }},
		{"image request", func(r *OpenAIForwardResult) { r.ImageEndpoint = true }},
		{"image usage", func(r *OpenAIForwardResult) { r.Usage.ImageInputTokens = 1 }},
		{"audio request", func(r *OpenAIForwardResult) { r.AudioUsage = &AudioUsage{} }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := base
			tc.edit(&result)
			if tc.name == "cache usage omitted but total usage known" {
				require.True(t, openAIGroupAntiDistillationUsageEligible(&result))
				return
			}
			require.False(t, openAIGroupAntiDistillationUsageEligible(&result))
		})
	}
}

func TestOpenAIUsageParserDistinguishesKnownZeroCacheFromMissing(t *testing.T) {
	known, ok := openAIUsageFromGJSON(gjson.Parse(`{"input_tokens":2000,"input_tokens_details":{"cached_tokens":0}}`))
	require.True(t, ok)
	require.True(t, known.CacheReadKnown)
	require.Zero(t, known.CacheReadInputTokens)

	unknown, ok := openAIUsageFromGJSON(gjson.Parse(`{"input_tokens":2000}`))
	require.True(t, ok)
	require.False(t, unknown.CacheReadKnown)
}
