package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"sort"
	"time"
)

// Each address has separate forward and cold checkpoints. Slots are not unique,
// so resume before the last fully processed signature for each owner/ATA.
type solanaCheckpoint struct {
	Before string `json:"before,omitempty"`
	Done   bool   `json:"done,omitempty"`
}

func (s *PaymentService) scanSolanaWindow(ctx context.Context, chain cryptoChainConfig, owner cryptoScanAddress, from, through int64, cold bool) (outErr error) {
	if !cryptoRateFresh(chain) {
		return errCryptoPrice
	}
	if from <= 0 || through < from {
		return errors.New("invalid Solana scan range")
	}
	requested := through
	rows, err := s.entClient.QueryContext(ctx, `INSERT INTO crypto_solana_backfills(address,from_slot,through_slot,cold)
 SELECT address,$2::bigint,$3::bigint,$4::boolean FROM crypto_deposit_addresses
 WHERE chain='solana' AND address=$1 AND user_id=$5 AND COALESCE(first_block,replay_from)<=$2::bigint
 AND (($4::boolean AND next_block>$3) OR (NOT $4::boolean AND next_block=$2))
 FOR UPDATE
 ON CONFLICT(address,cold) DO UPDATE SET updated_at=NOW()
 RETURNING from_slot,through_slot,progress`, owner.Address, from, through, cold, owner.UserID)
	if err != nil {
		return err
	}
	var raw []byte
	if !rows.Next() {
		_ = rows.Close()
		return errors.New("Solana checkpoint unavailable")
	}
	err = rows.Scan(&from, &through, &raw)
	_ = rows.Close()
	if err != nil {
		return err
	}
	defer func() {
		if outErr == nil {
			return
		}
		bounded, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
		defer cancel()
		_, _ = s.entClient.ExecContext(bounded, `UPDATE crypto_solana_backfills SET last_error='scan_interrupted',updated_at=NOW() WHERE address=$1 AND cold=$2 AND from_slot=$3 AND through_slot=$4 AND progress=$5::jsonb`, owner.Address, cold, from, through, string(raw))
	}()
	if (!cold && from != owner.Next) || through > requested || through >= int64(^uint64(0)>>1) {
		return errors.New("Solana cursor changed")
	}
	state := map[string]solanaCheckpoint{}
	if err = json.Unmarshal(raw, &state); err != nil || state == nil {
		return errors.New("invalid Solana checkpoint")
	}
	save := func() error {
		b, e := json.Marshal(state)
		if e != nil {
			return e
		}
		res, e := s.entClient.ExecContext(ctx, `UPDATE crypto_solana_backfills SET progress=$1::jsonb,last_error='',updated_at=NOW()
 WHERE address=$2 AND cold=$3 AND from_slot=$4 AND through_slot=$5 AND progress=$6::jsonb`, string(b), owner.Address, cold, from, through, string(raw))
		if e != nil {
			return e
		}
		if n, e := res.RowsAffected(); e != nil || n != 1 {
			return errors.New("Solana checkpoint superseded")
		}
		raw = b
		return nil
	}
	complete, err := solanaCryptoChain(chain).scanOwnerPage(ctx, chain.Assets, owner.Address, from, through, state, save, func(t cryptoTransfer) error {
		return s.recordCryptoDeposit(ctx, owner.UserID, chain, t)
	})
	if err != nil || !complete {
		return err
	}
	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	// Keep the address -> checkpoint lock order used by the initial upsert.
	var res sql.Result
	if cold {
		res, err = tx.ExecContext(ctx, `UPDATE crypto_deposit_addresses SET replayed_at=NOW() WHERE chain='solana' AND address=$1 AND user_id=$2 AND next_block>$3`, owner.Address, owner.UserID, through)
	} else {
		res, err = tx.ExecContext(ctx, `UPDATE crypto_deposit_addresses SET next_block=$1,scanned_at=NOW() WHERE chain='solana' AND address=$2 AND user_id=$3 AND next_block=$4`, through+1, owner.Address, owner.UserID, from)
	}
	if err != nil {
		return err
	}
	if n, e := res.RowsAffected(); e != nil || n != 1 {
		return errors.New("Solana address cursor changed")
	}
	res, err = tx.ExecContext(ctx, `DELETE FROM crypto_solana_backfills WHERE address=$1 AND cold=$2 AND from_slot=$3 AND through_slot=$4 AND progress=$5::jsonb`, owner.Address, cold, from, through, string(raw))
	if err != nil {
		return err
	}
	if n, e := res.RowsAffected(); e != nil || n != 1 {
		return errors.New("Solana scan already completed")
	}
	return tx.Commit()
}

func (client *cryptoSolanaClient) scanOwnerPage(ctx context.Context, assets []cryptoAsset, owner string, from, through int64,
	state map[string]solanaCheckpoint, save func() error, record func(cryptoTransfer) error) (bool, error) {
	atas, err := client.watchedATAs(ctx, owner, assets)
	if err != nil {
		return false, err
	}
	var accounts []string
	for ata := range atas {
		accounts = append(accounts, ata)
	}
	for _, a := range assets {
		if a.Native {
			accounts = append(accounts, owner)
		}
	}
	sort.Strings(accounts)
	if len(accounts) == 0 {
		return false, errors.New("no Solana accounts configured")
	}
	// Pin every watched account before the first RPC, including ATAs that
	// this pass may not reach. Never skip an unfinished, now-disabled asset.
	for account, pos := range state {
		if !pos.Done && !slices.Contains(accounts, account) {
			return false, errors.New("Solana checkpoint still needs a disabled asset")
		}
	}
	changed := false
	for _, account := range accounts {
		if _, exists := state[account]; !exists {
			state[account] = solanaCheckpoint{}
			changed = true
		}
	}
	if changed {
		if err = save(); err != nil {
			return false, err
		}
	}
	budget := cryptoReplayLimit
	for _, account := range accounts {
		pos := state[account]
		if pos.Done {
			continue
		}
		opts := map[string]any{"commitment": "finalized", "limit": budget}
		if pos.Before != "" {
			opts["before"] = pos.Before
		}
		var batch []cryptoSolanaSignature
		if err = client.call(ctx, "getSignaturesForAddress", []any{account, opts}, &batch); err != nil {
			return false, err
		}
		if len(batch) > budget {
			return false, errors.New("oversized Solana signature page")
		}
		lastSlot := ^uint64(0)
		for _, sig := range batch {
			if len(sig.Err) == 0 || sig.Slot == 0 || sig.Slot > lastSlot || sig.Signature == pos.Before || !validBase58Signature(sig.Signature) {
				return false, errors.New("invalid Solana signature page")
			}
			lastSlot = sig.Slot
			if sig.Slot < uint64(from) {
				pos.Done = true
				break
			}
			if sig.Slot <= uint64(through) && string(sig.Err) == "null" {
				var transfer *cryptoTransfer
				var block struct{ Blockhash string }
				if err = client.call(ctx, "getBlock", []any{sig.Slot, map[string]any{"commitment": "finalized", "transactionDetails": "none", "rewards": false, "maxSupportedTransactionVersion": 1}}, &block); err != nil {
					return false, err
				}
				if !validBase58PublicKey(block.Blockhash) {
					return false, errors.New("invalid Solana block identity")
				}
				if asset, ok := atas[account]; ok {
					transfer, err = client.transactionDeposit(ctx, sig.Signature, sig.Slot, owner, account, asset, block.Blockhash)
				} else {
					for _, a := range assets {
						if a.Native {
							transfer, err = client.nativeTransactionDeposit(ctx, sig.Signature, sig.Slot, owner, block.Blockhash, a)
							break
						}
					}
				}
				if err != nil {
					return false, err
				}
				if transfer != nil {
					if err = record(*transfer); err != nil {
						return false, err
					}
				}
			}
			pos.Before = sig.Signature
			state[account] = pos
			if err = save(); err != nil {
				return false, err
			}
		}
		pos.Done = pos.Done || len(batch) < budget
		state[account] = pos
		if err = save(); err != nil {
			return false, err
		}
		budget -= len(batch)
		if !pos.Done || budget == 0 {
			return false, nil
		}
	}
	return true, nil
}

func (s *PaymentService) replaySolana(ctx context.Context, chain cryptoChainConfig) error {
	if !cryptoRateFresh(chain) {
		return errCryptoPrice
	}
	head, err := solanaCryptoChain(chain).finalizedSlotFresh(ctx, chain.MaxHeadAge)
	if err != nil {
		return err
	}
	rows, err := s.entClient.QueryContext(ctx, `SELECT a.user_id,a.address,a.next_block,COALESCE(a.first_block,a.replay_from)
 FROM crypto_deposit_addresses a LEFT JOIN crypto_solana_backfills b ON b.address=a.address AND b.cold
 WHERE a.chain='solana' AND a.next_block>COALESCE(a.first_block,a.replay_from) AND a.next_block-1<=$1
 AND (a.replayed_at IS NULL OR a.replayed_at<=NOW()-interval '5 minutes' OR b.address IS NOT NULL)
 ORDER BY COALESCE(b.updated_at,a.replayed_at) NULLS FIRST,a.address LIMIT 8`, head)
	if err != nil {
		return err
	}
	origins := map[string]int64{}
	var addresses []cryptoScanAddress
	for rows.Next() {
		var a cryptoScanAddress
		var first int64
		if err = rows.Scan(&a.UserID, &a.Address, &a.Next, &first); err != nil {
			_ = rows.Close()
			return err
		}
		origins[a.Address] = first
		addresses = append(addresses, a)
	}
	err = rows.Err()
	_ = rows.Close()
	if err != nil {
		return err
	}
	return scanCryptoAddresses(ctx, addresses, func(ctx context.Context, a cryptoScanAddress) error {
		from := a.Next - cryptoReplayWindow
		if from < origins[a.Address] {
			from = origins[a.Address]
		}
		return s.scanSolanaWindow(ctx, chain, a, from, a.Next-1, true)
	})
}
