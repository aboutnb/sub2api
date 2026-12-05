package service

import (
	"context"
	"strings"
	"testing"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/stretchr/testify/require"
)

type qqLotteryFake struct {
	keys   []string
	pools  []LotteryPoolView
	failAt int
}

func (f *qqLotteryFake) Pools(context.Context, int64, bool) ([]LotteryPoolView, error) {
	return f.pools, nil
}
func (f *qqLotteryFake) Draw(_ context.Context, uid, id int64, key string) (*LotteryDrawView, error) {
	f.keys = append(f.keys, key)
	if f.failAt > 0 && len(f.keys) == f.failAt {
		return nil, infraerrors.Conflict("LOTTERY_NO_TICKETS", "empty")
	}
	return &LotteryDrawView{UserID: uid, PoolID: id, Prize: map[string]any{"name": "credit", "kind": "balance", "amount": .5}}, nil
}
func TestQQSiteLotteryStableRetryAndPartialResult(t *testing.T) {
	f := &qqLotteryFake{}
	p := &qqBotLottery{service: f}
	ctx := context.Background()
	reply, err := p.Draw(ctx, 1, 4, "app:message:one", 2)
	require.NoError(t, err)
	require.Equal(t, 2, strings.Count(reply, `余额 \$ 0.5`))
	_, err = p.Draw(ctx, 1, 4, "app:message:one", 2)
	require.NoError(t, err)
	require.Equal(t, f.keys[:2], f.keys[2:])
	require.NotEqual(t, f.keys[0], f.keys[1])
	require.Less(t, len(f.keys[0]), 128)
	f.keys = nil
	f.failAt = 2
	reply, err = p.Draw(ctx, 1, 4, "app:message:two", 3)
	require.NoError(t, err)
	require.Contains(t, reply, "1. credit")
	require.Contains(t, reply, "第 2 次停止")
	require.Len(t, f.keys, 2)
}
func TestQQSiteLotteryInfoUsesSelectedPool(t *testing.T) {
	f := &qqLotteryFake{pools: []LotteryPoolView{{ID: 3, Name: "shared", Available: 7, Mode: "single", Threshold: 20, DrawEnabled: true, GrantEnabled: true}}}
	p := &qqBotLottery{service: f}
	ctx := context.Background()
	s, err := p.State(ctx, 1, 3)
	require.NoError(t, err)
	require.True(t, s.UsesSiteRules)
	require.Equal(t, int64(7), s.Remaining)
	reply, err := p.Info(ctx, 1, 3, true)
	require.NoError(t, err)
	require.Contains(t, reply, "单笔充值门槛：\\$ 20.00")
	_, err = p.State(ctx, 1, 99)
	require.Error(t, err)
}
