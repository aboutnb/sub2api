package service

import (
	"context"
	"errors"
	"fmt"
	"time"
)

type CryptoRecoveryItem struct {
	Chain     string    `json:"chain"`
	Kind      string    `json:"kind"`
	Address   string    `json:"address"`
	From      int64     `json:"from"`
	Through   int64     `json:"through"`
	Reason    string    `json:"reason"`
	Count     int64     `json:"count"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (s *PaymentService) CryptoRecovery(ctx context.Context) ([]CryptoRecoveryItem, error) {
	rows, err := s.entClient.QueryContext(ctx, `(SELECT chain, 'rpc', '', 0::bigint,0::bigint, method,occurrences,updated_at FROM crypto_rpc_conflicts ORDER BY updated_at DESC LIMIT 30)
 UNION ALL (SELECT chain,CASE WHEN cold THEN 'replay' ELSE 'scan' END,address,from_slot,through_slot,last_error,1,updated_at
 FROM crypto_solana_backfills ORDER BY (last_error<>'') DESC,updated_at LIMIT 50)
 UNION ALL (SELECT chain,'alert','',0::bigint,0::bigint,CASE WHEN status='review' THEN review_reason ELSE 'pending_overdue' END,
 count(*),max(updated_at) FROM crypto_sweep_jobs WHERE status='review' OR (status IN('gas_pending','sweep_pending') AND updated_at<now()-interval '15 minutes') GROUP BY chain,6 ORDER BY max(updated_at) DESC LIMIT 50)
 UNION ALL SELECT a.chain,'backlog','',min(a.next_block),c.next_block-1,'',count(*),min(coalesce(a.scanned_at,a.assigned_at))
 FROM crypto_deposit_addresses a JOIN crypto_scan_cursors c ON c.chain=a.chain
 WHERE a.next_block<c.next_block GROUP BY a.chain,c.next_block`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	items := []CryptoRecoveryItem{}
	for rows.Next() {
		var item CryptoRecoveryItem
		if err := rows.Scan(&item.Chain, &item.Kind, &item.Address, &item.From, &item.Through, &item.Reason, &item.Count, &item.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *PaymentService) ResumeSolanaBackfill(ctx context.Context, address string, cold bool) error {
	if !validBase58PublicKey(address) {
		return errors.New("invalid Solana address")
	}
	chains, err := s.loadCryptoChains(ctx)
	if err != nil {
		return err
	}
	for _, chain := range chains {
		if chain.Chain != cryptoChainSolana {
			continue
		}
		head, err := solanaCryptoChain(chain).finalizedSlotFresh(ctx, chain.MaxHeadAge)
		if err != nil {
			return err
		}
		rows, err := s.entClient.QueryContext(ctx, `SELECT a.user_id,a.next_block,b.from_slot,b.through_slot
 FROM crypto_deposit_addresses a JOIN crypto_solana_backfills b USING(chain,address)
 WHERE a.chain='solana' AND a.address=$1 AND b.cold=$2 AND b.from_slot>=coalesce(a.first_block,a.replay_from)
 AND ((b.cold AND b.through_slot<a.next_block) OR (NOT b.cold AND b.from_slot=a.next_block))`, address, cold)
		if err != nil {
			return err
		}
		var from, through int64
		a := cryptoScanAddress{Address: address}
		if !rows.Next() {
			_ = rows.Close()
			return errors.New("no matching Solana checkpoint")
		}
		err = rows.Scan(&a.UserID, &a.Next, &from, &through)
		_ = rows.Close()
		if err != nil {
			return err
		}
		if uint64(through) > head {
			return errors.New("checkpoint above finalized slot")
		}
		return s.scanSolanaWindow(ctx, chain, a, from, through, cold)
	}
	return errors.New("solana is not enabled")
}

// Reconcile only the original signed transaction. No input can select a
// destination, change limits, construct a replacement, or trigger a broadcast.
func (s *PaymentService) ReconcileCryptoSweep(ctx context.Context, chainName string, id int64) error {
	if id <= 0 || !isSupportedCryptoChain(chainName) || s.cryptoConfigService == nil {
		return errors.New("invalid sweep")
	}
	chains, err := s.cryptoConfigService.LoadChains(ctx)
	if err != nil {
		return err
	}
	for _, chain := range chains {
		if chain.Chain == chainName {
			return s.recoverSweepReceipt(ctx, chain, id)
		}
	}
	return errors.New("network is not enabled")
}

var errSweepUnproven = errors.New("original transaction is not proven; job remains in review")

func (s *PaymentService) recoverSweepReceipt(ctx context.Context, chain cryptoChainConfig, id int64) error {
	locked, release, err := s.acquireCryptoSweepChainLock(ctx, chain.Chain)
	if err != nil {
		return err
	}
	defer release()
	if !locked {
		return errors.New("sweep worker busy")
	}
	return s.recoverSweepLocked(ctx, chain, id)
}

func (s *PaymentService) recoverSweepLocked(ctx context.Context, chain cryptoChainConfig, id int64) error {
	rows, err := s.entClient.QueryContext(ctx, `SELECT j.user_id,j.source_address,j.destination_address,j.derivation_index,j.asset_symbol,
 j.asset_contract,j.asset_decimals,j.sweep_tx_hash,j.gas_tx_hash,j.review_reason,coalesce(j.forwarder_batch,0)
 FROM crypto_sweep_jobs j JOIN crypto_deposits d ON d.chain=j.chain AND d.tx_hash=j.deposit_tx_hash AND d.log_index=j.deposit_log_index
 WHERE j.id=$1 AND j.chain=$2 AND j.status='review' AND d.user_id=j.user_id AND d.to_address=j.source_address
 AND d.asset_contract=j.asset_contract AND d.asset_decimals=j.asset_decimals AND d.asset_symbol=j.asset_symbol
 AND d.raw_amount=j.raw_amount AND d.status='credited' AND NOT d.provisional`, id, chain.Chain)
	if err != nil {
		return err
	}
	job := cryptoSweepJob{ID: id, Chain: chain.Chain}
	var reason string
	var batch int64
	if !rows.Next() {
		_ = rows.Close()
		return errSweepUnproven
	}
	err = rows.Scan(&job.UserID, &job.SourceAddress, &job.DestinationAddress, &job.DerivationIndex, &job.Asset.Symbol, &job.Asset.Contract, &job.Asset.Decimals, &job.SweepTxHash, &job.GasTxHash, &reason, &batch)
	_ = rows.Close()
	if err != nil {
		return err
	}
	job.Asset.Native = job.Asset.Contract == ""
	wallet, err := s.cryptoConfigService.WalletStatus(ctx)
	if err != nil {
		return err
	}
	if wallet == nil || !wallet.Configured {
		return errSweepUnproven
	}
	pin, err := s.sweepForwarder(ctx, job)
	if err != nil {
		return err
	}
	target := wallet.sweepDestination(chain.Chain)
	if pin != nil {
		target = pin.destination(chain.Chain, target)
	}
	if target == "" || !cryptoSweepAddressEqual(chain.Chain, job.DestinationAddress, target) {
		return errSweepUnproven
	}
	if pin == nil {
		owned, e := s.cryptoSweepSourceIsOwned(ctx, chain, job)
		if e != nil || !owned || batch != 0 {
			return errSweepUnproven
		}
	} else if batch <= 0 {
		return errSweepUnproven
	}
	gas := job.SweepTxHash == ""
	hash := job.SweepTxHash
	var height int64
	var original string
	var block string
	var proof, gasProof *rpcObservation
	var gasHeight int64
	var gasBlock string
	if chain.Chain == cryptoChainSolana {
		if gas || !validBase58Signature(hash) {
			return errSweepUnproven
		}
		rpc := solanaCryptoChain(chain)
		head, e := rpc.finalizedSlotFresh(ctx, chain.MaxHeadAge)
		if e != nil {
			return e
		}
		st, found, e := rpc.signatureStatuses(ctx, hash)
		if e != nil || !found || len(st) != 1 || st[0].Slot == 0 || st[0].Slot > head || st[0].ConfirmationStatus != "finalized" || string(st[0].Err) != "null" {
			return errSweepUnproven
		}
		height = int64(st[0].Slot)
		block, proof, err = solanaSweepProof(ctx, rpc, hash, st[0].Slot)
		if err != nil {
			return err
		}
	} else {
		if gas {
			if pin != nil || (reason != "gas_topup_reorg_requires_manual_review" && reason != "pending_gas_transaction_missing" && reason != "gas_broadcast_attempt_limit") {
				return errSweepUnproven
			}
			hash = job.GasTxHash
		}
		if !cryptoHex(hash, 32) {
			return errSweepUnproven
		}
		rpc := newCryptoRPCClient(chain)
		_, safe, e := rpc.depositHeads(ctx)
		if e != nil {
			return e
		}
		proofCtx, p := rpcEvidence(ctx, "eth_getTransactionReceipt")
		proof = p
		original = hash
		r, found, e := parseCryptoSweepReceipt(proofCtx, rpc, hash)
		if e == nil && !found {
			leader := job.ID
			if batch > 0 {
				leader = batch
			}
			sibling, _, se := s.sweepSibling(ctx, leader, gas, original)
			if se != nil {
				return se
			}
			if sibling != "" {
				hash = sibling
				proofCtx, proof = rpcEvidence(ctx, "eth_getTransactionReceipt")
				r, found, e = parseCryptoSweepReceipt(proofCtx, rpc, hash)
			}
		}
		if e != nil || !found || r.Status != "0x1" {
			return errSweepUnproven
		}
		height, e = cryptoQuantity(r.BlockNumber)
		if e != nil || height <= 0 || height > safe {
			return errSweepUnproven
		}
		block = r.BlockHash
		if ok, e := rpc.canonicalSweepBlock(ctx, height, block); e != nil || !ok {
			return errSweepUnproven
		}
		if pin != nil {
			job.ID = batch
			if ok, e := s.verifyForwarderReceipt(ctx, job, *pin, r); e != nil || !ok {
				return errSweepUnproven
			}
		}
		if !gas && job.GasTxHash != "" {
			gasCtx, p := rpcEvidence(ctx, "eth_getTransactionReceipt")
			gasProof = p
			gr, ok, e := parseCryptoSweepReceipt(gasCtx, rpc, job.GasTxHash)
			if e != nil || !ok || gr.Status != "0x1" {
				return errSweepUnproven
			}
			h, e := cryptoQuantity(gr.BlockNumber)
			if e != nil || h <= 0 || h > height || h > safe {
				return errSweepUnproven
			}
			gasHeight, gasBlock = h, gr.BlockHash
			if ok, e := rpc.canonicalSweepBlock(ctx, h, gr.BlockHash); e != nil || !ok {
				return errSweepUnproven
			}
		}
	}
	// The original batch shares one receipt. Lock every member and its
	// deposit before changing any status, even when recovery starts on a child.
	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	members, err := tx.QueryContext(ctx, `SELECT j.id, j.status, j.review_reason, j.sweep_tx_hash, j.gas_tx_hash,
 (j.chain=$3 AND j.user_id=$4 AND j.source_address=$5 AND j.destination_address=$6
 AND j.derivation_index=$7 AND j.asset_contract=$8 AND j.asset_symbol=$9 AND j.asset_decimals=$10
 AND d.user_id=j.user_id AND d.to_address=j.source_address AND d.asset_contract=j.asset_contract
 AND d.asset_symbol=j.asset_symbol AND d.asset_decimals=j.asset_decimals AND d.raw_amount=j.raw_amount
 AND d.status='credited' AND NOT d.provisional)
 FROM crypto_sweep_jobs j JOIN crypto_deposits d
 ON d.chain=j.chain AND d.tx_hash=j.deposit_tx_hash AND d.log_index=j.deposit_log_index
 WHERE ($2::bigint=0 AND j.id=$1 AND j.forwarder_batch IS NULL)
 OR ($2::bigint>0 AND j.forwarder_batch=$2)
 ORDER BY j.id FOR UPDATE OF j,d`, id, batch, chain.Chain, job.UserID, job.SourceAddress, job.DestinationAddress, job.DerivationIndex, job.Asset.Contract, job.Asset.Symbol, job.Asset.Decimals)
	if err != nil {
		return err
	}
	var expected int64
	var selected bool
	for members.Next() {
		var memberID int64
		var status, review, sweepHash, gasHash string
		var valid bool
		if err = members.Scan(&memberID, &status, &review, &sweepHash, &gasHash, &valid); err != nil {
			_ = members.Close()
			return err
		}
		if !valid || sweepHash != job.SweepTxHash || gasHash != job.GasTxHash ||
			(status != "review" && (batch <= 0 || status != "swept")) || (status == "review" && review != reason) {
			_ = members.Close()
			return errSweepUnproven
		}
		if memberID == id && status == "review" {
			selected = true
		}
		expected++
	}
	err = members.Err()
	_ = members.Close()
	if err != nil {
		return err
	}
	if !selected {
		return errSweepUnproven
	}
	if gasProof != nil {
		if _, err = tx.ExecContext(ctx, `UPDATE crypto_sweep_jobs SET gas_confirmed=true,gas_block_number=$2,gas_block_hash=$3,
 gas_canonical_checked_at=NOW(),gas_rpc_evidence=$4::jsonb WHERE id=$1`, id, gasHeight, gasBlock, gasProof.json()); err != nil {
			return err
		}
	}
	if original == "" {
		original = hash
	}
	query := `UPDATE crypto_sweep_jobs SET sweep_tx_hash=$7,status='swept',sweep_confirmed=true,sweep_block_number=$2,sweep_block_hash=$3,
 sweep_canonical_checked_at=NOW(),sweep_raw_tx_ciphertext='',sweep_rpc_evidence=$4::jsonb,review_reason='',last_error='',updated_at=NOW()
 WHERE (id=$1 OR ($6::bigint>0 AND forwarder_batch=$6)) AND sweep_tx_hash=$5 AND status IN ('review','swept')`
	if gas {
		query = `UPDATE crypto_sweep_jobs SET gas_tx_hash=$7,status='queued',gas_confirmed=true,gas_block_number=$2,gas_block_hash=$3,
 gas_canonical_checked_at=NOW(),gas_raw_tx_ciphertext='',gas_rpc_evidence=$4::jsonb,review_reason='',last_error='',updated_at=NOW()
 WHERE id=$1 AND gas_tx_hash=$5 AND sweep_tx_hash='' AND status='review' AND $6::bigint=0`
	}
	res, err := tx.ExecContext(ctx, query, id, height, block, proof.json(), original, batch, hash)
	if err != nil {
		return err
	}
	if n, e := res.RowsAffected(); e != nil || n != expected {
		return fmt.Errorf("sweep %d changed during reconciliation", id)
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	s.auditCryptoSweepEvent(ctx, id, "CRYPTO_SWEEP_RECONCILED", map[string]any{"chain": chain.Chain, "hash": hash, "height": height, "previous_reason": reason, "members": expected})
	return nil
}
