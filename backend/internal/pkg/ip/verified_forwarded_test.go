package ip

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestVerifiedForwardingRequiresValidServerContext(t *testing.T) {
	for _, value := range []string{"", "unknown", "evil.example", "198.51.100.4, 203.0.113.2"} {
		t.Run(value, func(t *testing.T) {
			c, engine := gin.CreateTestContext(httptest.NewRecorder())
			require.NoError(t, engine.SetTrustedProxies(nil))
			c.Request = httptest.NewRequest("GET", "/", nil)
			c.Request.RemoteAddr = "192.0.2.1:1234"
			c.Request.Header.Set(verifiedForwardedIPKey, "203.0.113.2")
			SetVerifiedForwardedIP(c, value)
			require.Equal(t, "192.0.2.1", GetTrustedClientIP(c))
		})
	}
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	SetVerifiedForwardedIP(c, "2001:db8::2")
	require.Equal(t, "2001:db8::2", GetTrustedClientIP(c))
	require.Equal(t, "2001:db8::2", GetClientIP(c))
	SetVerifiedForwardedIP(nil, "192.0.2.1")
}
