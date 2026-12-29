package service

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/cryptowallet"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	solanago "github.com/gagliardetto/solana-go"
	associatedtokenaccount "github.com/gagliardetto/solana-go/programs/associated-token-account"
	"github.com/gagliardetto/solana-go/programs/system"
	"github.com/gagliardetto/solana-go/programs/token"
)

const cryptoSolanaTokenAccountSize = 165

type cryptoSolanaBlockhash struct {
	Blockhash            string `json:"blockhash"`
	LastValidBlockHeight uint64 `json:"lastValidBlockHeight"`
}

type cryptoSolanaTokenAccount struct {
	Mint   string
	Owner  string
	Amount uint64
}

type cryptoSolanaAccountInfo struct {
	Owner string            `json:"owner"`
	Data  []json.RawMessage `json:"data"`
}

type cryptoSolanaSignatureStatus struct {
	Slot               uint64          `json:"slot"`
	Err                json.RawMessage `json:"err"`
	ConfirmationStatus string          `json:"confirmationStatus"`
}

func (s *PaymentService) runCryptoSolanaSweepChainWithConfig(ctx context.Context, chain cryptoChainConfig, config CryptoSweepAdminNetwork) error {
	if chain.Chain != cryptoChainSolana || config.Chain != cryptoChainSolana || !config.Enabled {
		return errors.New("network Solana: sweep chain is not explicitly enabled")
	}
	if err := validateCryptoSolanaSweepLimits(config); err != nil {
		return fmt.Errorf("invalid Solana sweep limits; execution stopped: %w", err)
	}
	rpc := solanaCryptoChain(chain)
	if _, err := rpc.finalizedSlotFresh(ctx, chain.MaxHeadAge); err != nil {
		return solanaChainError(err)
	}
	locked, unlock, err := s.acquireCryptoSweepChainLock(ctx, chain.Chain)
	if err != nil {
		return err
	}
	defer unlock()
	if !locked {
		return nil
	}
	wallet, err := s.cryptoConfigService.WalletStatus(ctx)
	if err != nil {
		return err
	}
	if !wallet.approvesSweep(config) {
		return errors.New("network Solana: sweep target approval does not match the saved destination")
	}
	if err := s.createCryptoSweepJobs(ctx, chain, config); err != nil {
		return err
	}
	if err := s.recheckCryptoSolanaSweepFinals(ctx, rpc, chain); err != nil {
		return err
	}
	jobs, err := s.listCryptoSweepJobsForExecution(ctx, chain.Chain)
	if err != nil {
		return err
	}
	for _, job := range jobs {
		pending, processErr := s.processCryptoSolanaSweepJob(ctx, rpc, chain, config, wallet.HotSolanaAddress, job)
		if processErr != nil && !errors.Is(processErr, errCryptoSweepPending) {
			return processErr
		}
		if pending || errors.Is(processErr, errCryptoSweepPending) {
			return nil
		}
	}
	return nil
}

func (s *PaymentService) processCryptoSolanaSweepJob(ctx context.Context, rpc *cryptoSolanaClient, chain cryptoChainConfig, config CryptoSweepAdminNetwork, hotAddress string, job cryptoSweepJob) (bool, error) {
	if job.DestinationAddress != config.ApprovedTarget || job.SourceAddress == job.DestinationAddress {
		return false, s.markCryptoSweepReview(ctx, job.ID, "sweep_target_mismatch")
	}
	if job.SweepTxHash != "" {
		return s.reconcileCryptoSolanaSweepTransaction(ctx, rpc, job)
	}
	if job.Status != "queued" {
		return false, nil
	}
	owned, err := s.cryptoSweepSourceIsOwned(ctx, chain, job)
	if err != nil {
		return false, err
	}
	if !owned {
		return false, s.markCryptoSweepReview(ctx, job.ID, "deposit_address_ownership_mismatch")
	}
	amount, ok := parseCryptoSolanaUint64(job.RawAmount)
	if !ok || amount == 0 {
		return false, s.markCryptoSweepReview(ctx, job.ID, "deposit_amount_invalid")
	}
	assetAllowed := false
	for _, asset := range chain.Assets {
		if asset.Symbol == job.Asset.Symbol && asset.Contract == job.Asset.Contract && asset.Decimals == job.Asset.Decimals && asset.Native == job.Asset.Native {
			assetAllowed = true
			break
		}
	}
	if !assetAllowed || job.Asset.Native && (job.Asset.Symbol != "SOL" || job.Asset.Contract != "") || !job.Asset.Native && (job.Asset.Symbol != "USDT" && job.Asset.Symbol != "USDC") {
		return false, s.markCryptoSweepReview(ctx, job.ID, "deposit_asset_not_allowlisted")
	}
	source, err := solanago.PublicKeyFromBase58(job.SourceAddress)
	if err != nil || source.IsZero() {
		return false, s.markCryptoSweepReview(ctx, job.ID, "deposit_source_address_invalid")
	}
	destination, err := solanago.PublicKeyFromBase58(job.DestinationAddress)
	if err != nil || destination.IsZero() {
		return false, s.markCryptoSweepReview(ctx, job.ID, "sweep_target_invalid")
	}
	var sourceToken, destinationToken solanago.PublicKey
	var mint solanago.PublicKey
	accountRent := uint64(0)
	createDestinationToken := false
	if !job.Asset.Native {
		mint, err = solanago.PublicKeyFromBase58(job.Asset.Contract)
		if err != nil || mint.IsZero() || job.Asset.Decimals < 0 || job.Asset.Decimals > 255 {
			return false, s.markCryptoSweepReview(ctx, job.ID, "token_mint_invalid")
		}
		sourceToken, _, err = solanago.FindAssociatedTokenAddress(source, mint)
		if err != nil {
			return false, err
		}
		destinationToken, _, err = solanago.FindAssociatedTokenAddress(destination, mint)
		if err != nil {
			return false, err
		}
		account, exists, accountErr := rpc.tokenAccount(ctx, sourceToken)
		if accountErr != nil {
			return false, accountErr
		}
		if !exists || account.Mint != mint.String() || account.Owner != source.String() || account.Amount < amount {
			return false, s.markCryptoSweepReview(ctx, job.ID, "credited_token_balance_not_available")
		}
		destinationAccount, exists, accountErr := rpc.tokenAccount(ctx, destinationToken)
		if accountErr != nil {
			return false, accountErr
		}
		if exists {
			if destinationAccount.Mint != mint.String() || destinationAccount.Owner != destination.String() {
				return false, s.markCryptoSweepReview(ctx, job.ID, "destination_token_account_identity_mismatch")
			}
		} else {
			createDestinationToken = true
			if err := rpc.call(ctx, "getMinimumBalanceForRentExemption", []any{cryptoSolanaTokenAccountSize, map[string]any{"commitment": "finalized"}}, &accountRent); err != nil || accountRent == 0 {
				return false, errors.New("network Solana: token-account rent quote is unavailable")
			}
			maxRent, valid := parseCryptoSweepPositiveInteger(config.MaxAccountRent)
			if !valid || !maxRent.IsUint64() || accountRent > maxRent.Uint64() {
				return false, s.markCryptoSweepReview(ctx, job.ID, "token_account_rent_limit_exceeded")
			}
		}
	}
	var sourceBalanceResult struct {
		Value uint64 `json:"value"`
	}
	if err := rpc.call(ctx, "getBalance", []any{source.String(), map[string]any{"commitment": "finalized"}}, &sourceBalanceResult); err != nil {
		return false, err
	}
	sourceBalance := sourceBalanceResult.Value
	retain, valid := parseCryptoSweepUint64(config.RetainLamports)
	if !valid {
		return false, s.markCryptoSweepReview(ctx, job.ID, "retained_sol_limit_invalid")
	}
	if job.Asset.Native && sourceBalance < amount || !job.Asset.Native && sourceBalance < retain {
		return false, s.markCryptoSweepReview(ctx, job.ID, "source_sol_fee_reserve_insufficient")
	}
	hotPrivate, hotPublic, err := s.cryptoSweepSolanaKey(ctx, 0, true)
	if err != nil {
		return false, err
	}
	defer clear(hotPrivate)
	if hotPublic.String() != hotAddress {
		return false, s.markCryptoSweepReview(ctx, job.ID, "hot_wallet_derivation_mismatch")
	}
	depositPrivate, depositPublic, err := s.cryptoSweepSolanaKey(ctx, job.DerivationIndex, false)
	if err != nil {
		return false, err
	}
	defer clear(depositPrivate)
	if depositPublic.String() != job.SourceAddress {
		return false, s.markCryptoSweepReview(ctx, job.ID, "deposit_signer_derivation_mismatch")
	}
	blockhash, lastValid, err := rpc.latestBlockhash(ctx)
	if err != nil {
		return false, err
	}
	instructions := make([]solanago.Instruction, 0, 2)
	if createDestinationToken {
		instructions = append(instructions, associatedtokenaccount.NewCreateIdempotentInstruction(hotPublic, destination, mint).Build())
	}
	feePayer := depositPublic
	if job.Asset.Native {
		instructions = append(instructions, system.NewTransferInstruction(amount, depositPublic, destination).Build())
	} else {
		feePayer = hotPublic
		instructions = append(instructions, token.NewTransferCheckedInstruction(amount, uint8(job.Asset.Decimals), sourceToken, mint, destinationToken, depositPublic, nil).Build())
	}
	tx, err := solanago.NewTransaction(instructions, blockhash, solanago.TransactionPayer(feePayer))
	if err != nil {
		return false, err
	}
	message, err := tx.Message.MarshalBinary()
	if err != nil {
		return false, err
	}
	var feeResult struct {
		Value *uint64 `json:"value"`
	}
	if err := rpc.call(ctx, "getFeeForMessage", []any{base64.StdEncoding.EncodeToString(message), map[string]any{"commitment": "finalized"}}, &feeResult); err != nil || feeResult.Value == nil {
		return false, errors.New("network Solana: transaction fee quote is unavailable")
	}
	fee := *feeResult.Value
	maxFee, valid := parseCryptoSweepUint64(config.MaxFeeLamports)
	if !valid || fee > maxFee {
		return false, s.markCryptoSweepReview(ctx, job.ID, "solana_fee_limit_exceeded")
	}
	cost := new(big.Int).Add(new(big.Int).SetUint64(fee), new(big.Int).SetUint64(accountRent))
	if !s.sweepEconomics(ctx, chain, job.Asset, new(big.Int).SetUint64(amount), cost) {
		return false, s.deferCryptoCost(ctx, job.ID)
	}
	if job.Asset.Native {
		if fee > sourceBalance || amount > sourceBalance-fee || retain > sourceBalance-amount-fee {
			return false, s.markCryptoSweepReview(ctx, job.ID, "solana_retained_balance_or_fee_insufficient")
		}
	} else {
		var hotBalanceResult struct {
			Value uint64 `json:"value"`
		}
		if err := rpc.call(ctx, "getBalance", []any{hotPublic.String(), map[string]any{"commitment": "finalized"}}, &hotBalanceResult); err != nil {
			return false, err
		}
		hotBalance := hotBalanceResult.Value
		if fee > hotBalance || accountRent > hotBalance-fee || retain > hotBalance-accountRent-fee {
			return false, s.markCryptoSweepReview(ctx, job.ID, "hot_sol_fee_or_rent_reserve_insufficient")
		}
	}
	if _, err := tx.Sign(func(key solanago.PublicKey) *solanago.PrivateKey {
		if key == depositPublic {
			private := solanago.PrivateKey(depositPrivate)
			return &private
		}
		if key == hotPublic {
			private := solanago.PrivateKey(hotPrivate)
			return &private
		}
		return nil
	}); err != nil {
		return false, err
	}
	if len(tx.Signatures) == 0 || tx.Signatures[0].IsZero() {
		return false, errors.New("network Solana: signer did not produce a transaction signature")
	}
	raw, err := tx.MarshalBinary()
	if err != nil {
		return false, err
	}
	defer clear(raw)
	ciphertext, err := payment.SealSecret(base64.StdEncoding.EncodeToString(raw), s.cryptoConfigService.key)
	if err != nil {
		return false, err
	}
	if err := s.persistCryptoSolanaSweepTx(ctx, job.ID, tx.Signatures[0].String(), ciphertext, blockhash.String(), lastValid, fee, accountRent, config); err != nil {
		return false, err
	}
	return true, s.broadcastCryptoSolanaSweepTx(ctx, rpc, job.ID, tx.Signatures[0].String(), ciphertext, blockhash.String(), lastValid, 0)
}

func (s *PaymentService) cryptoSweepSolanaKey(ctx context.Context, index uint32, hot bool) (solanago.PrivateKey, solanago.PublicKey, error) {
	vault, err := s.cryptoConfigService.loadWalletVault(ctx)
	if err != nil {
		return nil, solanago.PublicKey{}, err
	}
	mnemonic := vault.DepositMnemonic
	if hot {
		mnemonic = vault.HotMnemonic
	}
	deriver, err := cryptowallet.NewDeriver(mnemonic)
	if err != nil {
		return nil, solanago.PublicKey{}, errors.New("cannot derive authorized Solana sweep signer")
	}
	defer deriver.Close()
	private, public, err := deriver.SolanaKey(index)
	return solanago.PrivateKey(private), public, err
}

func (s *PaymentService) persistCryptoSolanaSweepTx(ctx context.Context, jobID int64, signature, ciphertext, blockhash string, lastValid, fee, rent uint64, config CryptoSweepAdminNetwork) error {
	if lastValid == 0 || lastValid > uint64(^uint64(0)>>1) || fee == 0 {
		return errors.New("invalid Solana sweep transaction lifetime or fee")
	}
	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	rows, err := tx.QueryContext(ctx, `INSERT INTO crypto_sweep_daily_limits(chain,limit_day,fee_lamports,account_rent_lamports)
 VALUES('solana',(NOW() AT TIME ZONE 'UTC')::date,$1,$2)
 ON CONFLICT(chain,limit_day) DO UPDATE SET fee_lamports=crypto_sweep_daily_limits.fee_lamports+EXCLUDED.fee_lamports,
 account_rent_lamports=crypto_sweep_daily_limits.account_rent_lamports+EXCLUDED.account_rent_lamports,updated_at=NOW()
 WHERE crypto_sweep_daily_limits.fee_lamports+EXCLUDED.fee_lamports<=$3
   AND crypto_sweep_daily_limits.account_rent_lamports+EXCLUDED.account_rent_lamports<=$4
 RETURNING fee_lamports`, fee, rent, config.DailyFeeLamports, config.DailyAccountRent)
	if err != nil {
		return err
	}
	reserved := rows.Next()
	_ = rows.Close()
	if !reserved {
		_ = tx.Rollback()
		return s.markCryptoSweepReview(ctx, jobID, "daily_solana_fee_or_rent_limit_exceeded")
	}
	result, err := tx.ExecContext(ctx, `UPDATE crypto_sweep_jobs SET status='sweep_pending',sweep_tx_hash=$2,
 sweep_raw_tx_ciphertext=$3,sweep_attempts=0,sweep_recent_blockhash=$4,sweep_last_valid_block_height=$5,
 sweep_fee_lamports=$6,sweep_account_rent_lamports=$7,last_error='',updated_at=NOW()
 WHERE id=$1 AND chain='solana' AND status='queued' AND sweep_tx_hash=''`, jobID, signature, ciphertext, blockhash, lastValid, fee, rent)
	if err != nil {
		return err
	}
	updated, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if updated != 1 {
		return errors.New("network Solana: sweep state changed concurrently")
	}
	return tx.Commit()
}

func (s *PaymentService) broadcastCryptoSolanaSweepTx(ctx context.Context, rpc *cryptoSolanaClient, jobID int64, signature, ciphertext, blockhash string, lastValid uint64, attempts int) error {
	if attempts >= cryptoSweepMaxBroadcastAttempts {
		return s.markCryptoSweepReview(ctx, jobID, "solana_broadcast_attempt_limit")
	}
	if len(s.cryptoConfigService.key) != payment.AES256KeySize {
		return errors.New("cannot recover pending Solana transaction without the vault encryption key")
	}
	encodedText, err := payment.OpenSecret(ciphertext, s.cryptoConfigService.key)
	if err != nil {
		return s.markCryptoSweepReview(ctx, jobID, "pending_signed_transaction_unreadable")
	}
	encoded, err := base64.StdEncoding.DecodeString(encodedText)
	if err != nil {
		return s.markCryptoSweepReview(ctx, jobID, "pending_signed_transaction_unreadable")
	}
	tx, err := solanago.TransactionFromBytes(encoded)
	clear(encoded)
	if err != nil || tx == nil || len(tx.Signatures) == 0 || tx.Signatures[0].String() != signature || tx.Message.RecentBlockhash.String() != blockhash {
		return s.markCryptoSweepReview(ctx, jobID, "pending_signed_transaction_identity_mismatch")
	}
	var height uint64
	if err := rpc.call(ctx, "getBlockHeight", []any{map[string]any{"commitment": "finalized"}}, &height); err != nil {
		return err
	}
	if height > lastValid {
		return s.markCryptoSweepReview(ctx, jobID, "solana_blockhash_expired_signature_unconfirmed")
	}
	var returned string
	if err := rpc.call(ctx, "sendTransaction", []any{encodedText, map[string]any{"encoding": "base64", "skipPreflight": false, "preflightCommitment": "finalized", "maxRetries": 0}}, &returned); err == nil && returned != signature {
		return s.markCryptoSweepReview(ctx, jobID, "rpc_returned_unexpected_transaction_signature")
	}
	if _, err := s.entClient.ExecContext(ctx, `UPDATE crypto_sweep_jobs SET sweep_attempts=$2,last_error='broadcast_unconfirmed',updated_at=NOW()
 WHERE id=$1 AND chain='solana' AND status='sweep_pending' AND sweep_tx_hash=$3`, jobID, attempts+1, signature); err != nil {
		return err
	}
	return errCryptoSweepPending
}

func (s *PaymentService) reconcileCryptoSolanaSweepTransaction(ctx context.Context, rpc *cryptoSolanaClient, job cryptoSweepJob) (bool, error) {
	if job.SweepTxHash == "" || job.SweepLastValidBlockHeight == 0 {
		return false, s.markCryptoSweepReview(ctx, job.ID, "pending_solana_transaction_identity_missing")
	}
	statuses, found, err := rpc.signatureStatuses(ctx, job.SweepTxHash)
	if err != nil {
		return false, err
	}
	if found {
		if len(statuses) != 1 {
			return false, s.markCryptoSweepReview(ctx, job.ID, "solana_signature_status_malformed")
		}
		status := statuses[0]
		if len(status.Err) == 0 {
			return false, errSweepUnproven
		}
		if string(status.Err) != "null" {
			return false, s.markCryptoSweepReview(ctx, job.ID, "solana_sweep_transaction_failed")
		}
		if status.ConfirmationStatus != "finalized" {
			return true, errCryptoSweepPending
		}
		return s.finalizeCryptoSolanaSweep(ctx, rpc, job, status.Slot)
	}
	var height uint64
	if err := rpc.call(ctx, "getBlockHeight", []any{map[string]any{"commitment": "finalized"}}, &height); err != nil {
		return false, err
	}
	if height > job.SweepLastValidBlockHeight {
		return false, s.markCryptoSweepReview(ctx, job.ID, "solana_blockhash_expired_signature_unconfirmed")
	}
	return true, s.broadcastCryptoSolanaSweepTx(ctx, rpc, job.ID, job.SweepTxHash, job.SweepRawCiphertext, job.SweepRecentBlockhash, job.SweepLastValidBlockHeight, job.SweepAttempts)
}

func (s *PaymentService) finalizeCryptoSolanaSweep(ctx context.Context, rpc *cryptoSolanaClient, job cryptoSweepJob, slot uint64) (bool, error) {
	blockHash, proof, e := solanaSweepProof(ctx, rpc, job.SweepTxHash, slot)
	if errors.Is(e, errSweepUnproven) {
		return false, s.markCryptoSweepReview(ctx, job.ID, "solana_final_transaction_identity_invalid")
	}
	if e != nil {
		return false, e
	}
	resultUpdate, err := s.entClient.ExecContext(ctx, `UPDATE crypto_sweep_jobs SET sweep_rpc_evidence=$5::jsonb,status='swept',sweep_confirmed=TRUE,sweep_block_number=$2,
 sweep_block_hash=$3,sweep_canonical_checked_at=NOW(),sweep_raw_tx_ciphertext='',last_error='',updated_at=NOW()
	WHERE id=$1 AND chain='solana' AND status='sweep_pending' AND sweep_tx_hash=$4`, job.ID, slot, blockHash, job.SweepTxHash, proof.json())
	if err != nil {
		return false, err
	}
	updated, err := resultUpdate.RowsAffected()
	if err != nil {
		return false, err
	}
	if updated == 1 {
		s.auditCryptoSweepCompletion(ctx, job.ID, job.Chain, job.SweepTxHash, slot)
	}
	return true, errCryptoSweepPending
}

func (s *PaymentService) recheckCryptoSolanaSweepFinals(ctx context.Context, rpc *cryptoSolanaClient, chain cryptoChainConfig) error {
	rows, err := s.entClient.QueryContext(ctx, `SELECT id,deposit_tx_hash,deposit_log_index,user_id,source_address,derivation_index,
 destination_address,asset_symbol,asset_contract,asset_decimals,raw_amount::text,amount_cny::text,status,
 sweep_tx_hash,sweep_raw_tx_ciphertext,sweep_attempts,sweep_block_number,sweep_block_hash,sweep_recent_blockhash,
 sweep_last_valid_block_height,sweep_fee_lamports::text,sweep_account_rent_lamports::text
 FROM crypto_sweep_jobs WHERE chain='solana' AND status IN ('sweep_pending','swept')
 AND (status='sweep_pending' OR sweep_canonical_checked_at IS NULL OR sweep_canonical_checked_at<=NOW()-($1*INTERVAL '1 second'))
 ORDER BY id LIMIT 100`, int64(chain.RecheckEvery/time.Second))
	if err != nil {
		return err
	}
	var jobs []cryptoSweepJob
	for rows.Next() {
		var job cryptoSweepJob
		var index, block sql.NullInt64
		if err := rows.Scan(&job.ID, &job.DepositTxHash, &job.DepositLogIndex, &job.UserID, &job.SourceAddress, &index,
			&job.DestinationAddress, &job.Asset.Symbol, &job.Asset.Contract, &job.Asset.Decimals, &job.RawAmount, &job.AmountCNY, &job.Status,
			&job.SweepTxHash, &job.SweepRawCiphertext, &job.SweepAttempts, &block, &job.SweepBlockHash, &job.SweepRecentBlockhash,
			&job.SweepLastValidBlockHeight, &job.SweepFeeLamports, &job.SweepAccountRentLamports); err != nil {
			_ = rows.Close()
			return err
		}
		if !index.Valid || index.Int64 < 0 {
			_ = rows.Close()
			return s.markCryptoSweepReview(ctx, job.ID, "deposit_derivation_index_invalid")
		}
		job.DerivationIndex = uint32(index.Int64)
		job.SweepBlockNumber = sqlNullInt64{Int64: block.Int64, Valid: block.Valid}
		jobs = append(jobs, job)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	_ = rows.Close()
	for _, job := range jobs {
		if job.Status == "sweep_pending" {
			_, err := s.reconcileCryptoSolanaSweepTransaction(ctx, rpc, job)
			if err != nil && !errors.Is(err, errCryptoSweepPending) {
				return err
			}
			continue
		}
		statuses, found, err := rpc.signatureStatuses(ctx, job.SweepTxHash)
		if err != nil {
			return err
		}
		if !found || len(statuses) != 1 || statuses[0].ConfirmationStatus != "finalized" || string(statuses[0].Err) != "null" || (job.SweepBlockNumber.Valid && statuses[0].Slot != uint64(job.SweepBlockNumber.Int64)) {
			if err := s.markCryptoSweepReview(ctx, job.ID, "solana_final_sweep_signature_not_canonical"); err != nil {
				return err
			}
			continue
		}
		var block struct {
			Blockhash string `json:"blockhash"`
		}
		if err := rpc.call(ctx, "getBlock", []any{statuses[0].Slot, map[string]any{"commitment": "finalized", "transactionDetails": "none", "rewards": false, "maxSupportedTransactionVersion": 1}}, &block); err != nil {
			return err
		}
		if block.Blockhash != job.SweepBlockHash {
			if err := s.markCryptoSweepReview(ctx, job.ID, "solana_sweep_reorg_requires_manual_review"); err != nil {
				return err
			}
			continue
		}
		if _, err := s.entClient.ExecContext(ctx, `UPDATE crypto_sweep_jobs SET sweep_canonical_checked_at=NOW() WHERE id=$1 AND status='swept'`, job.ID); err != nil {
			return err
		}
	}
	return nil
}

func (s *PaymentService) auditCryptoSweepCompletion(ctx context.Context, jobID int64, chain, signature string, slot uint64) {
	s.auditCryptoSweepEvent(ctx, jobID, "CRYPTO_SWEEP_CONFIRMED", map[string]any{"chain": chain, "signature": signature, "slot": slot})
}

func (s *PaymentService) auditCryptoSweepEvent(ctx context.Context, jobID int64, action string, details map[string]any) {
	var orderID sql.NullInt64
	rows, err := s.entClient.QueryContext(ctx, `SELECT d.order_id FROM crypto_sweep_jobs j JOIN crypto_deposits d
 ON d.chain=j.chain AND d.tx_hash=j.deposit_tx_hash AND d.log_index=j.deposit_log_index WHERE j.id=$1`, jobID)
	if err != nil {
		return
	}
	if rows.Next() && rows.Scan(&orderID) == nil && orderID.Valid {
		details["job_id"] = jobID
		s.writeAuditLog(ctx, orderID.Int64, action, cryptoDepositMethod, details)
	}
	_ = rows.Close()
}

func (c *cryptoSolanaClient) latestBlockhash(ctx context.Context) (solanago.Hash, uint64, error) {
	var result struct {
		Value cryptoSolanaBlockhash `json:"value"`
	}
	if err := c.call(ctx, "getLatestBlockhash", []any{map[string]any{"commitment": "finalized"}}, &result); err != nil {
		return solanago.Hash{}, 0, err
	}
	hash, err := solanago.HashFromBase58(result.Value.Blockhash)
	if err != nil || result.Value.LastValidBlockHeight == 0 {
		return solanago.Hash{}, 0, errors.New("network Solana: latest blockhash identity is invalid")
	}
	return hash, result.Value.LastValidBlockHeight, nil
}

func (c *cryptoSolanaClient) signatureStatuses(ctx context.Context, signature string) ([]cryptoSolanaSignatureStatus, bool, error) {
	var result struct {
		Value []*cryptoSolanaSignatureStatus `json:"value"`
	}
	if err := c.call(ctx, "getSignatureStatuses", []any{[]string{signature}, map[string]any{"searchTransactionHistory": true}}, &result); err != nil {
		return nil, false, err
	}
	if len(result.Value) != 1 || result.Value[0] == nil {
		return nil, false, nil
	}
	return []cryptoSolanaSignatureStatus{*result.Value[0]}, true, nil
}

func (c *cryptoSolanaClient) tokenAccount(ctx context.Context, address solanago.PublicKey) (cryptoSolanaTokenAccount, bool, error) {
	var result struct {
		Value *cryptoSolanaAccountInfo `json:"value"`
	}
	if err := c.call(ctx, "getAccountInfo", []any{address.String(), map[string]any{"encoding": "base64", "commitment": "finalized"}}, &result); err != nil {
		return cryptoSolanaTokenAccount{}, false, err
	}
	if result.Value == nil {
		return cryptoSolanaTokenAccount{}, false, nil
	}
	if result.Value.Owner != token.ProgramID.String() || len(result.Value.Data) == 0 {
		return cryptoSolanaTokenAccount{}, false, errors.New("network Solana: token account is owned by an unexpected program")
	}
	var encoded string
	if err := json.Unmarshal(result.Value.Data[0], &encoded); err != nil {
		return cryptoSolanaTokenAccount{}, false, errors.New("network Solana: token account data is invalid")
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(data) != cryptoSolanaTokenAccountSize {
		return cryptoSolanaTokenAccount{}, false, errors.New("network Solana: token account layout is invalid")
	}
	account := cryptoSolanaTokenAccount{Mint: solanago.PublicKeyFromBytes(data[:32]).String(), Owner: solanago.PublicKeyFromBytes(data[32:64]).String(), Amount: binary.LittleEndian.Uint64(data[64:72])}
	clear(data)
	return account, true, nil
}

func parseCryptoSolanaUint(raw string) (uint64, bool) {
	value := strings.TrimSpace(raw)
	if value == "0" {
		return 0, true
	}
	parsed, ok := parseCryptoSweepPositiveInteger(value)
	if !ok || !parsed.IsUint64() {
		return 0, false
	}
	return parsed.Uint64(), true
}

func parseCryptoSolanaUint64(raw string) (uint64, bool) { return parseCryptoSolanaUint(raw) }

func parseCryptoSweepUint64(raw string) (uint64, bool) { return parseCryptoSolanaUint(raw) }

func solanaSweepProof(ctx context.Context, rpc *cryptoSolanaClient, signature string, slot uint64) (string, *rpcObservation, error) {
	var result struct {
		Slot      uint64 `json:"slot"`
		BlockTime *int64 `json:"blockTime"`
		Meta      *struct {
			Err json.RawMessage `json:"err"`
		} `json:"meta"`
		Transaction struct {
			Signatures []string `json:"signatures"`
		} `json:"transaction"`
	}
	proofCtx, proof := rpcEvidence(ctx, "getTransaction")
	if err := rpc.call(proofCtx, "getTransaction", []any{signature, map[string]any{"commitment": "finalized", "encoding": "jsonParsed", "maxSupportedTransactionVersion": 1}}, &result); err != nil {
		return "", nil, err
	}
	if slot == 0 || result.Slot != slot || result.Meta == nil || string(result.Meta.Err) != "null" || len(result.Transaction.Signatures) == 0 || result.Transaction.Signatures[0] != signature {
		return "", nil, errSweepUnproven
	}
	var block struct {
		Blockhash string `json:"blockhash"`
	}
	if err := rpc.call(ctx, "getBlock", []any{slot, map[string]any{"commitment": "finalized", "transactionDetails": "none", "rewards": false, "maxSupportedTransactionVersion": 1}}, &block); err != nil {
		return "", nil, err
	}
	if !validBase58PublicKey(block.Blockhash) {
		return "", nil, errSweepUnproven
	}

	return block.Blockhash, proof, nil
}
