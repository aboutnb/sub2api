package repository

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/upstreamstats"
	"github.com/stretchr/testify/require"
)

func TestHTTPUpstreamExcludesOnlyConfirmedRefusal(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	defer server.Close()
	client := NewHTTPUpstream(nil)
	id := time.Now().UnixNano()
	since := time.Now()
	var responses []*http.Response
	for i := 0; i < 2; i++ {
		req, err := http.NewRequestWithContext(t.Context(), "POST", server.URL+"/v1/responses", strings.NewReader("{}"))
		require.NoError(t, err)
		resp, err := client.Do(req, "", id, 1)
		require.NoError(t, err)
		require.NoError(t, resp.Body.Close())
		responses = append(responses, resp)
	}
	upstreamstats.ExcludeRefusal(responses[0])
	upstreamstats.ExcludeRefusal(responses[0])
	stats := upstreamstats.Default.Snapshot([]int64{id}, since, time.Now())[id]
	require.Equal(t, int64(1), stats.Total)
	require.Equal(t, int64(1), stats.Failures)
}

func TestHTTPUpstreamRecordsAccountInferenceResponses(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-QA-Failure") != "" {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	client := NewHTTPUpstream(nil)
	accountID := time.Now().UnixNano()
	since := time.Now()
	for _, call := range []struct{ method, path, fail string }{
		{http.MethodPost, "/v1/responses", ""},
		{http.MethodPost, "/v1/chat/completions", "yes"},
		{http.MethodGet, "/v1/models", ""},
	} {
		req, err := http.NewRequestWithContext(t.Context(), call.method, server.URL+call.path, strings.NewReader("{}"))
		require.NoError(t, err)
		req.Header.Set("X-QA-Failure", call.fail)
		resp, err := client.Do(req, "", accountID, 1)
		require.NoError(t, err)
		require.NoError(t, resp.Body.Close())
	}
	evidence := upstreamstats.Default.Snapshot([]int64{accountID}, since, time.Now())[accountID]
	require.Equal(t, int64(2), evidence.Total)
	require.Equal(t, int64(1), evidence.Failures)
	require.Equal(t, int64(1), evidence.RateLimited)
	require.NotNil(t, evidence.Percent)
	require.Equal(t, 50.0, *evidence.Percent)
}
