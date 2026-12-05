package service

import (
	"net/http"
	"strings"
	"sync"
	"time"
)

type codexWSAnchorKey struct {
	account, apiKey int64
	scope           string
}
type codexWSAnchorEntry struct {
	connID  string
	expires time.Time
}
type codexWSAnchorStore struct {
	mu      sync.Mutex
	entries map[codexWSAnchorKey]codexWSAnchorEntry
}

func replaceCodexWSAnchorCookie(h http.Header, value string) {
	var keep []string
	for _, raw := range h.Values("Cookie") {
		for _, part := range strings.Split(raw, ";") {
			part = strings.TrimSpace(part)
			name, _, _ := strings.Cut(part, "=")
			if part != "" && strings.TrimSpace(name) != "__oailb" {
				keep = append(keep, part)
			}
		}
	}
	keep = append(keep, (&http.Cookie{Name: "__oailb", Value: value}).String())
	h.Set("Cookie", strings.Join(keep, "; "))
}
