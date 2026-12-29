package service

import (
	"context"
	"errors"
	"log/slog"
	"math/big"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

func globalSweepMinimum(raw string) (decimal.Decimal, error) {
	if raw == "" {
		raw = "1000"
	}
	if len(raw) > 24 || strings.Trim(raw, "0123456789.") != "" {
		return decimal.Zero, errors.New("invalid global sweep threshold")
	}
	v, e := decimal.NewFromString(raw)
	if e != nil || v.IsNegative() || v.Exponent() < -8 {
		return decimal.Zero, errors.New("invalid global sweep threshold")
	}
	return v, nil
}

// The automatic threshold is checked before reserving any jobs. Persist a
// short snapshot so concurrent chain workers cannot consume each other's trigger.
func (s *PaymentService) sweepCutoff(ctx context.Context, cfg *CryptoSweepAdminConfig, chain string) (time.Time, error) {
	minUSD, err := globalSweepMinimum(cfg.GlobalMinUSD)
	if err != nil {
		return time.Time{}, err
	}
	if minUSD.IsZero() {
		return time.Now().UTC().Add(time.Minute), nil
	}
	var enabled []string
	for _, n := range cfg.Networks {
		if n.Enabled && n.ApprovedTarget != "" {
			enabled = append(enabled, n.Chain)
		}
	}
	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return time.Time{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('crypto:sweep:planner',0))`); err != nil {
		return time.Time{}, err
	}
	var cutoff time.Time
	rows, err := tx.QueryContext(ctx, `SELECT cutoff FROM crypto_sweep_round WHERE chain=$1 AND threshold=$2 AND valid_until>now()`, chain, minUSD.String())
	if err != nil {
		return cutoff, err
	}
	if rows.Next() {
		err = rows.Scan(&cutoff)
		_ = rows.Close()
		return cutoff, err
	}
	err = rows.Err()
	_ = rows.Close()
	if err != nil {
		return cutoff, err
	}
	rows, err = tx.QueryContext(ctx, `SELECT d.chain,d.asset_symbol,d.asset_contract='',sum(d.token_amount)::text,now()
 FROM crypto_deposits d JOIN payment_orders o ON o.id=d.order_id AND o.user_id=d.user_id AND o.status='COMPLETED' AND o.provider_key='crypto_chain_deposit'
 JOIN crypto_deposit_addresses a ON d.chain=a.chain AND d.to_address=a.address AND d.user_id=a.user_id AND a.derivation_index IS NOT NULL
 WHERE d.chain=ANY(string_to_array($1,',')) AND d.status='credited' AND NOT d.provisional AND d.created_at<=now()
 AND NOT EXISTS(SELECT 1 FROM crypto_sweep_jobs j WHERE j.chain=d.chain AND j.deposit_tx_hash=d.tx_hash AND j.deposit_log_index=d.log_index)
 GROUP BY d.chain,d.asset_symbol,d.asset_contract`, strings.Join(enabled, ","))
	if err != nil {
		return cutoff, err
	}
	var total decimal.Decimal
	var natives = map[string]decimal.Decimal{}
	var participating = map[string]bool{}
	for rows.Next() {
		var name, symbol, raw string
		var native bool
		if err = rows.Scan(&name, &symbol, &native, &raw, &cutoff); err != nil {
			_ = rows.Close()
			return time.Time{}, err
		}
		v, e := decimal.NewFromString(raw)
		if e != nil {
			_ = rows.Close()
			return time.Time{}, e
		}
		participating[name] = true
		if native {
			natives[name] = natives[name].Add(v)
		} else {
			total = total.Add(v)
		}
	}
	err = rows.Err()
	_ = rows.Close()
	if err != nil {
		return time.Time{}, err
	}
	for name, v := range natives {
		if total.GreaterThanOrEqual(minUSD) {
			break
		}
		price, e := s.forwarderGasUSD(ctx, name)
		if e == nil {
			total = total.Add(v.Mul(price))
		}
	}
	if total.LessThan(minUSD) {
		return time.Time{}, nil
	}
	for name := range participating {
		if _, err = tx.ExecContext(ctx, `INSERT INTO crypto_sweep_round(chain,cutoff,threshold,valid_until) VALUES($1,$2,$3,now()+interval '90 seconds')
 ON CONFLICT(chain) DO UPDATE SET cutoff=excluded.cutoff,threshold=excluded.threshold,valid_until=excluded.valid_until`, name, cutoff, minUSD.String()); err != nil {
			return time.Time{}, err
		}
	}
	if !participating[chain] {
		cutoff = time.Time{}
	}
	return cutoff, tx.Commit()
}

func (s *PaymentService) sweepEconomics(ctx context.Context, chain cryptoChainConfig, asset cryptoAsset, amount, fee *big.Int) bool {
	if fee == nil || fee.Sign() < 0 || amount == nil || amount.Sign() <= 0 {
		return false
	}
	if asset.Native {
		return amount.Cmp(new(big.Int).Mul(fee, big.NewInt(4))) >= 0
	}
	usd, err := s.forwarderGasUSD(ctx, chain.Chain)
	if err != nil {
		return false
	}
	decimals := int32(18)
	if chain.Chain == cryptoChainSolana {
		decimals = 9
	}
	cost := decimal.NewFromBigInt(fee, -decimals).Mul(usd)
	return decimal.NewFromBigInt(amount, -int32(asset.Decimals)).GreaterThanOrEqual(cost.Mul(decimal.NewFromInt(4)))
}

func (s *PaymentService) deferCryptoCost(ctx context.Context, id int64) error {
	_, err := s.entClient.ExecContext(ctx, `UPDATE crypto_sweep_jobs SET last_error='economics_deferred',updated_at=now()
 WHERE id=$1 AND status='queued' AND sweep_tx_hash=''`, id)
	return err
}

// Called with the per-chain worker lock. Only re-read evidence for existing
// signatures. Fraud, reverted transfers and mismatched receipts stay in review.
func (s *PaymentService) autoReconcileCrypto(ctx context.Context, chain cryptoChainConfig) error {
	rows, err := s.entClient.QueryContext(ctx, `UPDATE crypto_sweep_jobs SET reconcile_after=now()+interval '5 minutes'
 WHERE id IN (SELECT id FROM crypto_sweep_jobs WHERE chain=$1 AND status='review'
 AND (forwarder_batch IS NULL OR id=forwarder_batch)
 AND (sweep_tx_hash<>'' OR gas_tx_hash<>'')
 AND (reconcile_after IS NULL OR reconcile_after<=now())
 AND review_reason IN ('gas_broadcast_attempt_limit','sweep_broadcast_attempt_limit','pending_gas_transaction_missing',
 'pending_sweep_transaction_missing','solana_broadcast_attempt_limit','solana_blockhash_expired_signature_unconfirmed',
 'solana_sweep_reorg_requires_manual_review','sweep_reorg_requires_manual_review','gas_topup_reorg_requires_manual_review',
 'reorged_pending_transaction_requires_manual_review')
 ORDER BY reconcile_after NULLS FIRST,id LIMIT 8) RETURNING id`, chain.Chain)
	if err != nil {
		return err
	}
	var ids []int64
	for rows.Next() {
		var id int64
		if err = rows.Scan(&id); err != nil {
			_ = rows.Close()
			return err
		}
		ids = append(ids, id)
	}
	err = rows.Err()
	_ = rows.Close()
	if err != nil {
		return err
	}
	for _, id := range ids {
		proof, stop := context.WithTimeout(ctx, 4*time.Second)
		e := s.recoverSweepLocked(proof, chain, id)
		stop()
		if e == nil {
			slog.Info("crypto sweep reconciled", "chain", chain.Chain, "job_id", id)
		} else if !errors.Is(e, errSweepUnproven) {
			slog.Warn("crypto reconciliation postponed", "chain", chain.Chain, "job_id", id)
		}
	}
	return nil
}
