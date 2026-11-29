package service

import (
	"context"
	"errors"
	"github.com/stretchr/testify/require"
	"testing"
)

type rotationVerificationCache struct {
	APIKeyCache
	allowed bool
	err     error
}

func (c rotationVerificationCache) AllowAPIKeyRotationAttempt(context.Context, int64) (bool, error) {
	return c.allowed, c.err
}
func (c rotationVerificationCache) ConsumeAPIKeyRotationCode(context.Context, int64, string) (bool, error) {
	return c.allowed, c.err
}

func TestAPIKeyRotationVerificationFailsClosed(t *testing.T) {
	for _, cache := range []APIKeyCache{nil, rotationVerificationCache{}, rotationVerificationCache{allowed: true, err: errors.New("redis unavailable")}} {
		s := &APIKeyService{cache: cache}
		require.Error(t, s.CheckRotationVerificationBudget(context.Background(), 7))
		require.Error(t, s.ConsumeRotationCode(context.Background(), 7, "123456"))
	}
	s := &APIKeyService{cache: rotationVerificationCache{allowed: true}}
	require.NoError(t, s.CheckRotationVerificationBudget(context.Background(), 7))
	require.NoError(t, s.ConsumeRotationCode(context.Background(), 7, "123456"))
}
