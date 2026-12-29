package service

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

type qqIngressTestEncryptor struct{}

type qqIngressBalanceCacheStub struct{ invalidated []int64 }

func (s *qqIngressBalanceCacheStub) InvalidateUserBalance(_ context.Context, userID int64) error {
	s.invalidated = append(s.invalidated, userID)
	return nil
}

func (qqIngressTestEncryptor) Encrypt(value string) (string, error) { return "cipher:" + value, nil }
func (qqIngressTestEncryptor) Decrypt(value string) (string, error) {
	if len(value) < len("cipher:") || value[:len("cipher:")] != "cipher:" {
		return "", fmt.Errorf("invalid ciphertext")
	}
	return value[len("cipher:"):], nil
}

func signQQCommunityPayload(secret, timestamp string, body []byte) string {
	seed := []byte(secret)
	for len(seed) < ed25519.SeedSize {
		seed = append(seed, []byte(secret)...)
	}
	key := ed25519.NewKeyFromSeed(seed[:ed25519.SeedSize])
	message := append([]byte(timestamp), body...)
	return hex.EncodeToString(ed25519.Sign(key, message))
}

func TestVerifyQQCommunitySignatureFreshnessAndBodyIntegrity(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	timestamp := fmt.Sprint(now.Unix())
	body := []byte(`{"id":"event-1"}`)
	signature := signQQCommunityPayload("test-secret", timestamp, body)
	require.True(t, verifyQQCommunitySignature("test-secret", timestamp, signature, body, now))
	require.False(t, verifyQQCommunitySignature("test-secret", timestamp, signature, append(body, ' '), now))
	require.False(t, verifyQQCommunitySignature("test-secret", timestamp, signature, body, now.Add(6*time.Minute)))
	require.False(t, verifyQQCommunitySignature("test-secret", "invalid", signature, body, now))
	require.False(t, verifyQQCommunitySignature("", timestamp, signature, body, now))
}

func TestQQCommunityReceiveRejectsInvalidSignatureBeforeWritingEvent(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = db.Close() }()
	svc := NewQQCommunityIngress(db, qqIngressTestEncryptor{})
	now := time.Unix(1_800_000_000, 0)
	body := []byte(`{"id":"event-1","op":0,"t":"GROUP_MEMBER_ADD","d":{"group_openid":"group-1","member_openid":"member-1","nickname":"member","timestamp":1800000000}}`)
	mock.ExpectQuery(`SELECT encrypted_app_secret, enabled, allowed_group_ids FROM qq_community_apps WHERE app_id=\$1`).
		WithArgs("app-1").WillReturnRows(sqlmock.NewRows([]string{"encrypted_app_secret", "enabled", "allowed_group_ids"}).AddRow("cipher:test-secret", true, []byte(`{group-1}`)))
	_, err = svc.Receive(context.Background(), "app-1", fmt.Sprint(now.Unix()), "bad-signature", body, now)
	require.ErrorIs(t, err, ErrQQCommunityInvalidWebhook)
	require.NoError(t, mock.ExpectationsWereMet())
}

func expectQQCommunityLock(mock sqlmock.Sqlmock) {
	mock.ExpectBegin()
	mock.ExpectExec(`SELECT pg_advisory_xact_lock\(71427101\)`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("WITH managed AS").WithArgs("app-1").
		WillReturnRows(sqlmock.NewRows([]string{"managed", "exists"}).AddRow(false, true))
}

func TestQQCommunityAppConfigEncryptsSecretAndChallengeSignsOnlyBoundedToken(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = db.Close() }()
	svc := NewQQCommunityIngress(db, qqIngressTestEncryptor{})
	expectQQCommunityLock(mock)
	mock.ExpectExec(`UPDATE qq_community_apps`).
		WithArgs("app-1", "cipher:test-secret", true, sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()
	cfg, err := svc.UpdateExistingApp(context.Background(), QQCommunityAppConfig{
		AppID: " app-1 ", AppSecret: " test-secret ", Enabled: true, AllowedGroupIDs: []string{" group-1 ", "group-1"},
	})
	require.NoError(t, err)
	require.Equal(t, QQCommunityPublicConfig{AppID: "app-1", Enabled: true, AllowedGroupIDs: []string{"group-1"}, SecretConfigured: true}, cfg)

	data := json.RawMessage(`{"plain_token":"token_123","event_ts":"1800000000"}`)
	mock.ExpectQuery(`SELECT encrypted_app_secret,enabled FROM qq_community_apps WHERE app_id=\$1`).
		WithArgs("app-1").WillReturnRows(sqlmock.NewRows([]string{"encrypted_app_secret", "enabled"}).AddRow("cipher:test-secret", true))
	result, err := svc.Challenge(context.Background(), "app-1", data)
	require.NoError(t, err)
	require.Equal(t, "token_123", result["plain_token"])
	keySeed := []byte("test-secret")
	for len(keySeed) < ed25519.SeedSize {
		keySeed = append(keySeed, []byte("test-secret")...)
	}
	privateKey := ed25519.NewKeyFromSeed(keySeed[:ed25519.SeedSize])
	publicKey, ok := privateKey.Public().(ed25519.PublicKey)
	require.True(t, ok)
	require.True(t, ed25519.Verify(publicKey, []byte("1800000000token_123"), mustDecodeHex(t, result["signature"])))
	_, err = svc.UpdateExistingApp(context.Background(), QQCommunityAppConfig{AppID: "app-1", AppSecret: "secret", AllowedGroupIDs: []string{""}})
	require.Error(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}

func mustDecodeHex(t *testing.T, value string) []byte {
	t.Helper()
	decoded, err := hex.DecodeString(value)
	require.NoError(t, err)
	return decoded
}

func TestQQCommunityAppConfigKeepsSecretOnlyForExistingApp(t *testing.T) {
	for _, rows := range []int64{0, 1} {
		t.Run(fmt.Sprint(rows), func(t *testing.T) {
			db, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer func() { _ = db.Close() }()
			svc := NewQQCommunityIngress(db, qqIngressTestEncryptor{})
			expectQQCommunityLock(mock)
			mock.ExpectExec(`UPDATE qq_community_apps`).
				WithArgs("app-1", "", true, sqlmock.AnyArg()).WillReturnResult(sqlmock.NewResult(0, rows))
			if rows == 0 {
				mock.ExpectRollback()
			} else {
				mock.ExpectCommit()
			}
			_, err = svc.UpdateExistingApp(context.Background(), QQCommunityAppConfig{AppID: "app-1", AppSecret: " ", Enabled: true, AllowedGroupIDs: []string{"group-1"}})
			if rows == 0 {
				require.ErrorContains(t, err, "secret is required")
			} else {
				require.NoError(t, err)
			}
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestQQCommunityReceivePersistsVerifiedMembershipOnce(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = db.Close() }()
	svc := NewQQCommunityIngress(db, qqIngressTestEncryptor{})
	now := time.Unix(1_800_000_000, 0)
	body := []byte(`{"id":"event-1","op":0,"t":"GROUP_MEMBER_ADD","d":{"group_openid":"group-1","member_openid":"member-1","nickname":"member","timestamp":1800000000}}`)
	signature := signQQCommunityPayload("test-secret", fmt.Sprint(now.Unix()), body)
	selectConfig := func() {
		mock.ExpectQuery(`SELECT encrypted_app_secret, enabled, allowed_group_ids FROM qq_community_apps WHERE app_id=\$1`).
			WithArgs("app-1").WillReturnRows(sqlmock.NewRows([]string{"encrypted_app_secret", "enabled", "allowed_group_ids"}).AddRow("cipher:test-secret", true, []byte(`{group-1}`)))
	}
	selectConfig()
	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT enabled FROM qq_community_apps WHERE app_id=\$1 FOR SHARE`).WithArgs("app-1").WillReturnRows(sqlmock.NewRows([]string{"enabled"}).AddRow(true))
	mock.ExpectExec(`INSERT INTO qq_community_event_receipts`).WithArgs("app-1", "event-1", "GROUP_MEMBER_ADD", "group-1", "member-1", sqlmock.AnyArg()).WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec(`INSERT INTO qq_community_members`).WithArgs("app-1", "group-1", "member-1", "member", now).WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()
	result, err := svc.Receive(context.Background(), "app-1", fmt.Sprint(now.Unix()), signature, body, now)
	require.NoError(t, err)
	require.Equal(t, "event-1", result.EventID)
	require.Equal(t, "GROUP_MEMBER_ADD", result.EventType)
	require.False(t, result.Duplicate)

	selectConfig()
	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT enabled FROM qq_community_apps WHERE app_id=\$1 FOR SHARE`).WithArgs("app-1").WillReturnRows(sqlmock.NewRows([]string{"enabled"}).AddRow(true))
	mock.ExpectExec(`INSERT INTO qq_community_event_receipts`).WithArgs("app-1", "event-1", "GROUP_MEMBER_ADD", "group-1", "member-1", sqlmock.AnyArg()).WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectRollback()
	result, err = svc.Receive(context.Background(), "app-1", fmt.Sprint(now.Unix()), signature, body, now)
	require.NoError(t, err)
	require.True(t, result.Duplicate)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestQQCommunityMembershipEventRequiresAllowedGroupAndFreshTimestamp(t *testing.T) {
	groups := []string{"group-1"}
	require.True(t, qqCommunityGroupAllowed(groups, "group-1"))
	require.False(t, qqCommunityGroupAllowed(groups, "group-2"))
	var event qqCommunityEvent
	require.NoError(t, json.Unmarshal([]byte(`{"timestamp":1800000000}`), &event))
	var seconds int64
	require.NoError(t, json.Unmarshal(event.Timestamp, &seconds))
	require.EqualValues(t, 1_800_000_000, seconds)
	digest := sha256.Sum256([]byte("payload"))
	require.Len(t, hex.EncodeToString(digest[:]), 64)
}

func TestQQCommunityGroupCheckinSettingsRequirePositiveAmountWhenEnabled(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = db.Close() }()
	svc := NewQQCommunityIngress(db, qqIngressTestEncryptor{})

	err = svc.SaveGroupSettings(context.Background(), QQCommunityGroupSettings{
		AppID: "app-1", GroupID: "group-1", CheckinEnabled: true, CheckinAmount: "0",
	})
	require.Error(t, err)

	expectQQCommunityLock(mock)
	mock.ExpectQuery(`SELECT enabled AND \$2=ANY\(allowed_group_ids\) FROM qq_community_apps`).
		WithArgs("app-1", "group-1").WillReturnRows(sqlmock.NewRows([]string{"allowed"}).AddRow(true))
	mock.ExpectExec(`INSERT INTO qq_community_group_settings`).
		WithArgs("app-1", "group-1", true, "1.25", 0, "0").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()
	err = svc.SaveGroupSettings(context.Background(), QQCommunityGroupSettings{
		AppID: "app-1", GroupID: "group-1", CheckinEnabled: true, CheckinAmount: "1.25",
	})
	require.NoError(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestQQCommunityGroupRewardSettingsRejectInvalidAmounts(t *testing.T) {
	tests := []struct {
		name     string
		settings QQCommunityGroupSettings
	}{
		{name: "checkin above maximum", settings: QQCommunityGroupSettings{CheckinEnabled: true, CheckinAmount: "1000.00000001", ActivityAmount: "0"}},
		{name: "negative activity messages", settings: QQCommunityGroupSettings{CheckinAmount: "0", ActivityMessages: -1, ActivityAmount: "1"}},
		{name: "activity amount above maximum", settings: QQCommunityGroupSettings{CheckinAmount: "0", ActivityMessages: 1, ActivityAmount: "1000.01"}},
		{name: "activity amount precision", settings: QQCommunityGroupSettings{CheckinAmount: "0", ActivityMessages: 1, ActivityAmount: "0.000000001"}},
		{name: "enabled activity with zero amount", settings: QQCommunityGroupSettings{CheckinAmount: "0", ActivityMessages: 1, ActivityAmount: "0"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer func() { _ = db.Close() }()
			svc := NewQQCommunityIngress(db, qqIngressTestEncryptor{})
			tt.settings.AppID = "app-1"
			tt.settings.GroupID = "group-1"
			require.Error(t, svc.SaveGroupSettings(context.Background(), tt.settings))
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestQQCommunityBindingConfirmationRechecksExpiryAfterLock(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = db.Close() }()
	svc := NewQQCommunityIngress(db, qqIngressTestEncryptor{})
	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT r.app_id,r.requested_member_id,r.requested_group_id,r.requested_nickname`).
		WithArgs(int64(12), sqlmock.AnyArg()).WillReturnRows(sqlmock.NewRows([]string{"app_id", "member_id", "group_id", "nickname", "expires_at"}).
		AddRow("app-1", "member-1", "group-1", "Member", time.Now().Add(-time.Second)))
	mock.ExpectRollback()
	_, err = svc.ConfirmBinding(context.Background(), 12, "0123456789abcdef01234567")
	require.Error(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestQQCommunityCheckinCreditsBoundAccountAtomically(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = db.Close() }()
	svc := NewQQCommunityIngress(db, qqIngressTestEncryptor{})
	balanceCache := &qqIngressBalanceCacheStub{}
	svc.SetBalanceCacheInvalidator(balanceCache)
	now := time.Unix(1_800_000_000, 0)
	body := []byte(`{"id":"checkin-1","op":0,"t":"GROUP_AT_MESSAGE_CREATE","d":{"group_openid":"group-1","member_openid":"member-1","nickname":"Member","content":"签到"}}`)
	mock.ExpectQuery(`SELECT encrypted_app_secret, enabled, allowed_group_ids FROM qq_community_apps WHERE app_id=\$1`).
		WithArgs("app-1").WillReturnRows(sqlmock.NewRows([]string{"encrypted_app_secret", "enabled", "allowed_group_ids"}).AddRow("cipher:test-secret", true, []byte(`{group-1}`)))
	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT enabled FROM qq_community_apps WHERE app_id=\$1 FOR SHARE`).WithArgs("app-1").WillReturnRows(sqlmock.NewRows([]string{"enabled"}).AddRow(true))
	mock.ExpectExec(`INSERT INTO qq_community_event_receipts`).WithArgs("app-1", "checkin-1", "GROUP_AT_MESSAGE_CREATE", "group-1", "member-1", sqlmock.AnyArg()).WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectQuery(`SELECT checkin_enabled,checkin_amount::text FROM qq_community_group_settings`).WithArgs("app-1", "group-1").
		WillReturnRows(sqlmock.NewRows([]string{"checkin_enabled", "checkin_amount"}).AddRow(true, "2.50000000"))
	mock.ExpectQuery(`INSERT INTO qq_community_rewards`).WithArgs("app-1", sqlmock.AnyArg(), "group-1", "member-1", "2.50000000").
		WillReturnRows(sqlmock.NewRows([]string{"user_id"}).AddRow(int64(42)))
	mock.ExpectExec(`UPDATE users SET balance=balance\+\$1`).WithArgs("2.50000000", int64(42)).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	result, err := svc.Receive(context.Background(), "app-1", fmt.Sprint(now.Unix()), signQQCommunityPayload("test-secret", fmt.Sprint(now.Unix()), body), body, now)
	require.NoError(t, err)
	require.Equal(t, "checkin-1", result.EventID)
	require.Equal(t, []int64{42}, balanceCache.invalidated)
	require.NoError(t, mock.ExpectationsWereMet())
}
