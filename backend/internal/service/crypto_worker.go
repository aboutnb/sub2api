package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/paymentorder"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/shopspring/decimal"
)

func (s *PaymentOrderExpiryService) runCrypto() {
	defer s.wg.Done()
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	ctx, cancel := context.WithCancel(context.Background())
	var workers sync.WaitGroup
	defer workers.Wait()
	defer cancel()
	active := map[string]bool{}
	done := make(chan string, 6)
	start := func(name string, work func(context.Context) error) {
		if active[name] {
			return
		}
		active[name] = true
		workers.Add(1)
		go func() {
			defer workers.Done()
			defer func() {
				select {
				case done <- name:
				case <-ctx.Done():
				}
			}()
			run, stop := context.WithTimeout(ctx, 90*time.Second)
			defer stop()
			release, ok := tryAcquireSingletonLeaderLock(run, s.lockCache, s.db, "payment:crypto:scan:"+name, s.instanceID, 2*time.Minute)
			if !ok {
				return
			}
			defer release()
			if err := work(run); err != nil {
				slog.Warn("crypto scan paused", "chain", name, "error", err)
			}
		}()
	}
	tick := func() {
		svc := s.paymentSvc
		if svc == nil {
			return
		}
		loadCtx, stop := context.WithTimeout(ctx, 5*time.Second)
		defer stop()
		var chains []cryptoChainConfig
		var err error
		if svc.cryptoConfigService != nil {
			chains, err = svc.cryptoConfigService.LoadChains(loadCtx)
		} else {
			chains, err = loadCryptoChains()
		}
		if err != nil {
			slog.Warn("crypto config unavailable", "error", err)
			return
		}
		if len(chains) > 0 {
			start("fulfillment", svc.retryCryptoFulfillment)
		}
		for _, cfg := range chains {
			start(cfg.Chain, func(run context.Context) error {
				if svc.cryptoConfigService != nil {
					svc.cryptoConfigService.prices.apply(run, &cfg)
				}
				return svc.scanCryptoNetwork(run, cfg)
			})
		}
	}
	tick()
	for {
		select {
		case <-s.stopCh:
			return
		case name := <-done:
			delete(active, name)
		case <-ticker.C:
			tick()
		}
	}
}

type cryptoScanAddress struct {
	UserID  int64
	Address string
	Next    int64
}

func (s *PaymentService) scanCryptoNetwork(ctx context.Context, chain cryptoChainConfig) error {
	if chain.RateMode == "c2c" && !cryptoRateFresh(chain) {
		err := fmt.Errorf("%s: %w", chain.Chain, errCryptoPrice)
		if e := s.recheckCryptoDeposits(ctx, chain); e != nil {
			return errors.Join(err, e)
		}
		return errors.Join(err, s.runCryptoSweepChain(ctx, chain))
	}
	var err error
	if chain.Chain == cryptoChainSolana {
		err = s.scanCryptoSolanaChain(ctx, chain)
	} else {
		err = s.scanCryptoEVMChain(ctx, chain)
	}
	if err != nil {
		return fmt.Errorf("%s: %w", chain.Chain, err)
	}
	return s.runCryptoSweepChain(ctx, chain)
}

func scanCryptoAddresses(ctx context.Context, addresses []cryptoScanAddress, fn func(context.Context, cryptoScanAddress) error) error {
	var wg sync.WaitGroup
	jobs := make(chan int)
	errs := make([]error, len(addresses))
	for range min(4, len(addresses)) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				run, cancel := context.WithTimeout(ctx, 25*time.Second)
				errs[i] = fn(run, addresses[i])
				cancel()
			}
		}()
	}
	for i := range addresses {
		if ctx.Err() != nil {
			break
		}
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	return errors.Join(append(errs, ctx.Err())...)
}

const (
	cryptoFulfillmentRetryLimit = 3
	cryptoFulfillmentRetryKey   = "crypto_fulfillment_retry_count"
	cryptoFulfillmentReviewKey  = "crypto_fulfillment_review_reason"
)

func (s *PaymentService) retryCryptoFulfillment(ctx context.Context) error {
	orders, err := s.entClient.PaymentOrder.Query().Where(
		paymentorder.ProviderKeyEQ(cryptoDepositMethod),
		paymentorder.Or(
			paymentorder.StatusEQ(OrderStatusPaid),
			paymentorder.StatusEQ(OrderStatusFailed),
			paymentorder.And(paymentorder.StatusEQ(OrderStatusRecharging), paymentorder.UpdatedAtLTE(time.Now().Add(-paymentFulfillmentLeaseDuration))),
		),
	).Limit(50).All(ctx)
	if err != nil {
		return err
	}
	for _, order := range orders {
		if order.Status == OrderStatusFailed {
			ready, prepareErr := s.prepareCryptoFailedRetry(ctx, order)
			if prepareErr != nil {
				slog.Warn("crypto fulfillment retry preparation failed", "order", order.ID, "error", prepareErr)
				continue
			}
			if !ready {
				continue
			}
		}
		if err := s.executeFulfillment(ctx, order.ID); err != nil {
			slog.Warn("crypto fulfillment pending", "order", order.ID, "error", err)
		}
	}
	return nil
}

func cryptoRetryCount(snapshot map[string]any) (int, bool) {
	value, ok := snapshot[cryptoFulfillmentRetryKey]
	if !ok {
		return 0, true
	}
	switch count := value.(type) {
	case int:
		return count, count >= 0
	case int64:
		return int(count), count >= 0 && int64(int(count)) == count
	case float64:
		return int(count), count >= 0 && count == float64(int(count))
	default:
		return 0, false
	}
}

func (s *PaymentService) prepareCryptoFailedRetry(ctx context.Context, order *dbent.PaymentOrder) (bool, error) {
	if order == nil || order.ProviderKey == nil || *order.ProviderKey != cryptoDepositMethod || order.OrderType != payment.OrderTypeBalance {
		return false, nil
	}
	if reason, _ := order.ProviderSnapshot[cryptoFulfillmentReviewKey].(string); strings.TrimSpace(reason) != "" {
		return false, nil
	}
	count, valid := cryptoRetryCount(order.ProviderSnapshot)
	if !valid || count >= cryptoFulfillmentRetryLimit {
		reason := "retry_counter_invalid"
		if valid {
			reason = "retry_limit_reached"
		}
		return false, s.markCryptoManualReview(ctx, order, reason)
	}
	chain, _ := order.ProviderSnapshot["chain"].(string)
	txHash, _ := order.ProviderSnapshot["tx_hash"].(string)
	logIndex, ok := snapshotInt64(order.ProviderSnapshot["log_index"])
	if chain == "" || txHash == "" || !ok {
		return false, s.markCryptoManualReview(ctx, order, "deposit_identity_missing")
	}
	rows, err := s.entClient.QueryContext(ctx, `SELECT COUNT(*) FROM crypto_deposits WHERE chain=$1 AND tx_hash=$2 AND log_index=$3 AND order_id=$4 AND status='credited'`, chain, txHash, logIndex, order.ID)
	if err != nil {
		return false, err
	}
	var eventCount int
	if rows.Next() {
		err = rows.Scan(&eventCount)
	}
	if rowsErr := rows.Err(); rowsErr != nil && err == nil {
		err = rowsErr
	}
	_ = rows.Close()
	if err != nil {
		return false, err
	}
	if eventCount != 1 {
		return false, s.markCryptoManualReview(ctx, order, "deposit_identity_not_unique")
	}
	existing, lookupErr := s.redeemService.GetByCode(ctx, order.RechargeCode)
	safe := existing == nil && errors.Is(lookupErr, ErrRedeemCodeNotFound)
	reason := ""
	if existing != nil && lookupErr == nil {
		if validateErr := validatePaymentRedeemCode(order, existing); validateErr == nil {
			safe = true
		} else {
			reason = "redeem_code_mismatch"
		}
	} else if !safe {
		reason = "redeem_lookup_uncertain"
	}
	if !safe {
		if err := s.markCryptoManualReview(ctx, order, reason); err != nil {
			return false, err
		}
		return false, nil
	}
	snapshot := cloneProviderSnapshot(order.ProviderSnapshot)
	snapshot[cryptoFulfillmentRetryKey] = count + 1
	updated, err := s.entClient.PaymentOrder.Update().Where(
		paymentorder.IDEQ(order.ID), paymentorder.ProviderKeyEQ(cryptoDepositMethod), paymentorder.StatusEQ(OrderStatusFailed),
	).SetStatus(OrderStatusPaid).SetProviderSnapshot(snapshot).ClearFailedAt().ClearFailedReason().Save(ctx)
	if err != nil {
		return false, fmt.Errorf("persist crypto retry attempt: %w", err)
	}
	return updated > 0, nil
}

func snapshotInt64(value any) (int64, bool) {
	switch number := value.(type) {
	case int:
		return int64(number), true
	case int64:
		return number, true
	case float64:
		return int64(number), number == float64(int64(number))
	default:
		return 0, false
	}
}

func (s *PaymentService) markCryptoManualReview(ctx context.Context, order *dbent.PaymentOrder, reason string) error {
	snapshot := cloneProviderSnapshot(order.ProviderSnapshot)
	if existing, _ := snapshot[cryptoFulfillmentReviewKey].(string); strings.TrimSpace(existing) != "" {
		return nil
	}
	snapshot[cryptoFulfillmentReviewKey] = reason
	if _, err := s.entClient.PaymentOrder.Update().Where(paymentorder.IDEQ(order.ID), paymentorder.StatusEQ(OrderStatusFailed)).SetProviderSnapshot(snapshot).Save(ctx); err != nil {
		return fmt.Errorf("persist crypto manual-review marker: %w", err)
	}
	_, err := s.entClient.ExecContext(ctx, `UPDATE crypto_deposits SET status='review',review_reason=$2,updated_at=NOW() WHERE order_id=$1`, order.ID, reason)
	return err
}

func (s *PaymentService) scanCryptoSolanaChain(ctx context.Context, chain cryptoChainConfig) error {
	client := solanaCryptoChain(chain)
	finalized, err := client.finalizedSlotFresh(ctx, chain.MaxHeadAge)
	if err != nil {
		return solanaChainError(err)
	}
	if err := s.recheckCryptoDeposits(ctx, chain); err != nil {
		return err
	}
	rows, err := s.entClient.QueryContext(ctx, "SELECT user_id,address,next_block FROM crypto_deposit_addresses WHERE chain=$1 ORDER BY scanned_at NULLS FIRST,next_block,user_id,address", chain.Chain)
	if err != nil {
		return err
	}
	addresses := make([]cryptoScanAddress, 0)
	for rows.Next() {
		var address cryptoScanAddress
		if err := rows.Scan(&address.UserID, &address.Address, &address.Next); err != nil {
			_ = rows.Close()
			return err
		}
		addresses = append(addresses, address)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	_ = rows.Close()
	if err := scanCryptoAddresses(ctx, addresses, func(ctx context.Context, address cryptoScanAddress) error {
		if address.Next > int64(finalized) {
			return nil
		}
		return s.scanSolanaWindow(ctx, chain, address, address.Next, int64(finalized), false)
	}); err != nil {
		return solanaChainError(err)
	}
	_, err = s.entClient.ExecContext(ctx, `INSERT INTO crypto_scan_cursors(chain,next_block) VALUES($1,$2) ON CONFLICT(chain) DO UPDATE SET next_block=GREATEST(crypto_scan_cursors.next_block,EXCLUDED.next_block),updated_at=NOW()`, chain.Chain, int64(finalized)+1)
	return err
}

func (s *PaymentService) scanCryptoEVMChain(ctx context.Context, chain cryptoChainConfig) error {
	rpc := newCryptoRPCClient(chain)
	head, finalized, err := rpc.depositHeads(ctx)
	if err != nil {
		return err
	}
	if err := s.recheckCryptoDeposits(ctx, chain); err != nil {
		return err
	}
	if finalized > 0 {
		if sharedErr := s.scanShared(ctx, chain, finalized); sharedErr != nil {
			slog.Warn("shared deposit scan deferred", "chain", chain.Chain)
		}
	}
	if finalized == 0 && !chain.ProvisionalCredit {
		return nil
	}
	rows, err := s.entClient.QueryContext(ctx, "SELECT user_id,address,next_block FROM crypto_deposit_addresses WHERE chain=$1 ORDER BY scanned_at NULLS FIRST,next_block,user_id,address", chain.Chain)
	if err != nil {
		return err
	}
	addresses := make([]cryptoScanAddress, 0)
	for rows.Next() {
		var item cryptoScanAddress
		if err := rows.Scan(&item.UserID, &item.Address, &item.Next); err != nil {
			_ = rows.Close()
			return err
		}
		addresses = append(addresses, item)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	_ = rows.Close()
	if err := scanCryptoAddresses(ctx, addresses, func(ctx context.Context, address cryptoScanAddress) error {
		if address.Next <= finalized {
			end := min(finalized, address.Next+499)
			transfers, err := scanCryptoEVMRange(ctx, chain, address.Next, end, []string{address.Address})
			if err != nil {
				return err
			}
			for _, transfer := range transfers {
				if !strings.EqualFold(transfer.To, address.Address) || transfer.BlockNumber < address.Next || transfer.BlockNumber > end {
					return errors.New("transfer outside assigned address scan range")
				}
				if err := s.recordCryptoDeposit(ctx, address.UserID, chain, transfer); err != nil {
					return err
				}
			}
			if _, err := s.entClient.ExecContext(ctx, `UPDATE crypto_deposit_addresses SET next_block=$1,scanned_at=NOW() WHERE chain=$2 AND user_id=$3 AND address=$4 AND next_block=$5`, end+1, chain.Chain, address.UserID, address.Address, address.Next); err != nil {
				return err
			}
		}
		if chain.ProvisionalCredit {
			start := address.Next
			if finalized+1 > start {
				start = finalized + 1
			}
			if start <= head {
				transfers, err := scanCryptoEVMRange(ctx, chain, start, head, []string{address.Address})
				if err != nil {
					return err
				}
				for _, transfer := range transfers {
					if !strings.EqualFold(transfer.To, address.Address) || transfer.BlockNumber < start || transfer.BlockNumber > head {
						return errors.New("provisional transfer outside assigned address scan range")
					}
					if err := s.recordCryptoDepositMode(ctx, address.UserID, chain, transfer, true); err != nil {
						return err
					}
				}
			}
		}
		return nil
	}); err != nil {
		return err
	}
	_, err = s.entClient.ExecContext(ctx, `INSERT INTO crypto_scan_cursors(chain,next_block) VALUES($1,$2) ON CONFLICT(chain) DO UPDATE SET next_block=GREATEST(crypto_scan_cursors.next_block,EXCLUDED.next_block),updated_at=NOW()`, chain.Chain, finalized+1)
	return err
}

func (s *PaymentService) recordCryptoDeposit(ctx context.Context, userID int64, chain cryptoChainConfig, transfer cryptoTransfer) error {
	return s.recordCryptoDepositMode(ctx, userID, chain, transfer, false)
}

// A gas funding transfer is an internal movement, even after a restart or
// a failed sweep. Hashes are persisted before the signed transaction is sent.
func (s *PaymentService) cryptoInternalTransfer(ctx context.Context, transfer cryptoTransfer) (bool, error) {
	if transfer.Chain == cryptoChainSolana {
		return false, nil
	}
	if transfer.From != "" {
		if s.cryptoConfigService == nil {
			return false, errors.New("wallet sender verification unavailable")
		}
		wallet, err := s.cryptoConfigService.WalletStatus(ctx)
		if err != nil {
			return false, err
		}
		if wallet == nil || !wallet.Configured {
			return false, errors.New("wallet sender verification unavailable")
		}
		if strings.EqualFold(wallet.HotEVMAddress, transfer.From) || strings.EqualFold(wallet.OperatorEVMAddress, transfer.From) {
			return true, nil
		}
	}
	rows, err := s.entClient.QueryContext(ctx, `SELECT EXISTS(
 SELECT 1 FROM crypto_sweep_jobs WHERE chain=$1 AND gas_tx_hash<>'' AND gas_tx_hash=$2
 UNION ALL SELECT 1 FROM crypto_deposit_addresses WHERE chain=$1 AND chain<>'solana' AND lower(address)=$3)`,
		transfer.Chain, strings.ToLower(transfer.TxHash), strings.ToLower(transfer.From))
	if err != nil {
		return false, err
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		return false, errors.New("cannot check crypto sender")
	}
	var internal bool
	if err = rows.Scan(&internal); err != nil {
		return false, err
	}
	return internal, nil
}

func (s *PaymentService) recordCryptoDepositMode(ctx context.Context, userID int64, chain cryptoChainConfig, transfer cryptoTransfer, provisional bool) error {
	return s.recordCryptoBound(ctx, userID, chain, transfer, provisional, 0)
}
func (s *PaymentService) recordCryptoBound(ctx context.Context, userID int64, chain cryptoChainConfig, transfer cryptoTransfer, provisional bool, sharedID int64) error {
	if provisional && !chain.ProvisionalCredit {
		return errors.New("provisional crypto credit is not enabled for this chain")
	}
	if transfer.Chain != chain.Chain || transfer.BlockNumber <= 0 || transfer.RawAmount == nil || transfer.RawAmount.Sign() <= 0 || !cryptoRateFresh(chain) {
		return errors.New("invalid crypto transfer")
	}
	if chain.Chain == cryptoChainSolana {
		if !validBase58Signature(transfer.TxHash) || !validBase58PublicKey(transfer.BlockHash) || !validBase58PublicKey(transfer.To) || transfer.LogIndex < 0 {
			return errors.New("invalid Solana transfer identity")
		}
	} else if !cryptoHex(transfer.TxHash, 32) || !cryptoHex(transfer.BlockHash, 32) || !cryptoHex(transfer.To, 20) || transfer.Native && transfer.LogIndex != -1 || !transfer.Native && transfer.LogIndex < 0 {
		return errors.New("invalid EVM transfer identity")
	}
	assetFound := false
	for _, asset := range chain.Assets {
		if asset.Symbol == transfer.Asset.Symbol && asset.Decimals == transfer.Asset.Decimals && asset.Native == transfer.Asset.Native && strings.EqualFold(asset.Contract, transfer.Asset.Contract) {
			assetFound = true
			break
		}
	}
	if !assetFound || transfer.TokenAmount != formatCryptoAmount(transfer.RawAmount, transfer.Asset.Decimals) {
		return errors.New("crypto transfer asset or amount does not match configuration")
	}
	if internal, checkErr := s.cryptoInternalTransfer(ctx, transfer); checkErr != nil || internal {
		return checkErr
	}
	if sharedID == 0 {
		addressMatch := "LOWER(address)=LOWER($3)"
		if chain.Chain == cryptoChainSolana {
			addressMatch = "address=$3"
		}
		rows, err := s.entClient.QueryContext(ctx, "SELECT address FROM crypto_deposit_addresses WHERE user_id=$1 AND chain=$2 AND "+addressMatch, userID, chain.Chain, transfer.To)
		if err != nil {
			return err
		}
		owned := rows.Next()
		if owned {
			err = rows.Scan(&transfer.To)
		} else {
			err = rows.Err()
		}
		_ = rows.Close()
		if err != nil {
			return err
		}
		if !owned {
			return errors.New("crypto transfer recipient is not assigned to this user")
		}
	}
	rate := chain.RatesCNY[transfer.Asset.Symbol]
	if sharedID == 0 && !rate.IsPositive() {
		return errors.New("asset settlement rate unavailable")
	}
	cfg, err := s.configService.GetPaymentConfig(ctx)
	if err != nil {
		return err
	}
	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if chain.Chain != cryptoChainSolana {
		if err := lockCryptoTx(ctx, tx, chain.Chain, transfer.TxHash); err != nil {
			return err
		}
		// A moved transaction cannot establish a second ledger identity. Let
		// recheck match its receipt under this same lock before accepting new logs.
		r, e := tx.QueryContext(ctx, `SELECT 1 FROM crypto_deposits WHERE chain=$1 AND tx_hash=$2
 AND (block_number<>$3 OR lower(block_hash)<>lower($4)) LIMIT 1`, chain.Chain, transfer.TxHash, transfer.BlockNumber, transfer.BlockHash)
		if e != nil {
			return e
		}
		moved := r.Next()
		e = r.Err()
		_ = r.Close()
		if e != nil {
			return e
		}
		if moved {
			_, e = tx.ExecContext(ctx, `UPDATE crypto_deposits SET canonical_checked_at=NULL
 WHERE chain=$1 AND tx_hash=$2 AND (status='credited' OR review_reason='finalized_event_no_longer_canonical')`, chain.Chain, transfer.TxHash)
			if e != nil {
				return e
			}
			return tx.Commit()
		}
	}
	if sharedID > 0 {
		if provisional || transfer.Native || transfer.BlockTime <= 0 {
			return errors.New("invalid shared event")
		}
		bound, e := tx.QueryContext(ctx, `UPDATE crypto_shared_orders SET state='matched',closed_at=now()
 WHERE id=$1 AND user_id=$2 AND chain=$3 AND address=$4 AND contract=$5 AND raw_amount=$6 AND state IN ('pending','expired')
 AND start_block<=$7 AND to_timestamp($8)>=date_trunc('second',created_at) AND to_timestamp($8)<expires_at AND asset=$9
 RETURNING rate::text`, sharedID, userID, chain.Chain, transfer.To, transfer.Asset.Contract, transfer.RawAmount.String(), transfer.BlockNumber, transfer.BlockTime, transfer.Asset.Symbol)
		if e != nil {
			return e
		}
		if !bound.Next() {
			e = bound.Err()
			_ = bound.Close()
			return e
		}
		var locked string
		e = bound.Scan(&locked)
		_ = bound.Close()
		if e != nil {
			return e
		}
		rate, e = decimal.NewFromString(locked)
		if e != nil || !rate.IsPositive() {
			return errors.New("invalid shared order settlement rate")
		}
	}
	result, err := tx.ExecContext(ctx, `INSERT INTO crypto_deposits(chain,tx_hash,log_index,block_number,block_hash,user_id,to_address,asset_symbol,asset_contract,asset_decimals,raw_amount,token_amount,rate,status,rpc_evidence,shared_order_id)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,'pending',$14::jsonb,NULLIF($15::bigint,0)) ON CONFLICT(chain,tx_hash,log_index) DO NOTHING`, chain.Chain, transfer.TxHash, transfer.LogIndex, transfer.BlockNumber, transfer.BlockHash, userID, transfer.To, transfer.Asset.Symbol, transfer.Asset.Contract, transfer.Asset.Decimals, transfer.RawAmount.String(), transfer.TokenAmount, rate.String(), transfer.Evidence.json(), sharedID)
	if err != nil {
		return err
	}
	inserted, err := result.RowsAffected()
	if err != nil || inserted == 0 {
		return err
	}
	// Serialize competing on-chain deposits for the same user before
	// reading the daily total. The event insert already deduplicates replays.
	if cfg.DailyLimit > 0 {
		if _, err = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtextextended('crypto-daily:' || $1::bigint::text,0))", userID); err != nil {
			return err
		}
	}
	units := decimal.RequireFromString(transfer.TokenAmount)
	gross := units.Mul(rate).RoundFloor(2)
	user, err := tx.User.Get(ctx, userID)
	if err != nil && !dbent.IsNotFound(err) {
		return err
	}
	quote, reason := cryptoQuote(cfg, gross)
	if user == nil || user.Status != payment.EntityStatusActive || user.DeletedAt != nil {
		reason = "inactive"
	} else if user.RechargeBonusDisabled {
		copyCfg := *cfg
		copyCfg.RechargeBonusTiers = nil
		quote, reason = cryptoQuote(&copyCfg, gross)
	}
	if reason == "" && !transfer.Asset.Native && chain.CreditMax.IsPositive() && (units.LessThan(chain.CreditMin) || units.GreaterThan(chain.CreditMax)) {
		reason = "amount"
	}
	if reason == "" {
		if err := s.checkDailyLimit(ctx, tx, userID, gross.InexactFloat64(), cfg.DailyLimit); err != nil {
			if !infraerrors.IsTooManyRequests(err) {
				return err
			}
			reason = "daily_limit"
		}
	}
	if reason != "" {
		status := "review"
		if reason == "amount" {
			status = "ignored"
			reason = "outside_payment_limits"
		}
		if _, err := tx.ExecContext(ctx, `UPDATE crypto_deposits SET status=$4,review_reason=$5,updated_at=NOW() WHERE chain=$1 AND tx_hash=$2 AND log_index=$3`, chain.Chain, transfer.TxHash, transfer.LogIndex, status, reason); err != nil {
			return err
		}
		return tx.Commit()
	}
	ref, err := s.allocateOutTradeNo(ctx, tx)
	if err != nil {
		return err
	}
	now := time.Now()
	order, err := tx.PaymentOrder.Create().SetUserID(userID).SetUserEmail(user.Email).SetUserName(user.Username).
		SetAmount(quote.Credited).SetPayAmount(gross.InexactFloat64()).SetBonusAmount(quote.Bonus).SetFeeRate(cfg.RechargeFeeRate).
		SetRechargeCode("CRYPTO-" + ref).SetOutTradeNo(ref).SetPaymentType(cryptoDepositMethod).SetProviderKey(cryptoDepositMethod).
		SetPaymentTradeNo(cryptoEventIdentity(transfer)).SetOrderType(payment.OrderTypeBalance).
		SetProviderSnapshot(map[string]any{"currency": payment.DefaultPaymentCurrency, "provider_key": cryptoDepositMethod, "chain": chain.Chain, "chain_id": chain.ChainID, "tx_hash": transfer.TxHash, "log_index": transfer.LogIndex, "asset": transfer.Asset.Symbol, "asset_contract": transfer.Asset.Contract, "asset_decimals": transfer.Asset.Decimals, "token_amount": transfer.TokenAmount, "rate_cny": rate.String(), "rate_source": chain.RateSource, "rate_degraded": chain.RateMode == "c2c" && !strings.Contains(chain.RateSource, "OKX + Binance"), "rate_updated_at": chain.RateUpdatedAt, "confirmations": chain.Confirmations, "provisional": provisional, "recharge_bonus_mode": cfg.RechargeBonusMode}).
		SetStatus(OrderStatusPaid).SetPaidAt(now).SetExpiresAt(now).SetClientIP("").SetSrcHost(chain.Chain).Save(ctx)
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE crypto_deposits SET status='credited',provisional=$5,order_id=$4,confirmations=CASE WHEN $5 THEN 0 ELSE $6::bigint END,updated_at=NOW() WHERE chain=$1 AND tx_hash=$2 AND log_index=$3 AND status='pending'`, chain.Chain, transfer.TxHash, transfer.LogIndex, order.ID, provisional, chain.Confirmations); err != nil {
		return err
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	s.writeAuditLog(ctx, order.ID, "CRYPTO_DEPOSIT_CONFIRMED", cryptoDepositMethod, map[string]any{"chain": chain.Chain, "asset": transfer.Asset.Symbol, "tx_hash": transfer.TxHash, "log_index": transfer.LogIndex})
	return s.executeFulfillment(ctx, order.ID)
}
