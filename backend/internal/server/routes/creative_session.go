package routes

import "context"

func invalidateCreativeSession(ctx context.Context, routes imageStudioPromptRouter, keyID int64) {
	if cache, ok := routes.(interface{ InvalidateCreativeSession(context.Context, int64) }); ok {
		cache.InvalidateCreativeSession(ctx, keyID)
	}
}
