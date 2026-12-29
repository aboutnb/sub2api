package service

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/shopspring/decimal"
)

type cryptoStoredDeposit struct {
	Chain       string
	TxHash      string
	LogIndex    int64
	BlockNumber int64
	BlockHash   string
	UserID      int64
	To          string
	Asset       cryptoAsset
	RawAmount   string
	Provisional bool
	OrderID     int64
}

func (s *PaymentService) recheckCryptoDeposits(ctx context.Context, chain cryptoChainConfig) error {
	if chain.RecheckEvery <= 0 {
		return errors.New("crypto canonical recheck interval is not configured")
	}
	rows, err := s.entClient.QueryContext(ctx, `SELECT chain,tx_hash,log_index,block_number,block_hash,user_id,to_address,asset_symbol,asset_contract,asset_decimals,raw_amount::text,provisional,COALESCE(order_id,0)
 FROM crypto_deposits WHERE chain=$1 AND (status='credited' OR
 (chain<>'solana' AND status='review' AND review_reason='finalized_event_no_longer_canonical' AND NOT provisional))
 AND (canonical_checked_at IS NULL OR canonical_checked_at <= NOW()-($2 * INTERVAL '1 second'))
 ORDER BY COALESCE(canonical_checked_at,created_at),created_at LIMIT 50`, chain.Chain, int64(chain.RecheckEvery/time.Second))
	if err != nil {
		return err
	}
	var deposits []cryptoStoredDeposit
	for rows.Next() {
		var deposit cryptoStoredDeposit
		if err := rows.Scan(&deposit.Chain, &deposit.TxHash, &deposit.LogIndex, &deposit.BlockNumber, &deposit.BlockHash, &deposit.UserID, &deposit.To,
			&deposit.Asset.Symbol, &deposit.Asset.Contract, &deposit.Asset.Decimals, &deposit.RawAmount, &deposit.Provisional, &deposit.OrderID); err != nil {
			_ = rows.Close()
			return err
		}
		deposit.Asset.Native = deposit.Asset.Contract == ""
		deposits = append(deposits, deposit)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	_ = rows.Close()
	for _, deposit := range deposits {
		// A delisted token must remain verifiable for its existing ledger rows.
		// Keep this local to the check; it cannot enable new deposits.
		checkChain := chain
		if chain.Chain != cryptoChainSolana && isVerifiedCryptoAsset(chain.Chain, deposit.Asset) {
			checkChain.Assets = []cryptoAsset{deposit.Asset}
		}
		canonical, err := cryptoDepositStillCanonical(ctx, checkChain, deposit)
		if err != nil {
			return err
		}
		if !canonical && !deposit.Provisional && chain.Chain != cryptoChainSolana {
			moved, e := s.reincludeCrypto(ctx, checkChain, deposit)
			if e != nil {
				return e
			}
			if moved {
				continue
			}
		}
		if canonical {
			if deposit.Provisional {
				finalized, finalityErr := cryptoProvisionalReachedFinality(ctx, chain, deposit)
				if finalityErr != nil {
					return finalityErr
				}
				if !finalized {
					_, err = s.entClient.ExecContext(ctx, `UPDATE crypto_deposits SET canonical_checked_at=NOW()
 WHERE chain=$1 AND tx_hash=$2 AND log_index=$3 AND status='credited' AND provisional`, deposit.Chain, deposit.TxHash, deposit.LogIndex)
					if err != nil {
						return err
					}
					continue
				}
				err = s.finalizeCryptoProvisional(ctx, chain, deposit)
			} else {
				_, err = s.entClient.ExecContext(ctx, `UPDATE crypto_deposits SET canonical_checked_at=NOW(),status='credited',review_reason=''
 WHERE chain=$1 AND tx_hash=$2 AND log_index=$3 AND block_hash=$4 AND NOT provisional
 AND (status='credited' OR (status='review' AND review_reason='finalized_event_no_longer_canonical'))`, deposit.Chain, deposit.TxHash, deposit.LogIndex, deposit.BlockHash)
			}
		} else {
			if deposit.Provisional {
				_, err = s.revokeCryptoProvisional(ctx, deposit, "provisional_event_no_longer_canonical")
			} else {
				_, err = s.entClient.ExecContext(ctx, `UPDATE crypto_deposits SET status='review',review_reason='finalized_event_no_longer_canonical',canonical_checked_at=NOW(),updated_at=NOW()
 WHERE chain=$1 AND tx_hash=$2 AND log_index=$3 AND block_hash=$4 AND NOT provisional AND (status='credited' OR (status='review' AND review_reason='finalized_event_no_longer_canonical'))`, deposit.Chain, deposit.TxHash, deposit.LogIndex, deposit.BlockHash)
			}
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *PaymentService) finalizeCryptoProvisional(ctx context.Context, chain cryptoChainConfig, deposit cryptoStoredDeposit) error {
	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	updated, err := tx.ExecContext(ctx, `UPDATE crypto_deposits
 SET provisional=FALSE,confirmations=$4,canonical_checked_at=NOW(),updated_at=NOW()
 WHERE chain=$1 AND tx_hash=$2 AND log_index=$3 AND status='credited' AND provisional`, deposit.Chain, deposit.TxHash, deposit.LogIndex, chain.Confirmations)
	if err != nil {
		return err
	}
	if n, e := updated.RowsAffected(); e != nil || n != 1 {
		return e
	}
	if deposit.OrderID > 0 {
		order, getErr := tx.PaymentOrder.Get(ctx, deposit.OrderID)
		if getErr != nil {
			return getErr
		}
		snapshot := cloneProviderSnapshot(order.ProviderSnapshot)
		snapshot["provisional"] = false
		if _, err = tx.PaymentOrder.UpdateOneID(order.ID).SetProviderSnapshot(snapshot).Save(ctx); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// cryptoProvisionalReachedFinality keeps an observed event provisional until
// the same confirmation depth used by the finalized scanner has elapsed. A
// canonical receipt alone is insufficient because it can still be reorged.
func cryptoProvisionalReachedFinality(ctx context.Context, chain cryptoChainConfig, deposit cryptoStoredDeposit) (bool, error) {
	if chain.Chain == cryptoChainSolana {
		return false, errors.New("invalid config: Solana provisional credit is not supported")
	}
	_, safe, err := newCryptoRPCClient(chain).depositHeads(ctx)
	if err != nil {
		return false, err
	}
	return deposit.BlockNumber > 0 && deposit.BlockNumber <= safe, nil
}

// revokeCryptoProvisional atomically removes only the original credited amount
// when the user's current balance can cover it. If funds were consumed, the
// event becomes review instead of creating a negative balance or a partial
// claw-back. The status transition is permanent and therefore idempotent.
func (s *PaymentService) revokeCryptoProvisional(ctx context.Context, deposit cryptoStoredDeposit, reason string) (bool, error) {
	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback() }()
	var userID, orderID int64
	var provisional bool
	var amount string
	rows, queryErr := tx.QueryContext(ctx, `SELECT user_id,COALESCE(order_id,0),provisional
 FROM crypto_deposits WHERE chain=$1 AND tx_hash=$2 AND log_index=$3 AND status='credited' FOR UPDATE`, deposit.Chain, deposit.TxHash, deposit.LogIndex)
	if queryErr != nil {
		return false, queryErr
	}
	if !rows.Next() {
		_ = rows.Close()
		return false, nil
	}
	err = rows.Scan(&userID, &orderID, &provisional)
	_ = rows.Close()
	if err != nil {
		return false, err
	}
	if !provisional || orderID <= 0 {
		return false, tx.Commit()
	}
	order, err := tx.PaymentOrder.Get(ctx, orderID)
	if err != nil {
		return false, errors.New("provisional payment order not found")
	}
	if order.UserID != userID || order.OrderType != payment.OrderTypeBalance || strings.TrimSpace(order.RechargeCode) == "" {
		return s.markProvisionalReorgReview(ctx, tx, deposit, reason, "provisional_reorg_credit_identity_uncertain")
	}
	amount = strconv.FormatFloat(order.Amount, 'f', -1, 64)
	credit, ok := newDecimalAmount(amount)
	if !ok || !credit.IsPositive() {
		return false, errors.New("provisional order amount is invalid")
	}
	var codeStatus, codeType, codeValue string
	var usedBy int64
	rows, err = tx.QueryContext(ctx, `SELECT status,type,value::text,COALESCE(used_by,0)
 FROM redeem_codes WHERE code=$1 FOR UPDATE`, order.RechargeCode)
	if err != nil {
		return false, err
	}
	if !rows.Next() {
		_ = rows.Close()
		return s.markProvisionalReorgReview(ctx, tx, deposit, reason, "provisional_reorg_credit_not_proven")
	}
	err = rows.Scan(&codeStatus, &codeType, &codeValue, &usedBy)
	_ = rows.Close()
	if err != nil {
		return false, err
	}
	codeAmount, amountOK := newDecimalAmount(codeValue)
	if codeStatus != StatusUsed || codeType != RedeemTypeBalance || usedBy != userID || !amountOK || !codeAmount.Equal(credit) {
		return s.markProvisionalReorgReview(ctx, tx, deposit, reason, "provisional_reorg_credit_not_proven")
	}
	if _, err = tx.ExecContext(ctx, `SELECT set_config('aivoza.bonus_usage','on',true)`); err != nil {
		return false, err
	}
	result, err := tx.ExecContext(ctx, `UPDATE users SET balance=balance-$1,updated_at=NOW()
 WHERE id=$2 AND deleted_at IS NULL AND balance >= $1`, credit.String(), userID)
	if err != nil {
		return false, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	if affected == 0 {
		if _, err = tx.ExecContext(ctx, `UPDATE crypto_deposits SET status='review',review_reason='provisional_reorg_balance_insufficient',provisional_revoke_reason=$4,canonical_checked_at=NOW(),updated_at=NOW()
 WHERE chain=$1 AND tx_hash=$2 AND log_index=$3 AND status='credited' AND provisional`, deposit.Chain, deposit.TxHash, deposit.LogIndex, reason); err != nil {
			return false, err
		}
		if err = tx.Commit(); err != nil {
			return false, err
		}
		return false, nil
	}
	if _, err = tx.ExecContext(ctx, `UPDATE recharge_bonus_writeoff_batches SET active=FALSE WHERE order_id=$1 AND active`, orderID); err != nil {
		return false, err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE crypto_deposits SET status='reverted',provisional=FALSE,provisional_revoked_at=NOW(),provisional_revoke_reason=$4,canonical_checked_at=NOW(),updated_at=NOW()
 WHERE chain=$1 AND tx_hash=$2 AND log_index=$3 AND status='credited' AND provisional`, deposit.Chain, deposit.TxHash, deposit.LogIndex, reason); err != nil {
		return false, err
	}
	order, getErr := tx.PaymentOrder.Get(ctx, orderID)
	if getErr != nil {
		return false, getErr
	}
	snapshot := cloneProviderSnapshot(order.ProviderSnapshot)
	snapshot["provisional"] = false
	snapshot["provisional_revoked"] = true
	snapshot["provisional_revoke_reason"] = reason
	if _, err = tx.PaymentOrder.UpdateOneID(orderID).SetProviderSnapshot(snapshot).Save(ctx); err != nil {
		return false, err
	}
	if err = tx.Commit(); err != nil {
		return false, err
	}
	s.writeAuditLog(ctx, orderID, "CRYPTO_DEPOSIT_PROVISIONAL_REVOKED", cryptoDepositMethod, map[string]any{"chain": deposit.Chain, "tx_hash": deposit.TxHash, "log_index": deposit.LogIndex, "reason": reason})
	return true, nil
}

func (s *PaymentService) markProvisionalReorgReview(ctx context.Context, tx *dbent.Tx, deposit cryptoStoredDeposit, reason, reviewReason string) (bool, error) {
	if _, err := tx.ExecContext(ctx, `UPDATE crypto_deposits SET status='review',review_reason=$4,provisional_revoke_reason=$5,canonical_checked_at=NOW(),updated_at=NOW()
 WHERE chain=$1 AND tx_hash=$2 AND log_index=$3 AND status='credited' AND provisional`, deposit.Chain, deposit.TxHash, deposit.LogIndex, reviewReason, reason); err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	if deposit.OrderID > 0 {
		s.writeAuditLog(ctx, deposit.OrderID, "CRYPTO_DEPOSIT_PROVISIONAL_REVIEW", cryptoDepositMethod, map[string]any{
			"chain": deposit.Chain, "tx_hash": deposit.TxHash, "log_index": deposit.LogIndex, "reason": reviewReason,
		})
	}
	return false, nil
}

func newDecimalAmount(value string) (decimal.Decimal, bool) {
	amount, err := decimal.NewFromString(strings.TrimSpace(value))
	return amount, err == nil
}

func cryptoDepositStillCanonical(ctx context.Context, chain cryptoChainConfig, stored cryptoStoredDeposit) (bool, error) {
	if stored.BlockNumber <= 0 || stored.BlockHash == "" || stored.To == "" {
		return false, errors.New("stored crypto deposit identity is incomplete")
	}
	wantAmount, ok := newBigInt(stored.RawAmount)
	if !ok || wantAmount.Sign() <= 0 {
		return false, errors.New("stored crypto deposit amount is invalid")
	}
	if chain.Chain == cryptoChainSolana {
		client := solanaCryptoChain(chain)
		finalized, err := client.finalizedSlotFresh(ctx, chain.MaxHeadAge)
		if err != nil {
			return false, err
		}
		if uint64(stored.BlockNumber) > finalized {
			return false, nil
		}
		var block struct {
			Blockhash string `json:"blockhash"`
		}
		if err := client.call(ctx, "getBlock", []any{uint64(stored.BlockNumber), map[string]any{"commitment": "finalized", "transactionDetails": "none", "rewards": false, "maxSupportedTransactionVersion": 1}}, &block); err != nil {
			return false, err
		}
		if block.Blockhash != stored.BlockHash {
			return false, nil
		}
		atas, err := client.watchedATAs(ctx, stored.To, chain.Assets)
		if err != nil {
			return false, err
		}
		if stored.Asset.Native {
			transfer, err := client.nativeTransactionDeposit(ctx, stored.TxHash, uint64(stored.BlockNumber), stored.To, block.Blockhash, stored.Asset)
			return err == nil && cryptoSameStoredTransfer(transfer, stored, wantAmount), err
		}
		for ata, asset := range atas {
			if asset.Symbol != stored.Asset.Symbol || asset.Contract != stored.Asset.Contract {
				continue
			}
			transfer, err := client.transactionDeposit(ctx, stored.TxHash, uint64(stored.BlockNumber), stored.To, ata, asset, block.Blockhash)
			if err != nil {
				return false, err
			}
			if cryptoSameStoredTransfer(transfer, stored, wantAmount) {
				return true, nil
			}
		}
		return false, nil
	}
	rpc := newCryptoRPCClient(chain)
	if stored.Asset.Native {
		transfers, err := rpc.scanNative(ctx, stored.BlockNumber, stored.BlockNumber, []string{stored.To})
		if err != nil {
			return false, err
		}
		for _, transfer := range transfers {
			if cryptoSameStoredTransfer(&transfer, stored, wantAmount) {
				return true, nil
			}
		}
		return false, nil
	}
	var canonicalBlock struct {
		Number string `json:"number"`
		Hash   string `json:"hash"`
	}
	if err := rpc.call(ctx, "eth_getBlockByNumber", []any{fmt.Sprintf("0x%x", stored.BlockNumber), false}, &canonicalBlock); err != nil {
		return false, err
	}
	canonicalNumber, numberErr := cryptoQuantity(canonicalBlock.Number)
	if numberErr != nil || canonicalNumber != stored.BlockNumber || !cryptoHex(canonicalBlock.Hash, 32) {
		return false, errors.New("canonical block identity is unavailable during deposit recheck")
	}
	if !strings.EqualFold(canonicalBlock.Hash, stored.BlockHash) {
		return false, nil
	}
	var receipt struct {
		Status          string      `json:"status"`
		TransactionHash string      `json:"transactionHash"`
		BlockNumber     string      `json:"blockNumber"`
		BlockHash       string      `json:"blockHash"`
		Logs            []cryptoLog `json:"logs"`
	}
	if err := rpc.call(ctx, "eth_getTransactionReceipt", []any{stored.TxHash}, &receipt); err != nil {
		return false, err
	}
	receiptNumber, numberErr := cryptoQuantity(receipt.BlockNumber)
	if !strings.EqualFold(receipt.TransactionHash, stored.TxHash) || numberErr != nil || receiptNumber != stored.BlockNumber || !strings.EqualFold(receipt.BlockHash, stored.BlockHash) {
		return false, errors.New("deposit receipt identity is uncertain during canonical recheck")
	}
	if receipt.Status != "0x1" {
		return false, nil
	}
	for _, log := range receipt.Logs {
		index, err := cryptoQuantity(log.LogIndex)
		if err != nil || index != stored.LogIndex {
			continue
		}
		transfer, err := rpc.verifyTransfer(ctx, log, map[string]struct{}{strings.ToLower(stored.To): {}})
		if err != nil {
			// Inconsistent RPC evidence is not proof of a chain rollback.
			return false, err
		}
		if cryptoSameStoredTransfer(&transfer, stored, wantAmount) {
			return true, nil
		}
	}
	return false, nil
}

func cryptoSameStoredTransfer(transfer *cryptoTransfer, stored cryptoStoredDeposit, wantAmount *big.Int) bool {
	if transfer == nil || transfer.Chain != stored.Chain || transfer.TxHash != stored.TxHash || transfer.LogIndex != stored.LogIndex ||
		transfer.BlockNumber != stored.BlockNumber || transfer.Asset.Symbol != stored.Asset.Symbol || transfer.Asset.Decimals != stored.Asset.Decimals ||
		transfer.Asset.Native != stored.Asset.Native || !strings.EqualFold(transfer.Asset.Contract, stored.Asset.Contract) || transfer.RawAmount == nil || transfer.RawAmount.Cmp(wantAmount) != 0 {
		return false
	}
	if stored.Chain == cryptoChainSolana {
		return transfer.To == stored.To && transfer.BlockHash == stored.BlockHash
	}
	return strings.EqualFold(transfer.To, stored.To) && strings.EqualFold(transfer.BlockHash, stored.BlockHash)
}

func newBigInt(value string) (*big.Int, bool) {
	parsed, ok := new(big.Int).SetString(value, 10)
	return parsed, ok
}
