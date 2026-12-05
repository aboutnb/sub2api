package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestQQCheckinUsesSiteSettlementWithoutBrowserCaptcha(t *testing.T) {
	ctx := context.Background()
	repo := &checkinRepoStub{state: &CheckinUserState{Role: RoleUser, Status: StatusActive, Balance: 10}}
	settings := checkinSettings(map[string]string{SettingKeyCheckinNormalMin: "0.42", SettingKeyCheckinNormalMax: "0.42", SettingKeyCheckinTurnstileEnabled: "true", SettingKeyTurnstileSiteKey: "site", SettingKeyTurnstileSecretKey: "secret"})
	svc := newCheckinServiceForTest(repo, settings)
	captcha := &checkinTurnstileStub{}
	svc.SetTurnstileService(captcha)
	adapter := &qqBotCheckin{service: svc}
	reply, err := adapter.Checkin(ctx, 7, "normal", "app", "member-private")
	require.NoError(t, err)
	require.Contains(t, reply, "+0.42 \\$")
	require.Contains(t, reply, "\\$\n结算后余额：")
	require.Equal(t, 1, repo.applyCalls)
	require.Zero(t, captcha.callCount)
	guard, ok := svc.abuseGuard.(*checkinAbuseGuardStub)
	require.True(t, ok)
	require.Equal(t, 24*time.Hour, guard.window)
	require.Equal(t, 1, guard.maxUsers)
	require.NotContains(t, guard.source, "member-private")
	require.Contains(t, guard.source, "qq-checkin:")

	// The public entry point cannot impersonate a trusted QQ source.
	_, _, err = svc.CheckInWithIdentityAndCaptcha(ctx, 8, "normal", CheckinIdentity{IP: guard.source}, "")
	require.ErrorIs(t, err, ErrCheckinSecurityUnavailable)
	require.Equal(t, 1, repo.applyCalls)
	_, _, err = svc.CheckInWithIdentityAndCaptcha(ctx, 8, "normal", CheckinIdentity{IP: "127.0.0.1"}, "")
	require.Error(t, err)
	require.Equal(t, 1, repo.applyCalls)

	// A record made by either entry point is returned without issuing a second reward.
	repo.existing = &CheckinRecord{Mode: "normal", RewardAmount: 0.42, BalanceAfter: 10.42}
	reply, err = adapter.Checkin(ctx, 7, "lucky", "app", "member-private")
	require.NoError(t, err)
	require.Contains(t, reply, "今日已签到")
	require.Contains(t, reply, "普通签到")
	_, fresh, err := svc.CheckInWithIdentityAndCaptcha(ctx, 7, "lucky", CheckinIdentity{IP: "127.0.0.1"}, "")
	require.NoError(t, err)
	require.False(t, fresh)
	require.Equal(t, 1, repo.applyCalls)
}

func TestQQCheckinSiteLimitsAndLuckyLoss(t *testing.T) {
	ctx := context.Background()
	t.Run("lucky loss is clamped by site settlement", func(t *testing.T) {
		stubCheckinRandom(t, 7_000_000_000, 299)
		repo := &checkinRepoStub{state: &CheckinUserState{Role: RoleUser, Status: StatusActive, Balance: 0.1}}
		svc := newCheckinServiceForTest(repo, checkinSettings(map[string]string{SettingKeyCheckinLuckyRewardType: CheckinRewardTypeAmount, SettingKeyCheckinLuckyAmountMin: "-3", SettingKeyCheckinLuckyAmountMax: "0.1"}))
		reply, err := (&qqBotCheckin{svc}).Checkin(ctx, 7, "lucky", "app", "member")
		require.NoError(t, err)
		require.Contains(t, reply, "运气签到")
		require.Contains(t, reply, "-0.10 \\$")
		require.Contains(t, reply, "0.00 \\$")
	})
	for _, scenario := range []struct {
		name     string
		settings map[string]string
		guard    *checkinAbuseGuardStub
		expected string
	}{
		{"disabled", map[string]string{SettingKeyCheckinEnabled: "false"}, &checkinAbuseGuardStub{allowed: true}, "已关闭"},
		{"mode disabled", map[string]string{SettingKeyCheckinLuckyEnabled: "false"}, &checkinAbuseGuardStub{allowed: true}, "未启用此签到方式"},
		{"source limit", nil, &checkinAbuseGuardStub{allowed: false}, "请勿切换绑定"},
		{"request limit", nil, &checkinAbuseGuardStub{allowed: true, requestDenied: true}, "过于频繁"},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			repo := &checkinRepoStub{state: &CheckinUserState{Role: RoleUser, Status: StatusActive, Balance: 10}}
			svc := newCheckinServiceForTest(repo, checkinSettings(scenario.settings))
			svc.abuseGuard = scenario.guard
			reply, err := (&qqBotCheckin{svc}).Checkin(ctx, 7, "lucky", "app", "member")
			require.NoError(t, err)
			require.Contains(t, reply, scenario.expected)
			require.Zero(t, repo.applyCalls)
		})
	}
}
