package middleware

import (
	"context"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestAPIKeyQueueBoundsWaitAndReleases(t *testing.T) {
	q := NewAPIKeyQueue(1, 1, time.Second)
	first, ok := q.acquire(context.Background(), "secret-1")
	require.True(t, ok)
	q.mu.Lock()
	for key := range q.keys {
		require.Len(t, key, 64, "queue state should use a credential digest, not the raw key")
		require.NotEqual(t, "secret-1", key)
	}
	q.mu.Unlock()
	done := make(chan func(), 1)
	go func() { release, _ := q.acquire(context.Background(), "secret-1"); done <- release }()
	require.Eventually(t, func() bool {
		q.mu.Lock()
		defer q.mu.Unlock()
		return len(q.keys) == 1 && func() bool {
			for _, entry := range q.keys {
				return entry.users == 2
			}
			return false
		}()
	}, time.Second, time.Millisecond)
	_, ok = q.acquire(context.Background(), "secret-1")
	require.False(t, ok)
	other, ok := q.acquire(context.Background(), "secret-2")
	require.True(t, ok)
	other()
	first()
	next := <-done
	require.NotNil(t, next)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, ok = q.acquire(ctx, "secret-1")
	require.False(t, ok)
	next()
	require.Zero(t, queueKeyCount(q))
}

func TestAPIKeyQueueDeadline(t *testing.T) {
	q := NewAPIKeyQueue(1, 2, time.Millisecond)
	release, ok := q.acquire(context.Background(), "credential-9")
	require.True(t, ok)
	_, ok = q.acquire(context.Background(), "credential-9")
	require.False(t, ok)
	require.Equal(t, 1, queueKeyCount(q))
	for _, entry := range q.keys {
		require.Equal(t, 1, entry.users)
	}
	release()
	require.Zero(t, queueKeyCount(q))
}

func TestAPIKeyQueueCanceledContextDoesNotTakeSlot(t *testing.T) {
	q := NewAPIKeyQueue(1, 1, time.Second)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, accepted := q.acquire(ctx, "credential")
	require.False(t, accepted)
	require.Empty(t, q.keys)
}

func TestAPIKeyQueueBeforeAuthMarksOnlyPOST(t *testing.T) {
	gin.SetMode(gin.TestMode)
	q := NewAPIKeyQueue(1, 1, time.Second)
	for _, tc := range []struct {
		method  string
		expects bool
	}{{"GET", false}, {"POST", true}, {"PATCH", false}, {"DELETE", false}} {
		t.Run(tc.method, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(tc.method, "/v1/resource", nil)
			q.BeforeAuth(func(c *gin.Context) {
				value, exists := c.Get(admissionQueueKey)
				require.Equal(t, tc.expects, exists)
				if exists {
					require.Same(t, q, value)
				}
			})(c)
		})
	}
}

func TestAPIKeyQueueFIFOForSameCredential(t *testing.T) {
	q := NewAPIKeyQueue(1, 2, time.Second)
	holder, ok := q.acquire(context.Background(), "credential")
	require.True(t, ok)
	order := make(chan int, 2)
	releaseFirst := make(chan struct{})
	releaseSecond := make(chan struct{})
	start := func(n int, releaseAfter <-chan struct{}) {
		go func() {
			release, ok := q.acquire(context.Background(), "credential")
			if !ok {
				order <- -n
				return
			}
			order <- n
			<-releaseAfter
			release()
		}()
	}
	start(1, releaseFirst)
	require.Eventually(t, func() bool { return queuedUsers(q) == 2 }, time.Second, time.Millisecond)
	start(2, releaseSecond)
	require.Eventually(t, func() bool { return queuedUsers(q) == 3 }, time.Second, time.Millisecond)
	holder()
	select {
	case got := <-order:
		require.Equal(t, 1, got)
	case <-time.After(time.Second):
		t.Fatal("first waiter did not acquire the released slot")
	}
	select {
	case got := <-order:
		t.Fatalf("waiter %d acquired before the first waiter released", got)
	case <-time.After(10 * time.Millisecond):
	}
	close(releaseFirst)
	select {
	case got := <-order:
		require.Equal(t, 2, got)
	case <-time.After(time.Second):
		t.Fatal("second waiter did not acquire the released slot")
	}
	close(releaseSecond)
	require.Eventually(t, func() bool { return queueKeyCount(q) == 0 }, time.Second, time.Millisecond)
}

func TestAPIKeyQueueCancellationRemovesWaiter(t *testing.T) {
	q := NewAPIKeyQueue(1, 2, time.Second)
	holder, ok := q.acquire(context.Background(), "credential")
	require.True(t, ok)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan bool, 1)
	go func() { _, accepted := q.acquire(ctx, "credential"); done <- accepted }()
	require.Eventually(t, func() bool { return queuedUsers(q) == 2 }, time.Second, time.Millisecond)
	cancel()
	require.False(t, <-done)
	holder()
	require.Eventually(t, func() bool { return queueKeyCount(q) == 0 }, time.Second, time.Millisecond)
}

func TestAPIKeyQueueCancellationDuringHandoffDoesNotLeakSlot(t *testing.T) {
	for i := 0; i < 100; i++ {
		q := NewAPIKeyQueue(1, 1, time.Second)
		holder, ok := q.acquire(context.Background(), "credential")
		require.True(t, ok)
		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan func(), 1)
		go func() { release, _ := q.acquire(ctx, "credential"); done <- release }()
		require.Eventually(t, func() bool { return queuedUsers(q) == 2 }, time.Second, time.Millisecond)
		var racers sync.WaitGroup
		racers.Add(2)
		go func() { defer racers.Done(); holder() }()
		go func() { defer racers.Done(); cancel() }()
		racers.Wait()
		if release := <-done; release != nil {
			release()
		}
		require.Zero(t, queueKeyCount(q))
	}
}

func TestAPIKeyQueueCanceledWaiterDoesNotBlockNext(t *testing.T) {
	q := NewAPIKeyQueue(1, 2, time.Second)
	holder, ok := q.acquire(context.Background(), "credential")
	require.True(t, ok)
	ctx, cancel := context.WithCancel(context.Background())
	first := make(chan bool, 1)
	go func() { _, accepted := q.acquire(ctx, "credential"); first <- accepted }()
	require.Eventually(t, func() bool { return queuedUsers(q) == 2 }, time.Second, time.Millisecond)
	next := make(chan func(), 1)
	go func() { release, _ := q.acquire(context.Background(), "credential"); next <- release }()
	require.Eventually(t, func() bool { return queuedUsers(q) == 3 }, time.Second, time.Millisecond)
	cancel()
	require.False(t, <-first)
	holder()
	release := <-next
	require.NotNil(t, release)
	release()
	release()
	require.Zero(t, queueKeyCount(q), "release is idempotent")
}

func TestAPIKeyQueuePreservesMultipleActiveSlots(t *testing.T) {
	q := NewAPIKeyQueue(2, 1, time.Second)
	first, ok := q.acquire(context.Background(), "credential")
	require.True(t, ok)
	second, ok := q.acquire(context.Background(), "credential")
	require.True(t, ok)
	next := make(chan func(), 1)
	go func() { release, _ := q.acquire(context.Background(), "credential"); next <- release }()
	require.Eventually(t, func() bool { return queuedUsers(q) == 3 }, time.Second, time.Millisecond)
	_, ok = q.acquire(context.Background(), "credential")
	require.False(t, ok)
	first()
	third := <-next
	require.NotNil(t, third)
	require.Equal(t, 2, queuedUsers(q))
	second()
	third()
	require.Zero(t, queueKeyCount(q))
}

func TestAdmissionRefreshesQueuedAuthorizationAndBillingData(t *testing.T) {
	gin.SetMode(gin.TestMode)
	q := NewAPIKeyQueue(1, 1, time.Second)
	holder, ok := q.acquire(context.Background(), "credential")
	require.True(t, ok)
	type outcome struct {
		key             *service.APIKey
		release         func()
		lookupPerformed bool
		err             error
	}
	done := make(chan outcome, 1)
	go func() {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest("POST", "/v1/responses", nil)
		c.Set(admissionQueueKey, q)
		freshGroup, quota := int64(42), 17.5
		key, release, lookupPerformed, _, err := admitKeyCredential(c, "credential", func(context.Context, string) (*service.APIKey, error) {
			return &service.APIKey{ID: 7, Status: service.StatusAPIKeyActive, GroupID: &freshGroup, Quota: quota}, nil
		}, AnthropicErrorWriter)
		done <- outcome{key: key, release: release, lookupPerformed: lookupPerformed, err: err}
	}()
	require.Eventually(t, func() bool { return queuedUsers(q) == 2 }, time.Second, time.Millisecond)
	holder()
	result := <-done
	require.NoError(t, result.err)
	require.True(t, result.lookupPerformed)
	require.NotNil(t, result.key)
	require.Equal(t, int64(42), *result.key.GroupID)
	require.Equal(t, 17.5, result.key.Quota)
	require.NotNil(t, result.release)
	result.release()
	require.Zero(t, queueKeyCount(q))
}

func TestAdmissionRejectsRevokedKeyAfterQueueWait(t *testing.T) {
	gin.SetMode(gin.TestMode)
	q := NewAPIKeyQueue(1, 1, time.Second)
	holder, ok := q.acquire(context.Background(), "revoked")
	require.True(t, ok)
	type result struct {
		lookupPerformed bool
		err             error
	}
	done := make(chan result, 1)
	go func() {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest("POST", "/v1/responses", nil)
		c.Set(admissionQueueKey, q)
		_, _, lookupPerformed, _, err := admitKeyCredential(c, "revoked", func(context.Context, string) (*service.APIKey, error) {
			return nil, service.ErrAPIKeyNotFound
		}, AnthropicErrorWriter)
		done <- result{lookupPerformed: lookupPerformed, err: err}
	}()
	require.Eventually(t, func() bool { return queuedUsers(q) == 2 }, time.Second, time.Millisecond)
	holder()
	got := <-done
	require.True(t, got.lookupPerformed, "a failed direct refresh must not fall back to cached authorization")
	require.ErrorIs(t, got.err, service.ErrAPIKeyNotFound)
	require.Eventually(t, func() bool { return queueKeyCount(q) == 0 }, time.Second, time.Millisecond)
}

func TestAdmissionQueueErrorsUseProtocolWriters(t *testing.T) {
	for _, tc := range []struct {
		name     string
		write    GatewayErrorWriter
		contains string
	}{{"anthropic", AnthropicErrorWriter, `"type":"error"`}, {"google", GoogleErrorWriter, `"code":429`}} {
		t.Run(tc.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			q := NewAPIKeyQueue(1, 0, time.Second)
			holder, ok := q.acquire(context.Background(), "credential")
			require.True(t, ok)
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest("POST", "/v1/responses", nil)
			c.Set(admissionQueueKey, q)
			_, _, _, rejected, err := admitKeyCredential(c, "credential", nil, tc.write)
			require.NoError(t, err)
			require.True(t, rejected)
			require.Equal(t, 429, w.Code)
			require.True(t, strings.Contains(w.Body.String(), tc.contains), w.Body.String())
			holder()
		})
	}
}

func queuedUsers(q *APIKeyQueue) int {
	q.mu.Lock()
	defer q.mu.Unlock()
	for _, entry := range q.keys {
		return entry.users
	}
	return 0
}

func queueKeyCount(q *APIKeyQueue) int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.keys)
}
