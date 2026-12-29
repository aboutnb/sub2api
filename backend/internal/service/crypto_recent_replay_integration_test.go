//go:build integration

package service_test

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/repository"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestCryptoSharedExactFinalityAndReplay(t *testing.T) {
	testCryptoSharedFinality(t, false)
}

func TestCryptoSharedUSDTAfterDelisting(t *testing.T) {
	testCryptoSharedFinality(t, true)
}

func testCryptoSharedFinality(t *testing.T, delist bool) {
	ctx := context.Background()
	db, client, user, wallet, svc := setupCryptoSweepTest(t)
	other, err := client.User.Create().SetEmail("shared-two@example.test").SetPasswordHash("unused").SetStatus("active").SetBalance(0).Save(ctx)
	require.NoError(t, err)
	const token = "0x55d398326f99059ff775485246999027b3197955"
	const addr = "0x9188888888888888888888888888888888888888"
	mock := &rotationRPC{t: t, chainID: 56, height: 100, operator: wallet.OperatorEVMAddress, receipts: map[string]any{}, balances: map[string]*big.Int{}}
	srv := httptest.NewTLSServer(mock)
	defer srv.Close()
	urlLocal, err := url.Parse(srv.URL)
	require.NoError(t, err)
	restart := func() {
		svc.SetCryptoDepositConfigService(service.NewCryptoDepositConfigService(repository.NewSettingRepository(client), []byte(strings.Repeat("s", 32)), client))
		service.SetCryptoTransportForTest(svc, cryptoLocalTransport{urlLocal, srv.Client().Transport})
	}
	restart()
	network := service.CryptoDepositAdminNetwork{Chain: "bsc", Enabled: true, RPCURL: "https://mock.example", ChainID: 56, Confirmations: 1, RateMode: "manual", RateSource: "local", RateUpdatedAt: time.Now().UTC().Format(time.RFC3339), RateMaxAgeSeconds: 3600, MaxHeadAgeSeconds: 180, CanonicalRecheckSeconds: 600, Assets: []service.CryptoDepositAdminAsset{{Symbol: "USDT", Contract: token, Decimals: 18, RateCNY: "7"}}}
	save := func() error {
		_, e := svc.UpdateCryptoDepositAdminConfig(ctx, service.CryptoDepositAdminConfig{Enabled: true, Networks: []service.CryptoDepositAdminNetwork{network}})
		return e
	}
	require.NoError(t, save())
	create := func(id int64) (*service.SharedCryptoOrder, error) {
		return svc.CreateSharedOrder(ctx, id, "bsc", "USDT", "10")
	}
	_, err = create(user.ID)
	require.Error(t, err)
	network.SharedEnabled = true
	network.SharedAddress = wallet.HotEVMAddress
	network.ConfirmShared = network.SharedAddress
	require.Error(t, save())
	network.SharedAddress = addr
	require.Error(t, save())
	network.ConfirmShared = addr
	require.NoError(t, save())
	overview := func() service.CryptoDepositNetworkInfo {
		info, e := svc.CryptoDeposit(ctx, user.ID, false, "bsc")
		require.NoError(t, e)
		require.Len(t, info.Networks, 1)
		return info.Networks[0]
	}
	before := overview()
	require.True(t, before.SharedEnabled)
	require.False(t, before.SharedHistory)
	require.Empty(t, before.Address)
	if delist {
		network.CreditMinAmount, network.CreditMaxAmount = "1000", "2000"
		require.NoError(t, save())
		unavailable := overview()
		require.False(t, unavailable.SharedEnabled)
		require.False(t, unavailable.Available)
		require.NotNil(t, unavailable.Assets)
		require.Empty(t, unavailable.Assets)
		network.CreditMinAmount, network.CreditMaxAmount = "", ""
		require.NoError(t, save())
	}
	// Simulate saving the redacted admin response without re-entering RPC or V2.
	settings, err := svc.GetCryptoDepositAdminConfig(ctx)
	require.NoError(t, err)
	require.Empty(t, settings.Networks[0].RPCURL)
	require.Empty(t, settings.Networks[0].ConfirmShared)
	settings.Networks[0].MaxHeadAgeSeconds++
	_, err = svc.UpdateCryptoDepositAdminConfig(ctx, *settings)
	require.NoError(t, err)
	require.True(t, overview().SharedEnabled)
	if delist {
		// V3 failing verification must not disable an independent V2 checkout.
		pins, e := json.Marshal([]map[string]any{mockPin(rotationHub2, 2)})
		require.NoError(t, e)
		t.Setenv("AIVOZA_CRYPTO_EVM_FORWARDERS", string(pins))
		t.Setenv("CRYPTO_FORWARDER_OPERATOR_KEY", "")
		noOperator := overview()
		require.False(t, noOperator.Available)
		require.Empty(t, noOperator.Address)
		require.True(t, noOperator.SharedEnabled)
	}
	type result struct {
		o *service.SharedCryptoOrder
		e error
	}
	pending := make(chan result, 2)
	for _, uid := range []int64{user.ID, other.ID} {
		go func() { o, e := create(uid); pending <- result{o, e} }()
	}
	for range 2 {
		r := <-pending
		require.NoError(t, r.e)
	}
	get := func(uid int64) service.SharedCryptoOrder {
		orders, e := svc.SharedOrders(ctx, uid)
		require.NoError(t, e)
		require.Len(t, orders, 1)
		return orders[0]
	}
	a, b := get(user.ID), get(other.ID)
	require.True(t, overview().SharedHistory)
	outsider, err := client.User.Create().SetEmail("no-orders@example.test").SetPasswordHash("unused").SetStatus("active").Save(ctx)
	require.NoError(t, err)
	unrelated, err := svc.CryptoDeposit(ctx, outsider.ID, false, "bsc")
	require.NoError(t, err)
	require.False(t, unrelated.Networks[0].SharedHistory)
	require.Empty(t, unrelated.Networks[0].History)
	require.NotEqual(t, a.Amount, b.Amount)
	_, err = create(user.ID)
	require.Error(t, err)
	require.Error(t, svc.CancelSharedOrder(ctx, user.ID, b.ID))
	require.NoError(t, svc.CancelSharedOrder(ctx, other.ID, b.ID))
	_, err = create(other.ID)
	require.Error(t, err)
	send := func(input string, off int64) {
		mock.mu.Lock()
		defer mock.mu.Unlock()
		mock.addDeposit(addr, token, 18)
		n, ok := new(big.Int).SetString(strings.ReplaceAll(input, ".", "")+strings.Repeat("0", 16), 10)
		require.True(t, ok)
		mock.incoming[len(mock.incoming)-1]["data"] = fmt.Sprintf("0x%064x", n.Add(n, big.NewInt(off)))
	}
	send(a.Amount, 1)
	send(b.Amount, 0)
	send(a.Amount, 0)
	send(a.Amount, 0)
	mock.height = 101
	require.NoError(t, service.ScanConfiguredCryptoForTest(svc))
	require.Equal(t, "pending", get(user.ID).Status)
	network.SharedEnabled = false
	network.Assets[0].RateCNY = "4"
	if delist {
		network.Assets = []service.CryptoDepositAdminAsset{
			{Symbol: "USDC", Contract: "0x8ac76a51cc950d9822d68b83fe1ad97b32cd580d", Decimals: 18, RateCNY: "4"},
		}
		network.SharedEnabled = true
		require.NoError(t, save())
		_, err = create(user.ID)
		require.ErrorContains(t, err, "asset unavailable")
		network.SharedEnabled = false
	}
	require.NoError(t, save())
	paused := overview()
	require.False(t, paused.SharedEnabled)
	require.True(t, paused.SharedHistory)
	require.Empty(t, paused.Address)
	_, err = create(user.ID)
	require.ErrorContains(t, err, "shared deposits unavailable")
	mock.height = 104
	restart()
	require.NoError(t, service.ScanConfiguredCryptoForTest(svc))
	require.Equal(t, "paid", get(user.ID).Status)
	require.Equal(t, "cancelled", get(other.ID).Status)
	require.Zero(t, client.User.GetX(ctx, other.ID).Balance)
	balance := client.User.GetX(ctx, user.ID).Balance
	require.Positive(t, balance)
	require.NoError(t, service.ScanConfiguredCryptoForTest(svc))
	require.Equal(t, balance, client.User.GetX(ctx, user.ID).Balance)
	after := overview()
	require.True(t, after.SharedHistory)
	require.False(t, after.SharedEnabled)
	require.Len(t, after.History, 1)
	require.Equal(t, "USDT", after.History[0].Asset)
	require.Equal(t, "credited", after.History[0].Status)
	var n int
	require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM crypto_deposits WHERE shared_order_id=$1`, a.ID).Scan(&n))
	require.Equal(t, 1, n)
	var quoted string
	require.NoError(t, db.QueryRowContext(ctx, "SELECT rate::int::text FROM crypto_deposits WHERE shared_order_id=$1", a.ID).Scan(&quoted))
	require.Equal(t, "7", quoted)
	require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM crypto_deposit_addresses WHERE address=$1`, addr).Scan(&n))
	require.Zero(t, n)
}

func TestCryptoLateLogsAndForwarderEconomics(t *testing.T) {
	ctx := context.Background()
	db, client, user, wallet, svc := setupCryptoSweepTest(t)
	const token = "0x55d398326f99059ff775485246999027b3197955"
	mock := &rotationRPC{t: t, chainID: 56, height: 100, treasury: "0x2222222222222222222222222222222222222222", operator: wallet.OperatorEVMAddress, receipts: map[string]any{}, balances: map[string]*big.Int{}}
	server := httptest.NewTLSServer(mock)
	defer server.Close()
	target, err := url.Parse(server.URL)
	require.NoError(t, err)
	settings := repository.NewSettingRepository(client)
	restart := func() {
		svc.SetCryptoDepositConfigService(service.NewCryptoDepositConfigService(settings, []byte(strings.Repeat("s", 32)), client))
		service.SetCryptoTransportForTest(svc, cryptoLocalTransport{target, server.Client().Transport})
	}
	restart()
	pins, _ := json.Marshal([]any{mockPin(rotationHub1, 1)})
	t.Setenv("AIVOZA_CRYPTO_EVM_FORWARDERS", string(pins))
	t.Setenv("AIVOZA_CRYPTO_EVM_AUTO_ROTATE", "true")
	network := service.CryptoDepositAdminNetwork{Chain: "bsc", Enabled: true, RPCURL: "https://mock.example", ChainID: 56, Confirmations: 1, RateMode: "manual", RateSource: "local", RateUpdatedAt: time.Now().UTC().Format(time.RFC3339), RateMaxAgeSeconds: 3600, MaxHeadAgeSeconds: 180, CanonicalRecheckSeconds: 600, Assets: []service.CryptoDepositAdminAsset{{Symbol: "USDT", Contract: token, Decimals: 18, RateCNY: "7"}}}
	_, err = svc.UpdateCryptoDepositAdminConfig(ctx, service.CryptoDepositAdminConfig{Enabled: true, Networks: []service.CryptoDepositAdminNetwork{network}})
	require.NoError(t, err)
	cfg := service.CryptoSweepAdminNetwork{Chain: "bsc", Enabled: true, MaxGasFeeWei: "10000000000000000", GasTopUpWei: "10000000000000000", DailyGasTopUpCount: 1, DailyGasTopUpWei: "10000000000000000", DailySweepCount: 10, DailySweepAmountCNY: "1000", SweepMinPerAddress: "3"}
	cfg.Destination, cfg.ConfirmDestination = mock.treasury, mock.treasury
	saved, err := svc.UpdateCryptoSweepAdminConfig(ctx, 1, service.CryptoSweepAdminConfig{Enabled: true, GlobalMinUSD: "0", Networks: []service.CryptoSweepAdminNetwork{cfg}})
	require.NoError(t, err)
	require.Equal(t, "3", saved.Networks[0].SweepMinPerAddress)
	cfg = saved.Networks[0]
	info, err := svc.CryptoDeposit(ctx, user.ID, true, "bsc")
	require.NoError(t, err)
	addr := info.Networks[0].Address
	require.NotEmpty(t, addr)
	require.Equal(t, 1, info.Networks[0].ForwarderVersion)
	scan := func() { t.Helper(); require.NoError(t, service.ScanConfiguredCryptoForTest(svc)) }
	replay := func() error { return service.ReplayConfiguredCryptoForTest(svc) }
	count := func(query string) int {
		t.Helper()
		var n int
		require.NoError(t, db.QueryRowContext(ctx, query).Scan(&n))
		return n
	}
	due := func() {
		_, err := db.ExecContext(ctx, "UPDATE crypto_scan_cursors SET updated_at=NOW()-interval '21 seconds' WHERE chain='recent-replay:bsc'")
		require.NoError(t, err)
	}
	add := func(height int, index int, units int64) string {
		mock.mu.Lock()
		defer mock.mu.Unlock()
		key := strings.ToLower(addr + token)
		balance := new(big.Int)
		if b := mock.balances[key]; b != nil {
			balance.Set(b)
		}
		hash := mock.addDeposit(addr, token, 18)
		amount := new(big.Int).Mul(big.NewInt(units), big.NewInt(1e18))
		log := mock.incoming[len(mock.incoming)-1]
		log["blockNumber"] = fmt.Sprintf("0x%x", height)
		log["logIndex"] = fmt.Sprintf("0x%x", index)
		log["data"] = fmt.Sprintf("0x%064x", amount)
		mock.receipts[hash].(map[string]any)["blockNumber"] = log["blockNumber"]
		if height > 100 {
			balance.Add(balance, amount)
		}
		mock.balances[key] = balance
		return hash
	}
	add(100, 0, 50) // pre-assignment, never credit
	first := add(101, 1, 1)
	mock.hideLogs = true
	mock.height = 102
	scan()
	require.Equal(t, 102, count("SELECT next_block FROM crypto_deposit_addresses WHERE chain='bsc'"))
	require.Zero(t, count("SELECT count(*) FROM crypto_deposits"))
	mock.hideLogs = false
	mock.invalidLogs = true
	require.Error(t, replay())
	require.Equal(t, 102, count("SELECT next_block FROM crypto_scan_cursors WHERE chain='bsc'"))
	mock.invalidLogs = false
	restart()
	require.NoError(t, replay())
	require.Equal(t, 7.0, client.User.GetX(ctx, user.ID).Balance)
	scan()
	require.Zero(t, count("SELECT count(*) FROM crypto_sweep_jobs"))
	require.Zero(t, count("SELECT count(*) FROM crypto_sweep_daily_limits"))
	require.Equal(t, 102, count("SELECT next_block FROM crypto_scan_cursors WHERE chain='recent-replay:bsc'"))
	second := add(101, 2, 2)
	require.NoError(t, replay()) // cooldown
	require.Equal(t, 7.0, client.User.GetX(ctx, user.ID).Balance)
	due()
	require.NoError(t, replay())
	require.Equal(t, 21.0, client.User.GetX(ctx, user.ID).Balance)
	require.Equal(t, 2, count("SELECT count(*) FROM crypto_deposits"))
	saved.GlobalMinUSD = "3.01"
	_, err = svc.UpdateCryptoSweepAdminConfig(ctx, 1, *saved)
	require.NoError(t, err)
	scan()
	require.Zero(t, count("SELECT count(*) FROM crypto_sweep_jobs"))
	saved.GlobalMinUSD = "3"
	_, err = svc.UpdateCryptoSweepAdminConfig(ctx, 1, *saved)
	require.NoError(t, err)
	mock.marketOffline = true
	restart()
	scan()
	require.Zero(t, count("SELECT count(*) FROM crypto_sweep_jobs"))
	mock.marketOffline = false
	mock.gasPrice = 3_000_000_000
	restart()
	scan() // 375000 * 3 gwei * $1000 = $1.125 > $0.75
	require.Zero(t, count("SELECT count(*) FROM crypto_sweep_jobs"))
	require.Zero(t, count("SELECT count(*) FROM crypto_sweep_daily_limits"))
	mock.gasPrice = 2_000_000_000
	mock.estimate = 400000
	scan() // planner passes, executor needs $1 after buffering
	require.Equal(t, 2, count("SELECT count(*) FROM crypto_sweep_jobs WHERE status='queued' AND last_error='forwarder_economics_deferred' AND sweep_tx_hash=''"))
	require.Zero(t, mock.sent)
	mock.estimate = 300000
	scan() // exactly 25%
	require.Equal(t, 1, mock.sent)
	mock.height = 104
	mock.marketOffline = true
	restart()
	scan()
	require.Equal(t, 2, count("SELECT count(*) FROM crypto_sweep_jobs WHERE status='swept'"))
	require.Equal(t, 1, count("SELECT count(DISTINCT sweep_tx_hash) FROM crypto_sweep_jobs"))
	require.Equal(t, 2, count("SELECT sweep_count FROM crypto_sweep_daily_limits WHERE chain='bsc'"))
	// Reject a partial batch even if the selected child's receipt is valid.
	var child int64
	require.NoError(t, db.QueryRowContext(ctx, "SELECT max(id) FROM crypto_sweep_jobs").Scan(&child))
	_, err = db.ExecContext(ctx, `UPDATE crypto_sweep_jobs SET status='review',review_reason='sweep_reorg_requires_manual_review'`)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, "UPDATE crypto_deposits SET status='review' WHERE tx_hash=(SELECT deposit_tx_hash FROM crypto_sweep_jobs WHERE id<>$1)", child)
	require.NoError(t, err)
	require.Error(t, svc.ReconcileCryptoSweep(ctx, "bsc", child))
	require.Equal(t, 2, count("SELECT count(*) FROM crypto_sweep_jobs WHERE status='review'"))
	_, err = db.ExecContext(ctx, "UPDATE crypto_deposits SET status='credited' WHERE status='review'")
	require.NoError(t, err)
	items, err := svc.CryptoRecovery(ctx)
	require.NoError(t, err)
	var alerted bool
	for _, item := range items {
		if item.Kind == "alert" && item.Count == 2 {
			alerted = true
		}
	}
	require.True(t, alerted)
	scan()
	require.Equal(t, 2, count("SELECT count(*) FROM crypto_sweep_jobs WHERE status='swept'"))
	_, err = db.ExecContext(ctx, "UPDATE crypto_sweep_jobs SET status='review',review_reason='sweep_reorg_requires_manual_review'")
	require.NoError(t, err)
	require.NoError(t, svc.ReconcileCryptoSweep(ctx, "bsc", child))
	require.Error(t, svc.ReconcileCryptoSweep(ctx, "bsc", child))
	require.Equal(t, 2, count("SELECT count(*) FROM crypto_sweep_jobs WHERE status='swept' AND sweep_rpc_evidence IS NOT NULL"))
	require.Equal(t, 1, mock.sent)
	saved.GlobalMinUSD = "0"
	_, err = svc.UpdateCryptoSweepAdminConfig(ctx, 1, *saved)
	require.NoError(t, err)
	for _, hash := range []string{first, second} {
		v, err := svc.VerifyCryptoDeposit(ctx, user.ID, service.CryptoDepositVerifyRequest{Chain: "bsc", TxHash: hash})
		require.NoError(t, err)
		require.Equal(t, "already_credited", v.Status)
	}
	due()
	require.NoError(t, replay())
	scan()
	require.Equal(t, 1, mock.sent)
	require.Equal(t, 21.0, client.User.GetX(ctx, user.ID).Balance)
	require.Equal(t, 2, count("SELECT count(*) FROM payment_orders"))
	require.Equal(t, 104, count("SELECT next_block FROM crypto_deposit_addresses WHERE chain='bsc'"))
	t.Log("1 + 2 USDT: 2 orders, 21 CNY, 1 batch, 1 broadcast, 0 duplicate credits")

	// The first address still owns late logs after its replacement. Lose the
	// second receipt in one block and resume from the first event after restart.
	_, err = svc.UpdateCryptoSweepAdminConfig(ctx, 1, service.CryptoSweepAdminConfig{})
	require.NoError(t, err)
	retired := mockPin(rotationHub1, 1)
	retired["treasuries"] = map[string]string{"bsc": mock.treasury}
	pins, err = json.Marshal([]any{mockPin(rotationHub2, 2), retired})
	require.NoError(t, err)
	t.Setenv("AIVOZA_CRYPTO_EVM_FORWARDERS", string(pins))
	info, err = svc.CryptoDeposit(ctx, user.ID, true, "bsc")
	require.NoError(t, err)
	require.NotEqual(t, addr, info.Networks[0].Address)
	require.Equal(t, 2, info.Networks[0].ForwarderVersion)
	add(103, 3, 1)
	missing := add(103, 4, 2)
	mock.mu.Lock()
	mock.missingReceipt = missing
	mock.mu.Unlock()
	due()
	require.Error(t, replay())
	require.Equal(t, 28.0, client.User.GetX(ctx, user.ID).Balance)
	require.Equal(t, 1, count("SELECT count(*) FROM crypto_scan_cursors WHERE chain='recent-replay:bsc' AND replay_state->>'block'='103' AND replay_state->>'index'='3'"))
	require.Equal(t, 104, count("SELECT next_block FROM crypto_scan_cursors WHERE chain='bsc'"))
	mock.mu.Lock()
	mock.missingReceipt = ""
	mock.mu.Unlock()
	restart()
	require.NoError(t, replay())
	require.Equal(t, 42.0, client.User.GetX(ctx, user.ID).Balance)
	due()
	require.NoError(t, replay())
	require.Equal(t, 4, count("SELECT count(*) FROM payment_orders"))
	require.Equal(t, 4, count("SELECT count(*) FROM crypto_deposits d JOIN crypto_deposit_addresses a ON a.chain=d.chain AND a.address=d.to_address WHERE a.retired_at IS NOT NULL AND d.status='credited'"))
	require.Equal(t, 42.0, client.User.GetX(ctx, user.ID).Balance)
	require.Equal(t, 1, mock.sent)

	// Two unswept deposits above plus 99 late logs span two planning pages.
	for i := 5; i <= 103; i++ {
		add(103, i, 1)
	}
	due()
	require.NoError(t, replay())
	require.Equal(t, 64, count("SELECT count(*) FROM crypto_deposits"))
	restart()
	require.NoError(t, replay())
	require.Equal(t, 103, count("SELECT count(*) FROM crypto_deposits"))
	cfg.DailySweepCount = 200
	_, err = svc.UpdateCryptoSweepAdminConfig(ctx, 1, service.CryptoSweepAdminConfig{Enabled: true, GlobalMinUSD: "0", Networks: []service.CryptoSweepAdminNetwork{cfg}})
	require.NoError(t, err)
	mock.mu.Lock()
	mock.marketOffline = false
	mock.mu.Unlock()
	scan()
	require.Equal(t, 100, count("SELECT count(*) FROM crypto_sweep_jobs WHERE status='queued'"))
	require.Equal(t, 1, mock.sent)
	scan()
	require.Equal(t, 2, mock.sent)
	scan()
	require.Equal(t, 103, count("SELECT count(*) FROM crypto_sweep_jobs WHERE status='swept'"))
	require.Equal(t, 2, count("SELECT count(DISTINCT sweep_tx_hash) FROM crypto_sweep_jobs"))
	require.Equal(t, 2, mock.sent)
	t.Log("101 deposits across 2 planning pages flushed in 1 additional transaction")
}
