package config

// EffectiveTrustedProxies mirrors the HTTP ingress policy. An unset list does
// not implicitly trust loopback or container networks.
func (c ServerConfig) EffectiveTrustedProxies() []string {
	if !c.TrustedProxiesConfigured {
		return nil
	}
	return append([]string(nil), c.TrustedProxies...)
}
