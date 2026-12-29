//go:build integration

package service_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	_ "github.com/Wei-Shaw/sub2api/ent/runtime"
	"github.com/Wei-Shaw/sub2api/internal/cryptowallet"
	"github.com/Wei-Shaw/sub2api/internal/repository"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/go-connections/nat"
	solanago "github.com/gagliardetto/solana-go"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

func checkDepositLotteryIsolation(t *testing.T, client *dbent.Client, svc *service.PaymentService, redeem *service.RedeemService) func() {
	t.Helper()
	ctx := context.Background()
	lottery := service.NewLotteryService(client, nil, nil, nil, nil, nil)
	svc.SetLotteryService(lottery)
	redeem.SetLotteryRechargeRecorder(lottery)
	_, err := lottery.SetEnabled(ctx, true)
	require.NoError(t, err)
	for _, mode := range []string{"single", "cumulative"} {
		input := service.LotteryPoolInput{Name: "pool-" + mode, Mode: mode, Threshold: 1, SortOrder: 1}
		pool, e := lottery.SavePool(ctx, 0, input)
		require.NoError(t, e)
		_, e = lottery.SavePrize(ctx, pool.ID, 0, service.LotteryPrizeInput{Name: "balance", Kind: "balance", Amount: 1, Weight: 1, Enabled: true})
		require.NoError(t, e)
		input.GrantEnabled = true
		_, e = lottery.SavePool(ctx, pool.ID, input)
		require.NoError(t, e)
	}
	return func() {
		t.Helper()
		require.Zero(t, client.LotteryContribution.Query().CountX(ctx))
		require.Zero(t, client.LotteryLedger.Query().CountX(ctx))
		rows, e := client.QueryContext(ctx, "SELECT 1 FROM lottery_payment_bindings")
		require.NoError(t, e)
		defer rows.Close()
		require.False(t, rows.Next())
		require.NoError(t, rows.Err())
	}
}

func TestCryptoAddressFamilyAndLedgerLifecycle(t *testing.T) {
	ctx := context.Background()
	pg, err := postgres.Run(ctx, "postgres:18.1-alpine3.23",
		postgres.WithDatabase("crypto_test"), postgres.WithUsername("postgres"), postgres.WithPassword("postgres"),
		postgres.BasicWaitStrategies(), testcontainers.WithHostConfigModifier(func(h *container.HostConfig) {
			h.PortBindings = nat.PortMap{"5432/tcp": {{HostIP: "127.0.0.1"}}}
		}))
	require.NoError(t, err)
	defer func() { _ = pg.Terminate(ctx) }()
	dsn, err := pg.ConnectionString(ctx, "sslmode=disable", "TimeZone=UTC")
	require.NoError(t, err)
	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	defer db.Close()
	require.NoError(t, repository.ApplyMigrations(ctx, db))
	var migrationChecksum string
	require.NoError(t, db.QueryRowContext(ctx, "SELECT checksum FROM schema_migrations WHERE filename=$1", "435_crypto_deposits.sql").Scan(&migrationChecksum))
	require.NotEmpty(t, migrationChecksum)
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	settings := repository.NewSettingRepository(client)
	require.NoError(t, settings.SetMultiple(ctx, map[string]string{
		service.SettingPaymentEnabled: "true", service.SettingBalanceRechargeMult: "1",
		service.SettingRechargeBonusTiers:    `[ {"min_amount":50,"bonus_percent":5} ]`,
		service.SettingUSDTMinRechargeAmount: "10", service.SettingMaxRechargeAmount: "140",
	}))
	users := repository.NewUserRepository(client, db)
	redeem := service.NewRedeemService(repository.NewRedeemCodeRepository(client), users, nil, nil, nil, client, nil, nil)
	svc := service.NewPaymentService(client, nil, nil, redeem, nil, service.NewPaymentConfigService(client, settings, nil), users, nil, nil)
	verifyLottery := checkDepositLotteryIsolation(t, client, svc, redeem)
	defer verifyLottery()
	cryptoConfig := service.NewCryptoDepositConfigService(settings, []byte(strings.Repeat("k", 32)), client)
	const depositMnemonic = "abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon about"
	const gasMnemonic = "legal winner thank year wave sausage worth useful legal winner thank yellow"
	require.NoError(t, cryptoConfig.InitializeWallet(ctx, depositMnemonic, gasMnemonic))
	svc.SetCryptoDepositConfigService(cryptoConfig)
	deriver, err := cryptowallet.NewDeriver(depositMnemonic)
	require.NoError(t, err)
	defer deriver.Close()
	firstUser, err := client.User.Create().SetEmail("crypto-a@example.test").SetPasswordHash("unused").SetStatus("active").SetBalance(0).Save(ctx)
	require.NoError(t, err)
	secondUser, err := client.User.Create().SetEmail("crypto-b@example.test").SetPasswordHash("unused").SetStatus("active").SetBalance(0).Save(ctx)
	require.NoError(t, err)
	var wg sync.WaitGroup
	claimed := make([]string, 8)
	claimErrors := make([]error, len(claimed))
	for i := range claimed {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			claimed[i], claimErrors[i] = service.AssignCryptoAddressForTest(svc, firstUser.ID, "bsc", 101)
		}(i)
	}
	wg.Wait()
	for i := range claimed {
		require.NoError(t, claimErrors[i])
		require.Equal(t, claimed[0], claimed[i])
	}
	firstExpected, err := deriver.EVMAddress(0)
	require.NoError(t, err)
	require.Equal(t, strings.ToLower(firstExpected.Hex()), claimed[0])
	shared, err := service.AssignCryptoAddressForTest(svc, firstUser.ID, "ethereum", 101)
	require.NoError(t, err)
	require.Equal(t, claimed[0], shared, "EVM networks must reuse the user's address-family assignment")
	other, err := service.AssignCryptoAddressForTest(svc, secondUser.ID, "ethereum", 201)
	require.NoError(t, err)
	require.NotEqual(t, shared, other, "an EVM address cannot be assigned to another user")
	secondExpected, err := deriver.EVMAddress(1)
	require.NoError(t, err)
	require.Equal(t, strings.ToLower(secondExpected.Hex()), other)
	for _, network := range []struct {
		name     string
		chainID  int64
		contract string
		decimals int
	}{
		{name: "bsc", chainID: 56, contract: "0x55d398326f99059ff775485246999027b3197955", decimals: 18},
		{name: "ethereum", chainID: 1, contract: "0xdac17f958d2ee523a2206206994597c13d831ec7", decimals: 6},
		{name: "polygon", chainID: 137, contract: "0xc2132d05d31c914a87c6611c10748aeb04b58e8f", decimals: 6},
		{name: "plasma", chainID: 9745, contract: "0xb8ce59fc3717ada4c02eadf9682a9e934f625ebb", decimals: 6},
	} {
		if network.name != "bsc" && network.name != "ethereum" {
			assigned, assignErr := service.AssignCryptoAddressForTest(svc, firstUser.ID, network.name, 101)
			require.NoError(t, assignErr)
			require.Equal(t, shared, assigned, "EVM addresses are shared by family")
		}
		server := newCryptoEVMDepositRPC(t, network.chainID, network.contract, shared, fmt.Sprintf("0x%064x", network.chainID), network.decimals)
		scanErr := service.ScanCryptoForTest(svc, network.name, server.URL, network.chainID)
		if scanErr == nil {
			scanErr = service.ScanCryptoForTest(svc, network.name, server.URL, network.chainID)
		}
		server.Close()
		require.NoError(t, scanErr, network.name)
	}
	for _, chainName := range []string{"bsc", "ethereum", "polygon", "plasma"} {
		var nextBlock int64
		require.NoError(t, db.QueryRowContext(ctx, "SELECT next_block FROM crypto_scan_cursors WHERE chain=$1", chainName).Scan(&nextBlock))
		require.Equal(t, int64(200), nextBlock, chainName+" cursor must persist the scanned range")
	}
	solanaPrivateKey, solanaPublicKey, err := deriver.SolanaKey(0)
	clear(solanaPrivateKey)
	solanaOwner := solanaPublicKey.String()
	solanaAddress, err := service.AssignCryptoAddressForTest(svc, firstUser.ID, "solana", 500)
	require.NoError(t, err)
	require.Equal(t, solanaOwner, solanaAddress)
	solanaServer := newCryptoSolanaDepositRPC(t, solanaOwner, "Es9vMFrzaCERmJfrF4H2FYD4KCoNkY11McCe8BenwNYB", strings.Repeat("1", 64))
	scanErr := service.ScanCryptoForTest(svc, "solana", solanaServer.URL)
	if scanErr == nil {
		scanErr = service.ScanCryptoForTest(svc, "solana", solanaServer.URL)
	}
	solanaServer.Close()
	require.NoError(t, scanErr, "solana")
	verifyHash := "0x" + fmt.Sprintf("%064x", 999)
	verifyBlockHash := "0x" + strings.Repeat("9", 64)
	verifyServer := newCryptoVerifyRPC(t, 1, "0xdac17f958d2ee523a2206206994597c13d831ec7", shared, verifyHash, verifyBlockHash)
	previousTransport := http.DefaultTransport
	http.DefaultTransport = verifyServer.Client().Transport
	t.Cleanup(func() {
		http.DefaultTransport = previousTransport
		verifyServer.Close()
	})
	t.Setenv("AIVOZA_CRYPTO_DEPOSITS", "true")
	t.Setenv("AIVOZA_CRYPTO_NETWORKS", "ethereum")
	t.Setenv("AIVOZA_CRYPTO_ETHEREUM_RPC_URL", verifyServer.URL)
	t.Setenv("AIVOZA_CRYPTO_ETHEREUM_CHAIN_ID", "1")
	t.Setenv("AIVOZA_CRYPTO_ETHEREUM_CONFIRMATIONS", "1")
	t.Setenv("AIVOZA_CRYPTO_ETHEREUM_CNY_PER_USDT", "7")
	t.Setenv("AIVOZA_CRYPTO_ETHEREUM_ETH_CNY", "18000")
	t.Setenv("AIVOZA_CRYPTO_ETHEREUM_RATE_SOURCE", "isolated integration fixture")
	t.Setenv("AIVOZA_CRYPTO_ETHEREUM_RATE_UPDATED_AT", time.Now().UTC().Format(time.RFC3339))
	t.Setenv("AIVOZA_CRYPTO_ETHEREUM_RATE_MAX_AGE_SECONDS", "3600")
	t.Setenv("AIVOZA_CRYPTO_ETHEREUM_MAX_HEAD_AGE_SECONDS", "180")
	t.Setenv("AIVOZA_CRYPTO_ETHEREUM_CANONICAL_RECHECK_SECONDS", "600")
	verified, err := svc.VerifyCryptoDeposit(ctx, firstUser.ID, service.CryptoDepositVerifyRequest{Chain: "ethereum", TxHash: verifyHash})
	require.NoError(t, err)
	require.Equal(t, "credited", verified.Status)
	require.Equal(t, "10", verified.Amount)
	repeated, err := svc.VerifyCryptoDeposit(ctx, firstUser.ID, service.CryptoDepositVerifyRequest{Chain: "ethereum", TxHash: verifyHash})
	require.NoError(t, err)
	require.Equal(t, "already_credited", repeated.Status)
	foreign, err := svc.VerifyCryptoDeposit(ctx, secondUser.ID, service.CryptoDepositVerifyRequest{Chain: "ethereum", TxHash: verifyHash})
	require.NoError(t, err)
	require.Equal(t, "not_found", foreign.Status, "a valid hash for another user's address must not disclose or credit it")
	require.Equal(t, 441.0, client.User.GetX(ctx, firstUser.ID).Balance)
	var chainEvents int
	require.NoError(t, db.QueryRowContext(ctx, "SELECT COUNT(*) FROM crypto_deposits WHERE user_id=$1 AND status='credited'", firstUser.ID).Scan(&chainEvents))
	require.Equal(t, 6, chainEvents)
	require.Equal(t, 441.0, client.User.GetX(ctx, firstUser.ID).Balance)
	var solanaCursor int64
	require.NoError(t, db.QueryRowContext(ctx, "SELECT next_block FROM crypto_scan_cursors WHERE chain='solana'").Scan(&solanaCursor))
	require.Equal(t, int64(501), solanaCursor)

	txHash := "0x" + fmt.Sprintf("%064x", 1)
	blockHash := "0x" + fmt.Sprintf("%064x", 2)
	require.NoError(t, service.RecordCryptoDepositForTest(svc, firstUser.ID, "ethereum", txHash, 2, 200, blockHash, shared, "USDT", "10", "7"))
	require.NoError(t, service.RecordCryptoDepositForTest(svc, firstUser.ID, "ethereum", txHash, 2, 200, blockHash, shared, "USDT", "10", "7"), "replayed event must be a no-op")
	require.Equal(t, 441.0, client.User.GetX(ctx, firstUser.ID).Balance, "replayed event must not credit the user twice")
	require.ErrorContains(t, service.RecordCryptoDepositForTest(svc, secondUser.ID, "ethereum", "0x"+fmt.Sprintf("%064x", 9), 9, 200, blockHash, shared, "USDT", "10", "7"), "not assigned to this user")
	var eventCount int
	require.NoError(t, db.QueryRowContext(ctx, "SELECT COUNT(*) FROM crypto_deposits WHERE chain='ethereum' AND tx_hash=$1 AND log_index=2", txHash).Scan(&eventCount))
	require.Equal(t, 1, eventCount)
	require.Equal(t, 6, client.PaymentOrder.Query().Where().CountX(ctx))
	var orderID int64
	require.NoError(t, db.QueryRowContext(ctx, "SELECT order_id FROM crypto_deposits WHERE chain='ethereum' AND tx_hash=$1 AND log_index=2", txHash).Scan(&orderID))
	_, err = db.ExecContext(ctx, "UPDATE payment_orders SET status='FAILED' WHERE id=$1", orderID)
	require.NoError(t, err)
	require.NoError(t, service.RetryCryptoFulfillmentForTest(svc))
	require.Equal(t, "COMPLETED", client.PaymentOrder.GetX(ctx, orderID).Status)
	require.Equal(t, 441.0, client.User.GetX(ctx, firstUser.ID).Balance, "failed fulfillment recovery is idempotent")

	ignoredHash := "0x" + fmt.Sprintf("%064x", 99)
	require.NoError(t, service.RecordCryptoDepositForTest(svc, firstUser.ID, "ethereum", ignoredHash, 3, 201, blockHash, shared, "USDT", "100", "7"))
	var ignoredStatus, ignoredReason string
	require.NoError(t, db.QueryRowContext(ctx, "SELECT status,review_reason FROM crypto_deposits WHERE chain='ethereum' AND tx_hash=$1 AND log_index=3", ignoredHash).Scan(&ignoredStatus, &ignoredReason))
	require.Equal(t, "ignored", ignoredStatus)
	require.Equal(t, "outside_payment_limits", ignoredReason)
	require.Equal(t, 441.0, client.User.GetX(ctx, firstUser.ID).Balance, "out-of-limit deposits do not create balance credit")
	provisionalHash := "0x" + fmt.Sprintf("%064x", 88)
	require.NoError(t, service.RecordCryptoDepositProvisionalForTest(svc, firstUser.ID, "ethereum", provisionalHash, 4, 202, blockHash, shared, "USDT", "10", "7"))
	var provisionalStatus bool
	require.NoError(t, db.QueryRowContext(ctx, "SELECT provisional FROM crypto_deposits WHERE chain='ethereum' AND tx_hash=$1", provisionalHash).Scan(&provisionalStatus))
	require.True(t, provisionalStatus)
	var provisionalOrderID int64
	require.NoError(t, db.QueryRowContext(ctx, "SELECT order_id FROM crypto_deposits WHERE chain='ethereum' AND tx_hash=$1", provisionalHash).Scan(&provisionalOrderID))
	require.Equal(t, 3.5, client.PaymentOrder.GetX(ctx, provisionalOrderID).BonusAmount, "provisional credit preserves the configured bonus snapshot")
	_, _, refundErr := svc.PrepareRefund(ctx, provisionalOrderID, 10, "fixture", true, true)
	require.ErrorContains(t, refundErr, "deposit finality is pending")
	require.Equal(t, 514.5, client.User.GetX(ctx, firstUser.ID).Balance, "provisional credit uses the same settled quote")
	pendingHash := "0x" + fmt.Sprintf("%064x", 89)
	pendingFrom := "0x" + strings.Repeat("b", 40)
	pendingLog := map[string]any{
		"address": "0xdac17f958d2ee523a2206206994597c13d831ec7", "data": "0x" + fmt.Sprintf("%064x", 10_000_000), "transactionHash": pendingHash,
		"blockNumber": "0xca", "blockHash": blockHash, "logIndex": "0x4",
		"topics": []string{
			"0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef",
			"0x000000000000000000000000" + pendingFrom[2:], "0x000000000000000000000000" + other[2:],
		},
	}
	require.NoError(t, service.RecordCryptoDepositProvisionalForTest(svc, secondUser.ID, "ethereum", pendingHash, 4, 202, blockHash, other, "USDT", "10", "7"))
	provisionalHead := int64(202)
	provisionalServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Method string            `json:"method"`
			Params []json.RawMessage `json:"params"`
		}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&request))
		var result any
		switch request.Method {
		case "eth_chainId":
			result = "0x1"
		case "eth_getBlockByNumber":
			var tag string
			require.NoError(t, json.Unmarshal(request.Params[0], &tag))
			if tag == "latest" || tag == "finalized" {
				result = map[string]any{"number": fmt.Sprintf("0x%x", provisionalHead), "hash": blockHash, "timestamp": fmt.Sprintf("0x%x", time.Now().Unix())}
			} else {
				result = map[string]any{"number": tag, "hash": blockHash, "transactions": []any{}}
			}
		case "eth_getTransactionReceipt":
			var hash string
			require.NoError(t, json.Unmarshal(request.Params[0], &hash))
			if strings.EqualFold(hash, pendingHash) {
				result = map[string]any{"status": "0x1", "transactionHash": pendingHash, "blockNumber": "0xca", "blockHash": blockHash, "logs": []any{pendingLog}}
			} else {
				var storedBlock int64
				var storedHash string
				require.NoError(t, db.QueryRowContext(ctx, `SELECT block_number,block_hash FROM crypto_deposits WHERE chain='ethereum' AND tx_hash=$1`, hash).Scan(&storedBlock, &storedHash))
				result = map[string]any{"status": "0x1", "transactionHash": hash, "blockNumber": fmt.Sprintf("0x%x", storedBlock), "blockHash": storedHash, "logs": []any{}}
			}
		default:
			t.Errorf("unexpected provisional RPC method %s", request.Method)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": 1, "result": result})
	}))
	provisionalPreviousTransport := http.DefaultTransport
	http.DefaultTransport = provisionalServer.Client().Transport
	t.Setenv("AIVOZA_CRYPTO_ETHEREUM_RPC_URL", provisionalServer.URL)
	t.Setenv("AIVOZA_CRYPTO_ETHEREUM_PROVISIONAL_CREDIT", "true")
	require.NoError(t, service.RecheckCryptoForTest(svc, "ethereum"))
	provisionalResult, verifyErr := svc.VerifyCryptoDeposit(ctx, secondUser.ID, service.CryptoDepositVerifyRequest{Chain: "ethereum", TxHash: pendingHash})
	require.NoError(t, verifyErr)
	require.Equal(t, "provisional", provisionalResult.Status)
	require.True(t, provisionalResult.Provisional)
	provisionalServer.Close()
	http.DefaultTransport = provisionalPreviousTransport
	var pendingStillProvisional bool
	require.NoError(t, db.QueryRowContext(ctx, "SELECT provisional FROM crypto_deposits WHERE chain='ethereum' AND tx_hash=$1", pendingHash).Scan(&pendingStillProvisional))
	require.True(t, pendingStillProvisional, "a canonical event below confirmation depth remains provisional")
	require.Equal(t, 73.5, client.User.GetX(ctx, secondUser.ID).Balance)
	_, err = db.ExecContext(ctx, "UPDATE crypto_deposits SET canonical_checked_at=NOW()-INTERVAL '601 seconds' WHERE chain='ethereum' AND tx_hash=$1", pendingHash)
	require.NoError(t, err)
	provisionalHead = 203
	provisionalServer = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Method string            `json:"method"`
			Params []json.RawMessage `json:"params"`
		}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&request))
		var result any
		switch request.Method {
		case "eth_chainId":
			result = "0x1"
		case "eth_getBlockByNumber":
			var tag string
			require.NoError(t, json.Unmarshal(request.Params[0], &tag))
			if tag == "latest" || tag == "finalized" {
				result = map[string]any{"number": fmt.Sprintf("0x%x", provisionalHead), "hash": blockHash, "timestamp": fmt.Sprintf("0x%x", time.Now().Unix())}
			} else {
				result = map[string]any{"number": tag, "hash": blockHash, "transactions": []any{}}
			}
		case "eth_getTransactionReceipt":
			result = map[string]any{"status": "0x1", "transactionHash": pendingHash, "blockNumber": "0xca", "blockHash": blockHash, "logs": []any{pendingLog}}
		default:
			t.Errorf("unexpected provisional finality RPC method %s", request.Method)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": 1, "result": result})
	}))
	http.DefaultTransport = provisionalServer.Client().Transport
	t.Setenv("AIVOZA_CRYPTO_ETHEREUM_RPC_URL", provisionalServer.URL)
	require.NoError(t, service.RecheckCryptoForTest(svc, "ethereum"))
	provisionalServer.Close()
	http.DefaultTransport = provisionalPreviousTransport
	var pendingFinal bool
	var pendingConfirmations int64
	require.NoError(t, db.QueryRowContext(ctx, "SELECT provisional,confirmations FROM crypto_deposits WHERE chain='ethereum' AND tx_hash=$1", pendingHash).Scan(&pendingFinal, &pendingConfirmations))
	require.False(t, pendingFinal, "a canonical event is finalized only after the configured depth")
	require.Equal(t, int64(1), pendingConfirmations)
	require.Equal(t, 73.5, client.User.GetX(ctx, secondUser.ID).Balance, "finalization must not credit twice")
	insufficientHash := "0x" + fmt.Sprintf("%064x", 90)
	require.NoError(t, service.RecordCryptoDepositProvisionalForTest(svc, secondUser.ID, "ethereum", insufficientHash, 5, 203, blockHash, other, "USDT", "10", "7"))
	_, err = db.ExecContext(ctx, "UPDATE users SET balance=0 WHERE id=$1", secondUser.ID)
	require.NoError(t, err)

	reorgServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Method string            `json:"method"`
			Params []json.RawMessage `json:"params"`
		}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&request))
		var result any
		switch request.Method {
		case "eth_chainId":
			result = "0x1"
		case "eth_getBlockByNumber":
			var tag string
			require.NoError(t, json.Unmarshal(request.Params[0], &tag))
			if tag == "latest" || tag == "finalized" {
				result = map[string]any{"number": "0xc8", "hash": verifyBlockHash, "timestamp": fmt.Sprintf("0x%x", time.Now().Unix())}
			} else {
				result = map[string]any{"number": tag, "hash": verifyBlockHash, "transactions": []any{}}
			}
		case "eth_getTransactionReceipt":
			result = map[string]any{"status": "0x1", "transactionHash": verifyHash, "blockNumber": "0x6e", "blockHash": verifyBlockHash, "logs": []any{}}
		default:
			t.Errorf("unexpected reorg RPC method %s", request.Method)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": 1, "result": result})
	}))
	reorgPreviousTransport := http.DefaultTransport
	http.DefaultTransport = reorgServer.Client().Transport
	t.Cleanup(func() {
		http.DefaultTransport = reorgPreviousTransport
		reorgServer.Close()
	})
	t.Setenv("AIVOZA_CRYPTO_ETHEREUM_RPC_URL", reorgServer.URL)
	t.Setenv("AIVOZA_CRYPTO_ETHEREUM_PROVISIONAL_CREDIT", "true")
	require.NoError(t, service.RecheckCryptoForTest(svc, "ethereum"))
	var reorgStatus string
	require.NoError(t, db.QueryRowContext(ctx, "SELECT status FROM crypto_deposits WHERE chain='ethereum' AND tx_hash=$1", verifyHash).Scan(&reorgStatus))
	require.Equal(t, "review", reorgStatus, "a finalized event missing from canonical receipt requires manual review")
	reviewResult, err := svc.VerifyCryptoDeposit(ctx, firstUser.ID, service.CryptoDepositVerifyRequest{Chain: "ethereum", TxHash: verifyHash})
	require.NoError(t, err)
	require.Equal(t, "review", reviewResult.Status, "hash lookup must expose the existing review state without re-crediting")
	var provisionalReverted, provisionalReason string
	require.NoError(t, db.QueryRowContext(ctx, "SELECT status,provisional_revoke_reason FROM crypto_deposits WHERE chain='ethereum' AND tx_hash=$1", provisionalHash).Scan(&provisionalReverted, &provisionalReason))
	require.Equal(t, "reverted", provisionalReverted)
	require.Equal(t, "provisional_event_no_longer_canonical", provisionalReason)
	require.Equal(t, 441.0, client.User.GetX(ctx, firstUser.ID).Balance, "provisional reorg rollback restores the pre-credit balance")
	revertedResult, err := svc.VerifyCryptoDeposit(ctx, firstUser.ID, service.CryptoDepositVerifyRequest{Chain: "ethereum", TxHash: provisionalHash})
	require.NoError(t, err)
	require.Equal(t, "reverted", revertedResult.Status, "the user query exposes the idempotent reorg rollback state")
	require.False(t, revertedResult.Provisional)
	var insufficientStatus, insufficientReason string
	var insufficientProvisional bool
	require.NoError(t, db.QueryRowContext(ctx, "SELECT status,provisional,review_reason FROM crypto_deposits WHERE chain='ethereum' AND tx_hash=$1", insufficientHash).Scan(&insufficientStatus, &insufficientProvisional, &insufficientReason))
	require.Equal(t, "review", insufficientStatus, "a rollback that would overdraw the user is manual review")
	require.True(t, insufficientProvisional, "an unsafe rollback keeps provisional state for manual review")
	require.Equal(t, "provisional_reorg_balance_insufficient", insufficientReason)
	require.Equal(t, 0.0, client.User.GetX(ctx, secondUser.ID).Balance)
	require.NoError(t, service.RecheckCryptoForTest(svc, "ethereum"), "rechecking a review row must be a no-op")
	require.Equal(t, 441.0, client.User.GetX(ctx, firstUser.ID).Balance, "finalized reorg review must not guess a balance clawback")
	require.Equal(t, 0.0, client.User.GetX(ctx, secondUser.ID).Balance, "manual-review reorg must remain idempotent")
	require.NoError(t, service.RecheckCryptoForTest(svc, "ethereum"), "replaying the same reorg scan must not reverse twice")
	require.Equal(t, 441.0, client.User.GetX(ctx, firstUser.ID).Balance)

	uncertainHash := "0x" + fmt.Sprintf("%064x", 91)
	require.NoError(t, service.RecordCryptoDepositProvisionalForTest(svc, firstUser.ID, "ethereum", uncertainHash, 6, 204, blockHash, shared, "USDT", "10", "7"))
	var uncertainOrderID int64
	require.NoError(t, db.QueryRowContext(ctx, `SELECT order_id FROM crypto_deposits WHERE chain='ethereum' AND tx_hash=$1`, uncertainHash).Scan(&uncertainOrderID))
	uncertainOrder := client.PaymentOrder.GetX(ctx, uncertainOrderID)
	_, err = db.ExecContext(ctx, `UPDATE users SET balance=balance-$1 WHERE id=$2`, uncertainOrder.Amount, firstUser.ID)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `UPDATE redeem_codes SET status='unused',used_by=NULL,used_at=NULL WHERE code=$1`, uncertainOrder.RechargeCode)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `UPDATE crypto_deposits SET canonical_checked_at=NOW()-INTERVAL '601 seconds' WHERE chain='ethereum' AND tx_hash=$1`, uncertainHash)
	require.NoError(t, err)
	require.NoError(t, service.RecheckCryptoForTest(svc, "ethereum"))
	var uncertainStatus, uncertainReason string
	require.NoError(t, db.QueryRowContext(ctx, `SELECT status,review_reason FROM crypto_deposits WHERE chain='ethereum' AND tx_hash=$1`, uncertainHash).Scan(&uncertainStatus, &uncertainReason))
	require.Equal(t, "review", uncertainStatus)
	require.Equal(t, "provisional_reorg_credit_not_proven", uncertainReason)
	require.Equal(t, 441.0, client.User.GetX(ctx, firstUser.ID).Balance, "uncertain fulfillment must never claw back unrelated balance")

	rpcFailureHash := "0x" + fmt.Sprintf("%064x", 92)
	require.NoError(t, service.RecordCryptoDepositProvisionalForTest(svc, firstUser.ID, "ethereum", rpcFailureHash, 7, 205, blockHash, shared, "USDT", "10", "7"))
	_, err = db.ExecContext(ctx, `UPDATE crypto_deposits SET canonical_checked_at=NOW()-INTERVAL '601 seconds' WHERE chain='ethereum' AND tx_hash=$1`, rpcFailureHash)
	require.NoError(t, err)
	rpcFailureServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "simulated RPC unavailable", http.StatusBadGateway)
	}))
	rpcFailurePreviousTransport := http.DefaultTransport
	http.DefaultTransport = rpcFailureServer.Client().Transport
	t.Setenv("AIVOZA_CRYPTO_ETHEREUM_RPC_URL", rpcFailureServer.URL)
	err = service.RecheckCryptoForTest(svc, "ethereum")
	http.DefaultTransport = rpcFailurePreviousTransport
	rpcFailureServer.Close()
	require.Error(t, err, "an RPC failure cannot prove a reorg")
	var rpcFailureStatus string
	var rpcFailureProvisional bool
	require.NoError(t, db.QueryRowContext(ctx, `SELECT status,provisional FROM crypto_deposits WHERE chain='ethereum' AND tx_hash=$1`, rpcFailureHash).Scan(&rpcFailureStatus, &rpcFailureProvisional))
	require.Equal(t, "credited", rpcFailureStatus)
	require.True(t, rpcFailureProvisional)
	require.Equal(t, 514.5, client.User.GetX(ctx, firstUser.ID).Balance, "RPC errors must not debit or revoke a provisional credit")
}

func TestCryptoSolanaTwoUserCursorIsolationAndRestartReplay(t *testing.T) {
	ctx := context.Background()
	pg, err := postgres.Run(ctx, "postgres:18.1-alpine3.23",
		postgres.WithDatabase("crypto_solana_two_user_test"), postgres.WithUsername("postgres"), postgres.WithPassword("postgres"),
		postgres.BasicWaitStrategies(), testcontainers.WithHostConfigModifier(func(h *container.HostConfig) {
			h.PortBindings = nat.PortMap{"5432/tcp": {{HostIP: "127.0.0.1"}}}
		}))
	require.NoError(t, err)
	defer func() { _ = pg.Terminate(ctx) }()
	dsn, err := pg.ConnectionString(ctx, "sslmode=disable", "TimeZone=UTC")
	require.NoError(t, err)
	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	defer db.Close()
	require.NoError(t, repository.ApplyMigrations(ctx, db))
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	settings := repository.NewSettingRepository(client)
	require.NoError(t, settings.SetMultiple(ctx, map[string]string{
		service.SettingPaymentEnabled: "true", service.SettingBalanceRechargeMult: "1",
		service.SettingUSDTMinRechargeAmount: "1", service.SettingMaxRechargeAmount: "1000",
	}))
	users := repository.NewUserRepository(client, db)
	redeem := service.NewRedeemService(repository.NewRedeemCodeRepository(client), users, nil, nil, nil, client, nil, nil)
	config := service.NewPaymentConfigService(client, settings, nil)
	svc := service.NewPaymentService(client, nil, nil, redeem, nil, config, users, nil, nil)
	cryptoConfig := service.NewCryptoDepositConfigService(settings, []byte(strings.Repeat("c", 32)), client)
	depositMnemonic := "abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon about"
	hotMnemonic := "legal winner thank year wave sausage worth useful legal winner thank yellow"
	require.NoError(t, cryptoConfig.InitializeWallet(ctx, depositMnemonic, hotMnemonic))
	svc.SetCryptoDepositConfigService(cryptoConfig)
	userA, err := client.User.Create().SetEmail("crypto-solana-a@example.test").SetPasswordHash("unused").SetStatus("active").SetBalance(0).Save(ctx)
	require.NoError(t, err)
	userB, err := client.User.Create().SetEmail("crypto-solana-b@example.test").SetPasswordHash("unused").SetStatus("active").SetBalance(0).Save(ctx)
	require.NoError(t, err)
	ownerA, err := service.AssignCryptoAddressForTest(svc, userA.ID, "solana", 500)
	require.NoError(t, err)
	mintUSDT := "Es9vMFrzaCERmJfrF4H2FYD4KCoNkY11McCe8BenwNYB"
	mintUSDC := "EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v"
	ataA := solanaATAForTest(t, ownerA, mintUSDT)
	require.NoError(t, err)
	type deposit struct {
		signature, owner, ata, mint, symbol, raw string
		slot                                     uint64
		native                                   bool
	}
	currentSlot := uint64(500)
	deposits := []deposit{{signature: strings.Repeat("1", 64), owner: ownerA, ata: ataA, mint: mintUSDT, symbol: "USDT", raw: "10000000", slot: 500}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Method string            `json:"method"`
			Params []json.RawMessage `json:"params"`
		}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&request))
		var result any
		switch request.Method {
		case "getGenesisHash":
			result = "5eykt4UsFv8P8NJdTREpY1vzqKqZKvdpKuc147dw2p"
		case "getSlot":
			result = currentSlot
		case "getBlockTime":
			result = time.Now().Unix()
		case "getSignaturesForAddress":
			var account string
			require.NoError(t, json.Unmarshal(request.Params[0], &account))
			items := make([]any, 0)
			for _, item := range deposits {
				if item.ata == account && item.slot <= currentSlot {
					items = append(items, map[string]any{"signature": item.signature, "slot": item.slot, "err": nil})
				}
			}
			result = items
		case "getBlock":
			result = map[string]any{"blockhash": ownerA}
		case "getTransaction":
			var signature string
			require.NoError(t, json.Unmarshal(request.Params[0], &signature))
			var item deposit
			for _, candidate := range deposits {
				if candidate.signature == signature {
					item = candidate
					break
				}
			}
			if item.native {
				result = map[string]any{"slot": item.slot, "meta": map[string]any{"err": nil, "preBalances": []uint64{0, 10000000000}, "postBalances": []uint64{1000000000, 9000000000}}, "transaction": map[string]any{"signatures": []string{item.signature}, "message": map[string]any{"accountKeys": []any{map[string]any{"pubkey": item.owner, "signer": false}, map[string]any{"pubkey": "11111111111111111111111111111111", "signer": true}}}}}
			} else {
				result = map[string]any{"slot": item.slot, "meta": map[string]any{"err": nil, "preTokenBalances": []any{}, "postTokenBalances": []any{map[string]any{"accountIndex": 0, "mint": item.mint, "owner": item.owner, "uiTokenAmount": map[string]any{"amount": item.raw}}}}, "transaction": map[string]any{"signatures": []string{item.signature}, "message": map[string]any{"accountKeys": []any{map[string]any{"pubkey": item.ata, "signer": false}, map[string]any{"pubkey": item.owner, "signer": false}}}}}
			}
		default:
			t.Fatalf("unexpected Solana RPC method %s", request.Method)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": 1, "result": result})
	}))
	defer server.Close()
	require.NoError(t, service.ScanCryptoForTest(svc, "solana", server.URL))
	ownerB, err := service.AssignCryptoAddressForTest(svc, userB.ID, "solana", 501)
	require.NoError(t, err)
	ataBUSDT := solanaATAForTest(t, ownerB, mintUSDT)
	ataBUSDC := solanaATAForTest(t, ownerB, mintUSDC)
	deposits = append(deposits,
		deposit{signature: strings.Repeat("2", 64), owner: ownerB, ata: ataBUSDT, mint: mintUSDT, symbol: "USDT", raw: "10000000", slot: 501},
		deposit{signature: strings.Repeat("3", 64), owner: ownerB, ata: ataBUSDC, mint: mintUSDC, symbol: "USDC", raw: "10000000", slot: 501},
		deposit{signature: strings.Repeat("4", 64), owner: ownerB, ata: ownerB, symbol: "SOL", raw: "1000000000", slot: 501, native: true},
	)
	currentSlot = 501
	require.NoError(t, service.ScanCryptoForTest(svc, "solana", server.URL))
	var userACount, userBCount int
	require.NoError(t, db.QueryRowContext(ctx, "SELECT COUNT(*) FROM crypto_deposits WHERE user_id=$1 AND status='credited'", userA.ID).Scan(&userACount))
	require.NoError(t, db.QueryRowContext(ctx, "SELECT COUNT(*) FROM crypto_deposits WHERE user_id=$1 AND status='credited'", userB.ID).Scan(&userBCount))
	require.Equal(t, 1, userACount)
	require.Equal(t, 3, userBCount, "all same-slot assets for the later address must be credited exactly once")
	firstBalanceA := client.User.GetX(ctx, userA.ID).Balance
	firstBalanceB := client.User.GetX(ctx, userB.ID).Balance
	require.Greater(t, firstBalanceA, 0.0)
	require.Greater(t, firstBalanceB, 0.0)
	require.NoError(t, service.ScanCryptoForTest(svc, "solana", server.URL))
	restarted := service.NewPaymentService(client, nil, nil, redeem, nil, config, users, nil, nil)
	restarted.SetCryptoDepositConfigService(cryptoConfig)
	require.NoError(t, service.ScanCryptoForTest(restarted, "solana", server.URL))
	require.Equal(t, firstBalanceA, client.User.GetX(ctx, userA.ID).Balance)
	require.Equal(t, firstBalanceB, client.User.GetX(ctx, userB.ID).Balance)
	require.NoError(t, db.QueryRowContext(ctx, "SELECT COUNT(*) FROM crypto_deposits WHERE status='credited'").Scan(&userACount))
	require.Equal(t, 4, userACount)
}

func solanaATAForTest(t *testing.T, owner, mint string) string {
	t.Helper()
	ownerKey, err := solanago.PublicKeyFromBase58(owner)
	require.NoError(t, err)
	mintKey, err := solanago.PublicKeyFromBase58(mint)
	require.NoError(t, err)
	ata, _, err := solanago.FindAssociatedTokenAddress(ownerKey, mintKey)
	require.NoError(t, err)
	return ata.String()
}

func newCryptoSolanaDepositRPC(t *testing.T, owner, mint, signature string) *httptest.Server {
	t.Helper()
	ownerKey, err := solanago.PublicKeyFromBase58(owner)
	require.NoError(t, err)
	mintKey, err := solanago.PublicKeyFromBase58(mint)
	require.NoError(t, err)
	ataKey, _, err := solanago.FindAssociatedTokenAddress(ownerKey, mintKey)
	require.NoError(t, err)
	ata := ataKey.String()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Method string `json:"method"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode Solana RPC request: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		var result any
		switch request.Method {
		case "getGenesisHash":
			result = "5eykt4UsFv8P8NJdTREpY1vzqKqZKvdpKuc147dw2p"
		case "getSlot":
			result = 500
		case "getBlockTime":
			result = time.Now().Unix()
		case "getSignaturesForAddress":
			result = []any{map[string]any{"signature": signature, "slot": 500, "err": nil}}
		case "getBlock":
			result = map[string]any{"blockhash": owner}
		case "getTransaction":
			result = map[string]any{
				"slot": 500,
				"meta": map[string]any{
					"err":              nil,
					"preTokenBalances": []any{},
					"postTokenBalances": []any{map[string]any{
						"accountIndex": 0, "mint": mint, "owner": owner,
						"uiTokenAmount": map[string]any{"amount": "10000000"},
					}},
					"preBalances": []uint64{100, 200}, "postBalances": []uint64{100, 200},
				},
				"transaction": map[string]any{
					"signatures": []string{signature},
					"message": map[string]any{"accountKeys": []any{
						map[string]any{"pubkey": ata, "signer": false},
						map[string]any{"pubkey": owner, "signer": false},
					}},
				},
			}
		default:
			t.Errorf("unexpected Solana RPC method %s", request.Method)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": 1, "result": result})
	}))
	return server
}

func newCryptoEVMDepositRPC(t *testing.T, chainID int64, contract, recipient, txHash string, decimals int) *httptest.Server {
	t.Helper()
	blockHash := "0x" + strings.Repeat("3", 64)
	from := "0x" + strings.Repeat("b", 40)
	raw := new(big.Int).Mul(big.NewInt(10), new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil))
	log := map[string]any{
		"address": contract, "data": fmt.Sprintf("0x%064x", raw), "transactionHash": txHash,
		"blockNumber": "0x6e", "blockHash": blockHash, "logIndex": "0x2",
		"topics": []string{
			"0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef",
			"0x000000000000000000000000" + from[2:], "0x000000000000000000000000" + recipient[2:],
		},
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Method string            `json:"method"`
			Params []json.RawMessage `json:"params"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode RPC request: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		var result any
		switch request.Method {
		case "eth_chainId":
			result = fmt.Sprintf("0x%x", chainID)
		case "eth_getBlockByNumber":
			var tag string
			if err := json.Unmarshal(request.Params[0], &tag); err != nil {
				t.Errorf("decode block tag: %v", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if tag == "latest" || tag == "finalized" {
				result = map[string]any{"number": "0xc8", "hash": blockHash, "timestamp": fmt.Sprintf("0x%x", time.Now().Unix())}
			} else {
				result = map[string]any{"number": tag, "hash": blockHash, "transactions": []any{}}
			}
		case "eth_getLogs":
			result = []any{log}
		case "eth_getTransactionReceipt":
			var hash string
			if err := json.Unmarshal(request.Params[0], &hash); err != nil {
				t.Errorf("decode transaction hash: %v", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if strings.EqualFold(hash, txHash) {
				result = map[string]any{"status": "0x1", "transactionHash": txHash, "blockNumber": "0x6e", "blockHash": blockHash, "logs": []any{log}}
			}
		default:
			t.Errorf("unexpected RPC method %s", request.Method)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": 1, "result": result})
	}))
	return server
}

func newCryptoVerifyRPC(t *testing.T, chainID int64, contract, recipient, txHash, blockHash string) *httptest.Server {
	t.Helper()
	from := "0x" + strings.Repeat("b", 40)
	log := map[string]any{
		"address": contract, "data": "0x" + fmt.Sprintf("%064x", 10_000_000), "transactionHash": txHash,
		"blockNumber": "0x6e", "blockHash": blockHash, "logIndex": "0x2",
		"topics": []string{
			"0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef",
			"0x000000000000000000000000" + from[2:], "0x000000000000000000000000" + recipient[2:],
		},
	}
	return httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Method string            `json:"method"`
			Params []json.RawMessage `json:"params"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode verify RPC request: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		var result any
		switch request.Method {
		case "eth_chainId":
			result = fmt.Sprintf("0x%x", chainID)
		case "eth_getBlockByNumber":
			var tag string
			if err := json.Unmarshal(request.Params[0], &tag); err != nil {
				t.Errorf("decode verify block tag: %v", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if tag == "latest" || tag == "finalized" {
				result = map[string]any{"number": "0xc8", "hash": blockHash, "timestamp": fmt.Sprintf("0x%x", time.Now().Unix())}
			} else {
				result = map[string]any{"number": tag, "hash": blockHash, "transactions": []any{}}
			}
		case "eth_getTransactionReceipt":
			var hash string
			if err := json.Unmarshal(request.Params[0], &hash); err != nil {
				t.Errorf("decode verify transaction hash: %v", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if strings.EqualFold(hash, txHash) {
				result = map[string]any{"status": "0x1", "transactionHash": txHash, "blockNumber": "0x6e", "blockHash": blockHash, "logs": []any{log}}
			}
		case "eth_getLogs":
			result = []any{log}
		default:
			t.Errorf("unexpected verify RPC method %s", request.Method)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": 1, "result": result})
	}))
}
