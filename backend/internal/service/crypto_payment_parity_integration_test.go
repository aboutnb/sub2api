//go:build integration

package service_test

import (
	"context"
	"fmt"
	"github.com/Wei-Shaw/sub2api/internal/repository"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestCryptoConcurrentDailyLimit(t *testing.T) {
	ctx := context.Background()
	db, client, user, _, svc := setupCryptoSweepTest(t)
	require.NoError(t, repository.NewSettingRepository(client).SetMultiple(ctx, map[string]string{service.SettingDailyRechargeLimit: "100"}))
	addr, err := service.AssignCryptoAddressForTest(svc, user.ID, "bsc", 101)
	require.NoError(t, err)
	var wg sync.WaitGroup
	var results [6]error
	for i := range results {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i] = service.RecordCryptoDepositForTest(svc, user.ID, "bsc", fmt.Sprintf("0x%064x", 100+i), 1, 101, rotationBlock, addr, "USDT", "10", "7")
		}()
	}
	wg.Wait()
	for _, e := range results {
		require.NoError(t, e)
	}
	var credited, review int
	require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FILTER(WHERE status='credited'),count(*) FILTER(WHERE status='review' AND review_reason='daily_limit') FROM crypto_deposits`).Scan(&credited, &review))
	require.Equal(t, 1, credited)
	require.Equal(t, 5, review)
	require.Equal(t, 73.5, client.User.GetX(ctx, user.ID).Balance)
}

func TestCryptoVerifyAndScanPaymentBoundaries(t *testing.T) {
	ctx := context.Background()
	db, client, user, wallet, svc := setupCryptoSweepTest(t)
	addr, err := service.AssignCryptoAddressForTest(svc, user.ID, "bsc", 101)
	require.NoError(t, err)
	mock := &rotationRPC{chainID: 56, height: 101, finalized: 101, hd: addr, t: t, balances: map[string]*big.Int{}, receipts: map[string]any{}}
	const token = "0x55d398326f99059ff775485246999027b3197955"
	hash := mock.addDeposit(addr, token, 18)
	prior := mock.addDeposit(addr, token, 18)
	mock.incoming[1]["blockNumber"] = "0x64"
	mock.receipts[prior].(map[string]any)["blockNumber"] = "0x64"
	dust := mock.addDeposit(addr, token, 18)
	zero := mock.incoming[2]
	zero["data"] = mockWord("0x00")
	mock.incoming = []map[string]any{zero, mock.incoming[0]}
	gas := fmt.Sprintf("0x%064x", 333)
	external := fmt.Sprintf("0x%064x", 334)
	for h, from := range map[string]string{gas: wallet.HotEVMAddress, external: "0x" + strings.Repeat("e", 40)} {
		mock.nativeTx = append(mock.nativeTx, map[string]string{"from": from, "to": addr, "value": "0xde0b6b3a7640000", "hash": h})
		mock.receipts[h] = map[string]any{"transactionHash": h, "blockNumber": "0x65", "blockHash": rotationBlock, "status": "0x1"}
	}
	server := httptest.NewTLSServer(mock)
	defer server.Close()
	prev := http.DefaultTransport
	http.DefaultTransport = server.Client().Transport
	defer func() { http.DefaultTransport = prev }()
	t.Setenv("AIVOZA_CRYPTO_NETWORKS", "bsc")
	t.Setenv("AIVOZA_CRYPTO_DEPOSITS", "true")
	for k, v := range map[string]string{"RPC_URL": server.URL, "MAX_HEAD_AGE_SECONDS": "180", "RATE_MAX_AGE_SECONDS": "3600", "RATE_SOURCE": "mock", "RATE_UPDATED_AT": time.Now().UTC().Format(time.RFC3339), "CNY_PER_USDT": "7", "BNB_CNY": "7", "CANONICAL_RECHECK_SECONDS": "600", "CONFIRMATIONS": "1"} {
		t.Setenv("AIVOZA_CRYPTO_BSC_"+k, v)
	}
	verify := func(h string) *service.CryptoDepositVerifyResult {
		t.Helper()
		res, e := svc.VerifyCryptoDeposit(ctx, user.ID, service.CryptoDepositVerifyRequest{Chain: "bsc", TxHash: h})
		require.NoError(t, e)
		return res
	}
	require.Equal(t, "not_found", verify(prior).Status)
	require.Equal(t, "not_found", verify(gas).Status)
	require.Equal(t, "not_found", verify(dust).Status)
	pending := verify(hash)
	require.Equal(t, "pending", pending.Status)
	require.Zero(t, pending.Confirmations)
	mock.mu.Lock()
	mock.height = 102
	mock.finalized = 100
	mock.mu.Unlock()
	require.Equal(t, "pending", verify(hash).Status)
	require.NoError(t, service.ScanCryptoForTest(svc, "bsc", server.URL))
	require.Zero(t, client.User.GetX(ctx, user.ID).Balance)
	mock.mu.Lock()
	mock.finalized = 101
	mock.mu.Unlock()
	require.Equal(t, "credited", verify(hash).Status)
	require.NoError(t, service.ScanCryptoForTest(svc, "bsc", server.URL))
	require.Equal(t, "not_found", verify(gas).Status)
	require.Equal(t, "already_credited", verify(external).Status)
	require.Equal(t, 80.5, client.User.GetX(ctx, user.ID).Balance)
	var start, next, count int
	require.NoError(t, db.QueryRowContext(ctx, "SELECT first_block,next_block FROM crypto_deposit_addresses WHERE user_id=$1 AND chain='bsc'", user.ID).Scan(&start, &next))
	require.Equal(t, 101, start)
	require.Equal(t, 102, next)
	require.NoError(t, db.QueryRowContext(ctx, "SELECT count(*) FROM crypto_deposits").Scan(&count))
	require.Equal(t, 2, count)
	require.Equal(t, "not_found", verify(prior).Status)
	var oid int64
	require.NoError(t, db.QueryRowContext(ctx, "SELECT order_id FROM crypto_deposits WHERE tx_hash=$1", hash).Scan(&oid))
	for state, expected := range map[string]string{"FAILED": "review", "RECHARGING": "pending", "PAID": "pending"} {
		_, err = db.ExecContext(ctx, "UPDATE payment_orders SET status=$1 WHERE id=$2", state, oid)
		require.NoError(t, err)
		require.Equal(t, expected, verify(hash).Status)
		info, e := svc.CryptoDeposit(ctx, user.ID, false, "bsc")
		require.NoError(t, e)
		require.Len(t, info.Networks[0].History, 2)
		for _, row := range info.Networks[0].History {
			if row.TxHash == hash {
				require.Equal(t, expected, row.Status)
			}
		}
	}
	_, err = db.ExecContext(ctx, "UPDATE payment_orders SET status='COMPLETED' WHERE id=$1", oid)
	require.NoError(t, err)
	require.Equal(t, "already_credited", verify(hash).Status)
	require.Equal(t, 80.5, client.User.GetX(ctx, user.ID).Balance)
}
