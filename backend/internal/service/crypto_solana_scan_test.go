package service

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func newCryptoSolanaClient(url string) *cryptoSolanaClient {
	return solanaCryptoChain(cryptoChainConfig{RPC: url, Chain: cryptoChainSolana})
}

func (client *cryptoSolanaClient) scanOwner(ctx context.Context, chain cryptoChainConfig, owner string, after, finalized uint64) ([]cryptoTransfer, error) {
	var transfers []cryptoTransfer
	done, err := client.scanOwnerPage(ctx, chain.Assets, owner, int64(after)+1, int64(finalized), map[string]solanaCheckpoint{}, func() error { return nil }, func(t cryptoTransfer) error {
		transfers = append(transfers, t)
		return nil
	})
	if err == nil && !done {
		return nil, errors.New("unexpected second page")
	}
	return transfers, err
}

func TestCryptoSolanaScanUsesFinalizedOwnerAndCanonicalATAProof(t *testing.T) {
	owner := "So11111111111111111111111111111111111111112"
	assets := cryptoDefaultAssets(cryptoChainSolana)
	var usdt cryptoAsset
	for _, asset := range assets {
		if asset.Symbol == "USDT" {
			usdt = asset
		}
	}
	ata, err := cryptoSolanaATA(owner, usdt.Contract)
	require.NoError(t, err)
	signature := strings.Repeat("1", 64)
	blockHash := owner
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Method string            `json:"method"`
			Params []json.RawMessage `json:"params"`
		}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&request))
		var result any
		switch request.Method {
		case "getGenesisHash":
			result = cryptoSolanaMainnetGenesis
		case "getSlot":
			result = 10
		case "getBlockTime":
			result = time.Now().Unix()
		case "getSignaturesForAddress":
			var account string
			require.NoError(t, json.Unmarshal(request.Params[0], &account))
			result = []any{}
			if account == ata {
				result = []any{map[string]any{"signature": signature, "slot": 10, "err": nil}}
			}
		case "getTransaction":
			result = map[string]any{
				"slot": 10,
				"meta": map[string]any{
					"err":               nil,
					"preTokenBalances":  []any{},
					"postTokenBalances": []any{map[string]any{"accountIndex": 0, "mint": usdt.Contract, "owner": owner, "uiTokenAmount": map[string]any{"amount": "1234567"}}},
					"preBalances":       []uint64{100, 200}, "postBalances": []uint64{100, 200},
				},
				"transaction": map[string]any{
					"signatures": []string{signature},
					"message":    map[string]any{"accountKeys": []any{map[string]any{"pubkey": ata, "signer": false}, map[string]any{"pubkey": owner, "signer": false}}},
				},
			}
		case "getBlock":
			result = map[string]any{"blockhash": blockHash}
		default:
			t.Fatalf("unexpected Solana RPC method %s", request.Method)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": 1, "result": result})
	}))
	defer server.Close()

	client := newCryptoSolanaClient(server.URL)
	chain := cryptoChainConfig{Chain: cryptoChainSolana, RPC: server.URL, Assets: assets}
	transfers, err := client.scanOwner(context.Background(), chain, owner, 0, 10)
	require.NoError(t, err)
	require.Len(t, transfers, 1)
	require.Equal(t, usdt.Symbol, transfers[0].Asset.Symbol)
	require.Equal(t, "1.234567", transfers[0].TokenAmount)
	require.Equal(t, int64(1), transfers[0].LogIndex)
	require.Equal(t, signature, transfers[0].TxHash)
	require.Equal(t, blockHash, transfers[0].BlockHash)
}

func TestCryptoSolanaScanSeparatesOwnersAcrossCursorAndSameSlot(t *testing.T) {
	assets := cryptoDefaultAssets(cryptoChainSolana)
	var usdt cryptoAsset
	for _, asset := range assets {
		if asset.Symbol == "USDT" {
			usdt = asset
		}
	}
	ownerA := "68QyivHD2vVHhTtVNeKHNJJg3qaTHsQTNatXwLDLr2C7"
	ownerB := "BJWo68Eon59ic1XFY26MuTwGLLvu2HeocAoLJpYfDfiD"
	ataA, err := cryptoSolanaATA(ownerA, usdt.Contract)
	require.NoError(t, err)
	ataB, err := cryptoSolanaATA(ownerB, usdt.Contract)
	require.NoError(t, err)
	signatureA := strings.Repeat("1", 64)
	signatureB := strings.Repeat("2", 64)
	blockHash := ownerA
	currentSlot := uint64(20)
	deposits := map[string]struct {
		signature string
		owner     string
		ata       string
		slot      uint64
	}{
		ataA: {signature: signatureA, owner: ownerA, ata: ataA, slot: 20},
		ataB: {signature: signatureB, owner: ownerB, ata: ataB, slot: 20},
	}
	bySignature := map[string]struct {
		signature string
		owner     string
		ata       string
		slot      uint64
	}{signatureA: deposits[ataA], signatureB: deposits[ataB]}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Method string            `json:"method"`
			Params []json.RawMessage `json:"params"`
		}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&request))
		var result any
		switch request.Method {
		case "getGenesisHash":
			result = cryptoSolanaMainnetGenesis
		case "getSlot":
			result = currentSlot
		case "getBlockTime":
			result = time.Now().Unix()
		case "getSignaturesForAddress":
			var account string
			require.NoError(t, json.Unmarshal(request.Params[0], &account))
			result = []any{}
			for _, deposit := range deposits {
				if deposit.ata == account && deposit.slot <= currentSlot {
					result = []any{map[string]any{"signature": deposit.signature, "slot": deposit.slot, "err": nil}}
				}
			}
		case "getTransaction":
			var signature string
			require.NoError(t, json.Unmarshal(request.Params[0], &signature))
			deposit, ok := bySignature[signature]
			if !ok || deposit.slot > currentSlot {
				result = nil
				break
			}
			result = map[string]any{
				"slot": deposit.slot,
				"meta": map[string]any{
					"err":              nil,
					"preTokenBalances": []any{},
					"postTokenBalances": []any{map[string]any{
						"accountIndex":  0,
						"mint":          usdt.Contract,
						"owner":         deposit.owner,
						"uiTokenAmount": map[string]any{"amount": "10000000"},
					}},
				},
				"transaction": map[string]any{
					"signatures": []string{deposit.signature},
					"message": map[string]any{"accountKeys": []any{
						map[string]any{"pubkey": deposit.ata, "signer": false},
						map[string]any{"pubkey": deposit.owner, "signer": false},
					}},
				},
			}
		case "getBlock":
			result = map[string]any{"blockhash": blockHash}
		default:
			t.Fatalf("unexpected Solana RPC method %s", request.Method)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": 1, "result": result})
	}))
	defer server.Close()

	client := newCryptoSolanaClient(server.URL)
	first, err := client.scanOwner(context.Background(), cryptoChainConfig{Chain: cryptoChainSolana, RPC: server.URL, Assets: assets}, ownerA, 19, currentSlot)
	require.NoError(t, err)
	require.Len(t, first, 1)
	require.Equal(t, signatureA, first[0].TxHash)
	require.Equal(t, ownerA, first[0].To)
	second, err := client.scanOwner(context.Background(), cryptoChainConfig{Chain: cryptoChainSolana, RPC: server.URL, Assets: assets}, ownerB, 19, currentSlot)
	require.NoError(t, err)
	require.Len(t, second, 1)
	require.Equal(t, signatureB, second[0].TxHash)
	require.Equal(t, ownerB, second[0].To)

	currentSlot = 21
	deposits[ataB] = struct {
		signature string
		owner     string
		ata       string
		slot      uint64
	}{signature: strings.Repeat("3", 64), owner: ownerB, ata: ataB, slot: 21}
	bySignature[deposits[ataB].signature] = deposits[ataB]
	late, err := client.scanOwner(context.Background(), cryptoChainConfig{Chain: cryptoChainSolana, RPC: server.URL, Assets: assets}, ownerB, 20, currentSlot)
	require.NoError(t, err)
	require.Len(t, late, 1, "a finalized transfer arriving after the prior cursor must be visible")
	require.Equal(t, deposits[ataB].signature, late[0].TxHash)
}

func TestCryptoSolanaRejectsWrongGenesisIdentity(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": 1, "result": "not-mainnet"})
	}))
	defer server.Close()
	_, err := newCryptoSolanaClient(server.URL).finalizedSlot(context.Background())
	require.ErrorContains(t, err, "genesis identity mismatch")
}

func TestCryptoSolanaRejectsStaleFinalizedHead(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Method string `json:"method"`
		}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&request))
		var result any
		switch request.Method {
		case "getGenesisHash":
			result = cryptoSolanaMainnetGenesis
		case "getSlot":
			result = 10
		case "getBlockTime":
			result = time.Now().Add(-time.Hour).Unix()
		default:
			t.Fatalf("unexpected Solana RPC method %s", request.Method)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": 1, "result": result})
	}))
	defer server.Close()
	_, err := newCryptoSolanaClient(server.URL).finalizedSlotFresh(context.Background(), time.Minute)
	require.ErrorContains(t, err, "stale")
}

func TestCryptoSolanaNativeDepositRequiresUnsignedReceiverDelta(t *testing.T) {
	owner := "So11111111111111111111111111111111111111112"
	signature := strings.Repeat("1", 64)
	asset := cryptoAsset{Symbol: "SOL", Native: true, Decimals: 9}
	for _, test := range []struct {
		name   string
		signer bool
		want   bool
	}{
		{name: "external funding", want: true},
		{name: "deposit address signed sweep", signer: true, want: false},
	} {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": 1, "result": map[string]any{
					"slot": 10,
					"meta": map[string]any{"err": nil, "preBalances": []uint64{100, 200}, "postBalances": []uint64{100, 1_000_000_200}},
					"transaction": map[string]any{
						"signatures": []string{signature},
						"message": map[string]any{"accountKeys": []any{
							map[string]any{"pubkey": "Vote111111111111111111111111111111111111111", "signer": false},
							map[string]any{"pubkey": owner, "signer": test.signer},
						}},
					},
				}})
			}))
			defer server.Close()
			transfer, err := newCryptoSolanaClient(server.URL).nativeTransactionDeposit(context.Background(), signature, 10, owner, owner, asset)
			require.NoError(t, err)
			if test.want {
				require.NotNil(t, transfer)
				require.Equal(t, "1", transfer.TokenAmount)
				require.Equal(t, int64(10), transfer.LogIndex)
			} else {
				require.Nil(t, transfer)
			}
		})
	}
}

func TestCryptoSolanaRequiresExplicitSuccess(t *testing.T) {
	const owner = "So11111111111111111111111111111111111111112"
	sig := strings.Repeat("1", 64)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"id": 1, "result": map[string]any{
			"slot": 10, "meta": map[string]any{"preBalances": []uint64{100}, "postBalances": []uint64{200}},
			"transaction": map[string]any{"signatures": []string{sig}, "message": map[string]any{"accountKeys": []string{owner}}},
		}})
	}))
	defer server.Close()
	c := newCryptoSolanaClient(server.URL)
	ctx := context.Background()
	_, err := c.nativeTransactionDeposit(ctx, sig, 10, owner, owner, cryptoAsset{Native: true})
	require.Error(t, err)
	_, err = c.transactionDeposit(ctx, sig, 10, owner, owner, cryptoAsset{}, owner)
	require.Error(t, err)
	_, _, err = solanaSweepProof(ctx, c, sig, 10)
	require.ErrorIs(t, err, errSweepUnproven)
}
