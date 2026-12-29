package service

import (
	"context"
	"crypto/ecdsa"
	"errors"
	"math/big"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/cryptowallet"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

func (s *PaymentService) sweepSibling(ctx context.Context, id int64, gas bool, original string) (string, string, error) {
	rows, err := s.entClient.QueryContext(ctx, `SELECT sibling_hash,raw_ciphertext FROM crypto_sweep_reprices WHERE job_id=$1 AND is_gas=$2 AND original_hash=$3`, id, gas, original)
	if err != nil {
		return "", "", err
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		return "", "", rows.Err()
	}
	var hash, cipher string
	err = rows.Scan(&hash, &cipher)
	return hash, cipher, err
}

// A stale quote can strand a signed legacy tx. Reprice at most once; never
// allocate another nonce, change a transfer or spend a second daily reservation.
func (s *PaymentService) bumpCryptoSweep(ctx context.Context, rpc *cryptoRPCClient, job cryptoSweepJob, gas bool, pin *forwarderPin, original, cipher string) (string, string, error) {
	chain := rpc.chain
	raw, err := payment.OpenSecret(cipher, s.cryptoConfigService.key)
	if err != nil {
		return "", "", err
	}
	var old types.Transaction
	nonce := job.SweepNonce
	if gas {
		nonce = job.GasNonce
	}
	if old.UnmarshalBinary(common.FromHex(raw)) != nil || old.Type() != types.LegacyTxType || old.To() == nil || old.ChainId().Cmp(big.NewInt(chain.ChainID)) != 0 ||
		!nonce.Valid || nonce.Int64 < 0 || old.Nonce() != uint64(nonce.Int64) || !strings.EqualFold(old.Hash().Hex(), original) {
		return "", "", errors.New("invalid transaction for repricing")
	}
	price, err := cryptoSweepGasPrice(ctx, rpc)
	if err != nil || price.Cmp(old.GasPrice()) <= 0 {
		return "", "", nil
	}
	floor := new(big.Int).Div(new(big.Int).Add(new(big.Int).Mul(old.GasPrice(), big.NewInt(9)), big.NewInt(7)), big.NewInt(8))
	if price.Cmp(floor) < 0 {
		price = floor
	}
	wallet, err := s.cryptoConfigService.WalletStatus(ctx)
	if err != nil {
		return "", "", err
	}
	cfg := wallet.sweepTargets[chain.Chain]
	cap, ok := parseCryptoSweepPositiveInteger(cfg.MaxGasFeeWei)
	fee := new(big.Int).Mul(price, new(big.Int).SetUint64(old.Gas()))
	if !cfg.Enabled || !ok || fee.Cmp(cap) > 0 {
		return "", "", nil
	}
	amount, ok := new(big.Int).SetString(job.RawAmount, 10)
	if !ok {
		return "", "", errors.New("invalid amount")
	}
	cost := new(big.Int).Set(fee)
	if gas {
		cost.Add(cost, old.Value())
	} else if job.GasConfirmed {
		cost.Add(cost, new(big.Int).Mul(price, big.NewInt(21000)))
	}
	if !s.sweepEconomics(ctx, chain, job.Asset, amount, cost) {
		return "", "", nil
	}
	sender, err := types.Sender(types.LatestSignerForChainID(old.ChainId()), &old)
	if err != nil {
		return "", "", err
	}
	if pin != nil {
		if gas || *old.To() != pin.Hub || sender != common.HexToAddress(wallet.OperatorEVMAddress) {
			return "", "", errForwarderSource
		}
	} else {
		owned, e := s.cryptoSweepSourceIsOwned(ctx, chain, job)
		if e != nil || !owned || !strings.EqualFold(job.DestinationAddress, cfg.ApprovedTarget) {
			return "", "", errForwarderSource
		}
	}
	balance, err := cryptoSweepNativeBalance(ctx, rpc, sender)
	if err != nil || balance.Cmp(new(big.Int).Add(fee, old.Value())) < 0 {
		return "", "", nil
	}
	signer := func() (*ecdsa.PrivateKey, common.Address, error) {
		if pin != nil {
			return forwarderOperatorKey()
		}
		if gas {
			return s.cryptoSweepEVMKey(ctx, 0, true)
		}
		return s.cryptoSweepEVMKey(ctx, job.DerivationIndex, false)
	}
	key, address, err := signer()
	if err != nil {
		return "", "", err
	}
	defer cryptowallet.ClearEVMKey(key)
	if address != sender {
		return "", "", errForwarderSource
	}
	raw, hash, err := signCryptoSweepTransaction(key, chain.ChainID, old.Nonce(), *old.To(), old.Value(), old.Data(), old.Gas(), price)
	if err != nil {
		return "", "", err
	}
	enc, err := payment.SealSecret(raw, s.cryptoConfigService.key)
	if err != nil {
		return "", "", err
	}
	res, err := s.entClient.ExecContext(ctx, `INSERT INTO crypto_sweep_reprices(job_id,is_gas,original_hash,sibling_hash,raw_ciphertext)
 SELECT id,$2,$3,$4,$5 FROM crypto_sweep_jobs WHERE id=$1
 AND (($2 AND status='gas_pending' AND gas_tx_hash=$3) OR (NOT $2 AND status='sweep_pending' AND sweep_tx_hash=$3))
 ON CONFLICT(job_id,is_gas) DO NOTHING`, job.ID, gas, original, hash, enc)
	if err != nil {
		return "", "", err
	}
	if n, e := res.RowsAffected(); e != nil || n != 1 {
		return "", "", errors.New("repricing state changed")
	}
	s.auditCryptoSweepEvent(ctx, job.ID, "CRYPTO_SWEEP_REPRICED", map[string]any{"original": original, "replacement": hash, "gas": gas})
	return hash, enc, nil
}
