package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type cryptoTestTransport func(*http.Request) (*http.Response, error)

func (f cryptoTestTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func cryptoTestReply(body string) *http.Response {
	return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Date": {time.Now().UTC().Format(http.TimeFormat)}}, Body: io.NopCloser(strings.NewReader(body))}
}

func TestCryptoLiveQuoteIsolationAndRecovery(t *testing.T) {
	ctx := context.Background()
	var calls atomic.Int32
	var mode atomic.Int32
	p := cryptoPrices{transport: cryptoTestTransport(func(r *http.Request) (*http.Response, error) {
		calls.Add(1)
		var body string
		switch r.URL.Hostname() {
		case "www.okx.com":
			body = `{"code":0,"data":{"buy":[{"price":"8","isTradable":false},{"price":"7.1"},{"price":"7"},{"price":"6.9"}]}}`
		case "p2p.binance.com":
			mid := "7"
			if mode.Load() == 1 {
				mid = "8"
			}
			body = fmt.Sprintf(`{"code":"000000","success":true,"data":[{"adv":{"price":"9"}},{"adv":{"price":"%s"}},{"adv":{"price":"4"}}]}`, mid)
		case "api.binance.com":
			if r.URL.Query().Get("symbol") != "SOLUSDT" {
				t.Error("unexpected spot pair")
			}
			body = `{"symbol":"SOLUSDT","price":"130.25"}`
			if mode.Load() == 2 {
				body = `{"symbol":"ETHUSDT","price":"130.25"}`
			}
		default:
			t.Errorf("unknown provider %s", r.URL.Hostname())
		}
		res := cryptoTestReply(body)
		if mode.Load() == 3 {
			res.Header.Set("Date", time.Now().UTC().Add(-2*time.Minute).Format(http.TimeFormat))
		}
		return res, nil
	})}
	chain := cryptoChainConfig{RateMode: "c2c", RateMaxAge: time.Hour, Assets: cryptoDefaultAssets(cryptoChainSolana)}
	var wg sync.WaitGroup
	for range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			cfg := chain
			p.apply(ctx, &cfg)
			if !cryptoRateFresh(cfg) || cfg.RatesCNY["SOL"].String() != "911.75" || cfg.RatesCNY["USDC"].String() != "7" || cfg.RateMaxAge != time.Minute {
				t.Errorf("incomplete SOL snapshot: %v", cfg.RatesCNY)
			}
		}()
	}
	wg.Wait()
	require.Equal(t, int32(3), calls.Load(), "one book pair and one ticker")
	expire := func(symbol string) {
		p.mu.Lock()
		defer p.mu.Unlock()
		q := p.cache[symbol]
		q.at = time.Now().Add(-2 * time.Minute)
		p.cache[symbol] = q
		delete(p.retryAt, symbol)
	}
	mode.Store(1)
	expire("USDT")
	p.apply(ctx, &chain)
	require.False(t, cryptoRateFresh(chain))
	require.Empty(t, chain.RatesCNY)
	require.NotContains(t, p.cache, "USDT")
	count := calls.Load()
	_, err := p.quote(ctx, "USDT", time.Minute)
	require.ErrorIs(t, err, errCryptoPrice)
	require.Equal(t, count, calls.Load(), "respect backoff")
	mode.Store(2)
	expire("USDT")
	expire("SOL")
	p.apply(ctx, &chain)
	require.False(t, cryptoRateFresh(chain), "wrong spot pair must block the network")
	mode.Store(3)
	expire("USDT")
	p.apply(ctx, &chain)
	require.False(t, cryptoRateFresh(chain), "reject stale HTTP responses")
	mode.Store(0)
	expire("USDT")
	expire("SOL")
	p.apply(ctx, &chain)
	require.True(t, cryptoRateFresh(chain))
	require.Equal(t, "911.75", chain.RatesCNY["SOL"].String())
}

func TestCryptoRPCPoolIsolationAndSingleBroadcast(t *testing.T) {
	ctx := context.Background()
	const primary = "https://a.example/key"
	for _, backups := range [][]string{nil, {"http://b.example"}, {"https://A.example:443/second"}, {"https://a.example:8443/alt"}, {"https://b.example", "https://c.example", "https://d.example"}} {
		_, err := cryptoEndpoints(primary, backups, true)
		require.Error(t, err)
	}
	var broadcasts atomic.Int32
	var stale atomic.Bool
	now := time.Now().Unix()
	newPool := func() *cryptoRPCPool {
		p := newCryptoPool(cryptoChainConfig{Chain: cryptoChainSolana, RPC: primary, Backups: []string{"https://b.example", "https://c.example"}, MaxHeadAge: time.Minute, DualRPC: true})
		p.client.Transport = cryptoTestTransport(func(r *http.Request) (*http.Response, error) {
			var req struct{ Method string }
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				return nil, err
			}
			host := r.URL.Hostname()
			var result any
			switch req.Method {
			case "getGenesisHash":
				result = cryptoSolanaMainnetGenesis
				if host == "a.example" {
					result = "wrong-network"
				}
			case "getSlot":
				if host == "a.example" {
					t.Error("wrong network passed the probe")
				}
				result = uint64(500)
				if host == "b.example" {
					result = uint64(501)
				}
			case "getBlockTime":
				result = now
				if stale.Load() && host == "c.example" {
					result = now - 600
				}
			case "sendTransaction", "eth_sendRawTransaction":
				broadcasts.Add(1)
				return nil, fmt.Errorf("lost response from %s", r.URL.String())
			default:
				t.Errorf("unexpected %s", req.Method)
			}
			b, _ := json.Marshal(map[string]any{"id": 1, "result": result})
			return cryptoTestReply(string(b)), nil
		})
		return p
	}
	p := newPool()
	rpc := &cryptoSolanaClient{pool: p}
	slot, err := rpc.finalizedSlotFresh(ctx, time.Minute)
	require.NoError(t, err)
	require.Equal(t, uint64(500), slot)
	for _, method := range []string{"sendTransaction", "eth_sendRawTransaction"} {
		var hash string
		_, err := newPool().call(ctx, method, []any{"fixture"}, &hash, false)
		require.Error(t, err)
		require.NotContains(t, err.Error(), "example")
	}
	require.Equal(t, int32(2), broadcasts.Load())
	stale.Store(true)
	_, err = (&cryptoSolanaClient{pool: newPool()}).finalizedSlotFresh(ctx, time.Minute)
	require.ErrorContains(t, err, "insufficient healthy")
}

func TestCryptoRPCPoolCommonHeightAndFork(t *testing.T) {
	ctx := context.Background()
	var fork atomic.Bool
	p := newCryptoPool(cryptoChainConfig{Chain: "bsc", ChainID: 56, RPC: "https://a.example", Backups: []string{"https://b.example"}, MaxHeadAge: time.Minute, DualRPC: true})
	p.client.Transport = cryptoTestTransport(func(r *http.Request) (*http.Response, error) {
		var req struct {
			Method string
			Params []any
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			return nil, err
		}
		if req.Method == "eth_chainId" {
			return cryptoTestReply(`{"id":1,"result":"0x38"}`), nil
		}
		height, hash := 100, 100
		if r.URL.Hostname() == "b.example" {
			if req.Params[0] == "latest" {
				height, hash = 101, 101
			} else if fork.Load() {
				hash = 999
			}
		}
		return cryptoTestReply(fmt.Sprintf(`{"id":1,"result":{"number":"0x%x","hash":"0x%064x","timestamp":"0x%x"}}`, height, hash, time.Now().Unix())), nil
	})
	rpc := &cryptoRPCClient{chain: p.chain, pool: p}
	h, err := rpc.chainHead(ctx, "latest")
	require.NoError(t, err)
	require.Equal(t, int64(100), h)
	fork.Store(true)
	_, err = rpc.chainHead(ctx, "latest")
	require.ErrorContains(t, err, "disagreement")
}

func TestCryptoQuoteServerAge(t *testing.T) {
	for _, tc := range []struct {
		date, age string
		valid     bool
	}{
		{"", "", false}, {"invalid", "", false}, {time.Now().UTC().Format(http.TimeFormat), "60", false},
		{time.Now().UTC().Format(http.TimeFormat), "25", true},
	} {
		p := cryptoPrices{transport: cryptoTestTransport(func(*http.Request) (*http.Response, error) {
			r := cryptoTestReply(`{"symbol":"SOLUSDT","price":"100"}`)
			r.Header.Set("Date", tc.date)
			r.Header.Set("Age", tc.age)
			return r, nil
		})}
		q, err := p.fetch(context.Background(), "SOL")
		if !tc.valid {
			require.ErrorIs(t, err, errCryptoPrice)
			continue
		}
		require.NoError(t, err)
		require.GreaterOrEqual(t, time.Since(q.at), 25*time.Second)
	}
}

func TestCryptoAddressScanBoundedAndIndependent(t *testing.T) {
	var active, peak, count atomic.Int32
	input := make([]cryptoScanAddress, 12)
	for i := range input {
		input[i].UserID = int64(i + 1)
	}
	err := scanCryptoAddresses(context.Background(), input, func(ctx context.Context, a cryptoScanAddress) error {
		n := active.Add(1)
		defer active.Add(-1)
		for old := peak.Load(); old < n; old = peak.Load() {
			if peak.CompareAndSwap(old, n) {
				break
			}
		}
		count.Add(1)
		time.Sleep(5 * time.Millisecond)
		if a.UserID == 1 {
			return fmt.Errorf("isolated fault")
		}
		return ctx.Err()
	})
	require.ErrorContains(t, err, "isolated fault")
	require.Equal(t, int32(12), count.Load())
	require.Greater(t, peak.Load(), int32(1))
	require.LessOrEqual(t, peak.Load(), int32(4))
}
