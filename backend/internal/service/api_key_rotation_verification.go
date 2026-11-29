package service

import (
	"context"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

func (s *APIKeyService) CheckRotationVerificationBudget(ctx context.Context, userID int64) error {
	limiter, ok := s.cache.(interface {
		AllowAPIKeyRotationAttempt(context.Context, int64) (bool, error)
	})
	if !ok {
		return infraerrors.ServiceUnavailable("KEY_VERIFICATION_UNAVAILABLE", "Key verification unavailable")
	}
	allowed, err := limiter.AllowAPIKeyRotationAttempt(ctx, userID)
	if err != nil {
		return infraerrors.ServiceUnavailable("KEY_VERIFICATION_UNAVAILABLE", "Key verification unavailable")
	}
	if !allowed {
		return infraerrors.TooManyRequests("KEY_VERIFICATION_RATE_LIMITED", "Too many verification attempts; retry after 10 minutes")
	}
	return nil
}

func (s *APIKeyService) ConsumeRotationCode(ctx context.Context, userID int64, code string) error {
	cache, ok := s.cache.(interface {
		ConsumeAPIKeyRotationCode(context.Context, int64, string) (bool, error)
	})
	if !ok {
		return infraerrors.ServiceUnavailable("KEY_VERIFICATION_UNAVAILABLE", "Key verification unavailable")
	}
	accepted, err := cache.ConsumeAPIKeyRotationCode(ctx, userID, code)
	if err != nil {
		return infraerrors.ServiceUnavailable("KEY_VERIFICATION_UNAVAILABLE", "Key verification unavailable")
	}
	if !accepted {
		return infraerrors.Forbidden("KEY_VERIFICATION_REPLAY", "Verification code already used; wait for a new code")
	}
	return nil
}
