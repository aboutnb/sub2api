package qqbot

import (
	"context"
	"database/sql"
	"errors"
)

// The host owns settlement, daily uniqueness and the site reward configuration.
type SiteCheckinProvider interface {
	Checkin(context.Context, int64, string, string, string) (string, error)
	Preview(context.Context, int64) (SiteCheckinPreview, error)
}

type SiteCheckinPreview struct {
	Eligible bool
	Done     bool
	Rule     string
	Expected float64
}

func (s *Service) SetSiteCheckinProvider(provider SiteCheckinProvider) { s.siteCheckin = provider }

var errCheckinModeChanged = errors.New("checkin mode changed")

func (s *Service) checkinCommand(ctx context.Context, c Config, j Job, command string) (string, error) {
	for attempt := 0; attempt < 2; attempt++ {
		text, err := s.checkinWithCurrentRules(ctx, c, j, command)
		if !errors.Is(err, errCheckinModeChanged) {
			return text, err
		}
	}
	return "签到配置正在更新，请稍后重试。", nil
}

func (s *Service) checkinWithCurrentRules(ctx context.Context, c Config, j Job, command string) (string, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback() }()
	current, err := s.lockConfig(ctx, tx)
	if err != nil {
		return "", err
	}
	// Match reward/unbinding lock order; do not lock users here because the
	// host's check-in repository settles that row in its own transaction.
	if _, err = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,272))`, c.AppID); err != nil {
		return "", err
	}
	if _, err = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock_shared($1)`, checkinConfigLock); err != nil {
		return "", err
	}
	cfg, err := loadCheckinConfig(ctx, tx, current.CheckinReward)
	if err != nil {
		return "", err
	}
	if !cfg.UseSiteRules {
		if err = tx.Rollback(); err != nil {
			return "", err
		}
		if command == "运气签到" {
			return "QQ 尚未启用站内签到规则，请在站内进行运气签到。", nil
		}
		return s.reward(ctx, c, j, "checkin")
	}
	if !current.Enabled || current.AppID != c.AppID || !current.allows(j.GroupID) || current.groupPolicy(j.GroupID).DisableActivities || !cfg.Enabled {
		return "当前群未启用签到。", nil
	}
	if s.siteCheckin == nil {
		return "站内签到服务暂不可用，请稍后重试。", nil
	}
	user, err := boundUser(ctx, tx, c.AppID, j.MemberID)
	if errors.Is(err, sql.ErrNoRows) {
		return "请先绑定站内账号，再进行签到。", nil
	}
	if err != nil {
		return "", err
	}
	mode := "normal"
	if command == "运气签到" {
		mode = "lucky"
	}
	return s.siteCheckin.Checkin(ctx, user, mode, c.AppID, j.MemberID)
}
