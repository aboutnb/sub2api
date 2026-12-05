package repository

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/mihomo"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestAstraRuntimeRotatesFailedNodeAndReleasesLease(t *testing.T) {
	cfg := &config.Config{}
	cfg.Gateway.CodexGatewayPin = config.CodexGatewayPinConfig{
		Enabled: true, RotateNodes: true, SourceAccountIDs: []int64{1}, TargetAccountIDs: []int64{2}, MaxNodeAttempts: 2,
	}
	upstream := NewRoutingHTTPUpstream(cfg)
	runtime, ok := upstream.(*astraRoutingUpstream)
	require.True(t, ok)
	runtime.listNodes = func() ([]mihomo.AstraNode, error) {
		return []mihomo.AstraNode{{Identity: "failed"}, {Identity: "healthy"}}, nil
	}
	pins, releases := 0, 0
	runtime.pinNode = func(_ context.Context, node mihomo.AstraNode) (string, func(), error) {
		pins++
		return "http://127.0.0.1:18080", func() { releases++ }, nil
	}
	runtime.SetAstraGatewayPreparer(func(ctx context.Context, id int64) error {
		egress, ok := ctx.Value(astraSourceEgressKey{}).(astraSourceEgress)
		require.True(t, ok)
		if egress.node.Identity == "failed" {
			return errors.New("synthetic probe failure")
		}
		runtime.current(ctx).recordSource(id, time.Now(), &codexGatewayRoute{
			node: egress.node, proxy: egress.proxy,
			cookie:  http.Cookie{Name: "__oailb", Value: "synthetic-route", Path: "/"},
			expires: time.Now().Add(time.Minute),
		}, true)
		return nil
	})
	require.NoError(t, runtime.PrepareAstraGateway(context.Background()))
	require.Equal(t, 2, pins)
	require.Equal(t, 2, releases)
	pool := runtime.current(context.Background())
	require.Equal(t, "healthy", pool.routes[1].node.Identity)
}

func TestAstraProductionRuntimeWiring(t *testing.T) {
	cfg := &config.Config{}
	upstream := NewRoutingHTTPUpstream(cfg)
	runtime, ok := upstream.(*astraRoutingUpstream)
	require.True(t, ok)
	require.Nil(t, runtime.preparer)
	service.NewAccountTestService(nil, nil, nil, nil, nil, upstream, cfg, nil)
	require.NotNil(t, runtime.preparer, "management must register the source preparer")
	require.NotNil(t, runtime.historyRecorder)
	service.NewOpenAIGatewayService(nil, nil, nil, nil, nil, nil, nil, cfg,
		nil, nil, nil, nil, nil, upstream, nil, nil, nil, nil, nil, nil, nil, nil)
	require.NotNil(t, runtime.tickets, "the shared transport must preserve unified ticket routing")
	require.ErrorContains(t, runtime.PrepareAstraGateway(context.Background()), "cookie_pool_disabled")

	// Settings are loaded dynamically; no process restart or transport rebuild.
	cfg.SetAstraRoutingLoader(func(context.Context) config.AstraRoutingSettings {
		return config.AstraRoutingSettings{CookiePool: config.CodexGatewayPinConfig{
			Enabled: true, RotateNodes: true, SourceAccountIDs: []int64{1}, TargetAccountIDs: []int64{2},
		}}
	})
	called := false
	runtime.listNodes = func() ([]mihomo.AstraNode, error) { called = true; return nil, nil }
	require.ErrorContains(t, runtime.PrepareAstraGateway(context.Background()), "astra_rotation_no_nodes")
	require.True(t, called, "preparation must reach node rotation")
}

func TestAstraRuntimeSourcePreparationAndSettingsRevision(t *testing.T) {
	cfg := &config.Config{}
	settings := config.AstraRoutingSettings{Revision: "first", CookiePool: config.CodexGatewayPinConfig{
		Enabled: true, SourceAccountIDs: []int64{1}, TargetAccountIDs: []int64{2},
	}}
	cfg.SetAstraRoutingLoader(func(context.Context) config.AstraRoutingSettings { return settings })
	upstream := NewRoutingHTTPUpstream(cfg)
	runtime, ok := upstream.(*astraRoutingUpstream)
	require.True(t, ok)
	calls := 0
	runtime.SetAstraGatewayPreparer(func(ctx context.Context, id int64) error {
		calls++
		require.Equal(t, int64(1), id)
		pool := runtime.current(ctx)
		pool.recordSource(id, time.Now(), &codexGatewayRoute{
			cookie:  http.Cookie{Name: "__oailb", Value: "synthetic-route", Path: "/"},
			expires: time.Now().Add(10 * time.Minute),
		}, true)
		return nil
	})
	require.NoError(t, runtime.PrepareAstraGateway(context.Background()))
	require.NoError(t, runtime.PrepareAstraGateway(context.Background()))
	require.Equal(t, 1, calls)
	oldPool := runtime.current(context.Background())
	settings.CookiePool.TargetAccountIDs = []int64{3}
	settings.Revision = "second"
	require.NotSame(t, oldPool, runtime.current(context.Background()))
	require.NoError(t, runtime.PrepareAstraGateway(context.Background()))
	require.Equal(t, 2, calls, "configuration changes must not reuse the stale pool")
}

func TestAstraDisabledPreservesHTTPTransport(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "Bearer synthetic-key", r.Header.Get("Authorization"))
		require.Equal(t, "own-cookie", r.Header.Get("Cookie"))
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte("ordinary-response"))
	}))
	defer server.Close()
	cfg := &config.Config{}
	cfg.Security.URLAllowlist.AllowPrivateHosts = true
	upstream := NewRoutingHTTPUpstream(cfg)
	for _, tls := range []bool{false, true} {
		req, err := http.NewRequest("POST", server.URL+"/v1/responses", nil)
		require.NoError(t, err)
		req.Header.Set("Authorization", "Bearer synthetic-key")
		req.Header.Set("Cookie", "own-cookie")
		var response *http.Response
		if tls {
			response, err = upstream.DoWithTLS(req, "", 1, 1, nil)
		} else {
			response, err = upstream.Do(req, "", 1, 1)
		}
		require.NoError(t, err)
		body, err := io.ReadAll(response.Body)
		require.NoError(t, response.Body.Close())
		require.NoError(t, err)
		require.Equal(t, http.StatusAccepted, response.StatusCode)
		require.Equal(t, "ordinary-response", string(body))
	}
}
