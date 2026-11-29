package httpclient

import (
	"net/http"
	"strings"
)

// EvictProxyClients removes temporary proxy clients without disturbing direct
// connections or clients for other proxies. In-flight requests remain open.
func EvictProxyClients(proxyURL string) {
	proxyURL = strings.TrimSpace(proxyURL)
	if proxyURL == "" {
		return
	}
	prefix := proxyURL + "|"
	sharedClients.Range(func(key, value any) bool {
		if k, ok := key.(string); ok && strings.HasPrefix(k, prefix) {
			if sharedClients.CompareAndDelete(key, value) {
				if client, ok := value.(*http.Client); ok {
					client.CloseIdleConnections()
				}
			}
		}
		return true
	})
}
