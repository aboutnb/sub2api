//go:build integration

package repository

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestQQCommunityMemberTransferIsAtomicAndOneTime(t *testing.T) {
	ctx := context.Background()
	client := testEntClient(t)
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	sender, err := client.User.Create().SetEmail("qq-transfer-from-" + suffix + "@example.test").SetPasswordHash("test").SetRole(service.RoleUser).SetStatus(service.StatusActive).SetBalance(20).Save(ctx)
	require.NoError(t, err)
	recipient, err := client.User.Create().SetEmail("qq-transfer-to-" + suffix + "@example.test").SetPasswordHash("test").SetRole(service.RoleUser).SetStatus(service.StatusActive).SetBalance(1).Save(ctx)
	require.NoError(t, err)
	appID := "qq-transfer-app-" + suffix
	t.Cleanup(func() {
		_, _ = integrationDB.ExecContext(ctx, `DELETE FROM qq_community_transfer_history WHERE from_user_id=$1 OR to_user_id=$1 OR from_user_id=$2 OR to_user_id=$2`, sender.ID, recipient.ID)
		_, _ = integrationDB.ExecContext(ctx, `DELETE FROM qq_community_transfer_requests WHERE from_user_id=$1 OR to_user_id=$1 OR from_user_id=$2 OR to_user_id=$2`, sender.ID, recipient.ID)
		_, _ = integrationDB.ExecContext(ctx, `DELETE FROM qq_community_bindings WHERE user_id=$1 OR user_id=$2`, sender.ID, recipient.ID)
		_, _ = integrationDB.ExecContext(ctx, `DELETE FROM users WHERE id=$1 OR id=$2`, sender.ID, recipient.ID)
		_, _ = integrationDB.ExecContext(ctx, `DELETE FROM qq_community_apps WHERE app_id=$1`, appID)
	})
	ingress := service.NewQQCommunityIngress(integrationDB, qqCommunityIntegrationEncryptor{})
	require.NoError(t, ingress.SaveAppConfig(ctx, service.QQCommunityAppConfig{AppID: appID, AppSecret: "integration-secret", Enabled: true, AllowedGroupIDs: []string{"group-1"}}))
	_, err = integrationDB.ExecContext(ctx, `INSERT INTO qq_community_bindings(app_id,member_id,user_id,group_id,nickname) VALUES($1,'member-from',$2,'group-1','sender')`, appID, sender.ID)
	require.NoError(t, err)

	pending, err := ingress.CreateTransferRequest(ctx, int64(sender.ID), recipient.Email, "6.5")
	require.NoError(t, err)
	require.Len(t, pending.Token, 64)
	var storedHash string
	require.NoError(t, integrationDB.QueryRowContext(ctx, `SELECT token_hash FROM qq_community_transfer_requests WHERE from_user_id=$1`, sender.ID).Scan(&storedHash))
	require.NotEqual(t, pending.Token, storedHash, "only the transfer token digest is stored")

	start := make(chan struct{})
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, confirmErr := ingress.ConfirmTransfer(ctx, int64(sender.ID), pending.Token)
			results <- confirmErr
		}()
	}
	close(start)
	wg.Wait()
	close(results)
	successes, failures := 0, 0
	for confirmErr := range results {
		if confirmErr == nil {
			successes++
		} else {
			failures++
		}
	}
	require.Equal(t, 1, successes)
	require.Equal(t, 1, failures)
	var senderBalance, recipientBalance float64
	require.NoError(t, integrationDB.QueryRowContext(ctx, `SELECT balance FROM users WHERE id=$1`, sender.ID).Scan(&senderBalance))
	require.NoError(t, integrationDB.QueryRowContext(ctx, `SELECT balance FROM users WHERE id=$1`, recipient.ID).Scan(&recipientBalance))
	require.Equal(t, 13.5, senderBalance)
	require.Equal(t, 7.5, recipientBalance)
	var historyCount, pendingCount int
	require.NoError(t, integrationDB.QueryRowContext(ctx, `SELECT count(*) FROM qq_community_transfer_history WHERE from_user_id=$1 AND to_user_id=$2`, sender.ID, recipient.ID).Scan(&historyCount))
	require.NoError(t, integrationDB.QueryRowContext(ctx, `SELECT count(*) FROM qq_community_transfer_requests WHERE from_user_id=$1`, sender.ID).Scan(&pendingCount))
	require.Equal(t, 1, historyCount)
	require.Zero(t, pendingCount)

	_, err = integrationDB.ExecContext(ctx, `INSERT INTO qq_community_bindings(app_id,member_id,user_id,group_id) VALUES($1,'member-to',$2,'group-1')`, appID, recipient.ID)
	require.NoError(t, err)
	now := time.Now()
	body := []byte(fmt.Sprintf(`{"id":"group-transfer","op":0,"t":"GROUP_AT_MESSAGE_CREATE","d":{"group_openid":"group-1","member_openid":"member-from","content":"/transfer %d 0.25"}}`, recipient.ID))
	ts := fmt.Sprint(now.Unix())
	_, err = ingress.Receive(ctx, appID, ts, signQQCommunityIntegrationEvent("integration-secret", ts, body), body, now)
	require.NoError(t, err)
	draft, err := ingress.ReviewPendingTransfer(ctx, int64(sender.ID))
	require.NoError(t, err)
	require.NotNil(t, draft)
	require.Equal(t, recipient.Email, draft.ToEmail)
	_, err = ingress.ConfirmTransfer(ctx, int64(sender.ID), draft.Token)
	require.NoError(t, err)
	require.NoError(t, integrationDB.QueryRowContext(ctx, `SELECT balance FROM users WHERE id=$1`, sender.ID).Scan(&senderBalance))
	require.Equal(t, 13.25, senderBalance)
}
