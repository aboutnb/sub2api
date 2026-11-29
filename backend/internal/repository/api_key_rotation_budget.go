package repository

import (
	"context"
	"fmt"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"time"
)

// Separate, shared budget; successful password checks do not reset it.
func (c *apiKeyCache) AllowAPIKeyRotationAttempt(ctx context.Context, userID int64) (bool, error) {
	n, err := c.rdb.Eval(ctx, `local n = redis.call('INCR', KEYS[1]); if n == 1 then redis.call('EXPIRE', KEYS[1], 600) end; return n`, []string{fmt.Sprintf("apikey:rotation_verify:%d", userID)}).Int64()
	return n <= 10, err
}

func (c *apiKeyCache) ConsumeAPIKeyRotationCode(ctx context.Context, userID int64, code string) (bool, error) {
	return c.rdb.SetNX(ctx, fmt.Sprintf("apikey:rotation_code:%d:%s", userID, service.HashAPIKey(code)), "1", 2*time.Minute).Result()
}
