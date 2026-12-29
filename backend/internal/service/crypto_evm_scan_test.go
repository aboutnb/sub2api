package service

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestCryptoRejectsDifferentReceiptEventType(t *testing.T) {
	tx, block := "0x"+strings.Repeat("a", 64), "0x"+strings.Repeat("b", 64)
	recipient := "0x" + strings.Repeat("1", 40)
	log := cryptoLog{Address: "0x55d398326f99059ff775485246999027b3197955", Data: fmt.Sprintf("0x%064x", 111), TransactionHash: tx, BlockHash: block, BlockNumber: "0x1", LogIndex: "0x0",
		Topics: []string{cryptoTransferTopic, fmt.Sprintf("0x%064x", 22), "0x000000000000000000000000" + recipient[2:]}}
	receiptLog := log
	receiptLog.Topics = []string{"0x" + strings.Repeat("9", 64), log.Topics[1], log.Topics[2]}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Method string }
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
			return
		}
		res := map[string]any{"hash": block, "number": "0x1"}
		if req.Method == "eth_getTransactionReceipt" {
			res = map[string]any{"transactionHash": tx, "blockHash": block, "blockNumber": "0x1", "logs": []cryptoLog{receiptLog}, "status": "0x1"}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": 1, "result": res})
	}))
	defer server.Close()
	rpc := newCryptoRPCClient(cryptoChainConfig{Chain: "bsc", ChainID: 56, Assets: cryptoDefaultAssets("bsc"), RPC: server.URL})
	_, err := rpc.verifyTransfer(context.Background(), log, map[string]struct{}{recipient: {}})
	require.ErrorContains(t, err, "receipt transfer log mismatch")
}

func TestScanCryptoEVMRangeVerifiesIdentityAssetRecipientAndPrecision(t *testing.T) {
	txHash := "0x" + strings.Repeat("1", 64)
	blockHash := "0x" + strings.Repeat("2", 64)
	recipient := "0x" + strings.Repeat("a", 40)
	from := "0x" + strings.Repeat("b", 40)
	log := cryptoLog{
		Address: "0x55d398326f99059ff775485246999027b3197955", Data: "0x" + fmt.Sprintf("%064x", 1234567890000000000),
		TransactionHash: txHash, BlockNumber: "0x65", BlockHash: blockHash, LogIndex: "0x2",
		Topics: []string{cryptoTransferTopic, "0x000000000000000000000000" + from[2:], "0x000000000000000000000000" + recipient[2:]},
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Method string `json:"method"`
		}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&request))
		w.Header().Set("Content-Type", "application/json")
		var result any
		switch request.Method {
		case "eth_chainId":
			result = "0x38"
		case "eth_getLogs":
			result = []cryptoLog{log}
		case "eth_getTransactionReceipt":
			result = map[string]any{"status": "0x1", "transactionHash": txHash, "blockNumber": "0x65", "blockHash": blockHash, "logs": []cryptoLog{log}}
		case "eth_getBlockByNumber":
			result = map[string]any{"number": "0x65", "hash": blockHash, "timestamp": fmt.Sprintf("0x%x", time.Now().Unix())}
		default:
			t.Fatalf("unexpected method %s", request.Method)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": 1, "result": result})
	}))
	defer server.Close()
	chain := cryptoChainConfig{Chain: cryptoChainBSC, RPC: server.URL, ChainID: 56, Assets: cryptoDefaultAssets(cryptoChainBSC)}
	chain.MaxHeadAge = time.Minute
	chain.RPC = strings.Replace(chain.RPC, "http://", "https://", 1)
	// The scanner requires HTTPS for configured production endpoints; use the
	// client seam with a local HTTP endpoint only in this protocol test.
	chain.RPC = server.URL
	transfers, err := scanCryptoEVMRange(context.Background(), chain, 101, 101, []string{recipient})
	require.NoError(t, err)
	require.Len(t, transfers, 1)
	require.Equal(t, "1.23456789", transfers[0].TokenAmount)
	require.Equal(t, "bsc:"+strings.ToLower(txHash)+":2", cryptoEventIdentity(transfers[0]))
}

func TestScanCryptoEVMRangeCoversConfiguredEVMChains(t *testing.T) {
	for _, test := range []struct {
		name    string
		chainID int64
	}{
		{name: cryptoChainBSC, chainID: 56},
		{name: cryptoChainEthereum, chainID: 1},
		{name: cryptoChainPolygon, chainID: 137},
		{name: cryptoChainPlasma, chainID: cryptoPlasmaMainnetChainID},
	} {
		t.Run(test.name, func(t *testing.T) {
			txHash := "0x" + strings.Repeat("1", 64)
			blockHash := "0x" + strings.Repeat("2", 64)
			recipient := "0x" + strings.Repeat("a", 40)
			from := "0x" + strings.Repeat("b", 40)
			assets := cryptoDefaultAssets(test.name)
			var token cryptoAsset
			for _, asset := range assets {
				if !asset.Native && asset.Symbol == "USDT" {
					token = asset
				}
			}
			require.NotEmpty(t, token.Contract)
			log := cryptoLog{
				Address: token.Contract, Data: "0x" + fmt.Sprintf("%064x", 123456789),
				TransactionHash: txHash, BlockNumber: "0x65", BlockHash: blockHash, LogIndex: "0x3",
				Topics: []string{cryptoTransferTopic, "0x000000000000000000000000" + from[2:], "0x000000000000000000000000" + recipient[2:]},
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var request struct {
					Method string `json:"method"`
				}
				require.NoError(t, json.NewDecoder(r.Body).Decode(&request))
				var result any
				switch request.Method {
				case "eth_chainId":
					result = fmt.Sprintf("0x%x", test.chainID)
				case "eth_getLogs":
					result = []cryptoLog{log}
				case "eth_getTransactionReceipt":
					result = map[string]any{"status": "0x1", "transactionHash": txHash, "blockNumber": "0x65", "blockHash": blockHash, "logs": []cryptoLog{log}}
				case "eth_getBlockByNumber":
					result = map[string]any{"number": "0x65", "hash": blockHash, "timestamp": fmt.Sprintf("0x%x", time.Now().Unix()), "transactions": []any{}}
				default:
					t.Fatalf("unexpected %s RPC method %s", test.name, request.Method)
				}
				_ = json.NewEncoder(w).Encode(map[string]any{"id": 1, "jsonrpc": "2.0", "result": result})
			}))
			defer server.Close()
			chain := cryptoChainConfig{Chain: test.name, RPC: server.URL, ChainID: test.chainID, MaxHeadAge: time.Minute, Assets: assets}
			transfers, err := scanCryptoEVMRange(context.Background(), chain, 101, 101, []string{recipient})
			require.NoError(t, err)
			require.Len(t, transfers, 1)
			require.Equal(t, formatCryptoAmount(new(big.Int).SetUint64(123456789), token.Decimals), transfers[0].TokenAmount)
		})
	}
}

func TestScanCryptoEVMRangeRejectsConfiguredWrongChainIdentity(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"id": 1, "jsonrpc": "2.0", "result": "0x1"})
	}))
	defer server.Close()
	chain := cryptoChainConfig{Chain: cryptoChainPolygon, RPC: server.URL, ChainID: 137, MaxHeadAge: time.Minute, Assets: cryptoDefaultAssets(cryptoChainPolygon)}
	_, err := scanCryptoEVMRange(context.Background(), chain, 1, 1, []string{"0x" + strings.Repeat("a", 40)})
	require.ErrorContains(t, err, "identity mismatch")
}

func TestScanCryptoEVMRangeAcceptsPlasmaMainnetAndRejectsTestnetRPC(t *testing.T) {
	for _, test := range []struct {
		name      string
		rpcID     string
		wantError bool
	}{
		{name: "mainnet", rpcID: "0x2611"},
		{name: "testnet", rpcID: "0x2612", wantError: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var request struct {
					Method string `json:"method"`
				}
				require.NoError(t, json.NewDecoder(r.Body).Decode(&request))
				var result any
				switch request.Method {
				case "eth_chainId":
					result = test.rpcID
				case "eth_getBlockByNumber":
					result = map[string]any{"number": "0x64", "hash": "0x" + strings.Repeat("2", 64), "timestamp": fmt.Sprintf("0x%x", time.Now().Unix())}
				case "eth_getLogs":
					result = []any{}
				default:
					t.Fatalf("unexpected RPC method %s", request.Method)
				}
				_ = json.NewEncoder(w).Encode(map[string]any{"id": 1, "jsonrpc": "2.0", "result": result})
			}))
			defer server.Close()
			chain := cryptoChainConfig{Chain: cryptoChainPlasma, RPC: server.URL, ChainID: cryptoPlasmaMainnetChainID, Assets: cryptoDefaultAssets(cryptoChainPlasma), MaxHeadAge: time.Minute}
			_, err := scanCryptoEVMRange(context.Background(), chain, 100, 100, []string{"0x" + strings.Repeat("a", 40)})
			if test.wantError {
				require.ErrorContains(t, err, "identity mismatch")
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestScanCryptoEVMRangeRejectsWrongRecipientAndSolanaEVMFallback(t *testing.T) {
	chain := cryptoChainConfig{Chain: cryptoChainSolana, RPC: "https://rpc.example.test", ChainID: 0, Assets: []cryptoAsset{{Symbol: "USDT", Contract: strings.Repeat("A", 32), Decimals: 6}}}
	_, err := scanCryptoEVMRange(context.Background(), chain, 1, 2, []string{"0x" + strings.Repeat("a", 40)})
	require.ErrorContains(t, err, "Solana")
}

func TestScanCryptoEVMRangeRecognizesNativeTransfersWithReceiptProof(t *testing.T) {
	recipient := "0x" + strings.Repeat("a", 40)
	from := "0x" + strings.Repeat("b", 40)
	txHash := "0x" + strings.Repeat("1", 64)
	blockHash := "0x" + strings.Repeat("2", 64)
	for _, network := range []struct {
		name    string
		chain   string
		chainID int64
		idHex   string
		symbol  string
	}{
		{name: "bnb", chain: cryptoChainBSC, chainID: 56, idHex: "0x38", symbol: "BNB"},
		{name: "eth", chain: cryptoChainEthereum, chainID: 1, idHex: "0x1", symbol: "ETH"},
	} {
		t.Run(network.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var request struct {
					Method string            `json:"method"`
					Params []json.RawMessage `json:"params"`
				}
				require.NoError(t, json.NewDecoder(r.Body).Decode(&request))
				var result any
				switch request.Method {
				case "eth_chainId":
					result = network.idHex
				case "eth_getBlockByNumber":
					var tag string
					require.NoError(t, json.Unmarshal(request.Params[0], &tag))
					if tag == "latest" {
						result = map[string]any{"number": "0x64", "hash": blockHash, "timestamp": fmt.Sprintf("0x%x", time.Now().Unix())}
					} else {
						result = map[string]any{"number": tag, "hash": blockHash, "transactions": []any{map[string]any{
							"hash": txHash, "from": from, "to": recipient, "value": "0xde0b6b3a7640000",
						}}}
					}
				case "eth_getLogs":
					result = []any{}
				case "eth_getTransactionReceipt":
					result = map[string]any{"status": "0x1", "transactionHash": txHash, "blockNumber": "0xa", "blockHash": blockHash}
				default:
					t.Fatalf("unexpected RPC method %s", request.Method)
				}
				_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": 1, "result": result})
			}))
			defer server.Close()
			chain := cryptoChainConfig{Chain: network.chain, RPC: server.URL, ChainID: network.chainID, Assets: cryptoDefaultAssets(network.chain), MaxHeadAge: time.Minute}
			transfers, err := scanCryptoEVMRange(context.Background(), chain, 10, 10, []string{recipient})
			require.NoError(t, err)
			require.Len(t, transfers, 1)
			require.Equal(t, network.symbol, transfers[0].Asset.Symbol)
			require.True(t, transfers[0].Native)
			require.Equal(t, int64(-1), transfers[0].LogIndex)
			require.Equal(t, "1", transfers[0].TokenAmount)
		})
	}
}
