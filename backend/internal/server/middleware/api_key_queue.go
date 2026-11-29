package middleware

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"golang.org/x/sync/semaphore"
)

type keyAdmission struct {
	slots *semaphore.Weighted
	users int
}

// APIKeyQueue bounds active and waiting requests per authenticated key on this instance.
type APIKeyQueue struct {
	mu             sync.Mutex
	keys           map[string]*keyAdmission
	limit, waiting int
	timeout        time.Duration
}

func NewAPIKeyQueue(limit, waiting int, timeout time.Duration) *APIKeyQueue {
	return &APIKeyQueue{keys: make(map[string]*keyAdmission), limit: limit, waiting: waiting, timeout: timeout}
}

func (q *APIKeyQueue) acquire(ctx context.Context, credential string) (func(), bool) {
	release, _, accepted := q.acquireCredential(ctx, credential)
	return release, accepted
}

// acquireCredential retains only a digest rather than the raw API key.
func (q *APIKeyQueue) acquireCredential(ctx context.Context, credential string) (release func(), waited bool, accepted bool) {
	if q == nil || ctx == nil || ctx.Err() != nil || q.limit <= 0 {
		return nil, false, false
	}
	digest := sha256.Sum256([]byte(credential))
	key := hex.EncodeToString(digest[:])
	q.mu.Lock()
	entry := q.keys[key]
	if entry == nil {
		entry = &keyAdmission{slots: semaphore.NewWeighted(int64(q.limit))}
		q.keys[key] = entry
	}
	if entry.users >= q.limit+q.waiting {
		q.mu.Unlock()
		return nil, false, false
	}
	entry.users++
	q.mu.Unlock()
	drop := func() {
		q.mu.Lock()
		defer q.mu.Unlock()
		entry.users--
		if entry.users == 0 {
			delete(q.keys, key)
		}
	}
	waited = !entry.slots.TryAcquire(1)
	if waited {
		wait, cancel := context.WithTimeout(ctx, q.timeout)
		err := entry.slots.Acquire(wait, 1)
		cancel()
		if err != nil {
			drop()
			return nil, true, false
		}
	}
	return func() { entry.slots.Release(1); drop() }, waited, true
}

const admissionQueueKey = "gateway_admission_queue"

func (q *APIKeyQueue) BeforeAuth(next gin.HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		if q.limit > 0 && c.Request.Method == http.MethodPost {
			c.Set(admissionQueueKey, q)
		}
		next(c)
	}
}

// Waiting requests reload auth state after their slot before evaluating policy.
// lookupPerformed stays true when refresh returns an error so callers never
// fall back to a possibly stale auth-cache entry.
func admitKeyCredential(c *gin.Context, credential string, refresh func(context.Context, string) (*service.APIKey, error), writeError GatewayErrorWriter) (apiKey *service.APIKey, release func(), lookupPerformed bool, rejected bool, err error) {
	value, _ := c.Get(admissionQueueKey)
	queue, _ := value.(*APIKeyQueue)
	if queue == nil {
		return nil, nil, false, false, nil
	}
	ctx := c.Request.Context()
	release, waited, accepted := queue.acquireCredential(ctx, credential)
	if !accepted {
		c.Abort()
		if ctx.Err() == nil {
			c.Header("Retry-After", "1")
			writeError(c, http.StatusTooManyRequests, "API key concurrency limit reached")
		}
		return nil, nil, false, true, nil
	}
	if ctx.Err() != nil {
		release()
		c.Abort()
		return nil, nil, false, true, nil
	}
	if waited {
		fresh, err := refresh(ctx, credential)
		if err != nil || fresh == nil {
			release()
			if err == nil {
				err = service.ErrAPIKeyNotFound
			}
			return nil, nil, true, false, err
		}
		return fresh, release, true, false, nil
	}
	return nil, release, false, false, nil
}
