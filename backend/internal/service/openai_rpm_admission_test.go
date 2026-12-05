package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type strictRPMAdmissionStub struct {
	RPMCache
	calls   int
	id      int64
	allowed bool
	err     error
}

func (s *strictRPMAdmissionStub) TryAcquireRPM(_ context.Context, id int64, _ int) (bool, int, time.Time, error) {
	s.calls++
	s.id = id
	return s.allowed, s.calls, time.Now().Add(time.Minute), s.err
}

func TestOpenAIRPMAdmissionAtSend(t *testing.T) {
	ctx := context.Background()
	parent := int64(8)
	account := &Account{ID: 9, ParentAccountID: &parent, Platform: PlatformOpenAI, Type: AccountTypeOAuth,
		Extra: map[string]any{"base_rpm": 10}}
	cache := &strictRPMAdmissionStub{allowed: true}
	svc := &OpenAIGatewayService{rpmCache: cache}
	require.NoError(t, svc.acquireOpenAIRPMForSend(ctx, account))
	require.Equal(t, 1, cache.calls)
	require.Equal(t, parent, cache.id, "virtual children share the real upstream account budget")
	cache.allowed = false
	require.ErrorIs(t, svc.acquireOpenAIRPMForSend(ctx, account), ErrOpenAIRPMExhausted)
	require.Equal(t, 2, cache.calls, "a later send must acquire its own slot")
	cache.err = errors.New("cache unavailable")
	require.ErrorIs(t, svc.acquireOpenAIRPMForSend(ctx, account), ErrOpenAIRPMUnavailable)
	svc.rpmCache = nil
	require.ErrorIs(t, svc.acquireOpenAIRPMForSend(ctx, account), ErrOpenAIRPMUnavailable)
	account.Type = AccountTypeAPIKey
	require.NoError(t, svc.acquireOpenAIRPMForSend(ctx, account), "legacy API keys do not acquire OAuth RPM slots")
}

func TestOpenAIRPMReservationConsumedOnlyOnce(t *testing.T) {
	account := &Account{ID: 1, Platform: PlatformOpenAI, Type: AccountTypeOAuth, Extra: map[string]any{"base_rpm": 10}}
	cache := &strictRPMAdmissionStub{allowed: true}
	svc := &OpenAIGatewayService{rpmCache: cache}
	ctx := WithOpenAIRPMReservation(context.Background(), account, AccountRPMState{Enabled: true, ResetAt: time.Now().Add(time.Minute)})
	require.NoError(t, svc.acquireOpenAIRPMForSend(ctx, account))
	require.Zero(t, cache.calls)
	require.NoError(t, svc.acquireOpenAIRPMForSend(ctx, account))
	require.Equal(t, 1, cache.calls)
}
