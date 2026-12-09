package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"golang.org/x/sync/singleflight"
)

const (
	groupAntiDistillationSettingPrefix = "group_anti_distillation:"
	groupAntiDistillationConfigTTL     = 10 * time.Second
	groupAntiDistillationCacheLimit    = 512
)

// GroupAntiDistillationConfig belongs to a group, never to an upstream account.
// The zero-cache signal is a protection heuristic, not proof of distillation.
type GroupAntiDistillationConfig struct {
	Enabled               bool  `json:"enabled"`
	PauseMinutes          int   `json:"pause_minutes"`
	LowTokenEnabled       bool  `json:"low_token_enabled"`
	LowTokenThreshold     int   `json:"low_token_threshold"`
	LowTokenSampleCount   int   `json:"low_token_sample_count"`
	LowTokenMinSamples    int   `json:"low_token_min_samples"`
	LowTokenWindowMinutes int   `json:"low_token_window_minutes"`
	ProbeAPIKeyID         int64 `json:"probe_api_key_id"`
}

func DefaultGroupAntiDistillationConfig() GroupAntiDistillationConfig {
	return GroupAntiDistillationConfig{
		PauseMinutes: 120, LowTokenThreshold: 100, LowTokenSampleCount: 20, LowTokenMinSamples: 18, LowTokenWindowMinutes: 10,
	}
}

type groupAntiDistillationCachedConfig struct {
	config    GroupAntiDistillationConfig
	expiresAt time.Time
}

// GroupAntiDistillationCache owns atomic per-user evidence and pause state.
// Adapters must deduplicate logical request IDs and never extend active pauses.
type GroupAntiDistillationCache interface {
	PauseRemaining(ctx context.Context, userID, groupID int64) (time.Duration, error)
	Observe(ctx context.Context, userID, groupID int64, requestID string, zero bool, pause time.Duration, startedAt time.Time) (bool, time.Time, error)
	ObserveLowTokens(ctx context.Context, userID, groupID int64, requestID string, low bool, sampleCount, minSamples int, window, pause time.Duration, startedAt time.Time) (bool, time.Time, error)
}

type GroupAntiDistillationService struct {
	settings SettingRepository
	groups   GroupRepository
	cache    GroupAntiDistillationCache
	users    UserRepository
	email    *EmailService
	auditDB  *sql.DB

	mu            sync.Mutex
	configs       map[int64]groupAntiDistillationCachedConfig
	configEpoch   uint64
	configLoads   singleflight.Group
	notifications chan struct{}
}

func NewGroupAntiDistillationService(settings SettingRepository, groups GroupRepository, cache GroupAntiDistillationCache, users UserRepository, email *EmailService) *GroupAntiDistillationService {
	return &GroupAntiDistillationService{
		settings: settings, groups: groups, cache: cache, users: users, email: email,
		configs: make(map[int64]groupAntiDistillationCachedConfig), notifications: make(chan struct{}, 8),
	}
}

// WithGroupAntiDistillationRequestStart marks the original request/WS turn start.
// This allows late completions from before a pause to be discarded after expiry.
func WithGroupAntiDistillationRequestStart(ctx context.Context, startedAt time.Time) context.Context {
	return context.WithValue(ctx, groupAntiDistillationRequestStartKey{}, startedAt)
}

type groupAntiDistillationRequestStartKey struct{}

func groupAntiDistillationSettingKey(groupID int64) string {
	return groupAntiDistillationSettingPrefix + strconv.FormatInt(groupID, 10)
}

// GetConfig uses a bounded, short-lived cache independent of API-key auth cache.
// A disabled group never checks a user's shared pause state.
func (s *GroupAntiDistillationService) GetConfig(ctx context.Context, groupID int64) (*GroupAntiDistillationConfig, error) {
	if s == nil || s.settings == nil || s.groups == nil {
		return nil, infraerrors.ServiceUnavailable("GROUP_PROTECTION_UNAVAILABLE", "分组保护暂时不可用")
	}
	if groupID <= 0 {
		return nil, ErrGroupNotFound
	}
	now := time.Now()
	s.mu.Lock()
	if cached, ok := s.configs[groupID]; ok && now.Before(cached.expiresAt) {
		cfg := cached.config
		s.mu.Unlock()
		return &cfg, nil
	}
	s.mu.Unlock()
	// A waiting caller can cancel independently; unrelated groups never wait on
	// each other's SQL while holding the cache lock.
	loaded := s.configLoads.DoChan(strconv.FormatInt(groupID, 10), func() (any, error) {
		s.mu.Lock()
		epoch := s.configEpoch
		if cached, ok := s.configs[groupID]; ok && time.Now().Before(cached.expiresAt) {
			cfg := cached.config
			s.mu.Unlock()
			return cfg, nil
		}
		s.mu.Unlock()
		loadedAt := time.Now()
		cfg, err := s.loadConfig(ctx, groupID)
		if err != nil {
			return nil, err
		}
		s.mu.Lock()
		if epoch == s.configEpoch {
			s.cacheConfigLocked(groupID, cfg, loadedAt)
		}
		s.mu.Unlock()
		return cfg, nil
	})
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case result := <-loaded:
		if result.Err != nil {
			return nil, result.Err
		}
		cfg, ok := result.Val.(GroupAntiDistillationConfig)
		if !ok {
			return nil, errors.New("invalid group protection config result")
		}
		return &cfg, nil
	}
}

func (s *GroupAntiDistillationService) loadConfig(ctx context.Context, groupID int64) (GroupAntiDistillationConfig, error) {
	group, err := s.groups.GetByIDLite(ctx, groupID)
	if err != nil {
		return GroupAntiDistillationConfig{}, err
	}
	if group == nil {
		return GroupAntiDistillationConfig{}, ErrGroupNotFound
	}
	cfg := DefaultGroupAntiDistillationConfig()
	if group.Platform == PlatformOpenAI {
		raw, err := s.settings.GetValue(ctx, groupAntiDistillationSettingKey(groupID))
		if err != nil && !errors.Is(err, ErrSettingNotFound) {
			return cfg, fmt.Errorf("read group protection config: %w", err)
		}
		if err == nil && strings.TrimSpace(raw) != "" {
			if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
				return cfg, errors.New("invalid stored group protection config")
			}
			if cfg.PauseMinutes == 0 {
				cfg.PauseMinutes = DefaultGroupAntiDistillationConfig().PauseMinutes
			}
			if err := validateGroupAntiDistillationConfig(&cfg); err != nil {
				return cfg, err
			}
		}
	}
	return cfg, nil
}

func validateGroupAntiDistillationConfig(cfg *GroupAntiDistillationConfig) error {
	defaults := DefaultGroupAntiDistillationConfig()
	if cfg.LowTokenThreshold == 0 {
		cfg.LowTokenThreshold = defaults.LowTokenThreshold
	}
	if cfg.LowTokenSampleCount == 0 {
		cfg.LowTokenSampleCount = defaults.LowTokenSampleCount
	}
	if cfg.LowTokenMinSamples == 0 {
		cfg.LowTokenMinSamples = defaults.LowTokenMinSamples
	}
	if cfg.LowTokenWindowMinutes == 0 {
		cfg.LowTokenWindowMinutes = defaults.LowTokenWindowMinutes
	}
	if cfg.PauseMinutes < 1 || cfg.PauseMinutes > 1440 {
		return infraerrors.BadRequest("INVALID_GROUP_ANTI_DISTILLATION", "暂停请求时长必须为 1–1440 分钟")
	}
	if cfg.LowTokenThreshold < 1 || cfg.LowTokenThreshold > 1000 || cfg.LowTokenSampleCount < 5 || cfg.LowTokenSampleCount > 100 || cfg.LowTokenMinSamples < 2 || cfg.LowTokenMinSamples > cfg.LowTokenSampleCount || cfg.LowTokenWindowMinutes < 1 || cfg.LowTokenWindowMinutes > 1440 || cfg.ProbeAPIKeyID < 0 {
		return infraerrors.BadRequest("INVALID_GROUP_LOW_TOKEN_POLICY", "低 token 阈值需为 1–1000，样本数需为 5–100，触发数需为 2 至样本数，时间窗需为 1–1440 分钟")
	}
	return nil
}

// SaveConfig updates only this group's independent setting. It does not save the
// rest of the group form or invalidate unrelated users or accounts.
func (s *GroupAntiDistillationService) SaveConfig(ctx context.Context, groupID int64, cfg GroupAntiDistillationConfig) error {
	if err := validateGroupAntiDistillationConfig(&cfg); err != nil {
		return err
	}
	if s == nil || s.groups == nil || s.settings == nil {
		return infraerrors.ServiceUnavailable("GROUP_PROTECTION_UNAVAILABLE", "分组保护暂时不可用")
	}
	group, err := s.groups.GetByIDLite(ctx, groupID)
	if err != nil {
		return err
	}
	if group == nil {
		return ErrGroupNotFound
	}
	if group.Platform != PlatformOpenAI {
		return infraerrors.BadRequest("GROUP_PROTECTION_OPENAI_ONLY", "仅 OpenAI 分组支持此保护")
	}
	raw, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	if err := s.settings.Set(ctx, groupAntiDistillationSettingKey(groupID), string(raw)); err != nil {
		return err
	}
	s.mu.Lock()
	s.configEpoch++
	delete(s.configs, groupID)
	s.mu.Unlock()
	// In-flight reads from before the save may finish, but cannot repopulate the
	// cache. Invalidation instead of setting avoids concurrent-save cache races.
	s.configLoads.Forget(strconv.FormatInt(groupID, 10))
	return nil
}

func (s *GroupAntiDistillationService) cacheConfigLocked(groupID int64, cfg GroupAntiDistillationConfig, now time.Time) {
	if s.configs == nil {
		s.configs = make(map[int64]groupAntiDistillationCachedConfig)
	}
	if len(s.configs) >= groupAntiDistillationCacheLimit {
		var oldestID int64
		var oldest time.Time
		for id, cached := range s.configs {
			if !now.Before(cached.expiresAt) {
				delete(s.configs, id)
			} else if oldest.IsZero() || cached.expiresAt.Before(oldest) {
				oldestID, oldest = id, cached.expiresAt
			}
		}
		if len(s.configs) >= groupAntiDistillationCacheLimit {
			delete(s.configs, oldestID)
		}
	}
	s.configs[groupID] = groupAntiDistillationCachedConfig{config: cfg, expiresAt: now.Add(groupAntiDistillationConfigTTL)}
}

// Check returns the remaining pause for enabled groups only. Errors must be
// treated as fail-open by admission; storage failures never establish a pause.
func (s *GroupAntiDistillationService) Check(ctx context.Context, userID, groupID int64, probeKeyIDs ...int64) (time.Duration, error) {
	if s == nil || userID <= 0 || groupID <= 0 {
		return 0, nil
	}
	cfg, err := s.GetConfig(ctx, groupID)
	if err != nil {
		return 0, err
	}
	if !cfg.Enabled && !cfg.LowTokenEnabled {
		return 0, nil
	}
	if cfg.ProbeAPIKeyID > 0 && len(probeKeyIDs) > 0 && probeKeyIDs[0] == cfg.ProbeAPIKeyID {
		return 0, nil
	}
	if s.cache == nil {
		return 0, errors.New("group protection cache unavailable")
	}
	return s.cache.PauseRemaining(ctx, userID, groupID)
}

// Observe is separate from billing's lossy usage queue. Callers supply final,
// successful text-generation results with explicit total usage. Cache usage can
// be unknown for low-token detection but is required for zero-cache detection.
// requestID identifies one logical gateway request or WS turn.
func (s *GroupAntiDistillationService) Observe(ctx context.Context, key *APIKey, requestID string, cacheReadTokens int, cacheReadKnown bool, inputTokens, outputTokens int) {
	if s == nil || key == nil || key.UserID <= 0 || key.Group == nil || key.Group.Platform != PlatformOpenAI || inputTokens < 0 || outputTokens < 0 || strings.TrimSpace(requestID) == "" {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	cfg, err := s.GetConfig(ctx, key.Group.ID)
	if err != nil {
		slog.Warn("group usage-protection config unavailable", "group_id", key.Group.ID)
		return
	}
	if (!cfg.Enabled && !cfg.LowTokenEnabled) || s.cache == nil {
		return
	}
	if cfg.ProbeAPIKeyID > 0 && key.ID == cfg.ProbeAPIKeyID {
		return
	}
	var triggered bool
	reason := "zero_cache"
	var until time.Time
	if cfg.Enabled && cacheReadKnown && cacheReadTokens >= 0 {
		triggered, until, err = s.observe(ctx, key.UserID, key.Group.ID, requestID, cacheReadTokens, time.Duration(cfg.PauseMinutes)*time.Minute)
		if err != nil {
			slog.Warn("group zero-cache protection observation unavailable", "group_id", key.Group.ID)
		}
	}
	if cfg.LowTokenEnabled {
		low := lowTokenUsage(inputTokens, outputTokens, cfg.LowTokenThreshold)
		lowTriggered, lowUntil, lowErr := s.cache.ObserveLowTokens(ctx, key.UserID, key.Group.ID, requestID, low, cfg.LowTokenSampleCount, cfg.LowTokenMinSamples, time.Duration(cfg.LowTokenWindowMinutes)*time.Minute, time.Duration(cfg.PauseMinutes)*time.Minute, requestStart(ctx))
		if lowErr != nil {
			slog.Warn("group low-token protection observation unavailable", "group_id", key.Group.ID)
		} else if lowTriggered {
			triggered, until = true, lowUntil
			reason = "low_token"
		}
	}
	if triggered {
		slog.Info("group usage protection restricted low-flow requests", "user_id", key.UserID, "group_id", key.Group.ID, "pause_minutes", cfg.PauseMinutes)
		s.recordPause(ctx, key, requestID, reason, *cfg, until)
		s.notify(key.UserID, until, reason, *cfg)
	}
}

func lowTokenUsage(inputTokens, outputTokens, threshold int) bool {
	return threshold > 0 && inputTokens >= 0 && outputTokens >= 0 && inputTokens < threshold && outputTokens < threshold
}

func requestStart(ctx context.Context) time.Time {
	startedAt, _ := ctx.Value(groupAntiDistillationRequestStartKey{}).(time.Time)
	return startedAt
}

func (s *GroupAntiDistillationService) observe(ctx context.Context, userID, groupID int64, requestID string, cacheReadTokens int, pause time.Duration) (bool, time.Time, error) {
	startedAt, _ := ctx.Value(groupAntiDistillationRequestStartKey{}).(time.Time)
	return s.cache.Observe(ctx, userID, groupID, requestID, cacheReadTokens == 0, pause, startedAt)
}

func (s *GroupAntiDistillationService) notify(userID int64, until time.Time, reason string, cfg GroupAntiDistillationConfig) {
	if s.email == nil || s.users == nil {
		slog.Warn("group zero-cache protection email unavailable", "user_id", userID)
		return
	}
	// No idle goroutines or unbounded request-triggered work. The pause remains
	// authoritative even when SMTP is unavailable or notification capacity is full.
	select {
	case s.notifications <- struct{}{}:
	default:
		slog.Warn("group zero-cache protection email capacity exceeded", "user_id", userID)
		return
	}
	go func() {
		defer func() { <-s.notifications }()
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		user, err := s.users.GetByID(ctx, userID)
		if err != nil || user == nil || strings.TrimSpace(user.Email) == "" {
			slog.Warn("group zero-cache protection email recipient unavailable", "user_id", userID)
			return
		}
		body := fmt.Sprintf("<p>%s</p><p>仅暂停此分组中完整文本输入估算与显式输出上限均低于 %d token 的低流请求；未限制输出、历史上下文或输入无法确认时放行。冷却至 %s（UTC）自动解除；已有响应继续完成，不禁用 API Key。</p>", pauseExplanation(reason, cfg), cfg.LowTokenThreshold, until.UTC().Format("2006-01-02 15:04:05"))
		if s.email.SendEmail(ctx, user.Email, "低流请求暂时受限：分组用量保护", body) == nil {
			return
		}
		// An uncertain SMTP acknowledgement must not cause a duplicate email.
		// SMTP errors may include recipient addresses, so do not log raw errors.
		slog.Warn("group zero-cache protection email delivery failed", "user_id", userID)
	}()
}
