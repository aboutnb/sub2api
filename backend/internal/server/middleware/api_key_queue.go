package middleware

import (
	"container/list"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type keyAdmission struct {
	active  int
	users   int
	waiters list.List
}

type keyAdmissionWaiter struct {
	ready   chan struct{}
	element *list.Element
	granted bool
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
		entry = &keyAdmission{}
		q.keys[key] = entry
	}
	if entry.users >= q.limit+q.waiting {
		q.mu.Unlock()
		return nil, false, false
	}
	entry.users++
	waited = entry.active >= q.limit || entry.waiters.Len() > 0
	var waiter *keyAdmissionWaiter
	if waited {
		waiter = &keyAdmissionWaiter{ready: make(chan struct{})}
		waiter.element = entry.waiters.PushBack(waiter)
	} else {
		entry.active++
	}
	q.mu.Unlock()
	// Registration and slot handoff share one lock so an admitted waiter cannot
	// be overtaken before it starts waiting on its notification channel.
	releaseLocked := func() {
		entry.active--
		entry.users--
		if front := entry.waiters.Front(); front != nil {
			next, ok := front.Value.(*keyAdmissionWaiter)
			if !ok {
				panic("invalid API key admission waiter")
			}
			entry.waiters.Remove(front)
			next.granted = true
			entry.active++
			close(next.ready)
		}
		if entry.users == 0 {
			delete(q.keys, key)
		}
	}
	var once sync.Once
	release = func() {
		once.Do(func() {
			q.mu.Lock()
			defer q.mu.Unlock()
			releaseLocked()
		})
	}
	if waited {
		wait, cancel := context.WithTimeout(ctx, q.timeout)
		defer cancel()
		select {
		case <-waiter.ready:
		case <-wait.Done():
		}
		q.mu.Lock()
		if wait.Err() != nil {
			if waiter.granted {
				releaseLocked()
			} else {
				entry.waiters.Remove(waiter.element)
				entry.users--
				if entry.users == 0 {
					delete(q.keys, key)
				}
			}
			q.mu.Unlock()
			return nil, true, false
		}
		q.mu.Unlock()
	}
	return release, waited, true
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
