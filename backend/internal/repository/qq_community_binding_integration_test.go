//go:build integration

package repository

import (
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

type qqCommunityIntegrationEncryptor struct{}

func (qqCommunityIntegrationEncryptor) Encrypt(value string) (string, error) {
	return "test:" + value, nil
}
func (qqCommunityIntegrationEncryptor) Decrypt(value string) (string, error) {
	return value[len("test:"):], nil
}

func signQQCommunityIntegrationEvent(secret, timestamp string, body []byte) string {
	seed := []byte(secret)
	for len(seed) < ed25519.SeedSize {
		seed = append(seed, []byte(secret)...)
	}
	privateKey := ed25519.NewKeyFromSeed(seed[:ed25519.SeedSize])
	message := append([]byte(timestamp), body...)
	return hex.EncodeToString(ed25519.Sign(privateKey, message))
}

func seedLegacyQQApp(t *testing.T, ctx context.Context, appID string) *service.QQCommunityIngress {
	t.Helper()
	_, err := integrationDB.ExecContext(ctx, `INSERT INTO qq_community_apps(app_id, encrypted_app_secret) VALUES($1, 'test:previous')`, appID)
	require.NoError(t, err)
	ingress := service.NewQQCommunityIngress(integrationDB, qqCommunityIntegrationEncryptor{})
	_, err = ingress.UpdateExistingApp(ctx, service.QQCommunityAppConfig{
		AppID: appID, AppSecret: "integration-secret", Enabled: true, AllowedGroupIDs: []string{"group-1"},
	})
	require.NoError(t, err)
	return ingress
}

func TestQQCommunitySignedBindingHandshake(t *testing.T) {
	ctx := context.Background()
	client := testEntClient(t)
	user, err := client.User.Create().SetEmail(fmt.Sprintf("qq-bind-%d@example.test", time.Now().UnixNano())).
		SetPasswordHash("test").SetRole(service.RoleUser).SetStatus(service.StatusActive).Save(ctx)
	require.NoError(t, err)
	appID := fmt.Sprintf("qq-bind-app-%d", time.Now().UnixNano())
	t.Cleanup(func() {
		_, _ = integrationDB.ExecContext(ctx, `DELETE FROM qq_community_rewards WHERE user_id=$1`, user.ID)
		_, _ = integrationDB.ExecContext(ctx, `DELETE FROM qq_community_daily_activity WHERE app_id=$1`, appID)
		_, _ = integrationDB.ExecContext(ctx, `DELETE FROM qq_community_bindings WHERE user_id=$1`, user.ID)
		_, _ = integrationDB.ExecContext(ctx, `DELETE FROM users WHERE id=$1`, user.ID)
		_, _ = integrationDB.ExecContext(ctx, `DELETE FROM qq_community_apps WHERE app_id=$1`, appID)
	})
	ingress := seedLegacyQQApp(t, ctx, appID)
	bindCode, err := ingress.CreateBindCode(ctx, int64(user.ID))
	require.NoError(t, err)
	var storedHash string
	require.NoError(t, integrationDB.QueryRowContext(ctx, `SELECT code_hash FROM qq_community_bind_requests WHERE user_id=$1`, user.ID).Scan(&storedHash))
	require.NotEqual(t, bindCode.Code, storedHash, "only a digest of the one-time code is persisted")

	now := time.Now().UTC().Truncate(time.Second)
	groupEvent, err := json.Marshal(map[string]any{
		"id": "event-1", "op": 0, "t": "GROUP_AT_MESSAGE_CREATE",
		"d": map[string]any{
			"group_openid": "group-1", "content": "绑定 " + bindCode.Code,
			"author": map[string]string{"member_openid": "member-1", "username": "tester"},
		},
	})
	require.NoError(t, err)
	result, err := ingress.Receive(ctx, appID, fmt.Sprint(now.Unix()), signQQCommunityIntegrationEvent("integration-secret", fmt.Sprint(now.Unix()), groupEvent), groupEvent, now)
	require.NoError(t, err)
	require.Equal(t, "event-1", result.EventID)

	binding, err := ingress.ConfirmBinding(ctx, int64(user.ID), bindCode.Code)
	require.NoError(t, err)
	require.Equal(t, appID, binding.AppID)
	require.Equal(t, "member-1", binding.MemberID)
	require.Equal(t, "group-1", binding.GroupID)
	require.Equal(t, "tester", binding.Nickname)
	_, err = ingress.ConfirmBinding(ctx, int64(user.ID), bindCode.Code)
	require.Error(t, err, "confirmation consumes the request")
	var persisted int
	require.NoError(t, integrationDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM qq_community_bindings WHERE app_id=$1 AND member_id='member-1' AND user_id=$2`, appID, user.ID).Scan(&persisted))
	require.Equal(t, 1, persisted)

	for _, event := range []struct {
		kind string
		at   int64
	}{
		{"GROUP_MEMBER_ADD", now.Unix()}, {"GROUP_MEMBER_REMOVE", now.Unix() - 1},
	} {
		body, err := json.Marshal(map[string]any{"id": event.kind, "op": 0, "t": event.kind, "d": map[string]any{
			"group_openid": "group-1", "member_openid": "member-1", "timestamp": event.at,
		}})
		require.NoError(t, err)
		ts := fmt.Sprint(now.Unix())
		_, err = ingress.Receive(ctx, appID, ts, signQQCommunityIntegrationEvent("integration-secret", ts, body), body, now)
		require.NoError(t, err)
	}
	require.NoError(t, integrationDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM qq_community_bindings WHERE user_id=$1`, user.ID).Scan(&persisted))
	require.Equal(t, 1, persisted, "a delayed leave must preserve a newer membership")

	var requestCount int
	require.NoError(t, integrationDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM qq_community_bind_requests WHERE user_id=$1`, user.ID).Scan(&requestCount))
	require.Zero(t, requestCount)

	require.NoError(t, ingress.SaveGroupSettings(ctx, service.QQCommunityGroupSettings{AppID: appID, GroupID: "group-1", CheckinAmount: "0", ActivityMessages: 2, ActivityAmount: "1.25"}))
	for _, id := range []string{"message-a", "message-a", "message-b", "message-c"} {
		body, err := json.Marshal(map[string]any{"id": id, "op": 0, "t": "GROUP_MESSAGE_CREATE", "d": map[string]string{"member_openid": "member-1", "group_openid": "group-1", "content": "hello"}})
		require.NoError(t, err)
		ts := fmt.Sprint(now.Unix())
		_, err = ingress.Receive(ctx, appID, ts, signQQCommunityIntegrationEvent("integration-secret", ts, body), body, now)
		require.NoError(t, err)
		var balance float64
		require.NoError(t, integrationDB.QueryRowContext(ctx, `SELECT balance FROM users WHERE id=$1`, user.ID).Scan(&balance))
		if id == "message-a" {
			require.Equal(t, user.Balance, balance)
		} else {
			require.Equal(t, user.Balance+1.25, balance)
		}
	}
	history, err := ingress.GroupHistory(ctx, appID, "group-1")
	require.NoError(t, err)
	var rewards int
	for _, row := range history {
		if row.Kind == "activity" {
			rewards++
			require.Equal(t, "member-1", row.Member)
		}
	}
	require.Equal(t, 1, rewards)
	yesterday := now.AddDate(0, 0, -1).Format(time.DateOnly)
	_, err = integrationDB.ExecContext(ctx, `INSERT INTO qq_ranking_activity(app_id,group_id,day,member_id,user_id,messages) VALUES($1,'group-1',$2,'member-1',$3,25)`, appID, yesterday, user.ID)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, _ = integrationDB.ExecContext(ctx, `DELETE FROM qq_ranking_settlements WHERE app_id=$1`, appID)
		_, _ = integrationDB.ExecContext(ctx, `DELETE FROM qq_ranking_activity WHERE app_id=$1`, appID)
	})
	input := service.QQRankingInput{App: appID, Group: "group-1", Day: yesterday, Limit: 10, Amount: "2.25"}
	preview, err := ingress.Ranking(ctx, input, now)
	require.NoError(t, err)
	require.Len(t, preview.Members, 1)
	require.Equal(t, "2.25", preview.Total)
	input.Confirm = "expired"
	_, err = ingress.Ranking(ctx, input, now)
	require.Error(t, err)
	input.Confirm = preview.Digest
	for i := 0; i < 2; i++ {
		receipt, err := ingress.Ranking(ctx, input, now)
		require.NoError(t, err)
		require.True(t, receipt.Settled)
	}
	var balance float64
	require.NoError(t, integrationDB.QueryRowContext(ctx, `SELECT balance FROM users WHERE id=$1`, user.ID).Scan(&balance))
	require.Equal(t, user.Balance+1.25+2.25, balance)
}
