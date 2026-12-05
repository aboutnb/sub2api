//go:build integration

package qqbot

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/migrations"
	"github.com/stretchr/testify/require"
)

type siteCheckinStub struct {
	calls             int
	user              int64
	mode, app, member string
	started, release  chan struct{}
}

func (p *siteCheckinStub) Checkin(_ context.Context, user int64, mode, app, member string) (string, error) {
	p.calls++
	p.user, p.mode, p.app, p.member = user, mode, app, member
	if p.started != nil {
		close(p.started)
		<-p.release
	}
	return "site settlement", nil
}
func (*siteCheckinStub) Preview(context.Context, int64) (SiteCheckinPreview, error) {
	return SiteCheckinPreview{Eligible: true, Done: true, Rule: "site rules"}, nil
}

func TestQQSiteCheckinRoutingAndCompatibility(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	s := savedBot(t, db)
	uid := user(t, db)
	bind(t, db, uid, "member")
	c, err := s.Config(ctx)
	require.NoError(t, err)
	cfg, err := s.CheckinConfig(ctx)
	require.NoError(t, err)
	cfg.UseSiteRules = true
	require.NoError(t, s.SaveCheckinConfig(ctx, cfg))
	provider := &siteCheckinStub{}
	s.SetSiteCheckinProvider(provider)
	job := Job{GroupID: "group", MemberID: "member"}
	for _, command := range []string{"签到", "运气签到"} {
		reply, err := s.checkinCommand(ctx, c, job, command)
		require.NoError(t, err)
		require.Equal(t, "site settlement", reply)
	}
	require.Equal(t, 2, provider.calls)
	require.Equal(t, uid, provider.user)
	require.Equal(t, "lucky", provider.mode)
	require.Equal(t, c.AppID, provider.app)
	var n int
	require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM qq_bot_rewards WHERE user_id=$1`, uid).Scan(&n))
	require.Zero(t, n)
	_, err = s.checkinCommand(ctx, c, Job{GroupID: "group", MemberID: "unbound"}, "签到")
	require.NoError(t, err)
	require.Equal(t, 2, provider.calls)
	_, err = s.checkinCommand(ctx, c, Job{GroupID: "not-allowed", MemberID: "member"}, "签到")
	require.NoError(t, err)
	require.Equal(t, 2, provider.calls)
	s.SetSiteCheckinProvider(nil)
	reply, err := s.checkinCommand(ctx, c, job, "签到")
	require.NoError(t, err)
	require.Contains(t, reply, "暂不可用")

	// Old clients cannot silently turn the site mode off by omitting its switch.
	raw, err := json.Marshal(cfg)
	require.NoError(t, err)
	var payload map[string]any
	require.NoError(t, json.Unmarshal(raw, &payload))
	delete(payload, "use_site_rules")
	raw, err = json.Marshal(payload)
	require.NoError(t, err)
	var oldClient CheckinConfig
	require.NoError(t, json.Unmarshal(raw, &oldClient))
	require.NoError(t, s.SaveCheckinConfig(ctx, oldClient))
	loaded, err := s.CheckinConfig(ctx)
	require.NoError(t, err)
	require.True(t, loaded.UseSiteRules)
	cfg.UseSiteRules = false
	require.NoError(t, s.SaveCheckinConfig(ctx, cfg))
	reply, err = s.checkinCommand(ctx, c, job, "签到")
	require.NoError(t, err)
	require.Contains(t, reply, "签到成功")
	reply, err = s.checkinCommand(ctx, c, job, "运气签到")
	require.NoError(t, err)
	require.Contains(t, reply, "尚未启用站内")
}

func TestQQSiteCheckinSerializesUnbinding(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	db := testDB(t)
	s := savedBot(t, db)
	uid := user(t, db)
	bind(t, db, uid, "member")
	c, err := s.Config(ctx)
	require.NoError(t, err)
	cfg, err := s.CheckinConfig(ctx)
	require.NoError(t, err)
	cfg.UseSiteRules = true
	require.NoError(t, s.SaveCheckinConfig(ctx, cfg))
	req := observedBinding(t, s, uid, "member")
	provider := &siteCheckinStub{started: make(chan struct{}), release: make(chan struct{})}
	s.SetSiteCheckinProvider(provider)
	settled, unbound := make(chan error, 1), make(chan error, 1)
	go func() {
		_, e := s.checkinCommand(ctx, c, Job{GroupID: "group", MemberID: "member"}, "签到")
		settled <- e
	}()
	select {
	case <-provider.started:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	go func() { unbound <- s.Unbind(ctx, uid, req) }()
	select {
	case e := <-unbound:
		close(provider.release)
		t.Fatalf("unbind overtook settlement: %v", e)
	case <-time.After(50 * time.Millisecond):
	}
	close(provider.release)
	require.NoError(t, <-settled)
	require.NoError(t, <-unbound)
	reply, err := s.checkinCommand(ctx, c, Job{GroupID: "group", MemberID: "member"}, "签到")
	require.NoError(t, err)
	require.Contains(t, reply, "请先绑定")
}

func TestSiteCheckinGrowthCountsDistinctDaysAndPreview(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	s := savedBot(t, db)
	uid := user(t, db)
	bind(t, db, uid, "member")
	raw, err := migrations.FS.ReadFile("191_daily_checkin.sql")
	require.NoError(t, err)
	_, err = db.Exec(string(raw))
	require.NoError(t, err)
	cfg, err := s.CheckinConfig(ctx)
	require.NoError(t, err)
	cfg.UseSiteRules = true
	require.NoError(t, s.SaveCheckinConfig(ctx, cfg))
	at := time.Now()
	_, err = db.Exec(`INSERT INTO checkin_records(user_id,checkin_date,mode,random_value,reward_amount,balance_before,balance_after,checked_in_at) VALUES($1,$2,'normal',1,1,0,1,$3)`, uid, day(at), at.Add(-time.Second))
	require.NoError(t, err)
	seedCheckin(t, db, uid, at.Add(-time.Second))
	total, streak, err := checkinProgress(ctx, db, uid, at)
	require.NoError(t, err)
	require.Equal(t, 1, total)
	require.Equal(t, 1, streak)
	s.SetSiteCheckinProvider(&siteCheckinStub{})
	insightsUsageTable(t, db)
	preview, err := s.PreviewActivities(ctx, uid)
	require.NoError(t, err)
	require.True(t, preview.CheckinUsesSiteRules)
	require.True(t, preview.CheckinDone)
	require.Equal(t, "site rules", preview.CheckinRule)
	require.Empty(t, preview.CheckinMilestones)
	cfg.Milestones = []CheckinMilestone{{ID: "site_no_stack", Name: "Legacy milestone", Kind: "checkin_total", Days: 1, Enabled: true, Reward: GrowthReward{Type: "balance", Amount: 99}}}
	require.NoError(t, s.SaveCheckinConfig(ctx, cfg))
	c, err := s.Config(ctx)
	require.NoError(t, err)
	_, grants, err := s.processGrowthTasks(ctx, c, Job{GroupID: "group", MemberID: "member"}, at, true)
	require.NoError(t, err)
	require.Zero(t, grants)
	var balance float64
	require.NoError(t, db.QueryRow(`SELECT balance FROM users WHERE id=$1`, uid).Scan(&balance))
	require.Zero(t, balance, "site rules must not stack legacy QQ milestone rewards")
}
