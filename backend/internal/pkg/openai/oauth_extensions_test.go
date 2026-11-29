package openai

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestSessionTakeHasOneWinner(t *testing.T) {
	store := &SessionStore{sessions: make(map[string]*OAuthSession)}
	store.Set("flow", &OAuthSession{CreatedAt: time.Now(), ConnectionID: "connection", ConnectionRevision: 3})
	store.Set("unrelated", &OAuthSession{CreatedAt: time.Now()})
	var winners atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if session, ok := store.Take("flow"); ok {
				winners.Add(1)
				if session.ConnectionID != "connection" || session.ConnectionRevision != 3 {
					t.Error("consumed session lost its connection identity")
				}
			}
		}()
	}
	wg.Wait()
	require.Equal(t, int64(1), winners.Load())
	_, ok := store.Get("flow")
	require.False(t, ok)
	_, ok = store.Get("unrelated")
	require.True(t, ok)
}

func TestSessionTakeRemovesExpiredSession(t *testing.T) {
	store := &SessionStore{sessions: make(map[string]*OAuthSession)}
	store.Set("expired", &OAuthSession{CreatedAt: time.Now().Add(-SessionTTL - time.Minute)})
	session, ok := store.Take("expired")
	require.False(t, ok)
	require.Nil(t, session)
	require.Empty(t, store.sessions)
}
