package service

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func TestBillingQuoteDoesNotChangeNormalizationOrDedupFingerprint(t *testing.T) {
	for _, raw := range []float64{0, 0.00000000495, 0.00000000505, 0.000078125} {
		legacy := UsageBillingCommand{RequestID: "quote", APIKeyID: 2, UserID: 3, BalanceCost: raw, APIKeyQuotaCost: raw}
		withQuote := legacy
		quote := raw
		withQuote.QuotedActualCost = &quote
		legacy.Normalize()
		withQuote.Normalize()
		require.Equal(t, legacy.RequestFingerprint, withQuote.RequestFingerprint)
		require.Equal(t, legacy.BalanceCost, withQuote.BalanceCost)
		require.Equal(t, raw, *withQuote.QuotedActualCost)
		fingerprint := withQuote.RequestFingerprint
		withQuote.Normalize()
		require.Equal(t, fingerprint, withQuote.RequestFingerprint)
		require.Equal(t, raw, *withQuote.QuotedActualCost)
	}
}
