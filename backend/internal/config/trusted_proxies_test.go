package config

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func TestEffectiveTrustedProxiesPreservesIngressPolicy(t *testing.T) {
	require.Empty(t, (ServerConfig{}).EffectiveTrustedProxies())
	require.Empty(t, (ServerConfig{TrustedProxies: []string{"127.0.0.1"}}).EffectiveTrustedProxies())
	require.Empty(t, (ServerConfig{TrustedProxiesConfigured: true}).EffectiveTrustedProxies())
	c := ServerConfig{TrustedProxiesConfigured: true, TrustedProxies: []string{"::1/128", "10.0.0.1"}}
	got := c.EffectiveTrustedProxies()
	require.Equal(t, c.TrustedProxies, got)
	got[0] = "0.0.0.0/0"
	require.Equal(t, "::1/128", c.TrustedProxies[0])
}
