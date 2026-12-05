//go:build integration

package qqbot

import (
	"context"
	"encoding/json"
	"github.com/stretchr/testify/require"
	"testing"
)

type siteLotteryStub struct {
	calls      int
	pool, user int64
	key        string
	count      int
}

func (p *siteLotteryStub) Draw(_ context.Context, uid, pool int64, key string, count int) (string, error) {
	p.calls++
	p.user, p.pool, p.key, p.count = uid, pool, key, count
	return "site lottery", nil
}
func (p *siteLotteryStub) Info(context.Context, int64, int64, bool) (string, error) {
	return "site pool", nil
}
func (p *siteLotteryStub) State(context.Context, int64, int64) (LotteryState, error) {
	return LotteryState{UsesSiteRules: true, Remaining: 7}, nil
}
func TestQQSiteLotteryRouting(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	s := savedBot(t, db)
	uid := user(t, db)
	bind(t, db, uid, "member")
	c, err := s.Config(ctx)
	require.NoError(t, err)
	cfg := defaultLotteryConfig()
	cfg.Enabled = true
	cfg.UseSiteRules = true
	cfg.SitePoolID = 42
	require.NoError(t, s.SaveLotteryConfig(ctx, cfg))
	p := &siteLotteryStub{}
	s.SetSiteLotteryProvider(p)
	j := Job{ID: "event", MessageID: "message", MemberID: "member", GroupID: "group"}
	_, err = db.Exec(`INSERT INTO qq_bot_jobs(id,app_id,event_key,event_type,group_id,member_id,message_id,payload) VALUES($1,$2,'event','GROUP_AT_MESSAGE_CREATE','group','member','message','{}')`, j.ID, c.AppID)
	require.NoError(t, err)
	reply, err := s.drawLotteryCount(ctx, c, j, 2)
	require.NoError(t, err)
	require.Equal(t, "site lottery", reply)
	require.Equal(t, uid, p.user)
	require.Equal(t, int64(42), p.pool)
	require.Equal(t, 2, p.count)
	require.Equal(t, c.AppID+":message:message", p.key)
	reply, err = s.drawLotteryCount(ctx, c, j, 2)
	require.NoError(t, err)
	require.Equal(t, "site lottery", reply)
	require.Equal(t, 1, p.calls, "delivery retries reuse the saved result")
	var n int
	require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM qq_bot_lottery_draws`).Scan(&n))
	require.Zero(t, n)
	state, err := s.LotteryState(ctx, uid)
	require.NoError(t, err)
	require.True(t, state.UsesSiteRules)
	require.Equal(t, int64(7), state.Remaining)
	reply, err = s.lotteryInfo(ctx, c, j, true)
	require.NoError(t, err)
	require.Equal(t, "site pool", reply)
	j.MemberID = "unbound"
	_, err = s.drawLotteryCount(ctx, c, j, 1)
	require.NoError(t, err)
	require.Equal(t, 1, p.calls)
	j.MemberID = "member"
	j.GroupID = "forbidden"
	_, err = s.drawLotteryCount(ctx, c, j, 1)
	require.NoError(t, err)
	require.Equal(t, 1, p.calls)
	j.GroupID = "group"
	j.ID = "new-event"
	j.MessageID = "new-message"
	s.SetSiteLotteryProvider(nil)
	reply, err = s.drawLotteryCount(ctx, c, j, 1)
	require.NoError(t, err)
	require.Contains(t, reply, "暂不可用")
	raw, err := json.Marshal(cfg)
	require.NoError(t, err)
	var fields map[string]any
	require.NoError(t, json.Unmarshal(raw, &fields))
	delete(fields, "use_site_rules")
	delete(fields, "site_pool_id")
	raw, err = json.Marshal(fields)
	require.NoError(t, err)
	var old LotteryConfig
	require.NoError(t, json.Unmarshal(raw, &old))
	require.NoError(t, s.SaveLotteryConfig(ctx, old))
	got, err := s.LotteryConfig(ctx)
	require.NoError(t, err)
	require.True(t, got.UseSiteRules)
	require.Equal(t, int64(42), got.SitePoolID)
}
