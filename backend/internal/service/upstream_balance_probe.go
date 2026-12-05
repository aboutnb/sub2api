package service

import (
	"strings"
	"time"
	"unicode"
)

// UpstreamBalanceSnapshot is the upstream balance read from GET /v1/usage. It
// is stored inside UpstreamBillingProbeSnapshot, so every path that drops the
// probe snapshot when the account's key, base URL or proxy changes drops the
// balance with it. Status reuses the probe status values and is tracked apart
// from the rate status because either endpoint can be missing on its own.
type UpstreamBalanceSnapshot struct {
	Status        string         `json:"status"`
	Data          map[string]any `json:"data,omitempty"`
	ReceivedAt    *time.Time     `json:"received_at,omitempty"`
	FreshUntil    *time.Time     `json:"fresh_until,omitempty"`
	LastAttemptAt time.Time      `json:"last_attempt_at"`
	HTTPStatus    int            `json:"http_status,omitempty"`
	LastError     string         `json:"last_error,omitempty"`
}

// sanitizeUpstreamBalanceText keeps an upstream-chosen display name printable:
// control and format characters (including bidi overrides) are removed and the
// result is capped at maxRunes.
func sanitizeUpstreamBalanceText(value string, maxRunes int) string {
	kept := make([]rune, 0, maxRunes)
	for _, r := range strings.TrimSpace(value) {
		if r == unicode.ReplacementChar || unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			continue
		}
		if len(kept) == maxRunes {
			break
		}
		kept = append(kept, r)
	}
	return strings.TrimSpace(string(kept))
}
