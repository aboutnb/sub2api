package service

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"
)

func ProvideGroupAntiDistillationService(settings SettingRepository, groups GroupRepository, cache GroupAntiDistillationCache, users UserRepository, email *EmailService, db *sql.DB) *GroupAntiDistillationService {
	s := NewGroupAntiDistillationService(settings, groups, cache, users, email)
	s.auditDB = db
	return s
}

func pauseExplanation(reason string, cfg GroupAntiDistillationConfig) string {
	if reason == "low_token" {
		return fmt.Sprintf("最近 %d 分钟的 %d 个请求中，至少 %d 个请求的输入或输出 token 数低于 %d，触发低 token 保护。", cfg.LowTokenWindowMinutes, cfg.LowTokenSampleCount, cfg.LowTokenMinSamples, cfg.LowTokenThreshold)
	}
	return "最近 20 个有效请求中，至少 18 个报告缓存读取为零，触发零缓存保护。"
}

func (s *GroupAntiDistillationService) recordPause(ctx context.Context, key *APIKey, requestID, reason string, cfg GroupAntiDistillationConfig, until time.Time) {
	if s.auditDB == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
	defer cancel()
	digest := sha256.Sum256([]byte(requestID))
	config, err := json.Marshal(cfg)
	if err == nil {
		_, err = s.auditDB.ExecContext(ctx, `INSERT INTO group_probe_decisions
			(group_id,user_id,api_key_id,request_digest,reason,policy,pause_until)
			VALUES ($1,$2,$3,$4,$5,$6,$7) ON CONFLICT DO NOTHING`, key.Group.ID, key.UserID, key.ID, digest[:], reason, string(config), until)
	}
	if err != nil {
		slog.Warn("group protection audit unavailable", "group_id", key.Group.ID, "reason", reason)
	}
}
