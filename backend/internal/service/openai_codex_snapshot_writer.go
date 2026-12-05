package service

import (
	"context"
	"time"
)

// Production repositories implement the shared, atomic observation CAS and
// return a cache publication error even if the database write already committed.
// In-memory/non-persistent adapters can retain the basic UpdateExtra contract.
type CodexUsageSnapshotRepository interface {
	UpdateCodexUsageSnapshot(context.Context, int64, map[string]any) (bool, error)
}

func codexUpdatesTime(updates map[string]any) time.Time {
	stamp, _ := updates["codex_usage_updated_at"].(string)
	parsed, _ := time.Parse(time.RFC3339Nano, stamp)
	return parsed
}

func persistCodexUsageUpdates(ctx context.Context, repo AccountRepository, id int64, updates map[string]any) (bool, error) {
	if writer, ok := repo.(CodexUsageSnapshotRepository); ok {
		return writer.UpdateCodexUsageSnapshot(ctx, id, updates)
	}
	if err := repo.UpdateExtra(ctx, id, updates); err != nil {
		return false, err
	}
	return true, nil
}
