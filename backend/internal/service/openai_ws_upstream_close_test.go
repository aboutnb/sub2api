package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"

	coderws "github.com/coder/websocket"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestUpstreamCloseAttributionIgnoresNonCloseErrors(t *testing.T) {
	c := &gin.Context{}
	markOpenAIWSUpstreamClose(c, errors.New("read timeout"))
	_, ok := GetOpsStreamError(c)
	require.False(t, ok)
}

func TestRelayErrorTextOmitsPeerReason(t *testing.T) {
	err := fmt.Errorf("read failed: %w", coderws.CloseError{Code: coderws.StatusInternalError, Reason: "secret task"})
	require.Equal(t, "websocket closed (code=1011)", relayErrorText(err))
	require.Equal(t, "timeout", relayErrorText(errors.New("timeout")))
}

func TestPassthroughLifecycle_UpstreamCloseIsAttributedWithoutPeerSecrets(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range []struct {
		name, reason, code string
		status             int
	}{
		{"generic", "private task text and token=secret", "upstream_websocket_closed", 502},
		{"owner", "encrypted_agent_recovery_owner_unavailable: private task", "encrypted_agent_recovery_owner_unavailable", 409},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			upstream := newStagedPassthroughConn()
			svc := newPassthroughLifecycleService(passthroughLifecycleConfig(), upstream)
			observed := make(chan OpsStreamError, 1)
			server, serverErr := startPassthroughLifecycleServerWithHooks(t, ctx, svc, passthroughLifecycleAccount(), func(c *gin.Context) *OpenAIWSIngressHooks {
				return &OpenAIWSIngressHooks{AfterTurn: func(_ int, _ *OpenAIForwardResult, err error) {
					if err != nil {
						value, _ := GetOpsStreamError(c)
						observed <- value
					}
				}}
			})
			defer server.Close()
			client := dialPassthroughLifecycleClient(t, server)
			defer func() { _ = client.CloseNow() }()
			_ = requirePassthroughUpstreamWrite(t, upstream, time.Second)
			upstream.Fail(coderws.CloseError{Code: coderws.StatusInternalError, Reason: tc.reason})
			_, closeErr := readPassthroughLifecycleFrame(t, client, 3*time.Second)
			require.Error(t, closeErr)
			select {
			case err := <-serverErr:
				require.Error(t, err)
			case <-time.After(3 * time.Second):
				t.Fatal("relay did not stop")
			}
			select {
			case value := <-observed:
				require.Equal(t, tc.code, value.Code)
				require.Equal(t, tc.status, value.IntendedStatus)
				require.NotNil(t, value.UpstreamWSFailure)
				require.Equal(t, "read_upstream", value.UpstreamWSFailure.Phase)
				require.Equal(t, int(coderws.StatusInternalError), value.UpstreamWSFailure.CloseCode)
				encoded, err := json.Marshal(value)
				require.NoError(t, err)
				require.NotContains(t, string(encoded), "private task")
				require.NotContains(t, string(encoded), "secret")
			case <-time.After(time.Second):
				t.Fatal("missing failure hook")
			}
		})
	}
}
