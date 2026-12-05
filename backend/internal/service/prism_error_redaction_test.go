package service

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPrismForwardErrorOnlyExposesOwnedCodes(t *testing.T) {
	for _, tc := range []struct {
		name string
		body string
		want string
	}{
		{"known", `{"error":{"type":"prism_busy","message":"secret-token and private prompt"}}`, "prism adapter returned HTTP 422 (prism_busy)"},
		{"unknown", `{"error":{"type":"secret-token","message":"private prompt"}}`, "prism adapter returned HTTP 422"},
		{"invalid", `secret-token and private prompt`, "prism adapter returned HTTP 422"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := prismBrowserForwardError(http.StatusUnprocessableEntity, []byte(tc.body))
			require.EqualError(t, err, tc.want)
		})
	}
}
