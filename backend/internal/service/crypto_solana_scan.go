package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"time"

	solanago "github.com/gagliardetto/solana-go"
)

const cryptoSolanaMainnetGenesis = "5eykt4UsFv8P8NJdTREpY1vzqKqZKvdpKuc147dw2p"

type cryptoSolanaClient struct{ pool *cryptoRPCPool }

func solanaCryptoChain(chain cryptoChainConfig) *cryptoSolanaClient {
	pool := chain.pool
	if pool == nil {
		pool = newCryptoPool(chain)
	}
	return &cryptoSolanaClient{pool: pool}
}
func (c *cryptoSolanaClient) call(ctx context.Context, method string, params []any, dest any) error {
	_, err := c.pool.call(ctx, method, params, dest, false)
	return err
}

func (c *cryptoSolanaClient) finalizedSlot(ctx context.Context) (uint64, error) {
	var genesis string
	if err := c.call(ctx, "getGenesisHash", nil, &genesis); err != nil {
		return 0, err
	}
	if genesis != cryptoSolanaMainnetGenesis {
		return 0, errors.New("network Solana: genesis identity mismatch")
	}
	var slot uint64
	if err := c.call(ctx, "getSlot", []any{map[string]any{"commitment": "finalized"}}, &slot); err != nil {
		return 0, err
	}
	if slot == 0 {
		return 0, errors.New("network Solana: finalized slot is empty")
	}
	return slot, nil
}

func (c *cryptoSolanaClient) finalizedSlotFresh(ctx context.Context, maxAge time.Duration) (uint64, error) {
	if maxAge <= 0 {
		return 0, errors.New("network Solana: maximum head age is not configured")
	}
	slot, err := c.finalizedSlot(ctx)
	if err != nil {
		return 0, err
	}
	var blockTime *int64
	if err := c.call(ctx, "getBlockTime", []any{slot}, &blockTime); err != nil {
		return 0, err
	}
	if blockTime == nil {
		return 0, errors.New("network Solana: finalized head time is unavailable")
	}
	now := time.Now().Unix()
	if now-*blockTime > int64(maxAge/time.Second) || *blockTime-now > 30 {
		return 0, errors.New("network Solana: finalized head is stale")
	}
	return slot, nil
}

func cryptoSolanaATA(owner, mint string) (string, error) {
	ownerKey, err := solanago.PublicKeyFromBase58(owner)
	if err != nil || ownerKey.IsZero() {
		return "", errors.New("invalid Solana owner")
	}
	mintKey, err := solanago.PublicKeyFromBase58(mint)
	if err != nil || mintKey.IsZero() {
		return "", errors.New("invalid Solana mint")
	}
	ata, _, err := solanago.FindAssociatedTokenAddress(ownerKey, mintKey)
	if err != nil {
		return "", err
	}
	return ata.String(), nil
}

type cryptoSolanaSignature struct {
	Signature string          `json:"signature"`
	Slot      uint64          `json:"slot"`
	Err       json.RawMessage `json:"err"`
}
type cryptoSolanaTokenBalance struct {
	AccountIndex  int    `json:"accountIndex"`
	Mint          string `json:"mint"`
	Owner         string `json:"owner"`
	UiTokenAmount struct {
		Amount string `json:"amount"`
	} `json:"uiTokenAmount"`
}

func (c *cryptoSolanaClient) nativeTransactionDeposit(ctx context.Context, signature string, slot uint64, owner, blockHash string, asset cryptoAsset) (*cryptoTransfer, error) {
	var result struct {
		Slot uint64 `json:"slot"`
		Meta *struct {
			Err  json.RawMessage `json:"err"`
			Pre  []uint64        `json:"preBalances"`
			Post []uint64        `json:"postBalances"`
		} `json:"meta"`
		Transaction struct {
			Signatures []string `json:"signatures"`
			Message    struct {
				AccountKeys []json.RawMessage `json:"accountKeys"`
			} `json:"message"`
		} `json:"transaction"`
	}
	proofCtx, proof := rpcEvidence(ctx, "getTransaction")
	if err := c.call(proofCtx, "getTransaction", []any{signature, map[string]any{"commitment": "finalized", "encoding": "jsonParsed", "maxSupportedTransactionVersion": 1}}, &result); err != nil {
		return nil, err
	}
	if result.Meta == nil || string(result.Meta.Err) != "null" || result.Slot != slot || len(result.Transaction.Signatures) == 0 || result.Transaction.Signatures[0] != signature {
		return nil, errors.New("network Solana: transaction is not finalized")
	}
	index := -1
	for i, raw := range result.Transaction.Message.AccountKeys {
		var key string
		if json.Unmarshal(raw, &key) == nil {
			if key == owner {
				index = i
				break
			}
			continue
		}
		var item struct {
			Pubkey string `json:"pubkey"`
			Signer bool   `json:"signer"`
		}
		if json.Unmarshal(raw, &item) == nil && item.Pubkey == owner {
			if item.Signer {
				return nil, nil
			}
			index = i
			break
		}
	}
	if index < 0 || index >= len(result.Meta.Pre) || index >= len(result.Meta.Post) || result.Meta.Post[index] <= result.Meta.Pre[index] {
		return nil, nil
	}
	delta := new(big.Int).SetUint64(result.Meta.Post[index] - result.Meta.Pre[index])
	return &cryptoTransfer{Evidence: proof, Chain: cryptoChainSolana, TxHash: signature, LogIndex: int64(index * 10), BlockNumber: int64(slot), BlockHash: blockHash, To: owner, Asset: asset, RawAmount: delta, TokenAmount: formatCryptoAmount(delta, asset.Decimals), Native: true}, nil
}

func (c *cryptoSolanaClient) watchedATAs(ctx context.Context, owner string, assets []cryptoAsset) (map[string]cryptoAsset, error) {
	out := map[string]cryptoAsset{}
	for _, asset := range assets {
		if asset.Native {
			continue
		}
		ata, err := cryptoSolanaATA(owner, asset.Contract)
		if err != nil {
			return nil, err
		}
		// Querying the deterministic ATA address works even if the token account
		// was closed after an earlier deposit; balance polling alone would lose
		// that finalized signature history.
		out[ata] = asset
	}
	return out, nil
}

func (c *cryptoSolanaClient) transactionDeposit(ctx context.Context, signature string, slot uint64, owner string, ata string, asset cryptoAsset, blockHash string) (*cryptoTransfer, error) {
	var result struct {
		Slot uint64 `json:"slot"`
		Meta *struct {
			Err  json.RawMessage            `json:"err"`
			Pre  []cryptoSolanaTokenBalance `json:"preTokenBalances"`
			Post []cryptoSolanaTokenBalance `json:"postTokenBalances"`
		} `json:"meta"`
		Transaction struct {
			Signatures []string `json:"signatures"`
			Message    struct {
				AccountKeys []json.RawMessage `json:"accountKeys"`
			} `json:"message"`
		} `json:"transaction"`
	}
	proofCtx, proof := rpcEvidence(ctx, "getTransaction")
	if err := c.call(proofCtx, "getTransaction", []any{signature, map[string]any{"commitment": "finalized", "encoding": "jsonParsed", "maxSupportedTransactionVersion": 1}}, &result); err != nil {
		return nil, err
	}
	if result.Meta == nil || string(result.Meta.Err) != "null" || result.Slot != slot || len(result.Transaction.Signatures) == 0 || result.Transaction.Signatures[0] != signature {
		return nil, errors.New("network Solana: transaction is not successful and finalized")
	}
	pubkeys := make([]string, len(result.Transaction.Message.AccountKeys))
	for i, raw := range result.Transaction.Message.AccountKeys {
		var text string
		if json.Unmarshal(raw, &text) == nil {
			pubkeys[i] = text
			continue
		}
		var entry struct {
			Pubkey string `json:"pubkey"`
		}
		if json.Unmarshal(raw, &entry) != nil {
			return nil, errors.New("network Solana: account key is invalid")
		}
		pubkeys[i] = entry.Pubkey
	}
	var before, after big.Int
	found := false
	for _, balance := range result.Meta.Pre {
		if balance.Mint == asset.Contract && balance.Owner == owner && balance.AccountIndex >= 0 && balance.AccountIndex < len(pubkeys) && pubkeys[balance.AccountIndex] == ata {
			if _, ok := before.SetString(balance.UiTokenAmount.Amount, 10); !ok {
				return nil, errors.New("network Solana: pre-token amount invalid")
			}
			found = true
		}
	}
	for _, balance := range result.Meta.Post {
		if balance.Mint == asset.Contract && balance.Owner == owner && balance.AccountIndex >= 0 && balance.AccountIndex < len(pubkeys) && pubkeys[balance.AccountIndex] == ata {
			if _, ok := after.SetString(balance.UiTokenAmount.Amount, 10); !ok {
				return nil, errors.New("network Solana: post-token amount invalid")
			}
			found = true
		}
	}
	if !found {
		return nil, nil
	}
	delta := new(big.Int).Sub(&after, &before)
	if delta.Sign() <= 0 {
		return nil, nil
	}
	index := int64(0)
	for i, key := range pubkeys {
		if key == ata {
			index = int64(i*10 + 1)
			break
		}
	}
	return &cryptoTransfer{Evidence: proof, Chain: cryptoChainSolana, TxHash: signature, LogIndex: index, BlockNumber: int64(slot), BlockHash: blockHash, From: "", To: owner, Asset: asset, RawAmount: delta, TokenAmount: formatCryptoAmount(delta, asset.Decimals)}, nil
}

func solanaChainError(err error) error { return fmt.Errorf("scan Solana: %w", err) }
