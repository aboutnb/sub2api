//go:build integration

package service_test

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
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
	"github.com/Wei-Shaw/sub2api/internal/repository"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/go-connections/nat"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	solanago "github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/programs/token"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

type sweepQuoteFixture struct{}

func (sweepQuoteFixture) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.Hostname() == "127.0.0.1" || req.URL.Hostname() == "localhost" {
		return http.DefaultTransport.RoundTrip(req)
	}
	return &http.Response{StatusCode: 200, Header: http.Header{"Date": []string{time.Now().UTC().Format(http.TimeFormat)}, "Content-Type": []string{"application/json"}}, Body: io.NopCloser(strings.NewReader(fmt.Sprintf(`{"symbol":%q,"price":"100"}`, req.URL.Query().Get("symbol"))))}, nil
}
func TestCryptoAdminStepUpConcurrent(t *testing.T) {
	_, _, _, _, svc := setupCryptoSweepTest(t)
	results := make(chan bool, 12)
	for range cap(results) {
		go func() {
			ok, err := svc.ConsumeCryptoStepUp(context.Background(), 42, "432101")
			if err != nil {
				t.Error(err)
			}
			results <- ok
		}()
	}
	n := 0
	for range cap(results) {
		if <-results {
			n++
		}
	}
	require.Equal(t, 1, n)
	ok, err := svc.ConsumeCryptoStepUp(context.Background(), 43, "432101")
	require.NoError(t, err)
	require.True(t, ok)
}

func setupCryptoSweepTest(t *testing.T) (*sql.DB, *dbent.Client, *dbent.User, *service.CryptoWalletAdminStatus, *service.PaymentService) {
	op, opErr := crypto.GenerateKey()
	require.NoError(t, opErr)
	t.Setenv("CRYPTO_FORWARDER_OPERATOR_KEY", hex.EncodeToString(crypto.FromECDSA(op)))
	t.Helper()
	ctx := context.Background()
	pg, err := postgres.Run(ctx, "postgres:18.1-alpine3.23",
		postgres.WithDatabase("crypto_sweep_test"), postgres.WithUsername("postgres"), postgres.WithPassword("postgres"),
		postgres.BasicWaitStrategies(), testcontainers.WithHostConfigModifier(func(h *container.HostConfig) {
			h.PortBindings = nat.PortMap{"5432/tcp": {{HostIP: "127.0.0.1"}}}
		}))
	require.NoError(t, err)
	t.Cleanup(func() { _ = pg.Terminate(ctx) })
	dsn, err := pg.ConnectionString(ctx, "sslmode=disable", "TimeZone=UTC")
	require.NoError(t, err)
	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	require.NoError(t, repository.ApplyMigrations(ctx, db))
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	settings := repository.NewSettingRepository(client)
	require.NoError(t, settings.SetMultiple(ctx, map[string]string{
		service.SettingPaymentEnabled: "true", service.SettingBalanceRechargeMult: "1",
		service.SettingRechargeBonusTiers:    `[{"min_amount":50,"bonus_percent":5}]`,
		service.SettingUSDTMinRechargeAmount: "1", service.SettingMaxRechargeAmount: "1000",
	}))
	users := repository.NewUserRepository(client, db)
	redeem := service.NewRedeemService(repository.NewRedeemCodeRepository(client), users, nil, nil, nil, client, nil, nil)
	svc := service.NewPaymentService(client, nil, nil, redeem, nil, service.NewPaymentConfigService(client, settings, nil), users, nil, nil)
	verifyLottery := checkDepositLotteryIsolation(t, client, svc, redeem)
	t.Cleanup(verifyLottery)
	key := []byte(strings.Repeat("s", 32))
	cryptoConfig := service.NewCryptoDepositConfigService(settings, key, client)
	const depositMnemonic = "abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon about"
	const hotMnemonic = "legal winner thank year wave sausage worth useful legal winner thank yellow"
	require.NoError(t, cryptoConfig.InitializeWallet(ctx, depositMnemonic, hotMnemonic))
	svc.SetCryptoDepositConfigService(cryptoConfig)
	service.SetCryptoTransportForTest(svc, sweepQuoteFixture{})
	user, err := client.User.Create().SetEmail("crypto-sweep@example.test").SetPasswordHash("unused").SetStatus("active").SetBalance(0).Save(ctx)
	require.NoError(t, err)
	wallet, err := cryptoConfig.WalletStatus(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, wallet.HotEVMAddress)
	return db, client, user, wallet, svc
}

func configureSweepNetwork(t *testing.T, svc *service.PaymentService, chain, contract string, decimals int) {
	t.Helper()
	n := service.CryptoDepositAdminNetwork{Chain: chain, Enabled: true, RPCURL: "https://fixture.example", ChainID: cryptoTestChainID(chain), Confirmations: 3,
		Assets:   []service.CryptoDepositAdminAsset{{Symbol: "USDT", Contract: contract, Decimals: decimals, RateCNY: "7"}},
		RateMode: "manual", RateSource: "isolated fixture", RateUpdatedAt: time.Now().UTC().Format(time.RFC3339), RateMaxAgeSeconds: 3600, MaxHeadAgeSeconds: 180, CanonicalRecheckSeconds: 600}
	if chain == "solana" {
		n.Confirmations = 1
	}
	_, err := svc.UpdateCryptoDepositAdminConfig(context.Background(), service.CryptoDepositAdminConfig{Enabled: true, Networks: []service.CryptoDepositAdminNetwork{n}})
	require.NoError(t, err)
}

func approveTestDestination(svc *service.PaymentService, n service.CryptoSweepAdminNetwork, target string) (service.CryptoSweepAdminNetwork, error) {
	n.Destination, n.ConfirmDestination = target, target
	cfg, err := svc.UpdateCryptoSweepAdminConfig(context.Background(), 42, service.CryptoSweepAdminConfig{Enabled: true, Networks: []service.CryptoSweepAdminNetwork{n}})
	if err != nil {
		return n, err
	}
	return cfg.Networks[0], nil
}

func TestCryptoGasRepriceWinnerAndRestart(t *testing.T) {
	for _, originalWins := range []bool{true, false} {
		t.Run(fmt.Sprintf("original=%v", originalWins), func(t *testing.T) {
			ctx := context.Background()
			db, client, user, wallet, svc := setupCryptoSweepTest(t)
			addr, e := service.AssignCryptoAddressForTest(svc, user.ID, "bsc", 201)
			require.NoError(t, e)
			const token = "0x55d398326f99059ff775485246999027b3197955"
			configureSweepNetwork(t, svc, "bsc", token, 18)
			rpc := newCryptoSweepMockRPC(t, 56, wallet.HotEVMAddress, addr, token, 18)
			defer rpc.server.Close()
			cfg, e := approveTestDestination(svc, service.CryptoSweepAdminNetwork{Chain: "bsc", Enabled: true, MaxGasFeeWei: "1000000000000000", GasTopUpWei: "10000000000000000", DailyGasTopUpCount: 1, DailyGasTopUpWei: "10000000000000000", DailySweepCount: 1, DailySweepAmountCNY: "100"}, "0x3333333333333333333333333333333333333333")
			require.NoError(t, e)
			require.NoError(t, service.RecordCryptoDepositForTest(svc, user.ID, "bsc", "0x"+strings.Repeat("a", 64), 1, 200, "0x"+strings.Repeat("d", 64), addr, "USDT", "10", "7"))
			run := func() { require.NoError(t, service.RunCryptoSweepForTest(svc, "bsc", rpc.server.URL, cfg)) }
			for range 3 {
				run()
			}
			rpc.mu.Lock()
			rpc.highPrice = true
			rpc.mu.Unlock()
			run()
			rpc.mu.Lock()
			txs := append([]*types.Transaction(nil), rpc.signed...)
			rpc.mu.Unlock()
			require.Len(t, txs, 4)
			require.Equal(t, txs[0].Nonce(), txs[3].Nonce())
			require.Equal(t, txs[0].To(), txs[3].To())
			require.Equal(t, txs[0].Value(), txs[3].Value())
			require.Equal(t, txs[0].Data(), txs[3].Data())
			require.Greater(t, txs[3].GasPrice().Cmp(txs[0].GasPrice()), 0)
			expected := txs[3].Hash().Hex()
			if originalWins {
				expected = txs[0].Hash().Hex()
			}
			rpc.mu.Lock()
			rpc.gasHash = expected
			rpc.highPrice = false
			rpc.confirm = true
			rpc.mu.Unlock()
			svc.SetCryptoDepositConfigService(service.NewCryptoDepositConfigService(repository.NewSettingRepository(client), []byte(strings.Repeat("s", 32)), client))
			service.SetCryptoTransportForTest(svc, sweepQuoteFixture{})
			run()
			var hash string
			var n int
			require.NoError(t, db.QueryRowContext(ctx, `SELECT gas_tx_hash FROM crypto_sweep_jobs WHERE gas_confirmed AND status='queued'`).Scan(&hash))
			require.Equal(t, expected, hash)
			var cleared bool
			require.NoError(t, db.QueryRowContext(ctx, `SELECT raw_ciphertext='' AND original_hash<>sibling_hash FROM crypto_sweep_reprices WHERE is_gas`).Scan(&cleared))
			require.True(t, cleared)
			require.NoError(t, db.QueryRowContext(ctx, `SELECT gas_topup_count FROM crypto_sweep_daily_limits`).Scan(&n))
			require.Equal(t, 1, n)
		})
	}
}

func TestCryptoSweepLifecycleIsSerializedAndReviewOnlyAfterReorg(t *testing.T) {
	ctx := context.Background()
	db, _, user, wallet, svc := setupCryptoSweepTest(t)
	chains := []string{"bsc", "ethereum", "polygon", "plasma"}
	for _, chain := range chains {
		t.Run(chain, func(t *testing.T) {
			address, err := service.AssignCryptoAddressForTest(svc, user.ID, chain, 201)
			require.NoError(t, err)
			txHash := "0x" + fmt.Sprintf("%064x", len(chain)+100)
			blockHash := "0x" + strings.Repeat("d", 64)
			require.NoError(t, service.RecordCryptoDepositForTest(svc, user.ID, chain, txHash, 1, 200, blockHash, address, "USDT", "10", "7"))

			assets := map[string]struct {
				contract string
				decimals int
			}{
				"bsc":      {"0x55d398326f99059ff775485246999027b3197955", 18},
				"ethereum": {"0xdac17f958d2ee523a2206206994597c13d831ec7", 6},
				"polygon":  {"0xc2132d05d31c914a87c6611c10748aeb04b58e8f", 6},
				"plasma":   {"0xb8ce59fc3717ada4c02eadf9682a9e934f625ebb", 6},
			}
			asset := assets[chain]
			rpc := newCryptoSweepMockRPC(t, cryptoTestChainID(chain), wallet.HotEVMAddress, address, asset.contract, asset.decimals)
			defer rpc.server.Close()
			config := service.CryptoSweepAdminNetwork{
				Chain: chain, Enabled: true,
				MaxGasFeeWei: "1000000000000000", GasTopUpWei: "10000000000000000",
				DailyGasTopUpCount: 1, DailyGasTopUpWei: "10000000000000000",
				DailySweepCount: 1, DailySweepAmountCNY: "100",
			}
			if chain == "polygon" {
				config.MaxGasFeeWei = "100000000000000000"
			}
			if chain == "bsc" {
				config.DailyGasTopUpCount = 2
				config.DailyGasTopUpWei = "20000000000000000"
				config.DailySweepCount = 2
				config.DailySweepAmountCNY = "200"
			}
			configureSweepNetwork(t, svc, chain, asset.contract, asset.decimals)
			_, err = approveTestDestination(svc, config, address)
			require.ErrorContains(t, err, "deposit address")
			target := fmt.Sprintf("0x%040x", cryptoTestChainID(chain)+100000)
			if chain == "bsc" {
				tx, e := db.BeginTx(ctx, nil)
				require.NoError(t, e)
				_, e = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1,0))", "aivoza.crypto_sweep."+chain)
				require.NoError(t, e)
				_, busy := approveTestDestination(svc, config, target)
				require.NoError(t, tx.Rollback())
				require.ErrorContains(t, busy, "worker busy")
			}
			config, err = approveTestDestination(svc, config, target)
			require.NoError(t, err)
			require.Equal(t, target, config.ApprovedTarget)
			require.Empty(t, config.ConfirmDestination)
			require.NotEqual(t, wallet.HotEVMAddress, target)
			const replacement = "0x2222222222222222222222222222222222222222"
			expectBlocked := func() {
				t.Helper()
				_, err := approveTestDestination(svc, config, replacement)
				require.ErrorContains(t, err, "outstanding sweeps")
			}
			run := func() error { return service.RunCryptoSweepForTest(svc, chain, rpc.server.URL, config) }
			err = service.RunCryptoSweepForTest(svc, chain, rpc.server.URL, config, cryptoTestChainID(chain)+1)
			require.ErrorContains(t, err, "chain identity mismatch", "a wrong-chain RPC must stop before job creation or signing")
			rpc.mu.Lock()
			require.Empty(t, rpc.sentHashes)
			rpc.mu.Unlock()

			if chain == "ethereum" {
				var wg sync.WaitGroup
				errors := make(chan error, 8)
				for range 8 {
					wg.Add(1)
					go func() { defer wg.Done(); errors <- run() }()
				}
				wg.Wait()
				close(errors)
				for runErr := range errors {
					require.NoError(t, runErr)
				}
			} else {
				require.NoError(t, run())
			}

			var jobCount int
			var status, gasHash string
			require.NoError(t, db.QueryRowContext(ctx, `SELECT COUNT(*),MIN(status),MIN(gas_tx_hash) FROM crypto_sweep_jobs WHERE chain=$1`, chain).Scan(&jobCount, &status, &gasHash))
			require.Equal(t, 1, jobCount)
			require.Equal(t, "gas_pending", status)
			require.NotEmpty(t, gasHash)
			expectBlocked()
			initialGasHash := gasHash
			rpc.mu.Lock()
			require.Len(t, rpc.sentHashes, 1, "concurrent workers must spend the hot wallet nonce once")
			rpc.mu.Unlock()

			// A missing receipt is an unknown state: retry the same encrypted signed
			// transaction rather than signing a fresh nonce or assuming failure.
			require.NoError(t, run())
			rpc.mu.Lock()
			require.Equal(t, initialGasHash, rpc.sentHashes[0])
			require.Equal(t, initialGasHash, rpc.sentHashes[len(rpc.sentHashes)-1])
			rpc.confirm = true
			rpc.mu.Unlock()
			require.NoError(t, run())
			require.NoError(t, db.QueryRowContext(ctx, `SELECT status FROM crypto_sweep_jobs WHERE chain=$1`, chain).Scan(&status))
			require.Equal(t, "queued", status, "gas confirmation must be durably recorded before a sweep is signed")
			expectBlocked()
			require.NoError(t, run())
			var sweepHash string
			require.NoError(t, db.QueryRowContext(ctx, `SELECT status,sweep_tx_hash FROM crypto_sweep_jobs WHERE chain=$1`, chain).Scan(&status, &sweepHash))
			require.Equal(t, "sweep_pending", status)
			require.NotEmpty(t, sweepHash)
			expectBlocked()
			require.NoError(t, run())
			require.NoError(t, db.QueryRowContext(ctx, "SELECT status FROM crypto_sweep_jobs WHERE chain=$1", chain).Scan(&status))
			require.Equal(t, "sweep_pending", status, "the inclusion block itself is depth zero")
			rpc.mu.Lock()
			rpc.advanced = true
			rpc.mu.Unlock()
			require.NoError(t, run())
			require.NoError(t, db.QueryRowContext(ctx, `SELECT status FROM crypto_sweep_jobs WHERE chain=$1`, chain).Scan(&status))
			require.Equal(t, "swept", status)

			var gasCount int
			require.NoError(t, db.QueryRowContext(ctx, `SELECT gas_topup_count FROM crypto_sweep_daily_limits WHERE chain=$1`, chain).Scan(&gasCount))
			require.Equal(t, 1, gasCount, "restart and replay must not reserve another gas top-up")
			var balanceAfterSweep float64
			require.NoError(t, db.QueryRowContext(ctx, `SELECT balance FROM users WHERE id=$1`, user.ID).Scan(&balanceAfterSweep))
			if chain == "ethereum" {
				secondHash := "0x" + fmt.Sprintf("%064x", 504)
				require.NoError(t, service.RecordCryptoDepositForTest(svc, user.ID, chain, secondHash, 2, 201, blockHash, address, "USDT", "5", "7"))
				config.DailyGasTopUpCount = 2
				config.DailyGasTopUpWei = "20000000000000000"
				config.DailySweepCount = 2
				config.DailySweepAmountCNY = "200"
				rpc.mu.Lock()
				rpc.sourceBal.SetInt64(0)
				rpc.confirm = false
				rpc.mu.Unlock()
				require.NoError(t, service.RunCryptoSweepForTest(svc, chain, rpc.server.URL, config))
				rpc.mu.Lock()
				rpc.confirm = true
				rpc.mu.Unlock()
				require.NoError(t, service.RunCryptoSweepForTest(svc, chain, rpc.server.URL, config))
				rpc.mu.Lock()
				rpc.sourceBal.SetInt64(0)
				rpc.mu.Unlock()
				require.NoError(t, service.RunCryptoSweepForTest(svc, chain, rpc.server.URL, config))
				var gasReviewStatus, gasReviewReason string
				require.NoError(t, db.QueryRowContext(ctx, `SELECT status,review_reason FROM crypto_sweep_jobs WHERE chain=$1 AND deposit_tx_hash=$2`, chain, secondHash).Scan(&gasReviewStatus, &gasReviewReason))
				require.Equal(t, "review", gasReviewStatus)
				require.Equal(t, "confirmed_gas_topup_balance_unavailable", gasReviewReason)
				require.NoError(t, db.QueryRowContext(ctx, `SELECT balance FROM users WHERE id=$1`, user.ID).Scan(&balanceAfterSweep))

				_, err := db.ExecContext(ctx, `UPDATE crypto_sweep_jobs SET sweep_canonical_checked_at=NOW()-INTERVAL '2 hours' WHERE chain=$1`, chain)
				require.NoError(t, err)
				rpc.mu.Lock()
				rpc.reorgSweep = true
				rpc.mu.Unlock()
				require.NoError(t, run())
				var reviewReason string
				require.NoError(t, db.QueryRowContext(ctx, `SELECT status,review_reason FROM crypto_sweep_jobs WHERE chain=$1 AND deposit_tx_hash=$2`, chain, txHash).Scan(&status, &reviewReason))
				require.Equal(t, "review", status)
				require.Equal(t, "sweep_reorg_requires_manual_review", reviewReason)
				expectBlocked()
				var balanceAfterReorg float64
				require.NoError(t, db.QueryRowContext(ctx, `SELECT balance FROM users WHERE id=$1`, user.ID).Scan(&balanceAfterReorg))
				require.Equal(t, balanceAfterSweep, balanceAfterReorg, "sweep reorg must not debit or re-credit user balance")
				var id int64
				require.NoError(t, db.QueryRowContext(ctx, "SELECT id FROM crypto_sweep_jobs WHERE chain=$1 AND deposit_tx_hash=$2", chain, txHash).Scan(&id))
				rpc.mu.Lock()
				broadcasts := len(rpc.sentHashes)
				rpc.mu.Unlock()
				recoverOriginal := func() error { return service.RecoverSweepForTest(svc, chain, rpc.server.URL, id) }
				require.Error(t, recoverOriginal())
				rpc.mu.Lock()
				rpc.reorgSweep = false
				rpc.confirm = true
				rpc.advanced = true
				rpc.sweepHash = sweepHash
				rpc.gasHash = gasHash
				rpc.mu.Unlock()
				require.NoError(t, recoverOriginal())
				require.Error(t, recoverOriginal())
				require.NoError(t, db.QueryRowContext(ctx, "SELECT status FROM crypto_sweep_jobs WHERE id=$1 AND sweep_rpc_evidence IS NOT NULL", id).Scan(&status))
				require.Equal(t, "swept", status)
				rpc.mu.Lock()
				after := len(rpc.sentHashes)
				rpc.mu.Unlock()
				require.Equal(t, broadcasts, after)
			}
			if chain == "bsc" {
				bnbHash := "0x" + fmt.Sprintf("%064x", 501)
				require.NoError(t, service.RecordCryptoDepositForTest(svc, user.ID, chain, bnbHash, -1, 201, blockHash, address, "BNB", "1", "500"))
				config.DailyGasTopUpCount = 2
				config.DailyGasTopUpWei = "20000000000000000"
				config.DailySweepCount = 2
				config.DailySweepAmountCNY = "6000"
				rpc.mu.Lock()
				rpc.sourceBal.SetInt64(1_000_000_000_000_000_000)
				rpc.confirm = false
				rpc.mu.Unlock()
				require.NoError(t, service.RunCryptoSweepForTest(svc, chain, rpc.server.URL, config))
				rpc.mu.Lock()
				rpc.confirm = true
				rpc.mu.Unlock()
				require.NoError(t, service.RunCryptoSweepForTest(svc, chain, rpc.server.URL, config))
				require.NoError(t, service.RunCryptoSweepForTest(svc, chain, rpc.server.URL, config))
				var bnbStatus string
				require.NoError(t, db.QueryRowContext(ctx, `SELECT status FROM crypto_sweep_jobs WHERE chain=$1 AND deposit_tx_hash=$2`, chain, bnbHash).Scan(&bnbStatus))
				require.Equal(t, "sweep_pending", bnbStatus)
				require.NoError(t, service.RunCryptoSweepForTest(svc, chain, rpc.server.URL, config))
				require.NoError(t, db.QueryRowContext(ctx, `SELECT status FROM crypto_sweep_jobs WHERE chain=$1 AND deposit_tx_hash=$2`, chain, bnbHash).Scan(&bnbStatus))
				require.Equal(t, "swept", bnbStatus, "native BNB is swept using exact ledger raw amount")
			}
			if chain == "plasma" {
				secondHash := "0x" + fmt.Sprintf("%064x", 502)
				require.NoError(t, service.RecordCryptoDepositForTest(svc, user.ID, chain, secondHash, 2, 202, blockHash, address, "USDT", "5", "7"))
				var balanceBeforeFailedSweep float64
				require.NoError(t, db.QueryRowContext(ctx, `SELECT balance FROM users WHERE id=$1`, user.ID).Scan(&balanceBeforeFailedSweep))
				config.DailyGasTopUpCount = 2
				config.DailyGasTopUpWei = "20000000000000000"
				config.DailySweepCount = 2
				config.DailySweepAmountCNY = "200"
				rpc.mu.Lock()
				rpc.sourceBal.SetInt64(0)
				rpc.confirm = false
				rpc.failGasReceipt = true
				rpc.mu.Unlock()
				require.NoError(t, service.RunCryptoSweepForTest(svc, chain, rpc.server.URL, config))
				rpc.mu.Lock()
				rpc.confirm = true
				rpc.mu.Unlock()
				require.NoError(t, service.RunCryptoSweepForTest(svc, chain, rpc.server.URL, config))
				var failedStatus, failedReason string
				require.NoError(t, db.QueryRowContext(ctx, `SELECT status,review_reason FROM crypto_sweep_jobs WHERE chain=$1 AND deposit_tx_hash=$2`, chain, secondHash).Scan(&failedStatus, &failedReason))
				require.Equal(t, "review", failedStatus)
				require.Equal(t, "gas_topup_transaction_reverted", failedReason)
				var balanceAfterFailedSweep float64
				require.NoError(t, db.QueryRowContext(ctx, `SELECT balance FROM users WHERE id=$1`, user.ID).Scan(&balanceAfterFailedSweep))
				require.Equal(t, balanceBeforeFailedSweep, balanceAfterFailedSweep, "a failed top-up must not alter credit or bonus")
				thirdHash := "0x" + fmt.Sprintf("%064x", 503)
				require.NoError(t, service.RecordCryptoDepositForTest(svc, user.ID, chain, thirdHash, 3, 203, blockHash, address, "USDT", "3", "7"))
				require.NoError(t, service.RunCryptoSweepForTest(svc, chain, rpc.server.URL, config))
				var limitedStatus, limitedReason string
				require.NoError(t, db.QueryRowContext(ctx, `SELECT status,review_reason FROM crypto_sweep_jobs WHERE chain=$1 AND deposit_tx_hash=$2`, chain, thirdHash).Scan(&limitedStatus, &limitedReason))
				require.Equal(t, "review", limitedStatus)
				require.Equal(t, "daily_sweep_limit_exceeded", limitedReason)
			}
			rpc.mu.Lock()
			signed := append([]*types.Transaction(nil), rpc.signed...)
			rpc.mu.Unlock()
			require.NotEmpty(t, signed)
			for _, tx := range signed {
				sender, e := types.Sender(types.LatestSignerForChainID(big.NewInt(cryptoTestChainID(chain))), tx)
				require.NoError(t, e)
				require.NotNil(t, tx.To())
				if *tx.To() == common.HexToAddress(address) {
					require.Equal(t, common.HexToAddress(wallet.HotEVMAddress), sender)
					require.Empty(t, tx.Data())
					continue
				}
				require.Equal(t, common.HexToAddress(address), sender)
				if len(tx.Data()) == 0 {
					require.Equal(t, common.HexToAddress(target), *tx.To())
				} else {
					require.Equal(t, common.HexToAddress(asset.contract), *tx.To())
					require.Len(t, tx.Data(), 68)
					require.Equal(t, common.HexToAddress(target), common.BytesToAddress(tx.Data()[16:36]))
				}
			}
			if chain == "polygon" {
				rotated, e := approveTestDestination(svc, config, replacement)
				require.NoError(t, e)
				require.Equal(t, replacement, rotated.ApprovedTarget)
				_, e = approveTestDestination(svc, config, target)
				require.ErrorContains(t, e, "reload")
				require.ErrorContains(t, run(), "target approval")
			}
		})
	}
}

func TestCryptoSolanaSweepLifecyclePersistsSignedTransactionsAndDoesNotChangeCredits(t *testing.T) {
	ctx := context.Background()
	pg, err := postgres.Run(ctx, "postgres:18.1-alpine3.23",
		postgres.WithDatabase("crypto_solana_sweep_test"), postgres.WithUsername("postgres"), postgres.WithPassword("postgres"),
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
	svc := service.NewPaymentService(client, nil, nil, redeem, nil, service.NewPaymentConfigService(client, settings, nil), users, nil, nil)
	verifyLottery := checkDepositLotteryIsolation(t, client, svc, redeem)
	defer verifyLottery()
	key := []byte(strings.Repeat("s", 32))
	cryptoConfig := service.NewCryptoDepositConfigService(settings, key, client)
	const depositMnemonic = "abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon about"
	const hotMnemonic = "legal winner thank year wave sausage worth useful legal winner thank yellow"
	require.NoError(t, cryptoConfig.InitializeWallet(ctx, depositMnemonic, hotMnemonic))
	svc.SetCryptoDepositConfigService(cryptoConfig)
	user, err := client.User.Create().SetEmail("crypto-solana-sweep@example.test").SetPasswordHash("unused").SetStatus("active").SetBalance(0).Save(ctx)
	require.NoError(t, err)
	address, err := service.AssignCryptoAddressForTest(svc, user.ID, "solana", 500)
	require.NoError(t, err)
	wallet, err := cryptoConfig.WalletStatus(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, wallet.HotSolanaAddress)

	service.SetCryptoTransportForTest(svc, sweepQuoteFixture{})
	deposits := []struct{ symbol, amount string }{{"USDT", "10"}, {"USDC", "5"}, {"SOL", "1"}}
	rpc := newCryptoSolanaSweepMockRPC(t, address, wallet.HotSolanaAddress)
	defer rpc.server.Close()
	for i, deposit := range deposits {
		rpc.addDeposit(t, address, deposit.symbol, deposit.amount, byte(i+1))
	}
	require.NoError(t, service.ScanCryptoForTest(svc, "solana", rpc.server.URL), "mock finalized incoming transactions must be scanned and credited before sweep job creation")
	var creditedCount int
	require.NoError(t, db.QueryRowContext(ctx, `SELECT COUNT(*) FROM crypto_deposits WHERE chain='solana' AND status='credited' AND NOT provisional`).Scan(&creditedCount))
	require.Equal(t, 3, creditedCount)
	var balanceBefore float64
	require.NoError(t, db.QueryRowContext(ctx, `SELECT balance FROM users WHERE id=$1`, user.ID).Scan(&balanceBefore))
	config := service.CryptoSweepAdminNetwork{
		Chain: "solana", Enabled: true,
		MaxFeeLamports: "10000", MaxAccountRent: "3000000", RetainLamports: "10000",
		DailyFeeLamports: "50000", DailyAccountRent: "6000000", DailySweepCount: 3, DailySweepAmountCNY: "200",
	}
	// The USDT and USDC balances are each below 11; their combined 15
	// must not trigger either SPL transfer. SOL is independent.
	configureSweepNetwork(t, svc, "solana", "Es9vMFrzaCERmJfrF4H2FYD4KCoNkY11McCe8BenwNYB", 6)
	target := solanago.NewWallet().PublicKey()
	config.SweepMinPerAddress = "11"
	config, err = approveTestDestination(svc, config, target.String())
	require.NoError(t, err)
	require.Equal(t, target.String(), config.ApprovedTarget)
	require.NoError(t, service.RunCryptoSolanaSweepForTest(svc, rpc.server.URL, config))
	var pendingTokens int
	require.NoError(t, db.QueryRowContext(ctx, "SELECT count(*) FROM crypto_sweep_jobs WHERE chain='solana' AND asset_symbol IN ('USDT','USDC')").Scan(&pendingTokens))
	require.Zero(t, pendingTokens)
	_, err = approveTestDestination(svc, config, solanago.NewWallet().PublicKey().String())
	require.ErrorContains(t, err, "outstanding sweeps")
	require.NoError(t, db.QueryRowContext(ctx, "SELECT count(*) FROM crypto_sweep_jobs WHERE chain='solana' AND asset_symbol='SOL'").Scan(&pendingTokens))
	require.Equal(t, 1, pendingTokens)
	config.SweepMinPerAddress = "5"
	require.NoError(t, service.RunCryptoSolanaSweepForTest(svc, rpc.server.URL, config))
	// Rebuild the service over the same isolated database to exercise restart recovery.
	restarted := service.NewPaymentService(client, nil, nil, redeem, nil, service.NewPaymentConfigService(client, settings, nil), users, nil, nil)
	restarted.SetLotteryService(service.NewLotteryService(client, nil, nil, nil, nil, nil))
	restarted.SetCryptoDepositConfigService(cryptoConfig)
	for i := 0; i < 10; i++ {
		require.NoError(t, service.RunCryptoSolanaSweepForTest(restarted, rpc.server.URL, config))
	}
	jobs, err := svc.GetCryptoSweepJobs(ctx, "solana", "", 10)
	require.NoError(t, err)
	require.Len(t, jobs, 3)
	for _, job := range jobs {
		require.Equal(t, target.String(), job.DestinationAddress)
		require.Equal(t, "swept", job.Status, "finalized transactions must appear in the reconciliation list")
	}
	var balanceAfter float64
	require.NoError(t, db.QueryRowContext(ctx, `SELECT balance FROM users WHERE id=$1`, user.ID).Scan(&balanceAfter))
	require.Equal(t, balanceBefore, balanceAfter, "on-chain collection must not credit or debit the user balance")
	rpc.mu.Lock()
	require.Len(t, rpc.uniqueSignatures, 3)
	require.Equal(t, 6, len(rpc.sentSignatures), "timeout recovery must resend the exact signed transactions")
	for signature, count := range rpc.sendCounts {
		require.Equal(t, 2, count, "each transaction should be broadcast twice under ambiguous-response recovery")
		require.NotEmpty(t, signature)
	}
	require.NoError(t, rpc.invalidSignedTx)
	initialSent := len(rpc.sentSignatures)
	signed := make([]string, 0, 3)
	for _, encoded := range rpc.transactionBytes {
		signed = append(signed, encoded)
	}
	rpc.mu.Unlock()
	require.Len(t, signed, 3)
	for _, encoded := range signed {
		raw, e := base64.StdEncoding.DecodeString(encoded)
		require.NoError(t, e)
		tx, e := solanago.TransactionFromBytes(raw)
		require.NoError(t, e)
		keys := tx.Message.AccountKeys
		ix := tx.Message.Instructions[len(tx.Message.Instructions)-1]
		if keys[ix.ProgramIDIndex] == solanago.SystemProgramID {
			require.Equal(t, address, keys[0].String())
			require.Equal(t, target, keys[ix.Accounts[1]])
		} else {
			require.Equal(t, solanago.TokenProgramID, keys[ix.ProgramIDIndex])
			require.Equal(t, wallet.HotSolanaAddress, keys[0].String())
			ata, _, e := solanago.FindAssociatedTokenAddress(target, keys[ix.Accounts[1]])
			require.NoError(t, e)
			require.Equal(t, ata, keys[ix.Accounts[2]])
			require.Equal(t, address, keys[ix.Accounts[3]].String())
		}
	}

	// An expired, unobserved signature is stopped for review, never re-signed.
	signature := solanago.Signature{}
	signature[0] = 9
	require.NoError(t, service.RecordCryptoDepositForTest(svc, user.ID, "solana", signature.String(), 9, 510, address, address, "SOL", "2", "7"))
	rpc.mu.Lock()
	rpc.blockHeight = 951
	rpc.mu.Unlock()
	config.DailySweepCount = 4
	config.DailySweepAmountCNY = "300"
	require.NoError(t, service.RunCryptoSolanaSweepForTest(restarted, rpc.server.URL, config))
	reviewJobs, err := restarted.GetCryptoSweepJobs(ctx, "solana", "review", 10)
	require.NoError(t, err)
	require.Len(t, reviewJobs, 1)
	require.Equal(t, "solana_blockhash_expired_signature_unconfirmed", reviewJobs[0].ReviewReason)
	rpc.mu.Lock()
	require.Len(t, rpc.sentSignatures, initialSent, "expired blockhash must not broadcast or produce a replacement transaction")
	rpc.blockHeight = 900
	rpc.sourceBalance = 1
	rpc.mu.Unlock()

	// A source with no fee reserve is reviewed before signing or broadcast.
	signature[0] = 10
	require.NoError(t, service.RecordCryptoDepositForTest(svc, user.ID, "solana", signature.String(), 10, 511, address, address, "SOL", "1", "7"))
	config.DailySweepCount = 5
	config.DailySweepAmountCNY = "400"
	require.NoError(t, service.RunCryptoSolanaSweepForTest(restarted, rpc.server.URL, config))
	reviewJobs, err = restarted.GetCryptoSweepJobs(ctx, "solana", "review", 10)
	require.NoError(t, err)
	require.Len(t, reviewJobs, 2)
	require.Equal(t, "source_sol_fee_reserve_insufficient", reviewJobs[0].ReviewReason)
	rpc.mu.Lock()
	require.Len(t, rpc.sentSignatures, initialSent)
	rpc.mu.Unlock()

	config.ApprovedTarget = address
	require.ErrorContains(t, service.RunCryptoSolanaSweepForTest(restarted, rpc.server.URL, config), "target approval")
}

type cryptoSweepMockRPC struct {
	signed         []*types.Transaction
	server         *httptest.Server
	mu             sync.Mutex
	chainID        int64
	hot            string
	source         string
	contract       string
	decimals       int
	confirm        bool
	advanced       bool
	reorgSweep     bool
	failGasReceipt bool
	highPrice      bool
	hotNonce       uint64
	sourceNonce    uint64
	sourceBal      *big.Int
	sentHashes     []string
	gasHash        string
	sweepHash      string
	gasAmount      *big.Int
	gasBlock       string
	sweepBlock     string
}

func newCryptoSweepMockRPC(t *testing.T, chainID int64, hot, source, contract string, decimals int) *cryptoSweepMockRPC {
	t.Helper()
	fixture := &cryptoSweepMockRPC{
		chainID: chainID, hot: strings.ToLower(hot), source: strings.ToLower(source), contract: strings.ToLower(contract),
		decimals: decimals, sourceBal: new(big.Int), gasBlock: "0x" + strings.Repeat("a", 64), sweepBlock: "0x" + strings.Repeat("b", 64),
	}
	fixture.server = httptest.NewServer(http.HandlerFunc(fixture.serveHTTP))
	return fixture
}

func (m *cryptoSweepMockRPC) serveHTTP(w http.ResponseWriter, r *http.Request) {
	var request struct {
		ID     int               `json:"id"`
		Method string            `json:"method"`
		Params []json.RawMessage `json:"params"`
	}
	if json.NewDecoder(r.Body).Decode(&request) != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	result := any(nil)
	m.mu.Lock()
	defer m.mu.Unlock()
	switch request.Method {
	case "eth_chainId":
		result = fmt.Sprintf("0x%x", m.chainID)
	case "eth_getBlockByNumber":
		var tag string
		_ = json.Unmarshal(request.Params[0], &tag)
		hash := "0x" + strings.Repeat("c", 64)
		number := "0xc9"
		if tag == "0xc8" {
			number, hash = tag, m.gasBlock
		} else if tag == "0xc9" {
			hash = m.sweepBlock
			if m.reorgSweep {
				hash = "0x" + strings.Repeat("e", 64)
			}
		} else if tag == "latest" || tag == "finalized" {
			if m.advanced {
				number = "0xca"
			}
		} else {
			number = tag
		}
		result = map[string]any{"number": number, "hash": hash, "timestamp": fmt.Sprintf("0x%x", time.Now().Unix())}
	case "eth_estimateGas":
		result = "0x5208"
	case "eth_gasPrice":
		result = "0x3b9aca00"
		if m.highPrice {
			result = "0x77359400"
		}
	case "eth_getTransactionCount":
		var address string
		if len(request.Params) > 0 {
			_ = json.Unmarshal(request.Params[0], &address)
		}
		if strings.EqualFold(address, m.hot) {
			result = fmt.Sprintf("0x%x", m.hotNonce)
		} else {
			result = fmt.Sprintf("0x%x", m.sourceNonce)
		}
	case "eth_getBalance":
		var address string
		if len(request.Params) > 0 {
			_ = json.Unmarshal(request.Params[0], &address)
		}
		balance := new(big.Int)
		if strings.EqualFold(address, m.hot) {
			balance.SetInt64(1_000_000_000_000_000_000)
		} else if strings.EqualFold(address, m.source) {
			balance.Set(m.sourceBal)
		}
		result = "0x" + balance.Text(16)
	case "eth_call":
		amount := new(big.Int).Exp(big.NewInt(10), big.NewInt(30), nil)
		result = "0x" + fmt.Sprintf("%064x", amount)
	case "eth_sendRawTransaction":
		var rawHex string
		if len(request.Params) != 1 || json.Unmarshal(request.Params[0], &rawHex) != nil {
			break
		}
		raw, err := hex.DecodeString(strings.TrimPrefix(rawHex, "0x"))
		if err != nil {
			break
		}
		var tx types.Transaction
		if tx.UnmarshalBinary(raw) != nil {
			break
		}
		m.signed = append(m.signed, &tx)
		hash := strings.ToLower(tx.Hash().Hex())
		isNewTransaction := !strings.EqualFold(hash, m.gasHash) && !strings.EqualFold(hash, m.sweepHash)
		if tx.To() != nil && strings.EqualFold(tx.To().Hex(), m.source) && tx.Value().Sign() > 0 {
			m.gasHash, m.gasAmount = hash, new(big.Int).Set(tx.Value())
			if isNewTransaction {
				m.hotNonce++
			}
		} else {
			m.sweepHash = hash
			if isNewTransaction {
				m.sourceNonce++
			}
		}
		m.sentHashes = append(m.sentHashes, hash)
		result = hash
	case "eth_getTransactionReceipt":
		var txHash string
		if len(request.Params) == 1 {
			_ = json.Unmarshal(request.Params[0], &txHash)
		}
		if txHash != "" && m.confirm && (strings.EqualFold(txHash, m.gasHash) || strings.EqualFold(txHash, m.sweepHash)) {
			isGas := strings.EqualFold(txHash, m.gasHash)
			blockNumber, blockHash := "0xc9", m.sweepBlock
			if isGas {
				blockNumber, blockHash = "0xc8", m.gasBlock
				m.sourceBal.Add(m.sourceBal, m.gasAmount)
			}
			status := "0x1"
			if isGas && m.failGasReceipt {
				status = "0x0"
			}
			result = map[string]any{"status": status, "transactionHash": txHash, "blockNumber": blockNumber, "blockHash": blockHash}
		}
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": request.ID, "result": result})
}

func cryptoTestChainID(chain string) int64 {
	switch chain {
	case "bsc":
		return 56
	case "ethereum":
		return 1
	case "polygon":
		return 137
	case "plasma":
		return 9745
	default:
		return 0
	}
}

type cryptoSolanaSweepMockRPC struct {
	server           *httptest.Server
	mu               sync.Mutex
	source           string
	hot              string
	sourceAccounts   map[string][]byte
	sendCounts       map[string]int
	sentSignatures   []string
	uniqueSignatures map[string]struct{}
	transactionBytes map[string]string
	finalized        map[string]bool
	depositByAddress map[string]cryptoSolanaSweepMockDeposit
	depositBySig     map[string]cryptoSolanaSweepMockDeposit
	invalidSignedTx  error
	blockHeight      uint64
	sourceBalance    uint64
}

func newCryptoSolanaSweepMockRPC(t *testing.T, source, hot string) *cryptoSolanaSweepMockRPC {
	t.Helper()
	mock := &cryptoSolanaSweepMockRPC{
		source: source, hot: hot, sourceAccounts: map[string][]byte{}, sendCounts: map[string]int{},
		uniqueSignatures: map[string]struct{}{}, transactionBytes: map[string]string{}, finalized: map[string]bool{},
		depositByAddress: map[string]cryptoSolanaSweepMockDeposit{}, depositBySig: map[string]cryptoSolanaSweepMockDeposit{},
		blockHeight: 900, sourceBalance: 20_000_000_000,
	}
	owner, err := solanago.PublicKeyFromBase58(source)
	require.NoError(t, err)
	for _, mintAddress := range []string{"Es9vMFrzaCERmJfrF4H2FYD4KCoNkY11McCe8BenwNYB", "EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v"} {
		mint, mintErr := solanago.PublicKeyFromBase58(mintAddress)
		require.NoError(t, mintErr)
		ata, _, ataErr := solanago.FindAssociatedTokenAddress(owner, mint)
		require.NoError(t, ataErr)
		data := make([]byte, 165)
		copy(data[:32], mint[:])
		copy(data[32:64], owner[:])
		binary.LittleEndian.PutUint64(data[64:72], 1_000_000_000_000)
		mock.sourceAccounts[ata.String()] = data
	}
	mock.server = httptest.NewServer(http.HandlerFunc(mock.serveHTTP))
	return mock
}

type cryptoSolanaSweepMockDeposit struct {
	Signature string
	Owner     string
	ATA       string
	Mint      string
	RawAmount string
	Native    bool
	Slot      uint64
}

func (m *cryptoSolanaSweepMockRPC) addDeposit(t *testing.T, owner, symbol, amount string, nonce byte) {
	t.Helper()
	signature := solanago.Signature{}
	signature[0] = nonce
	deposit := cryptoSolanaSweepMockDeposit{Signature: signature.String(), Owner: owner, Slot: 500}
	switch symbol {
	case "USDT":
		require.Equal(t, "10", amount)
		deposit.Mint, deposit.RawAmount = "Es9vMFrzaCERmJfrF4H2FYD4KCoNkY11McCe8BenwNYB", "10000000"
	case "USDC":
		require.Equal(t, "5", amount)
		deposit.Mint, deposit.RawAmount = "EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v", "5000000"
	case "SOL":
		require.Equal(t, "1", amount)
		deposit.RawAmount, deposit.Native = "1000000000", true
	default:
		t.Fatalf("unsupported Solana mock deposit %s", symbol)
	}
	if deposit.Native {
		deposit.ATA = owner
	} else {
		ownerKey, err := solanago.PublicKeyFromBase58(owner)
		require.NoError(t, err)
		mint, err := solanago.PublicKeyFromBase58(deposit.Mint)
		require.NoError(t, err)
		ata, _, err := solanago.FindAssociatedTokenAddress(ownerKey, mint)
		require.NoError(t, err)
		deposit.ATA = ata.String()
	}
	m.depositByAddress[deposit.ATA] = deposit
	m.depositBySig[deposit.Signature] = deposit
}

func (m *cryptoSolanaSweepMockRPC) serveHTTP(w http.ResponseWriter, r *http.Request) {
	var request struct {
		ID     int               `json:"id"`
		Method string            `json:"method"`
		Params []json.RawMessage `json:"params"`
	}
	if json.NewDecoder(r.Body).Decode(&request) != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	result := any(nil)
	m.mu.Lock()
	defer m.mu.Unlock()
	switch request.Method {
	case "getGenesisHash":
		result = "5eykt4UsFv8P8NJdTREpY1vzqKqZKvdpKuc147dw2p"
	case "getSlot":
		result = uint64(500)
	case "getSignaturesForAddress":
		var account string
		_ = json.Unmarshal(request.Params[0], &account)
		if deposit, ok := m.depositByAddress[account]; ok {
			result = []any{map[string]any{"signature": deposit.Signature, "slot": deposit.Slot, "err": nil}}
		} else {
			result = []any{}
		}
	case "getBlockTime":
		result = time.Now().Unix()
	case "getBalance":
		var address string
		_ = json.Unmarshal(request.Params[0], &address)
		if address == m.hot {
			result = map[string]any{"context": map[string]any{"slot": 500}, "value": uint64(1_000_000_000)}
		} else {
			result = map[string]any{"context": map[string]any{"slot": 500}, "value": m.sourceBalance}
		}
	case "getAccountInfo":
		var address string
		_ = json.Unmarshal(request.Params[0], &address)
		data, ok := m.sourceAccounts[address]
		if ok {
			result = map[string]any{"context": map[string]any{"slot": 500}, "value": map[string]any{
				"owner": token.ProgramID.String(), "data": []any{base64.StdEncoding.EncodeToString(data), "base64"},
			}}
		} else {
			result = map[string]any{"context": map[string]any{"slot": 500}, "value": nil}
		}
	case "getMinimumBalanceForRentExemption":
		result = uint64(2_039_280)
	case "getLatestBlockhash":
		result = map[string]any{"context": map[string]any{"slot": 500}, "value": map[string]any{"blockhash": "So11111111111111111111111111111111111111112", "lastValidBlockHeight": 950}}
	case "getFeeForMessage":
		result = map[string]any{"context": map[string]any{"slot": 500}, "value": uint64(5000)}
	case "getBlockHeight":
		result = m.blockHeight
	case "sendTransaction":
		var encoded string
		if len(request.Params) == 0 || json.Unmarshal(request.Params[0], &encoded) != nil {
			m.invalidSignedTx = errors.New("transaction is not base64 serialized")
			break
		}
		raw, decodeErr := base64.StdEncoding.DecodeString(encoded)
		if decodeErr != nil {
			m.invalidSignedTx = decodeErr
			break
		}
		tx, txErr := solanago.TransactionFromBytes(raw)
		if txErr != nil || tx == nil || tx.VerifySignatures() != nil || len(tx.Signatures) == 0 {
			m.invalidSignedTx = errors.New("signed Solana transaction failed serialization or signature verification")
			break
		}
		signature := tx.Signatures[0].String()
		if previous, exists := m.transactionBytes[signature]; exists && previous != encoded {
			m.invalidSignedTx = errors.New("same signature was paired with different serialized transaction bytes")
			break
		}
		m.transactionBytes[signature] = encoded
		m.sendCounts[signature]++
		m.sentSignatures = append(m.sentSignatures, signature)
		m.uniqueSignatures[signature] = struct{}{}
		if m.sendCounts[signature] == 1 {
			http.Error(w, "ambiguous RPC timeout after acceptance", http.StatusGatewayTimeout)
			return
		}
		m.finalized[signature] = true
		result = signature
	case "getSignatureStatuses":
		var signatures []string
		_ = json.Unmarshal(request.Params[0], &signatures)
		var status any
		if len(signatures) > 0 && m.finalized[signatures[0]] {
			status = map[string]any{"slot": uint64(501), "err": nil, "confirmationStatus": "finalized"}
		}
		result = map[string]any{"context": map[string]any{"slot": 501}, "value": []any{status}}
	case "getTransaction":
		var signature string
		_ = json.Unmarshal(request.Params[0], &signature)
		if deposit, exists := m.depositBySig[signature]; exists {
			if deposit.Native {
				result = map[string]any{
					"slot": deposit.Slot, "meta": map[string]any{"err": nil, "preBalances": []uint64{0, 2_000_000_000}, "postBalances": []uint64{1_000_000_000, 1_000_000_000}},
					"transaction": map[string]any{"signatures": []string{signature}, "message": map[string]any{"accountKeys": []string{deposit.Owner, m.source}}},
				}
			} else {
				result = map[string]any{
					"slot": deposit.Slot, "meta": map[string]any{"err": nil, "preTokenBalances": []any{}, "postTokenBalances": []any{map[string]any{
						"accountIndex": 0, "mint": deposit.Mint, "owner": deposit.Owner, "uiTokenAmount": map[string]any{"amount": deposit.RawAmount},
					}}},
					"transaction": map[string]any{"signatures": []string{signature}, "message": map[string]any{"accountKeys": []string{deposit.ATA, deposit.Owner}}},
				}
			}
		} else if m.finalized[signature] {
			result = map[string]any{"slot": uint64(501), "meta": map[string]any{"err": nil}, "transaction": map[string]any{"signatures": []string{signature}}}
		}
	case "getBlock":
		result = map[string]any{"blockhash": "So11111111111111111111111111111111111111112"}
	default:
		http.Error(w, "unsupported mock method: "+request.Method, http.StatusNotImplemented)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": request.ID, "result": result})
}
