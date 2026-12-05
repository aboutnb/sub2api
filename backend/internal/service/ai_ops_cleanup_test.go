package service

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

type cleanupPauseGuardRepo struct {
	AccountRepository
	state map[int64]AIOpsRuntime
	err   error
}

func (r cleanupPauseGuardRepo) AIOpsRuntime(ctx context.Context, ids []int64) (map[int64]AIOpsRuntime, error) {
	return r.state, r.err
}

func TestCleanupPreservesPersistedAccountPause(t *testing.T) {
	for _, tc := range []struct {
		name   string
		state  map[int64]AIOpsRuntime
		err    error
		reason string
	}{
		{name: "allowed", state: map[int64]AIOpsRuntime{7: {}}},
		{name: "paused", state: map[int64]AIOpsRuntime{7: {Paused: true}}, reason: "account_ineligible"},
		{name: "missing", reason: "account_ineligible"},
		{name: "unavailable", err: errors.New("offline"), reason: "latest_state_unavailable"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := &OpenAIGatewayService{accountRepo: cleanupPauseGuardRepo{state: tc.state, err: tc.err}}
			account := &Account{ID: 7, Platform: "openai"}
			got, err := s.latestOpenAITurnAccountForGroup(context.Background(), account, 0, false)
			if tc.reason == "" {
				require.NoError(t, err)
				require.Same(t, account, got)
				return
			}
			var denied *OpenAITurnAdmissionError
			require.ErrorAs(t, err, &denied)
			require.Equal(t, tc.reason, denied.Reason)
			require.Nil(t, got)
		})
	}
}
