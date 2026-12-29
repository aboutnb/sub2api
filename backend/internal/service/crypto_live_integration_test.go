//go:build integration

package service_test

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/repository"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

// All market and RPC calls terminate on this test's TLS server.
type cryptoLocalTransport struct {
	target *url.URL
	inner  http.RoundTripper
}

func (l cryptoLocalTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	clone.Host = req.URL.Host
	clone.URL.Host = l.target.Host
	return l.inner.RoundTrip(clone)
}

func TestCryptoLiveDepositFailoverAndPriceRecovery(t *testing.T) {
	ctx := context.Background()
	db, client, user, _, svc := setupCryptoSweepTest(t)
	settings := repository.NewSettingRepository(client)
	var transport cryptoLocalTransport
	restart := func() {
		svc.SetCryptoDepositConfigService(service.NewCryptoDepositConfigService(settings, []byte(strings.Repeat("s", 32)), client))
		service.SetCryptoTransportForTest(svc, transport)
	}
	var conflict, offline, single atomic.Bool
	var primary, providerA, providerB atomic.Int32
	mock := &rotationRPC{t: t, height: 100, chainID: 56, receipts: map[string]any{}, balances: map[string]*big.Int{}}
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Host {
		case "primary.example":
			primary.Add(1)
			http.Error(w, "unavailable", 503)
		case "second.example", "third.example":
			if conflict.Load() && r.Host == "third.example" {
				var req struct {
					Method string
					Params []json.RawMessage
				}
				if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
					t.Error(err)
					return
				}
				if req.Method == "eth_getLogs" {
					_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": 1, "result": []any{}})
					return
				}
				b, _ := json.Marshal(req)
				r.Body = http.NoBody
				r2, _ := http.NewRequest("POST", "https://fixture.invalid", strings.NewReader(string(b)))
				mock.ServeHTTP(w, r2)
				return
			}
			mock.ServeHTTP(w, r)
		case "www.okx.com":
			providerA.Add(1)
			if offline.Load() {
				http.Error(w, "unavailable", 503)
				return
			}
			if r.URL.Query().Get("side") != "buy" {
				t.Error("expected merchant buy ads")
			}
			_, _ = fmt.Fprint(w, `{"code":"0","data":{"buy":[{"price":"9"},{"price":"7.01"},{"price":"7"},{"price":"6.99"},{"price":"5"}]}}`)
		case "p2p.binance.com":
			providerB.Add(1)
			if offline.Load() || single.Load() {
				http.Error(w, "unavailable", 503)
				return
			}
			var params struct{ TradeType string }
			if json.NewDecoder(r.Body).Decode(&params) != nil || params.TradeType != "SELL" {
				t.Error("expected sell quotes")
			}
			_, _ = fmt.Fprint(w, `{"success":true,"code":"000000","data":[{"adv":{"price":"12","isTradable":false}},{"adv":{"price":"7.12"}},{"adv":{"price":"7.10"}},{"adv":{"price":"7.10"}},{"adv":{"price":"7.10"}},{"adv":{"price":"6.9"}}]}`)
		default:
			t.Errorf("unexpected host %s", r.Host)
			http.Error(w, "unknown host", 400)
		}
	}))
	defer server.Close()
	target, err := url.Parse(server.URL)
	require.NoError(t, err)
	transport = cryptoLocalTransport{target, server.Client().Transport}
	service.SetCryptoTransportForTest(svc, transport)
	const token = "0x55d398326f99059ff775485246999027b3197955"
	network := service.CryptoDepositAdminNetwork{Chain: "bsc", Enabled: true, RPCURL: "https://primary.example/api?token=fixture-secret", RPCBackups: []string{"https://second.example/fixture-backup", "https://third.example/test"}, DualRPC: true, ChainID: 56, Confirmations: 1, RateMode: "c2c", RateMaxAgeSeconds: 120, MaxHeadAgeSeconds: 180, CanonicalRecheckSeconds: 600, Assets: []service.CryptoDepositAdminAsset{{Symbol: "USDT", Contract: token, Decimals: 18}}}
	network.CreditMinAmount, network.CreditMaxAmount = "9", "10"
	saved, err := svc.UpdateCryptoDepositAdminConfig(ctx, service.CryptoDepositAdminConfig{Enabled: true, Networks: []service.CryptoDepositAdminNetwork{network}})
	require.NoError(t, err)
	b, _ := json.Marshal(saved)
	require.NotContains(t, string(b), "fixture-secret")
	require.NotContains(t, string(b), "fixture-backup")
	require.Equal(t, 2, saved.Networks[0].RPCBackupCount)
	_, err = svc.UpdateCryptoDepositAdminConfig(ctx, *saved)
	require.NoError(t, err)
	restart()
	info, err := svc.CryptoDeposit(ctx, user.ID, true, "bsc")
	require.NoError(t, err)
	require.Len(t, info.Networks, 1)
	n := info.Networks[0]
	require.True(t, n.Available)
	require.NotEmpty(t, n.Address)
	require.Equal(t, "7.05", n.Rate)
	require.Equal(t, "9", n.Assets[0].Minimum)
	require.Equal(t, "10", n.Assets[0].Maximum)
	require.Positive(t, primary.Load())
	mock.mu.Lock()
	hash := mock.addDeposit(n.Address, token, 18)
	mock.height = 102
	mock.mu.Unlock()
	cursor := func() int64 {
		var v int64
		require.NoError(t, db.QueryRowContext(ctx, "SELECT next_block FROM crypto_deposit_addresses WHERE chain='bsc' AND user_id=$1", user.ID).Scan(&v))
		return v
	}
	conflict.Store(true)
	require.ErrorContains(t, service.ScanConfiguredCryptoForTest(svc), "disagreement")
	require.Equal(t, int64(101), cursor())
	require.Zero(t, client.User.GetX(ctx, user.ID).Balance)
	items, recoveryErr := svc.CryptoRecovery(ctx)
	require.NoError(t, recoveryErr)
	require.NotEmpty(t, items)
	require.Equal(t, "rpc", items[0].Kind)
	require.Equal(t, "eth_getLogs", items[0].Reason)
	var evidence string
	require.NoError(t, db.QueryRowContext(ctx, "SELECT evidence::text FROM crypto_rpc_conflicts WHERE chain='bsc' AND method='eth_getLogs'").Scan(&evidence))
	require.NotContains(t, evidence, "example")
	require.NotContains(t, evidence, "fixture")
	conflict.Store(false)
	require.Equal(t, int32(1), providerA.Load())
	require.Equal(t, int32(1), providerB.Load())
	offline.Store(true)
	restart()
	info, err = svc.CryptoDeposit(ctx, user.ID, false, "bsc")
	require.NoError(t, err)
	require.False(t, info.Networks[0].Available)
	require.Empty(t, info.Networks[0].Address)
	require.ErrorContains(t, service.ScanConfiguredCryptoForTest(svc), "quote unavailable")
	require.Equal(t, int64(101), cursor())
	require.Zero(t, client.User.GetX(ctx, user.ID).Balance)
	offline.Store(false)
	restart()
	require.NoError(t, service.ScanConfiguredCryptoForTest(svc))
	require.Equal(t, int64(102), cursor())
	var count int
	var rate, source string
	require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*),min(d.rate::text),min(o.provider_snapshot->>'rate_source') FROM crypto_deposits d JOIN payment_orders o ON o.id=d.order_id`).Scan(&count, &rate, &source))
	require.Equal(t, 1, count)
	require.Equal(t, "7.05", rate)
	require.Equal(t, "OKX + Binance C2C", source)
	var proofs int
	require.NoError(t, db.QueryRowContext(ctx, "SELECT jsonb_array_length(rpc_evidence->'nodes'),rpc_evidence::text FROM crypto_deposits WHERE tx_hash=$1", hash).Scan(&proofs, &evidence))
	require.Equal(t, 2, proofs)
	require.NotContains(t, evidence, "fixture")
	require.NotContains(t, evidence, "example")
	var ts string
	require.NoError(t, db.QueryRowContext(ctx, "SELECT provider_snapshot->>'rate_updated_at' FROM payment_orders WHERE provider_snapshot->>'tx_hash'=$1", hash).Scan(&ts))
	observed, err := time.Parse(time.RFC3339Nano, ts)
	require.NoError(t, err)
	require.WithinDuration(t, time.Now(), observed, time.Minute)
	balance := client.User.GetX(ctx, user.ID).Balance
	var principal, credited float64
	require.NoError(t, db.QueryRowContext(ctx, "SELECT pay_amount,amount FROM payment_orders WHERE provider_snapshot->>'tx_hash'=$1", hash).Scan(&principal, &credited))
	require.Equal(t, 70.5, principal)
	require.Equal(t, credited, balance)
	require.Greater(t, balance, principal)
	single.Store(true)
	restart()
	latest, err := svc.CryptoDeposit(ctx, user.ID, false, "bsc")
	require.NoError(t, err)
	require.Equal(t, "7", latest.Networks[0].Rate)
	require.Equal(t, "OKX C2C", latest.Networks[0].RateSource)
	result, err := svc.VerifyCryptoDeposit(ctx, user.ID, service.CryptoDepositVerifyRequest{Chain: "bsc", TxHash: hash})
	require.NoError(t, err)
	require.Equal(t, "already_credited", result.Status)
	require.NoError(t, service.ScanConfiguredCryptoForTest(svc))
	require.Equal(t, balance, client.User.GetX(ctx, user.ID).Balance)
	require.NoError(t, db.QueryRowContext(ctx, "SELECT count(*),min(rate::text) FROM crypto_deposits").Scan(&count, &rate))
	require.Equal(t, 1, count)
	require.Equal(t, "7.05", rate)
	// An over-limit transfer must not create an order, even on a repeated verification.
	saved.Networks[0].CreditMinAmount, saved.Networks[0].CreditMaxAmount = "1", "9"
	saved, err = svc.UpdateCryptoDepositAdminConfig(ctx, *saved)
	require.NoError(t, err)
	restart()
	mock.mu.Lock()
	overLimit := mock.addDeposit(n.Address, token, 18)
	mock.mu.Unlock()
	for i := 0; i < 2; i++ {
		_, err = svc.VerifyCryptoDeposit(ctx, user.ID, service.CryptoDepositVerifyRequest{Chain: "bsc", TxHash: overLimit})
		require.NoError(t, err)
	}
	require.NoError(t, db.QueryRowContext(ctx, "SELECT count(*) FROM crypto_deposits WHERE tx_hash=$1 AND status='ignored' AND review_reason='outside_payment_limits' AND order_id IS NULL", overLimit).Scan(&count))
	require.Equal(t, 1, count)
	require.NoError(t, db.QueryRowContext(ctx, "SELECT count(*) FROM payment_orders WHERE user_id=$1", user.ID).Scan(&count))
	require.Equal(t, 1, count)
	require.Equal(t, balance, client.User.GetX(ctx, user.ID).Balance)
	saved.Networks[0].ClearRPCBackups = true
	cleared, err := svc.UpdateCryptoDepositAdminConfig(ctx, *saved)
	require.NoError(t, err)
	require.Zero(t, cleared.Networks[0].RPCBackupCount)
	require.False(t, cleared.Networks[0].DualRPC)
	require.True(t, cleared.Networks[0].RPCURLConfigured)
	t.Logf("principal %.2f, credited %.2f; single order retained after replay", principal, balance)
}
