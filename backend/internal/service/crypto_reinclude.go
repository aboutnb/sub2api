package service

import (
	"context"
	"strings"

	dbent "github.com/Wei-Shaw/sub2api/ent"
)

func lockCryptoTx(ctx context.Context, tx *dbent.Tx, chain, hash string) error {
	_, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1,0))", "crypto-event:"+chain+":"+strings.ToLower(hash))
	return err
}

// Never infer a mapping by position. Duplicate transfers and multi-event
// transactions require review because block-wide log indices can all change.
func (s *PaymentService) reincludeCrypto(ctx context.Context, chain cryptoChainConfig, d cryptoStoredDeposit) (bool, error) {
	if d.Provisional || d.OrderID <= 0 || chain.Chain == cryptoChainSolana {
		return false, nil
	}
	rpc := newCryptoRPCClient(chain)
	receipt, found, err := parseCryptoSweepReceipt(ctx, rpc, d.TxHash)
	if err != nil || !found || receipt.Status != "0x1" {
		return false, err
	}
	number, err := cryptoQuantity(receipt.BlockNumber)
	if err != nil || number <= 0 {
		return false, err
	}
	_, safe, err := rpc.depositHeads(ctx)
	if err != nil || number > safe {
		return false, err
	}
	want, ok := newBigInt(d.RawAmount)
	if !ok {
		return false, nil
	}
	var candidates []cryptoTransfer
	if d.Asset.Native {
		candidates, err = rpc.scanNative(ctx, number, number, []string{d.To})
		if err != nil {
			return false, err
		}
	} else {
		for _, log := range receipt.Logs {
			if len(log.Topics) != 3 || !strings.EqualFold(log.Address, d.Asset.Contract) || !strings.EqualFold(log.Topics[0], cryptoTransferTopic) || zeroCryptoTransfer(log) {
				continue
			}
			to, e := cryptoTopicAddress(log.Topics[2])
			if e != nil || !strings.EqualFold(to, d.To) {
				continue
			}
			t, e := rpc.verifyTransfer(ctx, log, map[string]struct{}{strings.ToLower(d.To): {}})
			if e != nil {
				return false, e
			}
			candidates = append(candidates, t)
		}
	}
	var replacement *cryptoTransfer
	for i := range candidates {
		t := &candidates[i]
		match := d
		match.LogIndex, match.BlockNumber, match.BlockHash = t.LogIndex, number, receipt.BlockHash
		if !cryptoSameStoredTransfer(t, match, want) {
			continue
		}
		if replacement != nil {
			return false, nil
		}
		replacement = t
	}
	if replacement == nil {
		return false, nil
	}
	if internal, e := s.cryptoInternalTransfer(ctx, *replacement); e != nil || internal {
		return false, e
	}
	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback() }()
	if err = lockCryptoTx(ctx, tx, d.Chain, d.TxHash); err != nil {
		return false, err
	}
	res, err := tx.ExecContext(ctx, `UPDATE crypto_deposits d SET log_index=$6,block_number=$7,block_hash=$8,
 rpc_evidence=$9::jsonb,canonical_checked_at=NOW(),updated_at=NOW(),status='credited',review_reason=''
 WHERE chain=$1 AND tx_hash=$2 AND log_index=$3 AND order_id=$4 AND block_hash=$5 AND NOT provisional
 AND (status='credited' OR (status='review' AND review_reason='finalized_event_no_longer_canonical'))
 AND (SELECT count(*) FROM crypto_deposits WHERE chain=$1 AND tx_hash=$2)=1
 AND EXISTS(SELECT 1 FROM crypto_deposit_addresses a WHERE a.chain=d.chain AND a.address=d.to_address AND a.user_id=d.user_id
 AND a.first_block IS NOT NULL AND a.first_block<=$7::bigint)`, d.Chain, d.TxHash, d.LogIndex, d.OrderID, d.BlockHash, replacement.LogIndex, number, replacement.BlockHash, replacement.Evidence.json())
	if err != nil {
		return false, err
	}
	if n, e := res.RowsAffected(); e != nil || n != 1 {
		return false, e
	}
	res, err = tx.ExecContext(ctx, `UPDATE payment_orders SET payment_trade_no=$2,
 provider_snapshot=provider_snapshot::jsonb || jsonb_build_object('log_index',$3::bigint,'block_number',$4::bigint,'block_hash',$5::text)
 WHERE id=$1 AND user_id=$6 AND provider_key=$7 AND provider_snapshot->>'tx_hash'=$8 AND provider_snapshot->>'chain'=$9
 AND provider_snapshot->>'log_index'=$10::bigint::text`, d.OrderID, cryptoEventIdentity(*replacement), replacement.LogIndex, number, replacement.BlockHash, d.UserID, cryptoDepositMethod, d.TxHash, d.Chain, d.LogIndex)
	if err != nil {
		return false, err
	}
	if n, e := res.RowsAffected(); e != nil || n != 1 {
		return false, e
	}
	if err = tx.Commit(); err != nil {
		return false, err
	}
	s.writeAuditLog(ctx, d.OrderID, "CRYPTO_DEPOSIT_REINCLUDED", cryptoDepositMethod, map[string]any{
		"chain": d.Chain, "tx_hash": d.TxHash, "old_block": d.BlockHash, "old_index": d.LogIndex, "new_block": replacement.BlockHash, "new_index": replacement.LogIndex})
	return true, nil
}
