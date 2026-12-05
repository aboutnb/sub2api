//go:build unit

package service

import (
	"context"
	"testing"
	"time"

	coderws "github.com/coder/websocket"
	"github.com/stretchr/testify/require"
)

func TestPassthroughAdmissionRejectsDisabledAccountNextTurn(t *testing.T) {
	ctx, cancel := context.WithCancelCause(context.Background())
	defer cancel(context.Canceled)
	upstream := newStagedPassthroughConn()
	account := passthroughLifecycleAccount()
	repo := &wsAdmissionRuntimeRepository{latest: account}
	svc := newPassthroughLifecycleService(passthroughLifecycleConfig(), upstream)
	svc.accountRepo = repo
	svc.requireLatestTurnAdmission = true
	server, done := startPassthroughLifecycleServer(t, ctx, svc, account)
	defer server.Close()
	client := dialPassthroughLifecycleClient(t, server)
	defer client.CloseNow()
	requirePassthroughUpstreamWrite(t, upstream, time.Second)
	upstream.Send(`{"type":"response.completed","response":{"id":"resp_first","model":"gpt-5.1","usage":{"input_tokens":1,"output_tokens":1}}}`)
	_, err := readPassthroughLifecycleFrame(t, client, time.Second)
	require.NoError(t, err)
	latest := *account
	latest.Schedulable = false
	repo.mu.Lock()
	repo.latest = &latest
	repo.mu.Unlock()
	writeCtx, cancelWrite := context.WithTimeout(ctx, time.Second)
	defer cancelWrite()
	require.NoError(t, client.Write(writeCtx, coderws.MessageText, []byte(`{"type":"response.create","model":"gpt-5.1","input":"next task"}`)))
	select {
	case err := <-done:
		require.ErrorContains(t, err, "account_ineligible")
	case <-time.After(3 * time.Second):
		t.Fatal("disabled account did not terminate passthrough")
	}
	select {
	case <-upstream.writes:
		t.Fatal("disabled account received another generation")
	default:
	}
}
