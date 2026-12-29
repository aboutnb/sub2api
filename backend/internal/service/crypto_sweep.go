package service

import (
	"context"
	"crypto/ecdsa"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"strings"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/cryptowallet"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/shopspring/decimal"
)

const cryptoSweepMaxBroadcastAttempts = 5

var errCryptoSweepPending = errors.New("crypto sweep transaction remains pending")

type cryptoSweepJob struct {
	ID                        int64
	Chain                     string
	DepositTxHash             string
	DepositLogIndex           int64
	UserID                    int64
	SourceAddress             string
	DerivationIndex           uint32
	DestinationAddress        string
	Asset                     cryptoAsset
	RawAmount                 string
	AmountCNY                 string
	Status                    string
	GasAmountWei              string
	GasTxHash                 string
	GasRawCiphertext          string
	GasNonce                  sqlNullInt64
	GasAttempts               int
	GasConfirmed              bool
	SweepTxHash               string
	SweepRawCiphertext        string
	SweepNonce                sqlNullInt64
	SweepAttempts             int
	SweepBlockNumber          sqlNullInt64
	SweepBlockHash            string
	SweepRecentBlockhash      string
	SweepLastValidBlockHeight uint64
	SweepFeeLamports          string
	SweepAccountRentLamports  string
}

// sqlNullInt64 avoids exposing database/sql types from this internal DTO.
type sqlNullInt64 struct {
	Int64 int64
	Valid bool
}

type cryptoSweepDeposit struct {
	Hub             string
	InitHash        string
	Chain           string
	TxHash          string
	LogIndex        int64
	UserID          int64
	Address         string
	DerivationIndex sqlNullInt64
	Symbol          string
	Contract        string
	Decimals        int
	RawAmount       string
	TokenAmount     string
	Rate            string
}

type cryptoSweepReceipt struct {
	Logs            []cryptoLog `json:"logs"`
	Status          string      `json:"status"`
	TransactionHash string      `json:"transactionHash"`
	BlockNumber     string      `json:"blockNumber"`
	BlockHash       string      `json:"blockHash"`
}

type cryptoSweepAdminJob struct {
	ID                 int64     `json:"id"`
	Chain              string    `json:"chain"`
	SourceAddress      string    `json:"source_address"`
	DestinationAddress string    `json:"destination_address"`
	Asset              string    `json:"asset"`
	Amount             string    `json:"amount"`
	Status             string    `json:"status"`
	GasTxHash          string    `json:"gas_tx_hash,omitempty"`
	SweepTxHash        string    `json:"sweep_tx_hash,omitempty"`
	ReviewReason       string    `json:"review_reason,omitempty"`
	LastError          string    `json:"last_error,omitempty"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

func (s *PaymentService) runCryptoSweepChain(ctx context.Context, chain cryptoChainConfig) error {
	if s == nil || s.cryptoConfigService == nil || (!isCryptoEVMSweepChain(chain.Chain) && chain.Chain != cryptoChainSolana) {
		return nil
	}
	config, err := s.cryptoConfigService.GetSweepAdminConfig(ctx)
	if err != nil {
		return err
	}
	if !config.Enabled {
		return nil
	}
	var network *CryptoSweepAdminNetwork
	for index := range config.Networks {
		if config.Networks[index].Chain == chain.Chain {
			network = &config.Networks[index]
			break
		}
	}
	if network == nil || !network.Enabled {
		return nil
	}
	cutoff, planErr := s.sweepCutoff(ctx, config, chain.Chain)
	network.deferNew = cutoff.IsZero() || planErr != nil
	network.cutoff = cutoff
	if planErr != nil {
		slog.Warn("crypto sweep planning unavailable", "chain", chain.Chain)
	}
	if chain.Chain == cryptoChainSolana {
		return s.runCryptoSolanaSweepChainWithConfig(ctx, chain, *network)
	}
	return s.runCryptoSweepChainWithConfig(ctx, chain, *network)
}

func (s *PaymentService) runCryptoSweepChainWithConfig(ctx context.Context, chain cryptoChainConfig, network CryptoSweepAdminNetwork) error {
	if !isCryptoEVMSweepChain(chain.Chain) || !network.Enabled || network.Chain != chain.Chain {
		return errors.New("crypto sweep chain is not explicitly enabled")
	}
	if err := validateCryptoSweepLimits(network); err != nil {
		return fmt.Errorf("invalid %s sweep limits; execution stopped: %w", chain.Chain, err)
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
	if !wallet.approvesSweep(network) {
		return fmt.Errorf("%s sweep target approval does not match the saved destination", chain.Chain)
	}
	if _, err := newCryptoRPCClient(chain).chainHead(ctx, "latest"); err != nil {
		return err
	}
	if err := s.createCryptoSweepJobs(ctx, chain, network); err != nil {
		return err
	}
	if err := s.recheckCryptoSweepFinals(ctx, chain); err != nil {
		return err
	}
	jobs, err := s.listCryptoSweepJobsForExecution(ctx, chain.Chain)
	if err != nil {
		return err
	}
	for _, job := range jobs {
		pending, processErr := s.processCryptoSweepJob(ctx, chain, network, job)
		if processErr != nil && !errors.Is(processErr, errCryptoSweepPending) {
			return processErr
		}
		if pending || errors.Is(processErr, errCryptoSweepPending) {
			// Keep gas-payer nonce use serialized until its transaction is reconciled.
			return nil
		}
	}
	return nil
}

// The session advisory lock serializes signer nonce allocation across app
// replicas, including periods when a transaction is waiting for finality.
func (s *PaymentService) acquireCryptoSweepChainLock(ctx context.Context, chain string) (bool, func(), error) {
	driver, ok := s.entClient.Driver().(interface{ DB() *sql.DB })
	if !ok {
		return false, nil, errors.New("crypto sweep requires a PostgreSQL session lock")
	}
	conn, err := driver.DB().Conn(ctx)
	if err != nil {
		return false, nil, err
	}
	var locked bool
	if err := conn.QueryRowContext(ctx, `SELECT pg_try_advisory_lock(hashtextextended($1,0))`, "aivoza.crypto_sweep."+chain).Scan(&locked); err != nil {
		_ = conn.Close()
		return false, nil, err
	}
	unlock := func() {
		if locked {
			unlockCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			var unlocked bool
			_ = conn.QueryRowContext(unlockCtx, `SELECT pg_advisory_unlock(hashtextextended($1,0))`, "aivoza.crypto_sweep."+chain).Scan(&unlocked)
			cancel()
		}
		_ = conn.Close()
	}
	return locked, unlock, nil
}

func (s *PaymentService) createCryptoSweepJobs(ctx context.Context, chain cryptoChainConfig, config CryptoSweepAdminNetwork) error {
	if err := s.autoReconcileCrypto(ctx, chain); err != nil {
		return err
	}
	if config.deferNew {
		return nil
	}
	// Filter before LIMIT so dust cannot starve other owners. The hub flushes
	// all of one asset; include queued members when evaluating the total.
	minUSD, gasUSD, ready := decimal.Zero, decimal.Zero, false
	if isCryptoEVMSweepChain(chain.Chain) {
		rows, err := s.entClient.QueryContext(ctx, `SELECT 1 FROM crypto_deposits d
 JOIN crypto_deposit_addresses a ON a.chain=d.chain AND a.address=d.to_address AND a.user_id=d.user_id
 WHERE d.chain=$1 AND a.forwarder_hub<>'' AND d.status='credited' AND NOT d.provisional
 AND NOT EXISTS (SELECT 1 FROM crypto_sweep_jobs j WHERE j.chain=d.chain
 AND j.deposit_tx_hash=d.tx_hash AND j.deposit_log_index=d.log_index) LIMIT 1`, chain.Chain)
		if err != nil {
			return err
		}
		hasForwarder := rows.Next()
		err = rows.Err()
		_ = rows.Close()
		if err != nil {
			return err
		}
		if hasForwarder {
			minUSD, gasUSD, ready = s.forwarderPlanMinimum(ctx, chain, config)
		}
	}
	var cutoff any
	if !config.cutoff.IsZero() {
		cutoff = config.cutoff
	}
	minimumRaw := config.SweepMinPerAddress
	if minimumRaw == "" && chain.Chain == cryptoChainSolana {
		minimumRaw = "1"
	}
	perAddress, err := forwarderMinimum(minimumRaw)
	if err != nil {
		return err
	}
	var nativePrice decimal.Decimal
	for _, a := range chain.Assets {
		if a.Native {
			if chain.RateCNY.IsPositive() && chain.RatesCNY[a.Symbol].IsPositive() {
				nativePrice = chain.RatesCNY[a.Symbol].Div(chain.RateCNY)
			} else if gasUSD.IsPositive() {
				nativePrice = gasUSD
			} else {
				nativePrice, _ = s.forwarderGasUSD(ctx, chain.Chain)
			}
			break
		}
	}
	rows, err := s.entClient.QueryContext(ctx, `WITH eligible AS (
 SELECT d.chain,d.tx_hash,d.log_index,d.user_id,d.to_address,a.derivation_index,d.asset_symbol,d.asset_contract,
 d.asset_decimals,d.raw_amount,d.token_amount,d.rate,a.forwarder_hub,a.forwarder_init_hash,d.created_at,j.id AS job_id,
 sum(d.token_amount) OVER (PARTITION BY d.to_address,d.asset_symbol,d.asset_contract,d.asset_decimals) AS total
 FROM crypto_deposits d JOIN crypto_deposit_addresses a
 ON a.user_id=d.user_id AND a.chain=d.chain AND a.address=d.to_address
 JOIN payment_orders o ON o.id=d.order_id AND o.user_id=d.user_id AND o.status='COMPLETED' AND o.provider_key='crypto_chain_deposit'
 LEFT JOIN crypto_sweep_jobs j ON j.chain=d.chain AND j.deposit_tx_hash=d.tx_hash AND j.deposit_log_index=d.log_index
 WHERE d.chain=$1 AND d.status='credited' AND NOT d.provisional AND a.derivation_index IS NOT NULL
 AND ($6::timestamptz IS NULL OR d.created_at <= $6)
 AND (j.id IS NULL OR (a.forwarder_hub<>'' AND j.status='queued' AND j.forwarder_batch IS NULL))
 )
 SELECT chain,tx_hash,log_index,user_id,to_address,derivation_index,asset_symbol,asset_contract,asset_decimals,
 raw_amount::text,token_amount::text,rate::text,forwarder_hub,forwarder_init_hash
 FROM eligible WHERE job_id IS NULL AND (forwarder_hub<>'' OR total * CASE WHEN asset_contract='' THEN $7::numeric ELSE 1 END >= $5::numeric)
 AND (forwarder_hub='' OR
 ($2 AND total * CASE WHEN asset_contract='' THEN $3::numeric ELSE 1 END >= $4::numeric))
 ORDER BY created_at,tx_hash,log_index LIMIT 100`, chain.Chain, ready, gasUSD.String(), minUSD.String(), perAddress.String(), cutoff, nativePrice.String())
	if err != nil {
		return err
	}
	var deposits []cryptoSweepDeposit
	for rows.Next() {
		var deposit cryptoSweepDeposit
		var index sql.NullInt64
		if err := rows.Scan(&deposit.Chain, &deposit.TxHash, &deposit.LogIndex, &deposit.UserID, &deposit.Address, &index,
			&deposit.Symbol, &deposit.Contract, &deposit.Decimals, &deposit.RawAmount, &deposit.TokenAmount, &deposit.Rate, &deposit.Hub, &deposit.InitHash); err != nil {
			_ = rows.Close()
			return err
		}
		deposit.DerivationIndex = sqlNullInt64{Int64: index.Int64, Valid: index.Valid}
		deposits = append(deposits, deposit)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	_ = rows.Close()
	for _, deposit := range deposits {
		if err := s.createCryptoSweepJob(ctx, chain, config, deposit); err != nil {
			return err
		}
	}
	return nil
}

func (s *PaymentService) createCryptoSweepJob(ctx context.Context, chain cryptoChainConfig, config CryptoSweepAdminNetwork, deposit cryptoSweepDeposit) error {
	status, reviewReason := "queued", ""
	index := uint32(0)
	if !deposit.DerivationIndex.Valid || deposit.DerivationIndex.Int64 < 0 || deposit.DerivationIndex.Int64 > int64(^uint32(0)>>1) {
		status, reviewReason = "review", "deposit_derivation_index_invalid"
	} else {
		index = uint32(deposit.DerivationIndex.Int64)
		var derived string
		if deposit.Hub != "" {
			policy, err := loadForwarderPolicy()
			if pin := policy.lookup(deposit.Hub, deposit.InitHash); err == nil && pin != nil {
				derived = pin.address(index).Hex()
			}
		} else {
			var err error
			derived, err = s.cryptoConfigService.deriveDepositAddress(ctx, chain.Chain, index)
			if err != nil {
				return err
			}
		}
		if !cryptoSweepAddressEqual(chain.Chain, derived, deposit.Address) {
			status, reviewReason = "review", "deposit_address_derivation_mismatch"
		}
	}
	assetFound := false
	var asset cryptoAsset
	for _, configured := range chain.Assets {
		if configured.Symbol == deposit.Symbol && configured.Contract == deposit.Contract && configured.Decimals == deposit.Decimals {
			assetFound, asset = true, configured
			break
		}
	}
	if !assetFound {
		status, reviewReason = "review", "deposit_asset_not_allowlisted"
	}
	rawAmount, ok := new(big.Int).SetString(strings.TrimSpace(deposit.RawAmount), 10)
	if !ok || rawAmount.Sign() <= 0 {
		status, reviewReason = "review", "deposit_amount_invalid"
	}
	tokenAmount, amountErr := decimal.NewFromString(deposit.TokenAmount)
	rate, rateErr := decimal.NewFromString(deposit.Rate)
	amountCNY := tokenAmount.Mul(rate).Round(8)
	if amountErr != nil || rateErr != nil || !amountCNY.IsPositive() {
		status, reviewReason = "review", "deposit_rate_snapshot_invalid"
	}
	destination := config.ApprovedTarget
	if deposit.Hub != "" {
		policy, err := loadForwarderPolicy()
		pin := policy.lookup(deposit.Hub, deposit.InitHash)
		if err != nil || pin == nil {
			destination = ""
		} else {
			destination = pin.destination(chain.Chain, destination)
		}
		if destination == "" {
			status, reviewReason = "review", "unverified_treasury_pin"
		}
	}
	if chain.Chain != cryptoChainSolana {
		destination = strings.ToLower(destination)
	}
	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	result, err := tx.ExecContext(ctx, `INSERT INTO crypto_sweep_jobs(
 chain,deposit_tx_hash,deposit_log_index,user_id,source_address,derivation_index,destination_address,
 asset_symbol,asset_contract,asset_decimals,raw_amount,amount_cny,status,review_reason)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14) ON CONFLICT(chain,deposit_tx_hash,deposit_log_index) DO NOTHING`,
		chain.Chain, deposit.TxHash, deposit.LogIndex, deposit.UserID, deposit.Address, index, destination,
		deposit.Symbol, deposit.Contract, deposit.Decimals, deposit.RawAmount, amountCNY.String(), status, reviewReason)
	if err != nil {
		return err
	}
	inserted, err := result.RowsAffected()
	if err != nil || inserted == 0 {
		return err
	}
	finalStatus := status
	if status == "queued" {
		reserved, reserveErr := reserveCryptoSweepAmount(ctx, tx, chain.Chain, amountCNY.String(), config)
		if reserveErr != nil {
			return reserveErr
		}
		if !reserved {
			if _, err := tx.ExecContext(ctx, `UPDATE crypto_sweep_jobs SET status='review',review_reason='daily_sweep_limit_exceeded',updated_at=NOW()
 WHERE chain=$1 AND deposit_tx_hash=$2 AND deposit_log_index=$3`, chain.Chain, deposit.TxHash, deposit.LogIndex); err != nil {
				return err
			}
			finalStatus = "review"
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	if orderID := s.cryptoDepositOrderID(ctx, deposit.Chain, deposit.TxHash, deposit.LogIndex); orderID > 0 {
		action := "CRYPTO_SWEEP_QUEUED"
		details := map[string]any{"chain": chain.Chain, "asset": asset.Symbol, "tx_hash": deposit.TxHash, "log_index": deposit.LogIndex}
		if finalStatus == "review" {
			action = "CRYPTO_SWEEP_MANUAL_REVIEW"
			if reviewReason == "" {
				reviewReason = "daily_sweep_limit_exceeded"
			}
			details["reason"] = reviewReason
		}
		s.writeAuditLog(ctx, orderID, action, cryptoDepositMethod, details)
	}
	return nil
}

func reserveCryptoSweepAmount(ctx context.Context, tx *dbent.Tx, chain, amount string, config CryptoSweepAdminNetwork) (bool, error) {
	rows, err := tx.QueryContext(ctx, `INSERT INTO crypto_sweep_daily_limits(chain,limit_day,sweep_count,sweep_amount_cny)
 SELECT $1,(NOW() AT TIME ZONE 'UTC')::date,1,$2::numeric WHERE $2::numeric <= $4::numeric AND $3::bigint>0
 ON CONFLICT(chain,limit_day) DO UPDATE SET sweep_count=crypto_sweep_daily_limits.sweep_count+1,
 sweep_amount_cny=crypto_sweep_daily_limits.sweep_amount_cny+EXCLUDED.sweep_amount_cny,updated_at=NOW()
 WHERE crypto_sweep_daily_limits.sweep_count<$3
   AND crypto_sweep_daily_limits.sweep_amount_cny+EXCLUDED.sweep_amount_cny<=$4
 RETURNING sweep_count`, chain, amount, int64(config.DailySweepCount), config.DailySweepAmountCNY)
	if err != nil {
		return false, err
	}
	defer func() { _ = rows.Close() }()
	return rows.Next(), rows.Err()
}

func (s *PaymentService) cryptoDepositOrderID(ctx context.Context, chain, txHash string, logIndex int64) int64 {
	var orderID sql.NullInt64
	rows, err := s.entClient.QueryContext(ctx, `SELECT order_id FROM crypto_deposits WHERE chain=$1 AND tx_hash=$2 AND log_index=$3`, chain, txHash, logIndex)
	if err != nil {
		return 0
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() || rows.Scan(&orderID) != nil || !orderID.Valid {
		return 0
	}
	return orderID.Int64
}

func (s *PaymentService) listCryptoSweepJobsForExecution(ctx context.Context, chain string) ([]cryptoSweepJob, error) {
	// A forwarder flushes its whole asset balance. Wait for the next planning
	// page if any completed deposit for this batch still lacks a job.
	rows, err := s.entClient.QueryContext(ctx, `SELECT id,chain,deposit_tx_hash,deposit_log_index,user_id,source_address,derivation_index,
 destination_address,asset_symbol,asset_contract,asset_decimals,raw_amount::text,amount_cny::text,status,gas_amount_wei::text,
 gas_tx_hash,gas_raw_tx_ciphertext,gas_nonce,gas_attempts,gas_confirmed,
 sweep_tx_hash,sweep_raw_tx_ciphertext,sweep_nonce,sweep_attempts,sweep_block_number,sweep_block_hash,
 sweep_recent_blockhash,sweep_last_valid_block_height,sweep_fee_lamports::text,sweep_account_rent_lamports::text
 FROM crypto_sweep_jobs j WHERE chain=$1 AND status IN ('queued','gas_pending','sweep_pending')
 AND (j.status<>'queued' OR NOT EXISTS (
   SELECT 1 FROM crypto_deposit_addresses a
   JOIN crypto_deposits d ON d.chain=a.chain AND d.user_id=a.user_id AND d.to_address=a.address
   JOIN payment_orders o ON o.id=d.order_id AND o.user_id=d.user_id AND o.status='COMPLETED' AND o.provider_key='crypto_chain_deposit'
   WHERE a.chain=j.chain AND a.address=j.source_address AND a.user_id=j.user_id AND a.forwarder_hub<>''
   AND d.asset_contract=j.asset_contract AND d.status='credited' AND NOT d.provisional
   AND NOT EXISTS (SELECT 1 FROM crypto_sweep_jobs other WHERE other.chain=d.chain
     AND other.deposit_tx_hash=d.tx_hash AND other.deposit_log_index=d.log_index)))
 AND (forwarder_batch IS NULL OR forwarder_batch=id) ORDER BY (status='queued'),updated_at,id LIMIT 100`, chain)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var jobs []cryptoSweepJob
	for rows.Next() {
		var job cryptoSweepJob
		var index, gasNonce, sweepNonce, sweepBlock sql.NullInt64
		if err := rows.Scan(&job.ID, &job.Chain, &job.DepositTxHash, &job.DepositLogIndex, &job.UserID, &job.SourceAddress, &index,
			&job.DestinationAddress, &job.Asset.Symbol, &job.Asset.Contract, &job.Asset.Decimals, &job.RawAmount, &job.AmountCNY, &job.Status,
			&job.GasAmountWei, &job.GasTxHash, &job.GasRawCiphertext, &gasNonce, &job.GasAttempts, &job.GasConfirmed,
			&job.SweepTxHash, &job.SweepRawCiphertext, &sweepNonce, &job.SweepAttempts, &sweepBlock, &job.SweepBlockHash,
			&job.SweepRecentBlockhash, &job.SweepLastValidBlockHeight, &job.SweepFeeLamports, &job.SweepAccountRentLamports); err != nil {
			return nil, err
		}
		job.Asset.Native = job.Asset.Contract == ""
		job.DerivationIndex = uint32(index.Int64)
		job.GasNonce = sqlNullInt64{Int64: gasNonce.Int64, Valid: gasNonce.Valid}
		job.SweepNonce = sqlNullInt64{Int64: sweepNonce.Int64, Valid: sweepNonce.Valid}
		job.SweepBlockNumber = sqlNullInt64{Int64: sweepBlock.Int64, Valid: sweepBlock.Valid}
		jobs = append(jobs, job)
	}
	return jobs, rows.Err()
}

func (s *PaymentService) recheckCryptoSweepFinals(ctx context.Context, chain cryptoChainConfig) error {
	rows, err := s.entClient.QueryContext(ctx, `SELECT id,gas_tx_hash,gas_block_number,gas_block_hash,sweep_tx_hash,sweep_block_number,sweep_block_hash
 FROM crypto_sweep_jobs WHERE chain=$1 AND status IN ('queued','sweep_pending','swept')
 AND ((gas_confirmed AND gas_block_number IS NOT NULL AND (gas_canonical_checked_at IS NULL OR gas_canonical_checked_at<=NOW()-($2*INTERVAL '1 second')))
   OR (sweep_confirmed AND sweep_block_number IS NOT NULL AND (sweep_canonical_checked_at IS NULL OR sweep_canonical_checked_at<=NOW()-($2*INTERVAL '1 second'))))
 ORDER BY id LIMIT 100`, chain.Chain, int64(chain.RecheckEvery/time.Second))
	if err != nil {
		return err
	}
	type confirmation struct {
		id             int64
		gasHash        string
		gasBlock       sql.NullInt64
		gasBlockHash   string
		sweepHash      string
		sweepBlock     sql.NullInt64
		sweepBlockHash string
	}
	var pending []confirmation
	for rows.Next() {
		var item confirmation
		if err := rows.Scan(&item.id, &item.gasHash, &item.gasBlock, &item.gasBlockHash, &item.sweepHash, &item.sweepBlock, &item.sweepBlockHash); err != nil {
			_ = rows.Close()
			return err
		}
		pending = append(pending, item)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	_ = rows.Close()
	rpc := newCryptoRPCClient(chain)
	for _, item := range pending {
		if item.gasHash != "" && item.gasBlock.Valid {
			canonical, err := rpc.canonicalSweepBlock(ctx, item.gasBlock.Int64, item.gasBlockHash)
			if err != nil {
				return err
			}
			if !canonical {
				if err := s.markCryptoSweepReview(ctx, item.id, "gas_topup_reorg_requires_manual_review"); err != nil {
					return err
				}
				continue
			}
			if _, err := s.entClient.ExecContext(ctx, `UPDATE crypto_sweep_jobs SET gas_canonical_checked_at=NOW() WHERE id=$1`, item.id); err != nil {
				return err
			}
		}
		if item.sweepHash != "" && item.sweepBlock.Valid {
			canonical, err := rpc.canonicalSweepBlock(ctx, item.sweepBlock.Int64, item.sweepBlockHash)
			if err != nil {
				return err
			}
			if !canonical {
				if err := s.markCryptoSweepReview(ctx, item.id, "sweep_reorg_requires_manual_review"); err != nil {
					return err
				}
				continue
			}
			if _, err := s.entClient.ExecContext(ctx, `UPDATE crypto_sweep_jobs SET sweep_canonical_checked_at=NOW() WHERE id=$1`, item.id); err != nil {
				return err
			}
		}
	}
	return nil
}

func (r *cryptoRPCClient) canonicalSweepBlock(ctx context.Context, height int64, expectedHash string) (bool, error) {
	if height <= 0 || !cryptoHex(expectedHash, 32) {
		return false, errors.New("stored crypto sweep block identity is invalid")
	}
	var block struct {
		Number string `json:"number"`
		Hash   string `json:"hash"`
	}
	if err := r.call(ctx, "eth_getBlockByNumber", []any{fmt.Sprintf("0x%x", height), false}, &block); err != nil {
		return false, err
	}
	if block.Number != fmt.Sprintf("0x%x", height) || !cryptoHex(block.Hash, 32) {
		return false, errors.New("crypto sweep canonical block identity is malformed")
	}
	return strings.EqualFold(block.Hash, expectedHash), nil
}

func (s *PaymentService) markCryptoSweepReview(ctx context.Context, jobID int64, reason string) error {
	result, err := s.entClient.ExecContext(ctx, `UPDATE crypto_sweep_jobs SET status='review',review_reason=$2,updated_at=NOW()
 WHERE (id=$1 OR (forwarder_batch=$1 AND status='sweep_pending')) AND status<>'review'`, jobID, reason)
	if err == nil {
		updated, rowsErr := result.RowsAffected()
		if rowsErr != nil || updated == 0 {
			return rowsErr
		}
		slog.Warn("crypto sweep requires review", "job_id", jobID, "reason", reason)
		var orderID sql.NullInt64
		rows, queryErr := s.entClient.QueryContext(ctx, `SELECT d.order_id FROM crypto_sweep_jobs j JOIN crypto_deposits d
 ON d.chain=j.chain AND d.tx_hash=j.deposit_tx_hash AND d.log_index=j.deposit_log_index WHERE j.id=$1`, jobID)
		if queryErr == nil {
			if rows.Next() && rows.Scan(&orderID) == nil && orderID.Valid {
				s.writeAuditLog(ctx, orderID.Int64, "CRYPTO_SWEEP_MANUAL_REVIEW", cryptoDepositMethod, map[string]any{"job_id": jobID, "reason": reason})
			}
			_ = rows.Close()
		}
	}
	return err
}

func cryptoSweepRPC(ctx context.Context, rpc *cryptoRPCClient, method string, params []any, destination any, allowNull bool) (bool, error) {
	return rpc.pool.call(ctx, method, params, destination, allowNull)
}

func cryptoSweepQuantity(value string) (*big.Int, error) {
	if !strings.HasPrefix(value, "0x") || len(value) < 3 {
		return nil, errors.New("invalid EVM quantity")
	}
	parsed, ok := new(big.Int).SetString(value[2:], 16)
	if !ok || parsed.Sign() < 0 {
		return nil, errors.New("invalid EVM quantity")
	}
	return parsed, nil
}

func cryptoSweepHex(value *big.Int) string {
	if value == nil || value.Sign() < 0 {
		return "0x0"
	}
	return "0x" + value.Text(16)
}

func cryptoSweepTokenBalanceCall(address string) string {
	return "0x70a08231" + strings.Repeat("0", 24) + strings.TrimPrefix(strings.ToLower(address), "0x")
}

func cryptoSweepTokenTransferData(destination common.Address, amount *big.Int) []byte {
	encoded := make([]byte, 4+32+32)
	copy(encoded[:4], []byte{0xa9, 0x05, 0x9c, 0xbb})
	copy(encoded[4+12:4+32], destination.Bytes())
	amount.FillBytes(encoded[4+32:])
	return encoded
}

func (s *PaymentService) processCryptoSweepJob(ctx context.Context, chain cryptoChainConfig, config CryptoSweepAdminNetwork, job cryptoSweepJob) (bool, error) {
	rpc := newCryptoRPCClient(chain)
	pin, err := s.sweepForwarder(ctx, job)
	if errors.Is(err, errForwarderSource) && job.Status == "queued" {
		return false, s.markCryptoSweepReview(ctx, job.ID, "deposit_address_ownership_mismatch")
	}
	if err != nil {
		return false, err
	}
	if pin != nil {
		return s.processForwarderSweep(ctx, rpc, config, job, *pin)
	}
	if !cryptoSweepAddressEqual(chain.Chain, job.DestinationAddress, config.ApprovedTarget) || cryptoSweepAddressEqual(chain.Chain, job.SourceAddress, job.DestinationAddress) {
		return false, s.markCryptoSweepReview(ctx, job.ID, "sweep_target_mismatch")
	}
	if job.GasTxHash != "" && !job.GasConfirmed {
		return s.reconcileCryptoSweepTransaction(ctx, rpc, chain, job, true)
	}
	if job.SweepTxHash != "" {
		return s.reconcileCryptoSweepTransaction(ctx, rpc, chain, job, false)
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
	amount, ok := new(big.Int).SetString(job.RawAmount, 10)
	if !ok || amount.Sign() <= 0 || amount.BitLen() > 256 {
		return false, s.markCryptoSweepReview(ctx, job.ID, "deposit_amount_invalid")
	}
	source := common.HexToAddress(job.SourceAddress)
	destination := common.HexToAddress(job.DestinationAddress)
	txTo := destination
	var data []byte
	value := new(big.Int)
	if job.Asset.Native {
		value.Set(amount)
	} else {
		txTo = common.HexToAddress(job.Asset.Contract)
		data = cryptoSweepTokenTransferData(destination, amount)
	}
	estimateArgs := []any{map[string]any{"from": source.Hex(), "to": txTo.Hex(), "value": cryptoSweepHex(value), "data": "0x" + hex.EncodeToString(data)}, "latest"}
	if job.Asset.Native {
		estimateArgs = []any{map[string]any{"from": source.Hex(), "to": txTo.Hex(), "value": cryptoSweepHex(value)}, "latest"}
	}
	var estimated string
	if _, err := cryptoSweepRPC(ctx, rpc, "eth_estimateGas", estimateArgs, &estimated, false); err != nil {
		return false, err
	}
	gasLimit, err := cryptoSweepParseGasLimit(estimated)
	if err != nil {
		return false, s.markCryptoSweepReview(ctx, job.ID, "gas_estimate_invalid")
	}
	price, err := cryptoSweepGasPrice(ctx, rpc)
	if err != nil {
		return false, err
	}
	fee := new(big.Int).Mul(new(big.Int).SetUint64(gasLimit), price)
	maxFee, ok := parseCryptoSweepPositiveInteger(config.MaxGasFeeWei)
	if !ok || fee.Cmp(maxFee) > 0 {
		return false, s.markCryptoSweepReview(ctx, job.ID, "gas_fee_limit_exceeded")
	}
	if !job.Asset.Native {
		balance, balanceErr := cryptoSweepTokenBalance(ctx, rpc, job.Asset.Contract, source)
		if balanceErr != nil {
			return false, balanceErr
		}
		if balance.Cmp(amount) < 0 {
			return false, s.markCryptoSweepReview(ctx, job.ID, "credited_token_balance_not_available")
		}
	}
	nativeBalance, err := cryptoSweepNativeBalance(ctx, rpc, source)
	if err != nil {
		return false, err
	}
	required := new(big.Int).Set(fee)
	if job.Asset.Native {
		required.Add(required, amount)
	}
	cost := new(big.Int).Set(fee)
	if nativeBalance.Cmp(required) < 0 || job.GasConfirmed {
		cost.Add(cost, new(big.Int).Mul(price, big.NewInt(21000)))
	}
	if !s.sweepEconomics(ctx, chain, job.Asset, amount, cost) {
		return false, s.deferCryptoCost(ctx, job.ID)
	}
	if nativeBalance.Cmp(required) < 0 {
		if job.Asset.Native && nativeBalance.Cmp(amount) < 0 {
			return false, s.markCryptoSweepReview(ctx, job.ID, "credited_native_balance_not_available")
		}
		if job.GasTxHash != "" && job.GasConfirmed {
			return false, s.markCryptoSweepReview(ctx, job.ID, "confirmed_gas_topup_balance_unavailable")
		}
		if err := s.prepareCryptoSweepGasTopUp(ctx, rpc, chain, config, job, source, nativeBalance, required); err != nil {
			return false, err
		}
		return true, errCryptoSweepPending
	}
	if err := s.prepareCryptoSweepTransaction(ctx, rpc, chain, config, job, source, txTo, amount, data, gasLimit, price); err != nil {
		return false, err
	}
	return true, errCryptoSweepPending
}

func (s *PaymentService) cryptoSweepSourceIsOwned(ctx context.Context, chain cryptoChainConfig, job cryptoSweepJob) (bool, error) {
	var assigned string
	var index sql.NullInt64
	rows, err := s.entClient.QueryContext(ctx, `SELECT address,derivation_index FROM crypto_deposit_addresses
	 WHERE user_id=$1 AND chain=$2 AND address=$3 AND forwarder_hub=''`, job.UserID, chain.Chain, job.SourceAddress)
	if err != nil {
		return false, err
	}
	if !rows.Next() {
		_ = rows.Close()
		return false, nil
	}
	err = rows.Scan(&assigned, &index)
	_ = rows.Close()
	if err != nil {
		return false, err
	}
	if !index.Valid || index.Int64 < 0 || index.Int64 != int64(job.DerivationIndex) || !cryptoSweepAddressEqual(chain.Chain, assigned, job.SourceAddress) {
		return false, nil
	}
	derived, err := s.cryptoConfigService.deriveDepositAddress(ctx, chain.Chain, job.DerivationIndex)
	if err != nil {
		return false, err
	}
	return cryptoSweepAddressEqual(chain.Chain, derived, assigned) && cryptoSweepAddressEqual(chain.Chain, derived, job.SourceAddress), nil
}

func cryptoSweepAddressEqual(chain, left, right string) bool {
	if chain == cryptoChainSolana {
		return left == right
	}
	return strings.EqualFold(left, right)
}

func cryptoSweepGasPrice(ctx context.Context, rpc *cryptoRPCClient) (*big.Int, error) {
	var raw string
	if _, err := cryptoSweepRPC(ctx, rpc, "eth_gasPrice", nil, &raw, false); err != nil {
		return nil, err
	}
	price, err := cryptoSweepQuantity(raw)
	if err != nil || price.Sign() <= 0 {
		return nil, errors.New("RPC returned an invalid gas price")
	}
	floor := map[string]int64{"bsc": 50_000_000, "polygon": 30_000_000_000, "ethereum": 1_000_000_000, "plasma": 1_000_000_000}[rpc.chain.Chain]
	if price.Cmp(big.NewInt(floor)) < 0 {
		return big.NewInt(floor), nil
	}
	return price, nil
}

func cryptoSweepNonce(ctx context.Context, rpc *cryptoRPCClient, address common.Address) (uint64, error) {
	var raw string
	if _, err := cryptoSweepRPC(ctx, rpc, "eth_getTransactionCount", []any{address.Hex(), "pending"}, &raw, false); err != nil {
		return 0, err
	}
	return cryptoSweepParseNonce(raw)
}

func cryptoSweepNativeBalance(ctx context.Context, rpc *cryptoRPCClient, address common.Address) (*big.Int, error) {
	var raw string
	if _, err := cryptoSweepRPC(ctx, rpc, "eth_getBalance", []any{address.Hex(), "latest"}, &raw, false); err != nil {
		return nil, err
	}
	return cryptoSweepQuantity(raw)
}

func cryptoSweepTokenBalance(ctx context.Context, rpc *cryptoRPCClient, contract string, address common.Address) (*big.Int, error) {
	var raw string
	if _, err := cryptoSweepRPC(ctx, rpc, "eth_call", []any{map[string]string{"to": contract, "data": cryptoSweepTokenBalanceCall(address.Hex())}, "latest"}, &raw, false); err != nil {
		return nil, err
	}
	return cryptoSweepQuantity(raw)
}

func (s *PaymentService) prepareCryptoSweepGasTopUp(ctx context.Context, rpc *cryptoRPCClient, chain cryptoChainConfig, config CryptoSweepAdminNetwork, job cryptoSweepJob, source common.Address, sourceBalance, required *big.Int) error {
	amount, ok := parseCryptoSweepPositiveInteger(config.GasTopUpWei)
	if !ok {
		return s.markCryptoSweepReview(ctx, job.ID, "gas_topup_limit_disabled")
	}
	hotKey, hotAddress, err := s.cryptoSweepEVMKey(ctx, 0, true)
	if err != nil {
		return err
	}
	defer cryptowallet.ClearEVMKey(hotKey)
	nativeBalance, err := cryptoSweepNativeBalance(ctx, rpc, hotAddress)
	if err != nil {
		return err
	}
	price, err := cryptoSweepGasPrice(ctx, rpc)
	if err != nil {
		return err
	}
	gasLimit := uint64(21000)
	fee := new(big.Int).Mul(new(big.Int).SetUint64(gasLimit), price)
	maxFee, ok := parseCryptoSweepPositiveInteger(config.MaxGasFeeWei)
	if !ok || fee.Cmp(maxFee) > 0 {
		return s.markCryptoSweepReview(ctx, job.ID, "gas_fee_limit_exceeded")
	}
	if new(big.Int).Add(new(big.Int).Set(sourceBalance), amount).Cmp(required) < 0 {
		return s.markCryptoSweepReview(ctx, job.ID, "gas_topup_would_not_cover_required_fee")
	}
	amount = new(big.Int).Sub(required, sourceBalance)
	if nativeBalance.Cmp(new(big.Int).Add(new(big.Int).Set(amount), fee)) < 0 {
		return s.markCryptoSweepReview(ctx, job.ID, "gas_wallet_underfunded")
	}
	nonce, err := cryptoSweepNonce(ctx, rpc, hotAddress)
	if err != nil {
		return err
	}
	raw, hash, err := signCryptoSweepTransaction(hotKey, chain.ChainID, nonce, source, amount, nil, gasLimit, price)
	if err != nil {
		return err
	}
	ciphertext, err := payment.SealSecret(raw, s.cryptoConfigService.key)
	if err != nil {
		return err
	}
	if err := s.persistCryptoSweepGasTx(ctx, job.ID, chain.Chain, amount.String(), hash, ciphertext, nonce, config); err != nil {
		return err
	}
	return s.broadcastCryptoSweepRawTx(ctx, rpc, job.ID, true, hash, ciphertext, 0)
}

func (s *PaymentService) prepareCryptoSweepTransaction(ctx context.Context, rpc *cryptoRPCClient, chain cryptoChainConfig, config CryptoSweepAdminNetwork, job cryptoSweepJob, source, destination common.Address, amount *big.Int, data []byte, gasLimit uint64, price *big.Int) error {
	nonce, err := cryptoSweepNonce(ctx, rpc, source)
	if err != nil {
		return err
	}
	depositKey, depositAddress, err := s.cryptoSweepEVMKey(ctx, job.DerivationIndex, false)
	if err != nil {
		return err
	}
	defer cryptowallet.ClearEVMKey(depositKey)
	if !strings.EqualFold(strings.ToLower(depositAddress.Hex()), job.SourceAddress) {
		return s.markCryptoSweepReview(ctx, job.ID, "deposit_signer_derivation_mismatch")
	}
	value := new(big.Int)
	if job.Asset.Native {
		value.Set(amount)
	}
	raw, hash, err := signCryptoSweepTransaction(depositKey, chain.ChainID, nonce, destination, value, data, gasLimit, price)
	if err != nil {
		return err
	}
	ciphertext, err := payment.SealSecret(raw, s.cryptoConfigService.key)
	if err != nil {
		return err
	}
	if err := s.persistCryptoSweepTx(ctx, job.ID, hash, ciphertext, nonce); err != nil {
		return err
	}
	return s.broadcastCryptoSweepRawTx(ctx, rpc, job.ID, false, hash, ciphertext, 0)
}

func (s *PaymentService) cryptoSweepEVMKey(ctx context.Context, index uint32, hot bool) (*ecdsa.PrivateKey, common.Address, error) {
	vault, err := s.cryptoConfigService.loadWalletVault(ctx)
	if err != nil {
		return nil, common.Address{}, err
	}
	mnemonic := vault.DepositMnemonic
	if hot {
		mnemonic = vault.HotMnemonic
	}
	deriver, err := cryptowallet.NewDeriver(mnemonic)
	if err != nil {
		return nil, common.Address{}, errors.New("cannot derive authorized sweep signer")
	}
	defer deriver.Close()
	return deriver.EVMKey(index)
}

func (s *PaymentService) persistCryptoSweepGasTx(ctx context.Context, jobID int64, chain, amount, hash, ciphertext string, nonce uint64, config CryptoSweepAdminNetwork) error {
	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	rows, err := tx.QueryContext(ctx, `INSERT INTO crypto_sweep_daily_limits(chain,limit_day,gas_topup_count,gas_topup_wei)
 VALUES($1,(NOW() AT TIME ZONE 'UTC')::date,1,$2)
 ON CONFLICT(chain,limit_day) DO UPDATE SET gas_topup_count=crypto_sweep_daily_limits.gas_topup_count+1,
 gas_topup_wei=crypto_sweep_daily_limits.gas_topup_wei+EXCLUDED.gas_topup_wei,updated_at=NOW()
 WHERE crypto_sweep_daily_limits.gas_topup_count<$3
   AND crypto_sweep_daily_limits.gas_topup_wei+EXCLUDED.gas_topup_wei<=$4
 RETURNING gas_topup_count`, chain, amount, int64(config.DailyGasTopUpCount), config.DailyGasTopUpWei)
	if err != nil {
		return err
	}
	reserved := rows.Next()
	_ = rows.Close()
	if !reserved {
		_ = tx.Rollback()
		if err := s.markCryptoSweepReview(ctx, jobID, "daily_gas_topup_limit_exceeded"); err != nil {
			return err
		}
		return nil
	}
	result, err := tx.ExecContext(ctx, `UPDATE crypto_sweep_jobs SET status='gas_pending',gas_amount_wei=$2,gas_tx_hash=$3,
 gas_raw_tx_ciphertext=$4,gas_nonce=$5,gas_attempts=0,last_error='',updated_at=NOW()
 WHERE id=$1 AND status='queued' AND gas_tx_hash=''`, jobID, amount, hash, ciphertext, int64(nonce))
	if err != nil {
		return err
	}
	updated, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if updated != 1 {
		return errors.New("crypto sweep gas state changed concurrently")
	}
	return tx.Commit()
}

func (s *PaymentService) persistCryptoSweepTx(ctx context.Context, jobID int64, hash, ciphertext string, nonce uint64) error {
	result, err := s.entClient.ExecContext(ctx, `UPDATE crypto_sweep_jobs SET status='sweep_pending',sweep_tx_hash=$2,
 sweep_raw_tx_ciphertext=$3,sweep_nonce=$4,sweep_attempts=0,last_error='',updated_at=NOW()
 WHERE id=$1 AND status='queued' AND sweep_tx_hash='' AND (gas_tx_hash='' OR gas_confirmed)`, jobID, hash, ciphertext, int64(nonce))
	if err != nil {
		return err
	}
	updated, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if updated != 1 {
		return errors.New("crypto sweep state changed concurrently")
	}
	return nil
}

func (s *PaymentService) broadcastCryptoSweepRawTx(ctx context.Context, rpc *cryptoRPCClient, jobID int64, gas bool, localHash, ciphertext string, attempts int) error {
	if attempts >= cryptoSweepMaxBroadcastAttempts {
		reason := "sweep_broadcast_attempt_limit"
		if gas {
			reason = "gas_broadcast_attempt_limit"
		}
		return s.markCryptoSweepReview(ctx, jobID, reason)
	}
	if len(s.cryptoConfigService.key) != payment.AES256KeySize {
		return errors.New("cannot recover pending sweep transaction without the vault encryption key")
	}
	raw, err := payment.OpenSecret(ciphertext, s.cryptoConfigService.key)
	if err != nil || !strings.HasPrefix(raw, "0x") || len(raw) < 8 {
		return s.markCryptoSweepReview(ctx, jobID, "pending_signed_transaction_unreadable")
	}
	encoded, err := hex.DecodeString(strings.TrimPrefix(raw, "0x"))
	if err != nil {
		return s.markCryptoSweepReview(ctx, jobID, "pending_signed_transaction_unreadable")
	}
	var signed types.Transaction
	if signed.UnmarshalBinary(encoded) != nil || !cryptoHex(localHash, 32) || !strings.EqualFold(signed.Hash().Hex(), localHash) ||
		!signed.ChainId().IsInt64() || signed.ChainId().Int64() != rpc.chain.ChainID {
		return s.markCryptoSweepReview(ctx, jobID, "pending_signed_transaction_identity_mismatch")
	}
	var returned string
	_, broadcastErr := cryptoSweepRPC(ctx, rpc, "eth_sendRawTransaction", []any{raw}, &returned, false)
	if broadcastErr == nil && !strings.EqualFold(returned, localHash) {
		return s.markCryptoSweepReview(ctx, jobID, "rpc_returned_unexpected_transaction_hash")
	}
	lastError := ""
	if broadcastErr != nil {
		lastError = "rpc_broadcast_unconfirmed"
	}
	query := `UPDATE crypto_sweep_jobs SET gas_attempts=$2,last_error=$3,updated_at=NOW() WHERE id=$1 AND status='gas_pending'`
	if !gas {
		query = `UPDATE crypto_sweep_jobs SET sweep_attempts=$2,last_error=$3,updated_at=NOW() WHERE id=$1 AND status='sweep_pending'`
	}
	if _, err := s.entClient.ExecContext(ctx, query, jobID, attempts+1, lastError); err != nil {
		return err
	}
	return errCryptoSweepPending
}

func (s *PaymentService) reconcileCryptoSweepTransaction(ctx context.Context, rpc *cryptoRPCClient, chain cryptoChainConfig, job cryptoSweepJob, gas bool) (bool, error) {
	return s.reconcileSweepReceipt(ctx, rpc, chain, job, gas, nil)
}

func (s *PaymentService) reconcileSweepReceipt(ctx context.Context, rpc *cryptoRPCClient, chain cryptoChainConfig, job cryptoSweepJob, gas bool, pin *forwarderPin) (bool, error) {
	txHash, ciphertext, attempts := job.SweepTxHash, job.SweepRawCiphertext, job.SweepAttempts
	if gas {
		txHash, ciphertext, attempts = job.GasTxHash, job.GasRawCiphertext, job.GasAttempts
	}
	proofCtx, proof := rpcEvidence(ctx, "eth_getTransactionReceipt")
	original := txHash
	receipt, found, err := parseCryptoSweepReceipt(proofCtx, rpc, txHash)
	if err == nil && !found {
		sibling, raw, e := s.sweepSibling(ctx, job.ID, gas, original)
		if e != nil {
			return false, e
		}
		if sibling != "" {
			txHash, ciphertext = sibling, raw
			proofCtx, proof = rpcEvidence(ctx, "eth_getTransactionReceipt")
			receipt, found, err = parseCryptoSweepReceipt(proofCtx, rpc, sibling)
		} else if attempts >= 3 && attempts < cryptoSweepMaxBroadcastAttempts && ciphertext != "" {
			hash, cipher, e := s.bumpCryptoSweep(ctx, rpc, job, gas, pin, original, ciphertext)
			if e != nil {
				return true, e
			}
			if hash != "" {
				txHash, ciphertext = hash, cipher
			}
		}
	}
	if err != nil {
		return false, err
	}
	if !found {
		if ciphertext == "" {
			reason := "pending_sweep_transaction_missing"
			if gas {
				reason = "pending_gas_transaction_missing"
			}
			return false, s.markCryptoSweepReview(ctx, job.ID, reason)
		}
		return true, s.broadcastCryptoSweepRawTx(ctx, rpc, job.ID, gas, txHash, ciphertext, attempts)
	}
	block, err := cryptoSweepQuantity(receipt.BlockNumber)
	if err != nil || !block.IsInt64() || block.Sign() <= 0 {
		return false, s.markCryptoSweepReview(ctx, job.ID, "sweep_receipt_block_invalid")
	}
	_, safe, err := rpc.depositHeads(ctx)
	if err != nil {
		return false, err
	}
	if block.Int64() > safe {
		return true, errCryptoSweepPending
	}
	canonical, err := rpc.canonicalSweepBlock(ctx, block.Int64(), receipt.BlockHash)
	if err != nil {
		return false, err
	}
	if !canonical {
		if ciphertext == "" {
			return false, s.markCryptoSweepReview(ctx, job.ID, "reorged_pending_transaction_requires_manual_review")
		}
		return true, s.broadcastCryptoSweepRawTx(ctx, rpc, job.ID, gas, txHash, ciphertext, attempts)
	}
	if receipt.Status != "0x1" {
		reason := "sweep_transaction_reverted"
		if gas {
			reason = "gas_topup_transaction_reverted"
		}
		return false, s.markCryptoSweepReview(ctx, job.ID, reason)
	}
	if pin != nil {
		valid, checkErr := s.verifyForwarderReceipt(ctx, job, *pin, receipt)
		if checkErr != nil {
			return false, checkErr
		}
		if !valid {
			return false, s.markCryptoSweepReview(ctx, job.ID, "forwarder_receipt_mismatch")
		}
	}
	if gas {
		var updated sql.Result
		updated, err = s.entClient.ExecContext(ctx, `UPDATE crypto_sweep_jobs SET gas_tx_hash=$6,gas_rpc_evidence=$5::jsonb,gas_confirmed=TRUE,gas_block_number=$2,gas_block_hash=$3,
 gas_canonical_checked_at=NOW(),gas_raw_tx_ciphertext='',status='queued',last_error='',updated_at=NOW()
 WHERE id=$1 AND status='gas_pending' AND gas_tx_hash=$4`, job.ID, block.Int64(), strings.ToLower(receipt.BlockHash), original, proof.json(), txHash)
		if err == nil {
			if count, rowsErr := updated.RowsAffected(); rowsErr != nil {
				err = rowsErr
			} else if count == 1 {
				s.auditCryptoSweepEvent(ctx, job.ID, "CRYPTO_SWEEP_GAS_CONFIRMED", map[string]any{"chain": chain.Chain, "tx_hash": txHash, "block": block.Uint64()})
			}
		}
	} else {
		var updated sql.Result
		updated, err = s.entClient.ExecContext(ctx, `UPDATE crypto_sweep_jobs SET sweep_tx_hash=$6,sweep_rpc_evidence=$5::jsonb,status='swept',sweep_confirmed=TRUE,sweep_block_number=$2,
 sweep_block_hash=$3,sweep_canonical_checked_at=NOW(),sweep_raw_tx_ciphertext='',last_error='',updated_at=NOW()
 WHERE (id=$1 OR forwarder_batch=$1) AND status='sweep_pending' AND sweep_tx_hash=$4`, job.ID, block.Int64(), strings.ToLower(receipt.BlockHash), original, proof.json(), txHash)
		if err == nil {
			if count, rowsErr := updated.RowsAffected(); rowsErr != nil {
				err = rowsErr
			} else if count > 0 {
				s.auditCryptoSweepCompletion(ctx, job.ID, chain.Chain, txHash, block.Uint64())
			}
		}
	}
	if err != nil {
		return false, err
	}
	return true, errCryptoSweepPending
}

func (s *PaymentService) GetCryptoSweepJobs(ctx context.Context, chain, status string, limit int) ([]cryptoSweepAdminJob, error) {
	return s.ListCryptoSweepJobs(ctx, chain, status, limit)
}

func signCryptoSweepTransaction(key *ecdsa.PrivateKey, chainID int64, nonce uint64, to common.Address, value *big.Int, data []byte, gasLimit uint64, gasPrice *big.Int) (string, string, error) {
	if key == nil || chainID <= 0 || value == nil || value.Sign() < 0 || gasPrice == nil || gasPrice.Sign() <= 0 || gasLimit == 0 {
		return "", "", errors.New("invalid signed transaction fields")
	}
	tx := types.NewTx(&types.LegacyTx{Nonce: nonce, To: &to, Value: new(big.Int).Set(value), Gas: gasLimit, GasPrice: new(big.Int).Set(gasPrice), Data: append([]byte(nil), data...)})
	signed, err := types.SignTx(tx, types.LatestSignerForChainID(big.NewInt(chainID)), key)
	if err != nil {
		return "", "", err
	}
	raw, err := signed.MarshalBinary()
	if err != nil {
		return "", "", err
	}
	defer clear(raw)
	return "0x" + hex.EncodeToString(raw), strings.ToLower(signed.Hash().Hex()), nil
}

func cryptoSweepParseNonce(raw string) (uint64, error) {
	quantity, err := cryptoSweepQuantity(raw)
	if err != nil || !quantity.IsInt64() {
		return 0, errors.New("invalid pending EVM nonce")
	}
	return quantity.Uint64(), nil
}

func cryptoSweepParseGasLimit(raw string) (uint64, error) {
	quantity, err := cryptoSweepQuantity(raw)
	if err != nil || !quantity.IsUint64() || quantity.Uint64() == 0 {
		return 0, errors.New("invalid EVM gas limit")
	}
	return quantity.Uint64(), nil
}

func parseCryptoSweepReceipt(ctx context.Context, rpc *cryptoRPCClient, txHash string) (*cryptoSweepReceipt, bool, error) {
	var receipt cryptoSweepReceipt
	found, err := cryptoSweepRPC(ctx, rpc, "eth_getTransactionReceipt", []any{txHash}, &receipt, true)
	if err != nil || !found {
		return nil, found, err
	}
	if !strings.EqualFold(receipt.TransactionHash, txHash) || !cryptoHex(receipt.BlockHash, 32) || receipt.Status != "0x0" && receipt.Status != "0x1" {
		return nil, false, errors.New("sweep receipt identity is malformed")
	}
	return &receipt, true, nil
}

func (s *PaymentService) ListCryptoSweepJobs(ctx context.Context, chain, status string, limit int) ([]cryptoSweepAdminJob, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	chain = strings.ToLower(strings.TrimSpace(chain))
	status = strings.ToLower(strings.TrimSpace(status))
	if chain != "" && !isCryptoEVMSweepChain(chain) && chain != cryptoChainSolana {
		return nil, errors.New("unsupported crypto sweep chain filter")
	}
	if status != "" && status != "queued" && status != "gas_pending" && status != "sweep_pending" && status != "swept" && status != "review" {
		return nil, errors.New("unsupported crypto sweep status filter")
	}
	rows, err := s.entClient.QueryContext(ctx, `SELECT id,chain,source_address,destination_address,asset_symbol,
 raw_amount::text,status,gas_tx_hash,sweep_tx_hash,review_reason,last_error,created_at,updated_at
 FROM crypto_sweep_jobs WHERE ($1='' OR chain=$1) AND ($2='' OR status=$2) ORDER BY id DESC LIMIT $3`, chain, status, limit)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var jobs []cryptoSweepAdminJob
	for rows.Next() {
		var job cryptoSweepAdminJob
		if err := rows.Scan(&job.ID, &job.Chain, &job.SourceAddress, &job.DestinationAddress, &job.Asset, &job.Amount,
			&job.Status, &job.GasTxHash, &job.SweepTxHash, &job.ReviewReason, &job.LastError, &job.CreatedAt, &job.UpdatedAt); err != nil {
			return nil, err
		}
		jobs = append(jobs, job)
	}
	return jobs, rows.Err()
}
