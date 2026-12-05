package service

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestCredentialGuardUsesCurrentUpstreamInsteadOfModelCache(t *testing.T) {
	for _, tc := range []struct {
		name   string
		warm   bool
		stale  bool
		status int
		want   string
	}{
		{"fresh cache cannot mask revoked credential", true, false, 401, AccountTokenGuardV2ProbeAuth},
		{"stale cache cannot mask revoked credential", true, true, 401, AccountTokenGuardV2ProbeAuth},
		{"fresh cache cannot mask unavailable upstream", true, false, 503, AccountTokenGuardV2ProbeTransient},
		{"not modified is not credential evidence", true, false, 304, AccountTokenGuardV2ProbeTransient},
		{"current valid credential", true, false, 200, AccountTokenGuardV2ProbeOK},
		{"cold valid credential", false, false, 200, AccountTokenGuardV2ProbeOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls, status atomic.Int32
			status.Store(http.StatusOK)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				if r.Header.Get("If-None-Match") != "" {
					t.Error("credential probe must request a current body, not revalidate cached evidence")
				}
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("ETag", `"probe"`)
				w.WriteHeader(int(status.Load()))
				if status.Load() == http.StatusOK {
					_, _ = fmt.Fprint(w, `{"models":[{"slug":"probe-model"}]}`)
				} else if status.Load() != http.StatusNotModified {
					_, _ = fmt.Fprint(w, `{}`)
				}
			}))
			defer server.Close()
			originalURL := chatgptCodexModelsURL
			chatgptCodexModelsURL = server.URL
			defer func() { chatgptCodexModelsURL = originalURL }()
			svc := &OpenAIGatewayService{}
			account := newCodexModelsTestAccount()
			if tc.warm {
				_, err := svc.fetchNativeCodexModelsManifest(context.Background(), account, CodexCanonicalClientVersion(), "")
				require.NoError(t, err)
				if tc.stale {
					svc.openAIModelsCache.mu.Lock()
					for key, entry := range svc.openAIModelsCache.entries {
						entry.expiresAt = time.Now().Add(-time.Second)
						svc.openAIModelsCache.entries[key] = entry
					}
					svc.openAIModelsCache.mu.Unlock()
				}
			}
			status.Store(int32(tc.status))
			guard := &AccountTokenGuardV2Service{prober: svc}
			result, _ := guard.probeAccount(context.Background(), account)
			require.Equal(t, tc.want, result)
			wantCalls := int32(1)
			if tc.warm {
				wantCalls++
			}
			require.Equal(t, wantCalls, calls.Load())
			before := calls.Load()
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			_, err := svc.FetchOpenAIModelsListFresh(ctx, account)
			require.ErrorIs(t, err, context.Canceled)
			require.Equal(t, before, calls.Load(), "cancelled probes must not submit a request")
		})
	}
}
