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
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/repository"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/require"
)

func mockWord(s string) string     { return common.HexToHash(s).Hex() }
func mockSelector(s string) string { return hexutil.Encode(crypto.Keccak256([]byte(s))[:4]) }

type rotationRPC struct {
	mu                     sync.Mutex
	chainID                int64
	height                 int
	gasPrice               uint64
	estimate               uint64
	marketOffline          bool
	hideLogs               bool
	invalidLogs            bool
	finalized              int
	nativeTx               []map[string]string
	oldTreasury            string
	treasury, operator, hd string
	wrongTreasury          bool
	pendingUpgrade         bool
	missingReceipt         string
	replays                int
	incoming               []map[string]any
	receipts               map[string]any
	balances               map[string]*big.Int
	sent                   int
	t                      *testing.T
}

var rotationHub1 = common.Address{19: 11}
var rotationHub2 = common.Address{19: 12}
var rotationHash = crypto.Keccak256Hash([]byte("test receiver"))
var rotationBlock = common.Hash{31: 77}.Hex()

func mockPin(hub common.Address, v int) map[string]any {
	p := map[string]any{"hub": hub, "version": v, "init_code_hash": rotationHash, "runtime_hash": crypto.Keccak256Hash([]byte{1, 2})}
	if v == 2 {
		p["implementation_hash"] = crypto.Keccak256Hash([]byte{3, 4})
	}
	return p
}

func (m *rotationRPC) addDeposit(address, contract string, decimals int) string {
	hash := fmt.Sprintf("0x%064x", len(m.incoming)+1)
	value := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(decimals+1)), nil)
	log := map[string]any{"address": contract, "data": fmt.Sprintf("0x%064x", value), "transactionHash": hash, "blockNumber": "0x65", "blockHash": rotationBlock, "logIndex": "0x1",
		"topics": []string{crypto.Keccak256Hash([]byte("Transfer(address,address,uint256)")).Hex(), mockWord("0x0123"), mockWord(address)}}
	m.incoming = append(m.incoming, log)
	m.receipts[hash] = map[string]any{"status": "0x1", "transactionHash": hash, "blockNumber": "0x65", "blockHash": rotationBlock, "logs": []any{log}}
	key := strings.ToLower(address + contract)
	if m.balances[key] == nil {
		m.balances[key] = new(big.Int)
	}
	m.balances[key].Add(m.balances[key], value)
	return hash
}

func (m *rotationRPC) target(hub common.Address) string {
	if hub == rotationHub1 && m.oldTreasury != "" {
		return m.oldTreasury
	}
	return m.treasury
}

func (m *rotationRPC) view(to, data string) string {
	one := mockWord("0x01")
	hub := common.HexToAddress(to)
	salt := crypto.Keccak256Hash([]byte("kedaya:deposit:v1:"), []byte{0, 0, 0, 0, 0, 0, 0, 1})
	switch data[:10] {
	case mockSelector("treasury()"):
		if m.wrongTreasury {
			return one
		}
		return mockWord(m.target(hub))
	case mockSelector("factory()"):
		return mockWord(to)
	case mockSelector("initCodeHash()"):
		return rotationHash.Hex()
	case mockSelector("isOperator(address)"):
		if data[10:] != mockWord(m.operator)[2:] {
			m.t.Error("unexpected operator")
		}
		return one
	case mockSelector("enforceTokenAllowlist()"), mockSelector("isTokenAllowed(address)"):
		return one
	case mockSelector("computeSalt(uint64)"):
		return salt.Hex()
	case mockSelector("predictDepositAddress(bytes32)"):
		return mockWord(crypto.CreateAddress2(hub, salt, rotationHash.Bytes()).Hex())
	case mockSelector("hubVersion()"):
		return mockWord("0x02")
	case mockSelector("implementation()"):
		return mockWord("0xff")
	case mockSelector("governanceDelay()"):
		return mockWord("0x15180")
	case mockSelector("balanceOf(address)"):
		amount := m.balances[strings.ToLower("0x"+data[len(data)-40:]+to)]
		if amount != nil {
			return common.BigToHash(amount).Hex()
		}
	case mockSelector("pendingImplementation()"):
		if m.pendingUpgrade {
			return one
		}
	case mockSelector("paused()"), mockSelector("pendingTreasury()"), mockSelector("treasuryEffectiveAt()"), mockSelector("upgradeEffectiveAt()"):
	default:
		m.t.Errorf("unexpected view %s", data)
	}
	return common.Hash{}.Hex()
}

func (m *rotationRPC) send(raw string) string {
	var tx types.Transaction
	if err := tx.UnmarshalBinary(common.FromHex(raw)); err != nil {
		m.t.Error(err)
		return ""
	}
	signer, err := types.Sender(types.LatestSignerForChainID(big.NewInt(m.chainID)), &tx)
	if err != nil || tx.To() == nil || tx.Value().Sign() != 0 {
		m.t.Error("invalid mock sweep")
		return ""
	}
	hash := strings.ToLower(tx.Hash().Hex())
	if hash == m.missingReceipt {
		m.replays++
		m.missingReceipt = ""
		return hash
	}
	var logs []any
	if *tx.To() == rotationHub1 || *tx.To() == rotationHub2 {
		data := tx.Data()
		if !strings.EqualFold(signer.Hex(), m.operator) || len(data) != 68 || hexutil.Encode(data[:4]) != mockSelector("sweepERC20(bytes32,address)") {
			m.t.Error("wrong forwarder operator or selector")
			return ""
		}
		salt := common.BytesToHash(data[4:36])
		source := crypto.CreateAddress2(*tx.To(), salt, rotationHash.Bytes())
		token := common.BytesToAddress(data[36:])
		amount := m.balances[strings.ToLower(source.Hex()+token.Hex())]
		if amount == nil || amount.Sign() == 0 {
			m.t.Error("unexpected duplicate flush")
			return ""
		}
		if *tx.To() == rotationHub2 && m.replays == 0 {
			m.missingReceipt = hash
		}
		logs = []any{map[string]any{"address": tx.To().Hex(), "transactionHash": hash, "blockHash": rotationBlock,
			"topics": []string{crypto.Keccak256Hash([]byte("DepositSweptERC20(bytes32,address,address,address,uint256)")).Hex(), salt.Hex(), mockWord(source.Hex()), mockWord(token.Hex())},
			"data":   mockWord(m.target(*tx.To())) + common.BigToHash(amount).Hex()[2:]}}
		amount.SetInt64(0)
	} else if !strings.EqualFold(signer.Hex(), m.hd) || len(tx.Data()) != 68 || hexutil.Encode(tx.Data()[:4]) != mockSelector("transfer(address,uint256)") {
		m.t.Error("wrong legacy HD signer or selector")
	}
	m.sent++
	m.receipts[hash] = map[string]any{"status": "0x1", "transactionHash": hash, "blockNumber": "0x66", "blockHash": rotationBlock, "logs": logs}
	return hash
}

func (m *rotationRPC) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if r.Method == http.MethodGet && r.URL.Path == "/api/v3/ticker/price" {
		if m.marketOffline {
			http.Error(w, "no quote", 503)
			return
		}
		want := map[int64]string{56: "BNBUSDT", 1: "ETHUSDT", 137: "POLUSDT"}[m.chainID]
		if want == "" || r.URL.Query().Get("symbol") != want {
			m.t.Error("wrong gas ticker")
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"symbol": want, "price": map[bool]string{true: "1", false: "1000"}[m.chainID == 137]})
		return
	}
	var req struct {
		Method string
		Params []json.RawMessage
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		m.t.Error(err)
		return
	}
	first := func() string { return strings.Trim(string(req.Params[0]), "\"") }
	var result any
	switch req.Method {
	case "eth_chainId":
		result = fmt.Sprintf("0x%x", m.chainID)
	case "eth_getBlockByNumber":
		tag := first()
		if tag == "latest" || tag == "finalized" {
			if tag == "finalized" && m.finalized > 0 {
				tag = fmt.Sprintf("0x%x", m.finalized)
			} else {
				tag = fmt.Sprintf("0x%x", m.height)
			}
		}
		result = map[string]any{"number": tag, "timestamp": fmt.Sprintf("0x%x", time.Now().Unix()), "hash": rotationBlock, "transactions": []any{}}
		if tag == "0x65" && len(m.nativeTx) > 0 {
			result.(map[string]any)["transactions"] = m.nativeTx
		}
	case "eth_getCode":
		result = "0x0102"
		if common.HexToAddress(first()) == (common.Address{19: 255}) {
			result = "0x0304"
		}
	case "eth_call":
		var call struct{ To, Data string }
		if err := json.Unmarshal(req.Params[0], &call); err != nil {
			m.t.Error(err)
			return
		}
		result = m.view(call.To, call.Data)
	case "eth_getLogs":
		if m.invalidLogs {
			http.Error(w, "RPC unavailable", 503)
			return
		}
		if m.hideLogs {
			result = []any{}
			break
		}
		var filter struct{ FromBlock, ToBlock string }
		_ = json.Unmarshal(req.Params[0], &filter)
		from, _ := hexutil.DecodeUint64(filter.FromBlock)
		to, _ := hexutil.DecodeUint64(filter.ToBlock)
		logs := []any{}
		for _, log := range m.incoming {
			height, _ := hexutil.DecodeUint64(log["blockNumber"].(string))
			if height < from || height > to {
				continue
			}
			if strings.Contains(string(req.Params[0]), log["topics"].([]string)[2]) {
				logs = append(logs, log)
			}
		}
		result = logs
	case "eth_getTransactionReceipt":
		if first() != m.missingReceipt {
			result = m.receipts[first()]
		}
	case "eth_getBalance":
		result = "0xde0b6b3a7640000"
	case "eth_getTransactionCount":
		result = fmt.Sprintf("0x%x", m.sent)
	case "eth_gasPrice":
		result = "0x1"
		if m.gasPrice > 0 {
			result = hexutil.EncodeUint64(m.gasPrice)
		}
	case "eth_estimateGas":
		result = "0x186a0"
		if m.estimate > 0 {
			result = hexutil.EncodeUint64(m.estimate)
		}
	case "eth_sendRawTransaction":
		result = m.send(first())
	default:
		m.t.Errorf("unexpected method %s", req.Method)
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": 1, "result": result})
}

func TestCryptoForwarderThreeGenerations(t *testing.T) {
	ctx := context.Background()
	db, client, user, wallet, svc := setupCryptoSweepTest(t)
	other, err := client.User.Create().SetEmail("other@example.test").SetPasswordHash("unused").SetStatus("active").Save(ctx)
	require.NoError(t, err)
	sol, err := service.AssignCryptoAddressForTest(svc, user.ID, "solana", 501)
	require.NoError(t, err)
	chains := []string{"bsc", "ethereum", "polygon", "plasma"}
	var hd string
	for _, chain := range chains {
		hd, err = service.AssignCryptoAddressForTest(svc, user.ID, chain, 100)
		require.NoError(t, err)
		_, err = service.AssignCryptoAddressForTest(svc, other.ID, chain, 100)
		require.NoError(t, err)
	}
	var first, second string
	for _, generation := range []int{1, 2} {
		for _, chain := range chains {
			t.Run(fmt.Sprintf("v%d/%s", generation, chain), func(t *testing.T) {
				rpc := &rotationRPC{t: t, chainID: cryptoTestChainID(chain), height: 100, hd: hd, treasury: wallet.HotEVMAddress, operator: wallet.OperatorEVMAddress, receipts: map[string]any{}, balances: map[string]*big.Int{}}
				server := httptest.NewTLSServer(rpc)
				defer server.Close()
				target, err := url.Parse(server.URL)
				require.NoError(t, err)
				transport := cryptoLocalTransport{target, server.Client().Transport}
				service.SetCryptoTransportForTest(svc, transport)
				prev := http.DefaultTransport
				http.DefaultTransport = server.Client().Transport
				defer func() { http.DefaultTransport = prev }()
				t.Setenv("AIVOZA_CRYPTO_DEPOSITS", "true")
				t.Setenv("AIVOZA_CRYPTO_NETWORKS", chain)
				for key, value := range map[string]string{"RPC_URL": server.URL, "MAX_HEAD_AGE_SECONDS": "180", "RATE_MAX_AGE_SECONDS": "3600", "RATE_SOURCE": "mock", "RATE_UPDATED_AT": time.Now().UTC().Format(time.RFC3339), "CNY_PER_USDT": "7", "ETH_CNY": "10", "BNB_CNY": "10", "CANONICAL_RECHECK_SECONDS": "600", "CONFIRMATIONS": "1"} {
					t.Setenv("AIVOZA_CRYPTO_"+strings.ToUpper(chain)+"_"+key, value)
				}
				configure := func(pins ...map[string]any) {
					b, e := json.Marshal(pins)
					require.NoError(t, e)
					t.Setenv("AIVOZA_CRYPTO_EVM_FORWARDERS", string(b))
				}
				load := func(claim bool) service.CryptoDepositNetworkInfo {
					info, e := svc.CryptoDeposit(ctx, user.ID, claim, chain)
					require.NoError(t, e)
					require.Len(t, info.Networks, 1)
					return info.Networks[0]
				}
				if generation == 1 {
					configure(mockPin(rotationHub1, 1))
					t.Setenv("AIVOZA_CRYPTO_EVM_AUTO_ROTATE", "false")
					require.Equal(t, hd, load(true).Address)
					t.Setenv("AIVOZA_CRYPTO_EVM_AUTO_ROTATE", "true")
					pending := load(false)
					require.True(t, pending.UpgradeAvailable)
					require.Empty(t, pending.Address)
					v1 := load(true)
					require.True(t, v1.HasLegacyAddress)
					require.NotEmpty(t, v1.Address)
					require.NotEqual(t, hd, v1.Address)
					if first == "" {
						first = v1.Address
					}
					require.Equal(t, first, v1.Address)
					return
				}

				rpc.oldTreasury = rpc.treasury
				retiredPin := mockPin(rotationHub1, 1)
				retiredPin["treasuries"] = map[string]string{chain: rpc.oldTreasury}
				configure(mockPin(rotationHub2, 2), retiredPin)
				cfg := service.CryptoSweepAdminNetwork{Chain: chain, Enabled: true, MaxGasFeeWei: "1000000000000000", GasTopUpWei: "10000000000000000", DailyGasTopUpCount: 1, DailyGasTopUpWei: "10000000000000000", DailySweepCount: 10, DailySweepAmountCNY: "1000"}
				if chain == "polygon" {
					cfg.MaxGasFeeWei = "100000000000000000"
				}
				rpc.treasury = fmt.Sprintf("0x%040x", rpc.chainID+999999)
				_, err = approveTestDestination(svc, cfg, rotationHub2.Hex())
				require.ErrorContains(t, err, "forwarder")
				_, err = approveTestDestination(svc, cfg, hd)
				require.ErrorContains(t, err, "deposit address")
				cfg, err = approveTestDestination(svc, cfg, rpc.treasury)
				require.NoError(t, err)
				require.NotEqual(t, wallet.HotEVMAddress, cfg.ApprovedTarget)
				t.Setenv("AIVOZA_CRYPTO_EVM_AUTO_ROTATE", "true")
				rpc.mu.Lock()
				rpc.wrongTreasury = true
				rpc.mu.Unlock()
				bad := load(true)
				require.False(t, bad.Available)
				require.Empty(t, bad.Address)
				rpc.mu.Lock()
				rpc.wrongTreasury = false
				rpc.pendingUpgrade = true
				rpc.mu.Unlock()
				require.False(t, load(true).Available)
				rpc.mu.Lock()
				rpc.pendingUpgrade = false
				rpc.mu.Unlock()
				var wg sync.WaitGroup
				for i := 0; i < 6; i++ {
					wg.Add(1)
					go func() {
						defer wg.Done()
						info, e := svc.CryptoDeposit(ctx, user.ID, true, chain)
						if e != nil || len(info.Networks) != 1 || info.Networks[0].Address == "" || info.Networks[0].Address == first {
							t.Errorf("concurrent upgrade: %v", e)
						}
					}()
				}
				wg.Wait()
				v2 := load(false)
				require.Equal(t, 2, v2.ForwarderVersion)
				require.True(t, v2.HasLegacyAddress)
				if second == "" {
					second = v2.Address
				}
				require.Equal(t, second, v2.Address)
				var current, retired int
				require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FILTER(WHERE retired_at IS NULL),count(*) FILTER(WHERE retired_at IS NOT NULL)
 FROM crypto_deposit_addresses WHERE user_id=$1 AND chain=$2`, user.ID, chain).Scan(&current, &retired))
				require.Equal(t, 1, current)
				require.Equal(t, 2, retired)
				var hashes []string
				rpc.mu.Lock()
				rpc.height = 104
				for _, addr := range []string{hd, first, second} {
					for _, asset := range v2.Assets {
						if asset.Symbol == "USDT" || asset.Symbol == "USDC" {
							hashes = append(hashes, rpc.addDeposit(addr, asset.Contract, asset.Decimals))
							if asset.Symbol == "USDT" && addr == second {
								hashes = append(hashes, rpc.addDeposit(addr, asset.Contract, asset.Decimals))
							}
						}
					}
				}
				rpc.mu.Unlock()
				require.Len(t, hashes, 7)
				verify := func(uid int64, hash string) string {
					v, e := svc.VerifyCryptoDeposit(ctx, uid, service.CryptoDepositVerifyRequest{Chain: chain, TxHash: hash})
					require.NoError(t, e)
					return v.Status
				}
				require.Equal(t, "not_found", verify(other.ID, hashes[0]))
				require.Equal(t, "credited", verify(user.ID, hashes[0]))
				require.NoError(t, service.ScanCryptoForTest(svc, chain, server.URL))
				for _, hash := range hashes {
					require.Equal(t, "already_credited", verify(user.ID, hash))
				}
				require.Len(t, load(false).History, 7)

				// A successful receipt at height 102 must not finalize at finalized=101.
				rpc.mu.Lock()
				rpc.finalized = 101
				rpc.mu.Unlock()
				for range 2 {
					require.NoError(t, service.RunCryptoSweepForTest(svc, chain, server.URL, cfg))
				}
				var blocked int
				require.NoError(t, db.QueryRowContext(ctx, "SELECT count(*) FROM crypto_sweep_jobs WHERE chain=$1 AND status='swept'", chain).Scan(&blocked))
				require.Zero(t, blocked)
				require.NoError(t, db.QueryRowContext(ctx, "SELECT count(*) FROM crypto_sweep_jobs WHERE chain=$1 AND status='sweep_pending'", chain).Scan(&blocked))
				require.Positive(t, blocked)
				rpc.mu.Lock()
				rpc.finalized = 102
				rpc.mu.Unlock()
				worker := svc
				for i := 0; i < 15; i++ {
					require.NoError(t, service.RunCryptoSweepForTest(worker, chain, server.URL, cfg))
					rpc.mu.Lock()
					waiting := rpc.missingReceipt != ""
					rpc.mu.Unlock()
					if waiting {
						settings := repository.NewSettingRepository(client)
						worker = service.NewPaymentService(client, nil, nil, nil, nil, service.NewPaymentConfigService(client, settings, nil), repository.NewUserRepository(client, db), nil, nil)
						worker.SetCryptoDepositConfigService(service.NewCryptoDepositConfigService(settings, []byte(strings.Repeat("s", 32)), client))
						service.SetCryptoTransportForTest(worker, transport)
					}
				}
				var swept, txs int
				require.NoError(t, db.QueryRowContext(ctx, "SELECT count(*),count(DISTINCT sweep_tx_hash) FROM crypto_sweep_jobs WHERE chain=$1 AND status='swept' AND gas_tx_hash=''", chain).Scan(&swept, &txs))
				require.Equal(t, 7, swept)
				var incorrect int
				require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM crypto_sweep_jobs WHERE chain=$1 AND lower(destination_address)<>lower(CASE WHEN lower(source_address)=lower($2) THEN $3::text ELSE $4::text END)`, chain, first, rpc.oldTreasury, rpc.treasury).Scan(&incorrect))
				require.Zero(t, incorrect)
				require.Equal(t, 6, txs)
				rpc.mu.Lock()
				sent := rpc.sent
				replays := rpc.replays
				rpc.mu.Unlock()
				require.Equal(t, 6, sent)
				require.Equal(t, 1, replays)
				require.NotSame(t, svc, worker)
				require.NoError(t, service.ScanCryptoForTest(svc, chain, server.URL))
				require.Len(t, load(false).History, 7)
				configure(mockPin(rotationHub1, 1), mockPin(rotationHub2, 2))
				require.Empty(t, load(true).Address, "active pin with the wrong treasury must not issue")
				rpc.mu.Lock()
				rpc.oldTreasury = rpc.treasury
				rpc.mu.Unlock()
				_, err = svc.CryptoDeposit(ctx, user.ID, true, chain)
				require.ErrorContains(t, err, "retired or invalid EVM address generation")
				configure(mockPin(rotationHub2, 2), mockPin(rotationHub1, 1))
				require.Equal(t, second, load(false).Address)
			})
		}
	}
	solAfter, err := service.AssignCryptoAddressForTest(svc, user.ID, "solana", 511)
	require.NoError(t, err)
	require.Equal(t, sol, solAfter)
	var paid, bonus, credited float64
	require.NoError(t, db.QueryRowContext(ctx, `SELECT sum(p.pay_amount),sum(p.bonus_amount),sum(p.amount)
 FROM payment_orders p JOIN crypto_deposits d ON d.order_id=p.id WHERE d.user_id=$1 AND d.status='credited'`, user.ID).Scan(&paid, &bonus, &credited))
	require.Equal(t, float64(4*7*70), paid)
	require.Equal(t, paid*0.05, bonus)
	require.Equal(t, paid+bonus, credited)
	require.Equal(t, credited, client.User.GetX(ctx, user.ID).Balance)
	require.Zero(t, client.User.GetX(ctx, other.ID).Balance)
}
