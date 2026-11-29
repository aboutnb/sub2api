package repository

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/redis/go-redis/v9"
)

var _ service.StickySessionAdminCache = (*gatewayCache)(nil)

func (c *gatewayCache) scanOpenAISessionBindings(ctx context.Context, groupID int64) (map[string]int64, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	prefix := fmt.Sprintf("%s%d:openai:", stickySessionPrefix, groupID)
	out := make(map[string]int64)
	var cursor uint64
	for {
		keys, next, err := c.rdb.Scan(ctx, cursor, prefix+"*", 200).Result()
		if err != nil {
			return nil, err
		}
		filtered := keys[:0]
		for _, key := range keys {
			suffix := strings.TrimPrefix(key, prefix)
			// Nested keys are response continuation/ownership state, not routing.
			if suffix != "" && !strings.Contains(suffix, ":") {
				filtered = append(filtered, key)
			}
		}
		if len(filtered) > 0 {
			values, err := c.rdb.MGet(ctx, filtered...).Result()
			if err != nil {
				return nil, err
			}
			for i, value := range values {
				text, ok := value.(string)
				if !ok {
					continue
				}
				id, err := strconv.ParseInt(text, 10, 64)
				if err == nil && id > 0 {
					out[filtered[i]] = id
				}
			}
		}
		cursor = next
		if cursor == 0 {
			return out, nil
		}
	}
}

func (c *gatewayCache) CountStickySessionBindings(ctx context.Context, groupID int64) (map[int64]int, error) {
	bindings, err := c.scanOpenAISessionBindings(ctx, groupID)
	if err != nil {
		return nil, err
	}
	counts := make(map[int64]int)
	for _, id := range bindings {
		counts[id]++
	}
	return counts, nil
}

var deleteObservedStickyBinding = redis.NewScript(`
if redis.call('GET', KEYS[1]) == ARGV[1] then
 return redis.call('DEL', KEYS[1])
end
return 0
`)

func (c *gatewayCache) ClearStickySessionBindings(ctx context.Context, groupID int64, accountIDs map[int64]struct{}) (int, error) {
	if accountIDs != nil && len(accountIDs) == 0 {
		return 0, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	bindings, err := c.scanOpenAISessionBindings(ctx, groupID)
	if err != nil {
		return 0, err
	}
	deleted := 0
	for key, id := range bindings {
		if _, ok := accountIDs[id]; accountIDs != nil && !ok {
			continue
		}
		// A concurrent rebind to another account must survive cleanup.
		n, err := deleteObservedStickyBinding.Run(ctx, c.rdb, []string{key}, id).Int()
		if err != nil {
			return deleted, err
		}
		deleted += n
	}
	return deleted, nil
}
