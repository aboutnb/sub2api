package service

import (
	"context"
	"strings"
)

type accountPlatformChangeKey struct{}

// WithAccountPlatformChange carries the validated platform transition through
// the transaction to the repository's metadata merge.
func WithAccountPlatformChange(ctx context.Context) context.Context {
	return context.WithValue(ctx, accountPlatformChangeKey{}, true)
}

// AccountPlatformChanging marks an explicit admin platform edit. Repository
// merges must discard the old platform's runtime metadata after taking the lock.
func AccountPlatformChanging(ctx context.Context) bool {
	changed, _ := ctx.Value(accountPlatformChangeKey{}).(bool)
	return changed
}

// AccountPlatformPortableExtra retains account-wide costs and quota accounting.
// Protocol options, model observations and provider runtime state are not portable.
func AccountPlatformPortableExtra(extra map[string]any) map[string]any {
	out := make(map[string]any)
	for key, value := range extra {
		if strings.HasPrefix(key, "quota_") || key == AccountCostMultiplierExtraKey || key == AccountCostAutoSyncExtraKey {
			out[key] = value
		}
	}
	return out
}
