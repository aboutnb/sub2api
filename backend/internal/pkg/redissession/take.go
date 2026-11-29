package redissession

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/redis/go-redis/v9"
)

// Lua supports older Redis deployments as well as atomic consumption across
// replicas. Invalid JSON is consumed too, preventing repeated replay attempts.
var takeSessionScript = redis.NewScript("local v=redis.call('GET',KEYS[1]); if v then redis.call('DEL',KEYS[1]) end; return v")

func (s *Store) Take(ctx context.Context, id string, dest any) (bool, error) {
	if s == nil || s.rdb == nil {
		return false, ErrNotConfigured
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return false, nil
	}
	if ctx == nil {
		ctx = context.Background()
	}
	raw, err := takeSessionScript.Run(ctx, s.rdb, []string{s.dataKey(id)}).Text()
	if errors.Is(err, redis.Nil) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if err := json.Unmarshal([]byte(raw), dest); err != nil {
		return false, err
	}
	return true, nil
}
