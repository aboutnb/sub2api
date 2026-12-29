package service

import (
	"context"
	"errors"
	"math/big"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"github.com/Wei-Shaw/sub2api/internal/cryptowallet"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/crypto"
)

var errForwarderSource = errors.New("unverified EVM sweep source")

// Look up the exact address, never the user's current assignment. Unpinned
// old hubs must not be signed for or treated as deposit private keys.
func (s *PaymentService) sweepForwarder(ctx context.Context, job cryptoSweepJob) (*forwarderPin, error) {
	rows, err := s.entClient.QueryContext(ctx, `SELECT forwarder_hub,forwarder_init_hash FROM crypto_deposit_addresses
 WHERE user_id=$1 AND chain=$2 AND address=$3 AND derivation_index=$4`, job.UserID, job.Chain, job.SourceAddress, job.DerivationIndex)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		if err = rows.Err(); err != nil {
			return nil, err
		}
		return nil, errForwarderSource
	}
	var hub, initHash string
	if err = rows.Scan(&hub, &initHash); err != nil {
		return nil, err
	}
	if hub == "" {
		return nil, nil
	}
	policy, err := loadForwarderPolicy()
	pin := policy.lookup(hub, initHash)
	if err != nil || pin == nil || !strings.EqualFold(pin.address(job.DerivationIndex).Hex(), job.SourceAddress) {
		return nil, errForwarderSource
	}
	return pin, nil
}

// Only Plasma lacks a gas/USDT market in the supported upstream mapping.
// A transient price failure on a priced chain must not bypass the ratio.
func (s *PaymentService) forwarderGasUSD(ctx context.Context, chain string) (decimal.Decimal, error) {
	var symbol string
	switch chain {
	case cryptoChainBSC:
		symbol = "BNB"
	case cryptoChainEthereum:
		symbol = "ETH"
	case cryptoChainSolana:
		symbol = "SOL"
	case cryptoChainPolygon:
		symbol = "POL"
	case cryptoChainPlasma:
		return decimal.Zero, nil
	default:
		return decimal.Zero, errCryptoPrice
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	q, err := s.cryptoConfigService.prices.quote(ctx, symbol, cryptoQuoteTTL)
	return q.rate, err
}

// Kedaya's planner uses a 300k default estimate plus 25%. Recheck the
// actual estimate and price immediately before signing a new transaction.
func (s *PaymentService) forwarderPlanMinimum(ctx context.Context, chain cryptoChainConfig, cfg CryptoSweepAdminNetwork) (decimal.Decimal, decimal.Decimal, bool) {
	minimum, err := forwarderMinimum(cfg.SweepMinPerAddress)
	if err != nil {
		return decimal.Zero, decimal.Zero, false
	}
	price, err := cryptoSweepGasPrice(ctx, newCryptoRPCClient(chain))
	if err != nil {
		return decimal.Zero, decimal.Zero, false
	}
	fee := new(big.Int).Mul(price, big.NewInt(375_000))
	cap, ok := parseCryptoSweepPositiveInteger(cfg.MaxGasFeeWei)
	if !ok || fee.Cmp(cap) > 0 {
		return decimal.Zero, decimal.Zero, false
	}
	gasUSD, err := s.forwarderGasUSD(ctx, chain.Chain)
	if err != nil {
		return decimal.Zero, decimal.Zero, false
	}
	return decimal.Max(minimum, forwarderBreakEven(fee, gasUSD)), gasUSD, true
}

func forwarderBreakEven(fee *big.Int, nativeUSD decimal.Decimal) decimal.Decimal {
	return decimal.NewFromBigInt(fee, -18).Mul(nativeUSD).Mul(decimal.NewFromInt(4))
}

// Compare exact amounts in USD. Stablecoins are at parity; fee is in wei.
func forwarderWorthSweeping(asset cryptoAsset, amount, fee *big.Int, nativeUSD, minimum decimal.Decimal) bool {
	if amount == nil || amount.Sign() <= 0 || fee == nil || fee.Sign() <= 0 || nativeUSD.IsNegative() {
		return false
	}
	usd := decimal.NewFromBigInt(amount, -int32(asset.Decimals))
	if asset.Native {
		usd = usd.Mul(nativeUSD)
	}
	return usd.GreaterThanOrEqual(decimal.Max(decimal.NewFromInt(1), minimum, forwarderBreakEven(fee, nativeUSD)))
}

func (s *PaymentService) processForwarderSweep(ctx context.Context, rpc *cryptoRPCClient, cfg CryptoSweepAdminNetwork, job cryptoSweepJob, pin forwarderPin) (bool, error) {
	chain := rpc.chain
	review := func(reason string) (bool, error) { return false, s.markCryptoSweepReview(ctx, job.ID, reason) }
	if !strings.EqualFold(pin.destination(job.Chain, cfg.ApprovedTarget), job.DestinationAddress) || job.GasTxHash != "" {
		return review("forwarder_wallet_mismatch")
	}
	allowed := false
	for _, a := range chain.Assets {
		if a.Symbol == job.Asset.Symbol && a.Native == job.Asset.Native && a.Contract == job.Asset.Contract && a.Decimals == job.Asset.Decimals {
			allowed = true
			break
		}
	}
	if !allowed {
		return review("forwarder_asset_mismatch")
	}
	wallet, err := s.cryptoConfigService.WalletStatus(ctx)
	if err != nil {
		return false, err
	}
	if err = pin.verify(ctx, rpc, wallet, []cryptoAsset{job.Asset}); err != nil {
		// A pending operator nonce must remain reserved. Do not replay to
		// a hub while its code, operator or treasury is unverified.
		if job.SweepTxHash != "" {
			return true, err
		}
		return review("forwarder_verification_failed")
	}
	if job.SweepTxHash != "" {
		return s.reconcileSweepReceipt(ctx, rpc, chain, job, false, &pin)
	}
	source := pin.address(job.DerivationIndex)
	salt := forwarderSalt(job.DerivationIndex)
	var balance *big.Int
	var data []byte
	if job.Asset.Native {
		data = forwarderCall("sweepNative(bytes32)", salt)
		balance, err = cryptoSweepNativeBalance(ctx, rpc, source)
	} else {
		data = forwarderCall("sweepERC20(bytes32,address)", salt, abiAddress(common.HexToAddress(job.Asset.Contract)))
		balance, err = cryptoSweepTokenBalance(ctx, rpc, job.Asset.Contract, source)
	}
	if err != nil {
		return false, err
	}
	if balance.Sign() <= 0 || balance.BitLen() > 256 {
		return review("forwarder_balance_unavailable")
	}
	operator := common.HexToAddress(wallet.OperatorEVMAddress)
	var estimate string
	args := map[string]string{"from": operator.Hex(), "to": pin.Hub.Hex(), "value": "0x0", "data": hexutil.Encode(data)}
	if err = rpc.call(ctx, "eth_estimateGas", []any{args, "latest"}, &estimate); err != nil {
		return false, err
	}
	limit, err := cryptoSweepParseGasLimit(estimate)
	if err != nil || limit > 1_500_000 {
		return review("gas_estimate_invalid")
	}
	limit = min(uint64(1_500_000), limit+limit/4)
	if limit < 120_000 {
		limit = 120_000
	}
	price, err := cryptoSweepGasPrice(ctx, rpc)
	if err != nil {
		return false, err
	}
	fee := new(big.Int).Mul(new(big.Int).SetUint64(limit), price)
	maxFee, ok := parseCryptoSweepPositiveInteger(cfg.MaxGasFeeWei)
	if !ok || fee.Cmp(maxFee) > 0 {
		return review("gas_fee_limit_exceeded")
	}
	minimum, err := forwarderMinimum(cfg.SweepMinPerAddress)
	if err != nil {
		return false, err
	}
	gasUSD, err := s.forwarderGasUSD(ctx, chain.Chain)
	if err != nil || !forwarderWorthSweeping(job.Asset, balance, fee, gasUSD, minimum) {
		// Retry a still-unsigned batch after the balance grows or fees fall.
		_, err = s.entClient.ExecContext(ctx, `UPDATE crypto_sweep_jobs SET last_error='forwarder_economics_deferred',updated_at=NOW()
            WHERE id=$1 AND status='queued' AND sweep_tx_hash=''`, job.ID)
		return false, err
	}
	available, err := cryptoSweepNativeBalance(ctx, rpc, operator)
	if err != nil {
		return false, err
	}
	if available.Cmp(fee) < 0 {
		return review("forwarder_operator_underfunded")
	}
	nonce, err := cryptoSweepNonce(ctx, rpc, operator)
	if err != nil {
		return false, err
	}
	key, signer, err := forwarderOperatorKey()
	if err != nil {
		return false, err
	}
	defer cryptowallet.ClearEVMKey(key)
	if signer != operator {
		return review("forwarder_operator_mismatch")
	}
	raw, hash, err := signCryptoSweepTransaction(key, chain.ChainID, nonce, pin.Hub, new(big.Int), data, limit, price)
	if err != nil {
		return false, err
	}
	cipher, err := payment.SealSecret(raw, s.cryptoConfigService.key)
	if err != nil {
		return false, err
	}

	// Reserve the whole flush atomically. Do not sweep uncredited dust,
	// provisional funds, reviewed deposits or jobs outside their daily limit.
	result, err := s.entClient.ExecContext(ctx, `WITH batch AS (
 SELECT j.id,j.raw_amount FROM crypto_sweep_jobs j
 JOIN crypto_deposits d ON d.chain=j.chain AND d.tx_hash=j.deposit_tx_hash AND d.log_index=j.deposit_log_index
 JOIN payment_orders o ON o.id=d.order_id AND o.user_id=d.user_id AND o.provider_key='crypto_chain_deposit' AND o.status='COMPLETED'
 WHERE j.chain=$1 AND j.user_id=$2 AND j.source_address=$3 AND j.asset_contract=$4
 AND j.asset_symbol=$5 AND j.destination_address=$6 AND j.derivation_index=$7 AND j.asset_decimals=$8
 AND j.status='queued' AND j.sweep_tx_hash='' AND j.gas_tx_hash='' AND j.forwarder_batch IS NULL
 AND d.user_id=j.user_id AND d.to_address=j.source_address AND d.raw_amount=j.raw_amount
 AND d.asset_contract=j.asset_contract AND d.asset_symbol=j.asset_symbol AND d.asset_decimals=j.asset_decimals
 AND d.status='credited' AND NOT d.provisional FOR UPDATE OF j,d
 ) UPDATE crypto_sweep_jobs SET status='sweep_pending',forwarder_batch=$9,sweep_tx_hash=$10,
 sweep_raw_tx_ciphertext=CASE WHEN id=$9 THEN $11 ELSE '' END,sweep_nonce=$12,last_error='',updated_at=NOW()
 WHERE id IN (SELECT id FROM batch) AND EXISTS (SELECT 1 FROM batch WHERE id=$9)
 AND (SELECT sum(raw_amount) FROM batch)=$13::numeric`,
		job.Chain, job.UserID, job.SourceAddress, job.Asset.Contract, job.Asset.Symbol, job.DestinationAddress,
		job.DerivationIndex, job.Asset.Decimals, job.ID, hash, cipher, int64(nonce), balance.String())
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	if n == 0 {
		return review("forwarder_unreconciled_balance")
	}
	return true, s.broadcastCryptoSweepRawTx(ctx, rpc, job.ID, false, hash, cipher, 0)
}

func (s *PaymentService) verifyForwarderReceipt(ctx context.Context, job cryptoSweepJob, pin forwarderPin, receipt *cryptoSweepReceipt) (bool, error) {
	rows, err := s.entClient.QueryContext(ctx, `SELECT COALESCE(sum(raw_amount),0)::text FROM crypto_sweep_jobs
 WHERE forwarder_batch=$1 AND chain=$2 AND sweep_tx_hash=$3 AND status IN ('sweep_pending','review','swept')`, job.ID, job.Chain, job.SweepTxHash)
	if err != nil {
		return false, err
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		return false, rows.Err()
	}
	var total string
	if err = rows.Scan(&total); err != nil {
		return false, err
	}
	amount, ok := new(big.Int).SetString(total, 10)
	if !ok || amount.Sign() <= 0 || amount.BitLen() > 256 {
		return false, nil
	}
	job.SweepTxHash = receipt.TransactionHash
	return matchesForwarderEvent(job, pin, receipt, amount), nil
}

func matchesForwarderEvent(job cryptoSweepJob, pin forwarderPin, receipt *cryptoSweepReceipt, amount *big.Int) bool {
	treasury := abiAddress(common.HexToAddress(job.DestinationAddress))
	source := abiAddress(pin.address(job.DerivationIndex))
	salt := forwarderSalt(job.DerivationIndex)
	token := abiAddress(common.HexToAddress(job.Asset.Contract))
	signature := "DepositSweptERC20(bytes32,address,address,address,uint256)"
	indexed := token
	data := treasury.Hex() + common.BigToHash(amount).Hex()[2:]
	if job.Asset.Native {
		signature = "DepositSweptNative(bytes32,address,address,uint256)"
		indexed = treasury
		data = common.BigToHash(amount).Hex()
	}
	topic := crypto.Keccak256Hash([]byte(signature)).Hex()
	for _, log := range receipt.Logs {
		if !log.Removed && len(log.Topics) == 4 && strings.EqualFold(log.Address, pin.Hub.Hex()) &&
			strings.EqualFold(log.TransactionHash, job.SweepTxHash) && strings.EqualFold(log.BlockHash, receipt.BlockHash) &&
			strings.EqualFold(log.Topics[0], topic) && strings.EqualFold(log.Topics[1], salt.Hex()) &&
			strings.EqualFold(log.Topics[2], source.Hex()) && strings.EqualFold(log.Topics[3], indexed.Hex()) &&
			strings.EqualFold(log.Data, data) {
			return true
		}
	}
	return false
}
