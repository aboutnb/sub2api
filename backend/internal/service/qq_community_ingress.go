package service

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/lib/pq"
)

var (
	ErrQQCommunityDisabled       = errors.New("QQ community integration is disabled")
	ErrQQCommunityInvalidWebhook = errors.New("invalid QQ community webhook")
	ErrQQCommunityDuplicateEvent = errors.New("duplicate QQ community event")
	ErrQQCommunityManagedByBot   = errors.New("QQ application is managed by QQBot")
	ErrQQCommunityLegacyOnly     = errors.New("QQ community management only supports existing applications")
)

type QQCommunityAppConfig struct {
	AppID           string
	AppSecret       string
	Enabled         bool
	AllowedGroupIDs []string
}

type QQCommunityPublicConfig struct {
	AppID            string   `json:"app_id"`
	Enabled          bool     `json:"enabled"`
	AllowedGroupIDs  []string `json:"allowed_group_ids"`
	SecretConfigured bool     `json:"secret_configured"`
	ManagedByBot     bool     `json:"managed_by_bot"`
}

type QQCommunityIngressResult struct {
	Duplicate bool
	EventID   string
	EventType string
}

type QQCommunityBindCode struct {
	Code      string    `json:"code"`
	ExpiresAt time.Time `json:"expires_at"`
}

type QQCommunityBinding struct {
	AppID     string    `json:"app_id"`
	MemberID  string    `json:"member_id"`
	GroupID   string    `json:"group_id"`
	Nickname  string    `json:"nickname"`
	CreatedAt time.Time `json:"created_at"`
}

type QQCommunityGroupSettings struct {
	AppID            string    `json:"app_id"`
	GroupID          string    `json:"group_id"`
	CheckinEnabled   bool      `json:"checkin_enabled"`
	CheckinAmount    string    `json:"checkin_amount"`
	ActivityMessages int       `json:"activity_messages"`
	ActivityAmount   string    `json:"activity_amount"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type QQCommunityBalanceCacheInvalidator interface {
	InvalidateUserBalance(context.Context, int64) error
}

var qqCommunityAmountPattern = regexp.MustCompile(`^(0|[1-9][0-9]{0,3})(\.[0-9]{1,8})?$`)

type qqCommunityPayload struct {
	ID   string          `json:"id"`
	Op   int             `json:"op"`
	Type string          `json:"t"`
	Data json.RawMessage `json:"d"`
}

type qqCommunityEvent struct {
	GroupID   string          `json:"group_openid"`
	MemberID  string          `json:"member_openid"`
	Nickname  string          `json:"nickname"`
	Timestamp json.RawMessage `json:"timestamp"`
	Content   string          `json:"content"`
	Author    struct {
		MemberID string `json:"member_openid"`
		Nickname string `json:"username"`
	} `json:"author"`
}

// QQCommunityIngress stores only authenticated event metadata and a payload
// digest. The raw body and secret are never persisted in event receipts.
type QQCommunityIngress struct {
	db           *sql.DB
	encryptor    SecretEncryptor
	balanceCache QQCommunityBalanceCacheInvalidator
}

func NewQQCommunityIngress(db *sql.DB, encryptor SecretEncryptor) *QQCommunityIngress {
	return &QQCommunityIngress{db: db, encryptor: encryptor}
}

func ProvideQQCommunityIngress(db *sql.DB, encryptor SecretEncryptor, cache *BillingCacheService) *QQCommunityIngress {
	s := NewQQCommunityIngress(db, encryptor)
	s.SetBalanceCacheInvalidator(cache)
	return s
}

func (s *QQCommunityIngress) SetBalanceCacheInvalidator(invalidator QQCommunityBalanceCacheInvalidator) {
	if s != nil {
		s.balanceCache = invalidator
	}
}

// Include live QQBot configurations even if no legacy row existed at activation.
const managedQQApps = `WITH managed AS (
	SELECT app_id FROM qq_bot_community_upgrades
	UNION
	SELECT cfg->>'app_id' FROM (SELECT (SELECT NULLIF(value,'') FROM settings WHERE key='qq_bot_config')::jsonb AS cfg) bot
	WHERE cfg->>'enabled'='true'
)`

func lockLegacyQQApp(ctx context.Context, tx *sql.Tx, appID string) error {
	// Acquire the same transaction lock as qqbot/config.go before reading ownership.
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(71427101)`); err != nil {
		return err
	}
	var managed, exists bool
	if err := tx.QueryRowContext(ctx, managedQQApps+`
		SELECT EXISTS(SELECT 1 FROM managed WHERE app_id=$1),
		       EXISTS(SELECT 1 FROM qq_community_apps WHERE app_id=$1)`, appID).Scan(&managed, &exists); err != nil {
		return err
	}
	if managed {
		return ErrQQCommunityManagedByBot
	}
	if !exists {
		return ErrQQCommunityLegacyOnly
	}
	return nil
}

func (s *QQCommunityIngress) UpdateExistingApp(ctx context.Context, cfg QQCommunityAppConfig) (QQCommunityPublicConfig, error) {
	if s == nil || s.db == nil || s.encryptor == nil {
		return QQCommunityPublicConfig{}, errors.New("QQ community ingress unavailable")
	}
	cfg.AppID = strings.TrimSpace(cfg.AppID)
	cfg.AppSecret = strings.TrimSpace(cfg.AppSecret)
	if len(cfg.AppID) == 0 || len(cfg.AppID) > 128 || len(cfg.AppSecret) > 256 {
		return QQCommunityPublicConfig{}, errors.New("invalid QQ app configuration")
	}
	groups := make([]string, 0, len(cfg.AllowedGroupIDs))
	seen := make(map[string]struct{}, len(cfg.AllowedGroupIDs))
	for _, groupID := range cfg.AllowedGroupIDs {
		groupID = strings.TrimSpace(groupID)
		if groupID == "" || len(groupID) > 128 {
			return QQCommunityPublicConfig{}, errors.New("invalid QQ group id")
		}
		if _, ok := seen[groupID]; !ok {
			groups = append(groups, groupID)
			seen[groupID] = struct{}{}
		}
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return QQCommunityPublicConfig{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if err := lockLegacyQQApp(ctx, tx, cfg.AppID); err != nil {
		return QQCommunityPublicConfig{}, err
	}
	var encrypted string
	if cfg.AppSecret != "" {
		encrypted, err = s.encryptor.Encrypt(cfg.AppSecret)
		if err != nil {
			return QQCommunityPublicConfig{}, fmt.Errorf("encrypt QQ app secret: %w", err)
		}
	}
	result, err := tx.ExecContext(ctx, `UPDATE qq_community_apps
		SET encrypted_app_secret=COALESCE(NULLIF($2,''),encrypted_app_secret),
		    enabled=$3, allowed_group_ids=$4, updated_at=NOW()
		WHERE app_id=$1 AND ($2<>'' OR encrypted_app_secret<>'')`,
		cfg.AppID, encrypted, cfg.Enabled, pq.Array(groups))
	if err != nil {
		return QQCommunityPublicConfig{}, err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return QQCommunityPublicConfig{}, err
	}
	if count == 0 {
		if encrypted == "" {
			return QQCommunityPublicConfig{}, errors.New("QQ app secret is required")
		}
		return QQCommunityPublicConfig{}, ErrQQCommunityLegacyOnly
	}
	if err := tx.Commit(); err != nil {
		return QQCommunityPublicConfig{}, err
	}
	return QQCommunityPublicConfig{
		AppID: cfg.AppID, Enabled: cfg.Enabled, AllowedGroupIDs: groups, SecretConfigured: true,
	}, nil
}

func (s *QQCommunityIngress) PublicAppConfig(ctx context.Context) (QQCommunityPublicConfig, error) {
	if s == nil || s.db == nil {
		return QQCommunityPublicConfig{}, errors.New("QQ community ingress unavailable")
	}
	var cfg QQCommunityPublicConfig
	var groups pq.StringArray
	err := s.db.QueryRowContext(ctx, managedQQApps+`
		SELECT a.app_id,a.enabled,a.allowed_group_ids,m.app_id IS NOT NULL AS managed_by_bot
		FROM qq_community_apps a LEFT JOIN managed m USING(app_id)
		ORDER BY managed_by_bot, a.enabled DESC, a.app_id LIMIT 1`).
		Scan(&cfg.AppID, &cfg.Enabled, &groups, &cfg.ManagedByBot)
	if errors.Is(err, sql.ErrNoRows) {
		return QQCommunityPublicConfig{AllowedGroupIDs: []string{}}, nil
	}
	if err != nil {
		return QQCommunityPublicConfig{}, err
	}
	cfg.AllowedGroupIDs = []string(groups)
	cfg.SecretConfigured = true
	return cfg, nil
}

func (s *QQCommunityIngress) HasActiveApp(ctx context.Context, appID string) (bool, error) {
	if s == nil || s.db == nil {
		return false, errors.New("QQ community ingress unavailable")
	}
	var active bool
	err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM qq_community_apps WHERE app_id=$1 AND enabled)`, appID).Scan(&active)
	return active, err
}

func (s *QQCommunityIngress) Challenge(ctx context.Context, appID string, data json.RawMessage) (map[string]string, error) {
	if s == nil || s.db == nil || s.encryptor == nil {
		return nil, errors.New("QQ community ingress unavailable")
	}
	var encrypted string
	var enabled bool
	if err := s.db.QueryRowContext(ctx, `SELECT encrypted_app_secret,enabled FROM qq_community_apps WHERE app_id=$1`, strings.TrimSpace(appID)).Scan(&encrypted, &enabled); err != nil || !enabled {
		return nil, ErrQQCommunityInvalidWebhook
	}
	secret, err := s.encryptor.Decrypt(encrypted)
	if err != nil {
		return nil, ErrQQCommunityInvalidWebhook
	}
	var challenge struct {
		PlainToken string `json:"plain_token"`
		EventTS    string `json:"event_ts"`
	}
	if json.Unmarshal(data, &challenge) != nil || len(challenge.PlainToken) == 0 || len(challenge.PlainToken) > 128 || len(challenge.EventTS) == 0 || len(challenge.EventTS) > 20 {
		return nil, ErrQQCommunityInvalidWebhook
	}
	for _, r := range challenge.PlainToken {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_', r == '=', r == '-':
		default:
			return nil, ErrQQCommunityInvalidWebhook
		}
	}
	if _, err := strconv.ParseInt(challenge.EventTS, 10, 64); err != nil {
		return nil, ErrQQCommunityInvalidWebhook
	}
	seed := []byte(secret)
	for len(seed) < ed25519.SeedSize {
		seed = append(seed, []byte(secret)...)
	}
	key := ed25519.NewKeyFromSeed(seed[:ed25519.SeedSize])
	return map[string]string{
		"plain_token": challenge.PlainToken,
		"signature":   hex.EncodeToString(ed25519.Sign(key, []byte(challenge.EventTS+challenge.PlainToken))),
	}, nil
}

func (s *QQCommunityIngress) Receive(ctx context.Context, appID, timestamp, signature string, body []byte, now time.Time) (QQCommunityIngressResult, error) {
	if s == nil || s.db == nil || s.encryptor == nil {
		return QQCommunityIngressResult{}, errors.New("QQ community ingress unavailable")
	}
	appID = strings.TrimSpace(appID)
	if appID == "" || len(body) == 0 || len(body) > 2<<20 {
		return QQCommunityIngressResult{}, ErrQQCommunityInvalidWebhook
	}
	var encrypted string
	var enabled bool
	var groups pq.StringArray
	if err := s.db.QueryRowContext(ctx, `SELECT encrypted_app_secret, enabled, allowed_group_ids FROM qq_community_apps WHERE app_id=$1`, appID).Scan(&encrypted, &enabled, &groups); err != nil {
		return QQCommunityIngressResult{}, ErrQQCommunityInvalidWebhook
	}
	if !enabled {
		return QQCommunityIngressResult{}, ErrQQCommunityDisabled
	}
	secret, err := s.encryptor.Decrypt(encrypted)
	if err != nil || !verifyQQCommunitySignature(secret, timestamp, signature, body, now) {
		return QQCommunityIngressResult{}, ErrQQCommunityInvalidWebhook
	}
	var payload qqCommunityPayload
	if json.Unmarshal(body, &payload) != nil || payload.Op != 0 || payload.ID == "" || len(payload.ID) > 128 || payload.Type == "" || len(payload.Type) > 96 {
		return QQCommunityIngressResult{}, ErrQQCommunityInvalidWebhook
	}
	var event qqCommunityEvent
	if json.Unmarshal(payload.Data, &event) != nil {
		return QQCommunityIngressResult{}, ErrQQCommunityInvalidWebhook
	}
	if event.MemberID == "" {
		event.MemberID = event.Author.MemberID
	}
	if event.Nickname == "" {
		event.Nickname = event.Author.Nickname
	}
	if event.GroupID == "" || len(event.GroupID) > 128 || event.MemberID == "" || len(event.MemberID) > 128 || !qqCommunityGroupAllowed(groups, event.GroupID) {
		return QQCommunityIngressResult{}, ErrQQCommunityInvalidWebhook
	}
	var membershipAt time.Time
	if payload.Type == "GROUP_MEMBER_ADD" || payload.Type == "GROUP_MEMBER_REMOVE" {
		var seconds int64
		if json.Unmarshal(event.Timestamp, &seconds) != nil || seconds <= 0 {
			return QQCommunityIngressResult{}, ErrQQCommunityInvalidWebhook
		}
		membershipAt = time.Unix(seconds, 0)
		if membershipAt.After(now.Add(time.Minute)) || membershipAt.Before(now.Add(-30*24*time.Hour)) {
			return QQCommunityIngressResult{}, ErrQQCommunityInvalidWebhook
		}
	}
	digest := sha256.Sum256(body)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return QQCommunityIngressResult{}, err
	}
	defer func() { _ = tx.Rollback() }()
	// Serialize an in-flight callback with the full-bot activation transaction.
	if err = tx.QueryRowContext(ctx, `SELECT enabled FROM qq_community_apps WHERE app_id=$1 FOR SHARE`, appID).Scan(&enabled); err != nil {
		return QQCommunityIngressResult{}, err
	}
	if !enabled {
		return QQCommunityIngressResult{}, ErrQQCommunityDisabled
	}
	result, err := tx.ExecContext(ctx, `
		INSERT INTO qq_community_event_receipts(app_id,event_id,event_type,group_id,member_id,payload_sha256)
		VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT(app_id,event_id) DO NOTHING`,
		appID, payload.ID, payload.Type, event.GroupID, event.MemberID, hex.EncodeToString(digest[:]))
	if err != nil {
		return QQCommunityIngressResult{}, err
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return QQCommunityIngressResult{}, err
	}
	if changed == 0 {
		return QQCommunityIngressResult{Duplicate: true, EventID: payload.ID, EventType: payload.Type}, nil
	}
	var creditedUser int64
	switch payload.Type {
	case "GROUP_MEMBER_ADD":
		_, err = tx.ExecContext(ctx, `
			INSERT INTO qq_community_members(app_id,group_id,member_id,nickname,active,first_seen_at,last_seen_at,last_membership_at)
			VALUES($1,$2,$3,$4,TRUE,$5,$5,$5)
			ON CONFLICT(app_id,group_id,member_id) DO UPDATE SET nickname=EXCLUDED.nickname,active=TRUE,
			 last_seen_at=GREATEST(qq_community_members.last_seen_at,EXCLUDED.last_seen_at),
			 last_membership_at=EXCLUDED.last_membership_at
			WHERE EXCLUDED.last_membership_at>qq_community_members.last_membership_at`,
			appID, event.GroupID, event.MemberID, event.Nickname, membershipAt)
	case "GROUP_MEMBER_REMOVE":
		result, err = tx.ExecContext(ctx, `INSERT INTO qq_community_members(app_id,group_id,member_id,active,first_seen_at,last_seen_at,last_membership_at)
			VALUES($1,$2,$3,FALSE,$4,$4,$4) ON CONFLICT(app_id,group_id,member_id) DO UPDATE
			SET active=FALSE,last_membership_at=EXCLUDED.last_membership_at
			WHERE qq_community_members.last_membership_at<EXCLUDED.last_membership_at`,
			appID, event.GroupID, event.MemberID, membershipAt)
		if err == nil {
			changed, err = result.RowsAffected()
		}
		if err == nil && changed > 0 {
			_, err = tx.ExecContext(ctx, `DELETE FROM qq_community_transfer_requests t USING qq_community_bindings b
				WHERE b.app_id=$1 AND b.member_id=$2 AND b.group_id=$3 AND t.app_id=b.app_id
				AND (t.from_user_id=b.user_id OR t.to_user_id=b.user_id)`, appID, event.MemberID, event.GroupID)
		}
		if err == nil && changed > 0 {
			_, err = tx.ExecContext(ctx, `DELETE FROM qq_community_bindings WHERE app_id=$1 AND member_id=$2 AND group_id=$3`, appID, event.MemberID, event.GroupID)
		}
	case "GROUP_AT_MESSAGE_CREATE", "GROUP_MESSAGE_CREATE":
		words := strings.Fields(event.Content)
		if len(words) == 2 && (words[0] == "/bind" || words[0] == "绑定") && validQQCommunityBindCode(words[1]) {
			codeHash := qqCommunityHash(words[1])
			_, err = tx.ExecContext(ctx, `UPDATE qq_community_bind_requests
				SET requested_member_id=$1,requested_group_id=$2,requested_nickname=$3
				WHERE app_id=$4 AND code_hash=$5 AND expires_at>NOW() AND requested_member_id=''`,
				event.MemberID, event.GroupID, event.Nickname, appID, codeHash)
		}
		if err == nil && strings.TrimSpace(event.Content) == "签到" {
			creditedUser, err = s.grantDailyCheckin(ctx, tx, appID, event.GroupID, event.MemberID, now)
		} else if len(words) > 0 && (words[0] == "转账" || words[0] == "/transfer") {
			if len(words) == 3 {
				err = queueQQGroupTransfer(ctx, tx, appID, event.GroupID, event.MemberID, words[1], words[2])
			}
		} else if err == nil && len(words) > 0 && words[0] != "/bind" && words[0] != "绑定" {
			creditedUser, err = recordQQGroupActivity(ctx, tx, appID, event.GroupID, event.MemberID, now)
		}
	}
	if err != nil {
		return QQCommunityIngressResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return QQCommunityIngressResult{}, err
	}
	if creditedUser > 0 {
		s.refreshBalances(ctx, creditedUser)
	}
	return QQCommunityIngressResult{EventID: payload.ID, EventType: payload.Type}, nil
}

func (s *QQCommunityIngress) GetGroupSettings(ctx context.Context, appID, groupID string) (QQCommunityGroupSettings, error) {
	var settings QQCommunityGroupSettings
	err := s.db.QueryRowContext(ctx, `SELECT app_id,group_id,checkin_enabled,checkin_amount::text,updated_at,activity_messages,activity_amount::text
		FROM qq_community_group_settings WHERE app_id=$1 AND group_id=$2`, appID, groupID).
		Scan(&settings.AppID, &settings.GroupID, &settings.CheckinEnabled, &settings.CheckinAmount, &settings.UpdatedAt, &settings.ActivityMessages, &settings.ActivityAmount)
	if errors.Is(err, sql.ErrNoRows) {
		return QQCommunityGroupSettings{AppID: appID, GroupID: groupID, CheckinAmount: "0"}, nil
	}
	return settings, err
}

func (s *QQCommunityIngress) SaveGroupSettings(ctx context.Context, settings QQCommunityGroupSettings) error {
	settings.AppID = strings.TrimSpace(settings.AppID)
	settings.GroupID = strings.TrimSpace(settings.GroupID)
	settings.CheckinAmount = strings.TrimSpace(settings.CheckinAmount)
	settings.ActivityAmount = strings.TrimSpace(settings.ActivityAmount)
	if settings.AppID == "" || len(settings.AppID) > 128 || settings.GroupID == "" || len(settings.GroupID) > 128 ||
		!qqCommunityAmountPattern.MatchString(settings.CheckinAmount) {
		return errors.New("invalid QQ community group settings")
	}
	amount, err := strconv.ParseFloat(settings.CheckinAmount, 64)
	if settings.ActivityAmount == "" {
		settings.ActivityAmount = "0"
	}
	activityAmount, parseErr := strconv.ParseFloat(settings.ActivityAmount, 64)
	if settings.ActivityMessages < 0 || settings.ActivityMessages > 10000 || !qqCommunityAmountPattern.MatchString(settings.ActivityAmount) || parseErr != nil || activityAmount > 1000 || settings.ActivityMessages > 0 && activityAmount <= 0 {
		return errors.New("invalid QQ activity reward")
	}
	if err != nil || amount > 1000 || (settings.CheckinEnabled && amount <= 0) {
		return errors.New("invalid QQ community reward amount")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := lockLegacyQQApp(ctx, tx, settings.AppID); err != nil {
		return err
	}
	var allowed bool
	if err := tx.QueryRowContext(ctx, `SELECT enabled AND $2=ANY(allowed_group_ids) FROM qq_community_apps WHERE app_id=$1`, settings.AppID, settings.GroupID).Scan(&allowed); err != nil || !allowed {
		return errors.New("QQ community group is not enabled or allowed")
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO qq_community_group_settings(app_id,group_id,checkin_enabled,checkin_amount,activity_messages,activity_amount,updated_at)
		VALUES($1,$2,$3,$4,$5,$6,NOW()) ON CONFLICT(app_id,group_id) DO UPDATE SET activity_messages=EXCLUDED.activity_messages,activity_amount=EXCLUDED.activity_amount,
		checkin_enabled=EXCLUDED.checkin_enabled,checkin_amount=EXCLUDED.checkin_amount,updated_at=NOW()`,
		settings.AppID, settings.GroupID, settings.CheckinEnabled, settings.CheckinAmount, settings.ActivityMessages, settings.ActivityAmount)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (s *QQCommunityIngress) grantDailyCheckin(ctx context.Context, tx *sql.Tx, appID, groupID, memberID string, now time.Time) (int64, error) {
	var enabled bool
	var amount string
	err := tx.QueryRowContext(ctx, `SELECT checkin_enabled,checkin_amount::text FROM qq_community_group_settings WHERE app_id=$1 AND group_id=$2`, appID, groupID).Scan(&enabled, &amount)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && !enabled) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	activityKey := fmt.Sprintf("checkin:%s:%s:%s", groupID, memberID, now.UTC().Format("2006-01-02"))
	var userID int64
	err = tx.QueryRowContext(ctx, `INSERT INTO qq_community_rewards(app_id,activity_key,kind,group_id,member_id,user_id,amount)
		SELECT $1,$2,'checkin',$3,$4,b.user_id,$5 FROM qq_community_bindings b JOIN users u ON u.id=b.user_id
		WHERE b.app_id=$1 AND b.group_id=$3 AND b.member_id=$4 AND u.status='active' AND u.deleted_at IS NULL
		ON CONFLICT(app_id,activity_key) DO NOTHING RETURNING user_id`, appID, activityKey, groupID, memberID, amount).Scan(&userID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	result, err := tx.ExecContext(ctx, `UPDATE users SET balance=balance+$1,updated_at=NOW() WHERE id=$2 AND status='active' AND deleted_at IS NULL`, amount, userID)
	if err != nil {
		return 0, err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}
	if rows != 1 {
		return 0, errors.New("QQ community reward user became unavailable")
	}
	return userID, nil
}

func (s *QQCommunityIngress) refreshBalances(ctx context.Context, ids ...int64) {
	if s.balanceCache == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()
	for _, id := range ids {
		if err := s.balanceCache.InvalidateUserBalance(ctx, id); err != nil {
			slog.WarnContext(ctx, "QQ balance cache invalidation failed", "user_id", id, "error", err)
		}
	}
}

func (s *QQCommunityIngress) CreateBindCode(ctx context.Context, userID int64) (QQCommunityBindCode, error) {
	if s == nil || s.db == nil || userID <= 0 {
		return QQCommunityBindCode{}, errors.New("QQ community binding unavailable")
	}
	var appID string
	if err := s.db.QueryRowContext(ctx, `SELECT app_id FROM qq_community_apps WHERE enabled ORDER BY app_id LIMIT 1`).Scan(&appID); err != nil {
		return QQCommunityBindCode{}, ErrQQCommunityDisabled
	}
	var raw [12]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return QQCommunityBindCode{}, err
	}
	code := hex.EncodeToString(raw[:])
	expiresAt := time.Now().Add(10 * time.Minute)
	_, err := s.db.ExecContext(ctx, `INSERT INTO qq_community_bind_requests(user_id,app_id,code_hash,expires_at)
		SELECT $1,$2,$3,$4 FROM users WHERE id=$1 AND status='active' AND deleted_at IS NULL
		ON CONFLICT(user_id) DO UPDATE SET app_id=EXCLUDED.app_id,code_hash=EXCLUDED.code_hash,
		 requested_member_id='',requested_group_id='',requested_nickname='',expires_at=EXCLUDED.expires_at,created_at=NOW()`, userID, appID, qqCommunityHash(code), expiresAt)
	if err != nil {
		return QQCommunityBindCode{}, err
	}
	return QQCommunityBindCode{Code: code, ExpiresAt: expiresAt}, nil
}

func (s *QQCommunityIngress) ConfirmBinding(ctx context.Context, userID int64, code string) (QQCommunityBinding, error) {
	if s == nil || s.db == nil || userID <= 0 || !validQQCommunityBindCode(code) {
		return QQCommunityBinding{}, ErrQQCommunityInvalidWebhook
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return QQCommunityBinding{}, err
	}
	defer func() { _ = tx.Rollback() }()
	var binding QQCommunityBinding
	var expiresAt time.Time
	err = tx.QueryRowContext(ctx, `SELECT r.app_id,r.requested_member_id,r.requested_group_id,r.requested_nickname
		,r.expires_at
		FROM qq_community_bind_requests r JOIN users u ON u.id=r.user_id
		JOIN qq_community_apps a ON a.app_id=r.app_id
		WHERE r.user_id=$1 AND r.code_hash=$2 AND r.expires_at>NOW() AND r.requested_member_id<>''
		AND u.status='active' AND u.deleted_at IS NULL AND a.enabled AND r.requested_group_id=ANY(a.allowed_group_ids)
		FOR UPDATE OF r FOR NO KEY UPDATE OF u`, userID, qqCommunityHash(code)).
		Scan(&binding.AppID, &binding.MemberID, &binding.GroupID, &binding.Nickname, &expiresAt)
	if err != nil || !expiresAt.After(time.Now()) {
		return QQCommunityBinding{}, errors.New("QQ 绑定码无效、未在允许的群内使用或已过期")
	}
	err = tx.QueryRowContext(ctx, `INSERT INTO qq_community_bindings(app_id,member_id,user_id,group_id,nickname)
		VALUES($1,$2,$3,$4,$5) RETURNING created_at`, binding.AppID, binding.MemberID, userID, binding.GroupID, binding.Nickname).Scan(&binding.CreatedAt)
	if err != nil {
		return QQCommunityBinding{}, errors.New("该 QQ 身份或网站账号已绑定，不能重复绑定")
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM qq_community_bind_requests WHERE user_id=$1`, userID); err != nil {
		return QQCommunityBinding{}, err
	}
	if err := tx.Commit(); err != nil {
		return QQCommunityBinding{}, err
	}
	return binding, nil
}

func qqCommunityHash(value string) string {
	digest := sha256.Sum256([]byte(strings.TrimSpace(value)))
	return hex.EncodeToString(digest[:])
}

func validQQCommunityBindCode(value string) bool {
	if len(value) != 24 {
		return false
	}
	_, err := hex.DecodeString(value)
	return err == nil
}

func verifyQQCommunitySignature(secret, timestamp, signature string, body []byte, now time.Time) bool {
	ts, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil || now.Sub(time.Unix(ts, 0)) > 5*time.Minute || time.Unix(ts, 0).Sub(now) > time.Minute || secret == "" {
		return false
	}
	seed := []byte(secret)
	for len(seed) < ed25519.SeedSize {
		seed = append(seed, []byte(secret)...)
	}
	privateKey := ed25519.NewKeyFromSeed(seed[:ed25519.SeedSize])
	sig, err := hex.DecodeString(signature)
	if err != nil {
		return false
	}
	message := make([]byte, 0, len(timestamp)+len(body))
	message = append(message, timestamp...)
	message = append(message, body...)
	publicKey, ok := privateKey.Public().(ed25519.PublicKey)
	if !ok {
		return false
	}
	return ed25519.Verify(publicKey, message, sig)
}

func qqCommunityGroupAllowed(groups pq.StringArray, groupID string) bool {
	for _, allowed := range groups {
		if allowed == groupID {
			return true
		}
	}
	return false
}
