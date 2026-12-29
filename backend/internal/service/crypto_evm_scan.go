package service

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"time"
)

const cryptoTransferTopic = "0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef"

type cryptoRPCClient struct {
	chain cryptoChainConfig
	pool  *cryptoRPCPool
}

type cryptoLog struct {
	Address         string   `json:"address"`
	Data            string   `json:"data"`
	TransactionHash string   `json:"transactionHash"`
	BlockNumber     string   `json:"blockNumber"`
	BlockHash       string   `json:"blockHash"`
	LogIndex        string   `json:"logIndex"`
	Topics          []string `json:"topics"`
	Removed         bool     `json:"removed"`
}

type cryptoTransfer struct {
	BlockTime   int64
	Evidence    *rpcObservation
	Chain       string
	TxHash      string
	LogIndex    int64
	BlockNumber int64
	BlockHash   string
	From        string
	To          string
	Asset       cryptoAsset
	RawAmount   *big.Int
	TokenAmount string
	Native      bool
}

func newCryptoRPCClient(chain cryptoChainConfig) *cryptoRPCClient {
	pool := chain.pool
	if pool == nil {
		pool = newCryptoPool(chain)
	}
	return &cryptoRPCClient{chain: chain, pool: pool}
}
func (r *cryptoRPCClient) call(ctx context.Context, method string, params []any, dest any) error {
	_, err := r.pool.call(ctx, method, params, dest, false)
	return err
}

func cryptoQuantity(value string) (int64, error) {
	if !strings.HasPrefix(value, "0x") || len(value) < 3 {
		return 0, errors.New("invalid RPC quantity")
	}
	result, err := strconv.ParseInt(value[2:], 16, 63)
	if err != nil {
		return 0, errors.New("invalid RPC quantity")
	}
	return result, nil
}

func (r *cryptoRPCClient) chainHead(ctx context.Context, tag string) (int64, error) {
	var chainID string
	if err := r.call(ctx, "eth_chainId", nil, &chainID); err != nil {
		return 0, err
	}
	actual, err := cryptoQuantity(chainID)
	if err != nil || actual != r.chain.ChainID || actual != cryptoChainID(r.chain.Chain) {
		return 0, fmt.Errorf("%s chain identity mismatch", r.chain.Chain)
	}
	var block struct {
		Number    string `json:"number"`
		Hash      string `json:"hash"`
		Timestamp string `json:"timestamp"`
	}
	if err := r.call(ctx, "eth_getBlockByNumber", []any{tag, false}, &block); err != nil {
		return 0, err
	}
	height, err := cryptoQuantity(block.Number)
	if err != nil || height < 1 || !cryptoHex(block.Hash, 32) {
		return 0, fmt.Errorf("%s invalid head", r.chain.Chain)
	}
	if tag == "latest" {
		if block.Timestamp == "" {
			return 0, fmt.Errorf("%s latest head timestamp unavailable", r.chain.Chain)
		}
		timestamp, tsErr := cryptoQuantity(block.Timestamp)
		if tsErr != nil || r.chain.MaxHeadAge <= 0 || time.Now().Unix()-timestamp > int64(r.chain.MaxHeadAge/time.Second) || timestamp-time.Now().Unix() > 30 {
			return 0, fmt.Errorf("%s stale head", r.chain.Chain)
		}
	}
	return height, nil
}

// The inclusion block is depth zero. An RPC finalized tag cannot substitute
// for the configured depth, and extra depth cannot bypass finality.
func (r *cryptoRPCClient) depositHeads(ctx context.Context) (latest, safe int64, err error) {
	latest, err = r.chainHead(ctx, "latest")
	if err != nil {
		return 0, 0, err
	}
	finalized, err := r.chainHead(ctx, "finalized")
	if err != nil {
		return 0, 0, err
	}
	if finalized > latest {
		return 0, 0, errors.New("finalized block exceeds latest head")
	}
	if r.chain.Confirmations >= uint64(latest) {
		return latest, 0, nil
	}
	return latest, min(finalized, latest-int64(r.chain.Confirmations)), nil
}

func cryptoAssetByContract(chain cryptoChainConfig, contract string) (cryptoAsset, bool) {
	for _, asset := range chain.Assets {
		if !asset.Native && strings.EqualFold(asset.Contract, contract) {
			return asset, true
		}
	}
	return cryptoAsset{}, false
}

func cryptoTopicAddress(topic string) (string, error) {
	if !cryptoHex(topic, 32) || !strings.HasPrefix(strings.ToLower(topic), "0x000000000000000000000000") {
		return "", errors.New("invalid indexed address")
	}
	return "0x" + strings.ToLower(topic[26:]), nil
}

func (r *cryptoRPCClient) scanLogs(ctx context.Context, from, to int64, recipients []string) ([]cryptoLog, error) {
	if from <= 0 || to < from || len(recipients) == 0 {
		return nil, nil
	}
	topics := make([]string, 0, len(recipients))
	for _, address := range recipients {
		if !cryptoHex(address, 20) {
			return nil, errors.New("invalid recipient address")
		}
		topics = append(topics, "0x000000000000000000000000"+strings.ToLower(address[2:]))
	}
	contracts := make([]string, 0)
	for _, asset := range r.chain.Assets {
		if !asset.Native {
			contracts = append(contracts, asset.Contract)
		}
	}
	if len(contracts) == 0 {
		return nil, nil
	}
	filter := map[string]any{"address": contracts, "fromBlock": fmt.Sprintf("0x%x", from), "toBlock": fmt.Sprintf("0x%x", to), "topics": []any{cryptoTransferTopic, nil, topics}}
	var logs []cryptoLog
	if err := r.call(ctx, "eth_getLogs", []any{filter}, &logs); err != nil {
		return nil, err
	}
	return logs, nil
}

func (r *cryptoRPCClient) scanNative(ctx context.Context, from, to int64, recipients []string) ([]cryptoTransfer, error) {
	var native cryptoAsset
	found := false
	for _, asset := range r.chain.Assets {
		if asset.Native {
			native, found = asset, true
			break
		}
	}
	if !found || to < from {
		return nil, nil
	}
	owners := make(map[string]struct{}, len(recipients))
	for _, address := range recipients {
		owners[strings.ToLower(address)] = struct{}{}
	}
	var out []cryptoTransfer
	for height := from; height <= to; height++ {
		var block struct {
			Number       string `json:"number"`
			Hash         string `json:"hash"`
			Transactions []struct {
				Hash  string `json:"hash"`
				From  string `json:"from"`
				To    string `json:"to"`
				Value string `json:"value"`
			} `json:"transactions"`
		}
		if err := r.call(ctx, "eth_getBlockByNumber", []any{fmt.Sprintf("0x%x", height), true}, &block); err != nil {
			return nil, err
		}
		if block.Number != fmt.Sprintf("0x%x", height) || !cryptoHex(block.Hash, 32) {
			return nil, errors.New("native scan returned invalid block identity")
		}
		for _, tx := range block.Transactions {
			to := strings.ToLower(tx.To)
			if _, ok := owners[to]; !ok || tx.To == "" || !cryptoHex(tx.Hash, 32) || !cryptoHex(tx.From, 20) || !strings.HasPrefix(tx.Value, "0x") {
				continue
			}
			raw, ok := new(big.Int).SetString(tx.Value[2:], 16)
			if !ok || raw.Sign() <= 0 {
				continue
			}
			var receipt struct {
				Status          string `json:"status"`
				TransactionHash string `json:"transactionHash"`
				BlockNumber     string `json:"blockNumber"`
				BlockHash       string `json:"blockHash"`
			}
			proofCtx, proof := rpcEvidence(ctx, "eth_getTransactionReceipt")
			if err := r.call(proofCtx, "eth_getTransactionReceipt", []any{tx.Hash}, &receipt); err != nil {
				return nil, err
			}
			if !strings.EqualFold(receipt.TransactionHash, tx.Hash) || receipt.BlockNumber != block.Number || !strings.EqualFold(receipt.BlockHash, block.Hash) {
				return nil, errors.New("native transfer receipt identity mismatch")
			}
			if receipt.Status == "0x0" {
				continue
			}
			if receipt.Status != "0x1" {
				return nil, errors.New("native transfer receipt status unavailable")
			}
			out = append(out, cryptoTransfer{Evidence: proof, Chain: r.chain.Chain, TxHash: strings.ToLower(tx.Hash), LogIndex: -1, BlockNumber: height, BlockHash: strings.ToLower(block.Hash), From: strings.ToLower(tx.From), To: to, Asset: native, RawAmount: raw, TokenAmount: formatCryptoAmount(raw, native.Decimals), Native: true})
		}
	}
	return out, nil
}

// A zero-value ERC-20 Transfer is valid but has no balance effect. Do
// not let it stall the scan cursor or hide a later payment in the batch.
func zeroCryptoTransfer(log cryptoLog) bool {
	return !log.Removed && len(log.Topics) == 3 && strings.EqualFold(log.Topics[0], cryptoTransferTopic) && log.Data == "0x"+strings.Repeat("0", 64)
}

func (r *cryptoRPCClient) verifyTransfer(ctx context.Context, log cryptoLog, recipientSet map[string]struct{}) (cryptoTransfer, error) {
	if log.Removed || len(log.Topics) != 3 || !strings.EqualFold(log.Topics[0], cryptoTransferTopic) || !cryptoHex(log.TransactionHash, 32) || !cryptoHex(log.BlockHash, 32) || !cryptoHex(log.Data, 32) {
		return cryptoTransfer{}, errors.New("invalid transfer log")
	}
	asset, ok := cryptoAssetByContract(r.chain, log.Address)
	if !ok {
		return cryptoTransfer{}, errors.New("asset contract is not configured")
	}
	from, err := cryptoTopicAddress(log.Topics[1])
	if err != nil {
		return cryptoTransfer{}, err
	}
	to, err := cryptoTopicAddress(log.Topics[2])
	if err != nil {
		return cryptoTransfer{}, err
	}
	if _, ok := recipientSet[strings.ToLower(to)]; !ok {
		return cryptoTransfer{}, errors.New("transfer recipient is not assigned")
	}
	block, err := cryptoQuantity(log.BlockNumber)
	if err != nil {
		return cryptoTransfer{}, err
	}
	index, err := cryptoQuantity(log.LogIndex)
	if err != nil {
		return cryptoTransfer{}, err
	}
	raw, ok := new(big.Int).SetString(log.Data[2:], 16)
	if !ok || raw.Sign() <= 0 {
		return cryptoTransfer{}, errors.New("invalid transfer amount")
	}
	var receipt struct {
		Status          string      `json:"status"`
		TransactionHash string      `json:"transactionHash"`
		BlockNumber     string      `json:"blockNumber"`
		BlockHash       string      `json:"blockHash"`
		Logs            []cryptoLog `json:"logs"`
	}
	proofCtx, proof := rpcEvidence(ctx, "eth_getTransactionReceipt")
	if err := r.call(proofCtx, "eth_getTransactionReceipt", []any{log.TransactionHash}, &receipt); err != nil {
		return cryptoTransfer{}, err
	}
	var canonical struct {
		Timestamp string `json:"timestamp"`
		Hash      string `json:"hash"`
		Number    string `json:"number"`
	}
	if err := r.call(ctx, "eth_getBlockByNumber", []any{log.BlockNumber, false}, &canonical); err != nil {
		return cryptoTransfer{}, err
	}
	if receipt.Status != "0x1" || !strings.EqualFold(receipt.TransactionHash, log.TransactionHash) || !strings.EqualFold(receipt.BlockHash, log.BlockHash) || receipt.BlockNumber != log.BlockNumber || !strings.EqualFold(canonical.Hash, log.BlockHash) || canonical.Number != log.BlockNumber {
		return cryptoTransfer{}, errors.New("receipt is not canonical or successful")
	}
	matched := false
	for _, candidate := range receipt.Logs {
		if !candidate.Removed && candidate.LogIndex == log.LogIndex && candidate.BlockNumber == log.BlockNumber && strings.EqualFold(candidate.Address, log.Address) && strings.EqualFold(candidate.Data, log.Data) && len(candidate.Topics) == 3 && strings.EqualFold(candidate.Topics[0], cryptoTransferTopic) && strings.EqualFold(candidate.Topics[1], log.Topics[1]) && strings.EqualFold(candidate.Topics[2], log.Topics[2]) && strings.EqualFold(candidate.BlockHash, log.BlockHash) && strings.EqualFold(candidate.TransactionHash, log.TransactionHash) {
			matched = true
			break
		}
	}
	if !matched {
		return cryptoTransfer{}, errors.New("receipt transfer log mismatch")
	}
	ts, _ := cryptoQuantity(canonical.Timestamp)
	return cryptoTransfer{BlockTime: ts, Evidence: proof, Chain: r.chain.Chain, TxHash: strings.ToLower(log.TransactionHash), LogIndex: index, BlockNumber: block, BlockHash: strings.ToLower(log.BlockHash), From: from, To: to, Asset: asset, RawAmount: raw, TokenAmount: formatCryptoAmount(raw, asset.Decimals)}, nil
}

func formatCryptoAmount(raw *big.Int, decimals int) string {
	if raw == nil {
		return "0"
	}
	digits := raw.String()
	if decimals <= 0 {
		return digits
	}
	for len(digits) <= decimals {
		digits = "0" + digits
	}
	whole := digits[:len(digits)-decimals]
	frac := strings.TrimRight(digits[len(digits)-decimals:], "0")
	if frac == "" {
		return whole
	}
	return whole + "." + frac
}

// scanCryptoEVMRange is deliberately side-effect free. Callers persist a
// transfer before advancing their chain cursor, making retries and process
// crashes safe. It is also used by the tx-hash verifier after recipient checks.
func scanCryptoEVMRange(ctx context.Context, chain cryptoChainConfig, from, to int64, recipients []string) ([]cryptoTransfer, error) {
	if chain.Chain == cryptoChainSolana {
		return nil, errors.New("network Solana: requires finalized signature scanning, not EVM logs")
	}
	rpc := newCryptoRPCClient(chain)
	head, err := rpc.chainHead(ctx, "latest")
	if err != nil {
		return nil, err
	}
	if to > head {
		return nil, errors.New("scan range exceeds verified chain head")
	}
	logs, err := rpc.scanLogs(ctx, from, to, recipients)
	if err != nil {
		return nil, err
	}
	set := make(map[string]struct{}, len(recipients))
	for _, address := range recipients {
		set[strings.ToLower(address)] = struct{}{}
	}
	transfers := make([]cryptoTransfer, 0, len(logs))
	for _, log := range logs {
		if zeroCryptoTransfer(log) {
			continue
		}
		transfer, verifyErr := rpc.verifyTransfer(ctx, log, set)
		if verifyErr != nil {
			return nil, verifyErr
		}
		transfers = append(transfers, transfer)
	}
	native, err := rpc.scanNative(ctx, from, to, recipients)
	if err != nil {
		return nil, err
	}
	transfers = append(transfers, native...)
	return transfers, nil
}

// cryptoEventIdentity is the only durable identity accepted for EVM token
// crediting. Log index matters because one tx may contain multiple transfers.
func cryptoEventIdentity(t cryptoTransfer) string {
	return strings.ToLower(t.Chain) + ":" + strings.ToLower(t.TxHash) + ":" + strconv.FormatInt(t.LogIndex, 10)
}
