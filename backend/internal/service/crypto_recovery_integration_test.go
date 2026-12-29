//go:build integration

package service_test

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestCryptoReincludedSingleLedgerAndSweep(t *testing.T) {
	ctx := context.Background()
	db, client, user, wallet, svc := setupCryptoSweepTest(t)
	address, err := service.AssignCryptoAddressForTest(svc, user.ID, "bsc", 100)
	require.NoError(t, err)
	const token = "0x55d398326f99059ff775485246999027b3197955"
	mock := &rotationRPC{t: t, height: 104, chainID: 56, receipts: map[string]any{}, balances: map[string]*big.Int{}}
	hash := mock.addDeposit(address, token, 18)
	server := httptest.NewServer(mock)
	defer server.Close()
	originalBlock := "0x" + strings.Repeat("a", 64)
	require.NoError(t, service.RecordCryptoDepositForTest(svc, user.ID, "bsc", hash, 7, 100, originalBlock, address, "USDT", "10", "7"))
	balance := client.User.GetX(ctx, user.ID).Balance
	require.Positive(t, balance)
	var orderID int64
	require.NoError(t, db.QueryRowContext(ctx, "SELECT order_id FROM crypto_deposits WHERE tx_hash=$1", hash).Scan(&orderID))
	_, err = db.ExecContext(ctx, `INSERT INTO crypto_sweep_jobs(chain,deposit_tx_hash,deposit_log_index,user_id,source_address,derivation_index,destination_address,asset_symbol,asset_contract,asset_decimals,raw_amount,amount_cny)
 SELECT chain,tx_hash,log_index,user_id,to_address,0,$2,asset_symbol,asset_contract,asset_decimals,raw_amount,70 FROM crypto_deposits WHERE tx_hash=$1`, hash, wallet.HotEVMAddress)
	require.NoError(t, err)
	require.NoError(t, service.RecordCryptoDepositForTest(svc, user.ID, "bsc", hash, 1, 101, rotationBlock, address, "USDT", "10", "7"))
	require.Equal(t, balance, client.User.GetX(ctx, user.ID).Balance)
	for range 2 {
		require.NoError(t, service.ScanCryptoForTest(svc, "bsc", server.URL))
	}
	var count int
	require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM crypto_deposits d JOIN crypto_sweep_jobs j ON j.deposit_log_index=d.log_index
 JOIN payment_orders p ON p.id=d.order_id WHERE d.log_index=1 AND d.order_id=$1 AND d.block_number=101 AND d.status='credited'
 AND p.provider_snapshot->>'log_index'='1' AND d.rpc_evidence IS NOT NULL`, orderID).Scan(&count))
	require.Equal(t, 1, count)
	require.NoError(t, db.QueryRowContext(ctx, "SELECT count(*) FROM payment_orders WHERE user_id=$1", user.ID).Scan(&count))
	require.Equal(t, 1, count)
	require.Equal(t, balance, client.User.GetX(ctx, user.ID).Balance)
}

func TestCryptoSolanaInterruptedPageColdReplay(t *testing.T) {
	ctx := context.Background()
	db, client, user, _, svc := setupCryptoSweepTest(t)
	address, err := service.AssignCryptoAddressForTest(svc, user.ID, "solana", 500)
	require.NoError(t, err)
	const mint = "Es9vMFrzaCERmJfrF4H2FYD4KCoNkY11McCe8BenwNYB"
	ata := solanaATAForTest(t, address, mint)
	var phase atomic.Int32
	paid, late := strings.Repeat("A", 80), strings.Repeat("B", 80)
	sig := func(i int) string {
		return fmt.Sprintf("%s%c%c", strings.Repeat("C", 70), 'a'+rune(i/10), 'a'+rune(i%10))
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Method string
			Params []json.RawMessage
		}
		if json.NewDecoder(r.Body).Decode(&req) != nil {
			http.Error(w, "json", 400)
			return
		}
		var result any
		switch req.Method {
		case "getGenesisHash":
			result = "5eykt4UsFv8P8NJdTREpY1vzqKqZKvdpKuc147dw2p"
		case "getSlot":
			result = 500
		case "getBlockTime":
			result = time.Now().Unix()
		case "getBlock":
			result = map[string]any{"blockhash": address}
		case "getSignaturesForAddress":
			var account string
			var opts struct{ Before string }
			_ = json.Unmarshal(req.Params[0], &account)
			_ = json.Unmarshal(req.Params[1], &opts)
			items := []any{}
			if account == ata {
				switch phase.Load() {
				case 0:
					for i := 0; i < 64; i++ {
						items = append(items, map[string]any{"signature": sig(i), "slot": 500, "err": "failed"})
					}
				case 1, 2:
					if opts.Before != sig(63) {
						t.Error("lost durable before signature")
					}
					if phase.Load() == 1 {
						http.Error(w, "interrupted", 503)
						return
					}
					items = append(items, map[string]any{"signature": paid, "slot": 500, "err": nil})
				case 3:
					for _, id := range []string{paid, late} {
						items = append(items, map[string]any{"signature": id, "slot": 500, "err": nil})
					}
				}
			}
			result = items
		case "getTransaction":
			var id string
			_ = json.Unmarshal(req.Params[0], &id)
			result = map[string]any{"slot": 500, "meta": map[string]any{"err": nil, "preTokenBalances": []any{}, "postTokenBalances": []any{map[string]any{"accountIndex": 0, "mint": mint, "owner": address, "uiTokenAmount": map[string]any{"amount": "10000000"}}}},
				"transaction": map[string]any{"signatures": []string{id}, "message": map[string]any{"accountKeys": []string{ata, address}}}}
		default:
			t.Errorf("unexpected method %s", req.Method)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"id": 1, "result": result})
	}))
	defer server.Close()
	scan := func() error { return service.ScanCryptoForTest(svc, "solana", server.URL) }
	require.NoError(t, scan())
	_, err = db.ExecContext(ctx, "UPDATE crypto_solana_backfills SET progress=progress || jsonb_build_object('disabled_ata','{}'::jsonb)")
	require.NoError(t, err)
	require.ErrorContains(t, scan(), "disabled asset")
	_, err = db.ExecContext(ctx, "UPDATE crypto_solana_backfills SET progress=progress-'disabled_ata'")
	require.NoError(t, err)
	phase.Store(1)
	require.Error(t, scan())
	items, err := svc.CryptoRecovery(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, items)
	require.Equal(t, "scan_interrupted", items[0].Reason)
	var cursor int
	require.NoError(t, db.QueryRowContext(ctx, "SELECT next_block FROM crypto_deposit_addresses WHERE address=$1", address).Scan(&cursor))
	require.Equal(t, 500, cursor)
	phase.Store(2)
	require.NoError(t, scan())
	first := client.User.GetX(ctx, user.ID).Balance
	require.Positive(t, first)
	phase.Store(3)
	for range 2 {
		_, err = db.ExecContext(ctx, "UPDATE crypto_deposit_addresses SET replayed_at=NULL WHERE address=$1", address)
		require.NoError(t, err)
		require.NoError(t, service.ReplaySolanaForTest(svc, server.URL))
	}
	require.Equal(t, 2*first, client.User.GetX(ctx, user.ID).Balance)
	require.NoError(t, db.QueryRowContext(ctx, "SELECT next_block FROM crypto_deposit_addresses WHERE address=$1", address).Scan(&cursor))
	require.Equal(t, 501, cursor)
	items, err = svc.CryptoRecovery(ctx)
	require.NoError(t, err)
	require.Empty(t, items)
}
