package service

import (
	"context"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/mihomo"
)

var boundCodexTicketForeignIdentityHeaders = []string{
	"session-id",
	"conversation_id",
	"installation_id",
	"x-codex-installation-id",
	"thread_id",
	"thread-id",
	"turn_id",
	"turn-id",
	"window_id",
	"x-codex-window-id",
	"x-client-request-id",
	"x-codex-turn-metadata",
}

// Harvest probes never send these. Conversation / WS inject them after the
// probe identity is already locked into the 292.
var boundCodexTicketHarvestStrippedHeaders = []string{
	"x-codex-beta-features",
	openAICodexRoutingHintHeader,
	"accept-language",
	responsesLiteHeaderKey,
}

func restoreBoundCodexTicketHarvestIdentity(h http.Header, ticket *openAICodexTicket) {
	if h == nil || ticket == nil {
		return
	}
	if ticket.Length == 780 {
		h.Del(responsesLiteHeaderKey)
		if codexTicketCookiesFresh(ticket, time.Now()) {
			h.Set("Cookie", strings.Join(ticket.HarvestCookies, "; "))
		} else {
			h.Del("Cookie")
		}
		return
	}
	prevBeta := strings.TrimSpace(h.Get("OpenAI-Beta"))
	if session := harvestTicketSessionID(ticket); session != "" {
		h.Set("session_id", session)
	}
	if codexTicketCookiesFresh(ticket, time.Now()) {
		h.Set("Cookie", strings.Join(ticket.HarvestCookies, "; "))
	} else {
		h.Del("Cookie")
	}
	for _, key := range boundCodexTicketForeignIdentityHeaders {
		h.Del(key)
	}
	for _, key := range boundCodexTicketHarvestStrippedHeaders {
		h.Del(key)
	}
	applyOpenAICodexTicketHarvestIdentity(h, ticket.Model)
	for _, key := range boundCodexTicketHarvestStrippedHeaders {
		h.Del(key)
	}
	if ticket.HarvestLite {
		h.Set(responsesLiteHeaderKey, "true")
	}
	if prevBeta == openAIWSBetaV1Value || prevBeta == openAIWSBetaV2Value {
		h.Set("OpenAI-Beta", prevBeta)
	}
}

func openAIAccountProxyURL(account *Account) string {
	if account != nil && account.ProxyID != nil && account.Proxy != nil {
		return account.Proxy.URL()
	}
	return ""
}

func (s *OpenAIGatewayService) loadCodexTicketDirectedSidecar(ctx context.Context, proxyURL string) (*mihomo.DirectedSidecar, error) {
	dataDir := os.Getenv("DATA_DIR")
	seen := map[string]bool{}
	var last error
	for _, candidate := range []string{proxyURL, s.openAICodexTicketHarvestFixedProxyURL(ctx)} {
		candidate = strings.TrimSpace(candidate)
		if candidate == "" || seen[candidate] {
			continue
		}
		seen[candidate] = true
		sidecar, err := mihomo.LoadDirectedSidecar(dataDir, candidate)
		if err == nil {
			return sidecar, nil
		}
		last = err
	}
	if last != nil {
		return nil, last
	}
	return nil, ErrOpenAICodexTicketUnavailable
}

// A single complete ticket determines the egress for self and reuse acquisition.
func (s *OpenAIGatewayService) pinStoredCodexTicketEgress(ctx context.Context, ticket *openAICodexTicket, proxyURL string) (string, func(), error) {
	noop := func() {}
	pinned := strings.TrimSpace(ticket.HarvestProxyURL)
	if pinned == "" {
		pinned = s.openAICodexTicketHarvestFixedProxyURL(ctx)
	}
	if pinned == "" {
		return proxyURL, noop, nil
	}
	if strings.TrimSpace(ticket.HarvestNodeID) == "" && strings.TrimSpace(ticket.HarvestNodeName) == "" {
		return pinned, noop, nil
	}
	if ticket.HarvestNodeProvider == "managed" {
		proxy, release, err := mihomo.PinNode(ctx, ticket.HarvestNodeID)
		if err != nil {
			return "", noop, ErrOpenAICodexTicketUnavailable
		}
		return proxy, release, nil
	}
	sidecar, err := s.loadCodexTicketDirectedSidecar(ctx, pinned)
	if err != nil {
		return "", noop, ErrOpenAICodexTicketUnavailable
	}
	node, ok := sidecar.Lookup(ctx, ticket.HarvestNodeID, ticket.HarvestNodeName)
	if !ok {
		return "", noop, ErrOpenAICodexTicketUnavailable
	}
	release, err := sidecar.Acquire(ctx, node)
	if err != nil {
		return "", noop, ErrOpenAICodexTicketUnavailable
	}
	recordCodexHarvestNode(node.Name, "Selector", 0)
	return sidecar.ProxyURL, release, nil
}
