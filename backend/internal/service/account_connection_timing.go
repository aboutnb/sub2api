package service

import (
	"context"
	"time"
)

type accountTestStartKey struct{}

// WithAccountTestTimingStart includes handler validation in the test lifetime.
func WithAccountTestTimingStart(ctx context.Context, start time.Time) context.Context {
	return context.WithValue(ctx, accountTestStartKey{}, start)
}
