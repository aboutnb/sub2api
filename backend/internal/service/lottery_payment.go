package service

import (
	"context"
	"log/slog"
	"strconv"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/lotterypool"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/shopspring/decimal"
)

// Native deposits have no checkout quote. Their provisional credits can be
// revoked, and finalization or sweep retries are not new purchases.
func lotteryCheckout(o *dbent.PaymentOrder) bool {
	return o != nil && o.OrderType == payment.OrderTypeBalance &&
		o.PaymentType != cryptoDepositMethod && o.PaymentType != legacyBSCDepositPaymentType &&
		(o.ProviderKey == nil || *o.ProviderKey != cryptoDepositMethod)
}

// Freeze the first eligible ordinary pool at checkout. Never reassign a paid order.
func (s *LotteryService) bindOrder(ctx context.Context, c *dbent.Client, o *dbent.PaymentOrder, base, quoted, multiplier float64) error {
	if s == nil || !lotteryCheckout(o) {
		return nil
	}
	enabled, err := lotteryEnabled(ctx, c, true)
	if err != nil {
		return err
	}
	if enabled && isFinitePositive(base) && isFinitePositive(quoted) && isFinitePositive(o.PayAmount) {
		q := c.LotteryPool.Query().Where(ordinaryLotteryPool, lotterypool.DeletedAtIsNil(), lotterypool.GrantEnabled(true))
		pools, e := q.Order(dbent.Asc(lotterypool.FieldID)).ForUpdate().All(ctx)
		if e != nil {
			return e
		}
		var winner *dbent.LotteryPool
		for _, p := range pools {
			if winner != nil && winner.SortOrder <= p.SortOrder {
				continue
			}
			prizes, e := s.prizeViews(ctx, c, p.ID, true)
			if e != nil {
				return e
			}
			inv, e := lotteryInventory(ctx, c, p.ID, prizes)
			if e != nil {
				return e
			}
			if inv.Free == 0 {
				continue
			}
			winner = p
		}
		if winner != nil {
			if !winner.RuleLocked {
				if _, err = c.LotteryPool.UpdateOneID(winner.ID).SetRuleLocked(true).Save(ctx); err != nil {
					return err
				}
			}
			_, err = c.ExecContext(ctx, `INSERT INTO lottery_payment_bindings(order_id,pool_id,currency,pay_base,quoted_total,multiplier,cutoff)
    VALUES($1,$2,$3,$4,$5,$6,$7)`, o.ID, winner.ID, PaymentOrderCurrency(o), base, quoted, normalizeBalanceRechargeMultiplier(multiplier), o.ExpiresAt)
			return err
		}
	}
	return nil
}

type lotteryQuote struct {
	poolID                   int64
	currency                 string
	base, quoted, multiplier decimal.Decimal
	cutoff                   time.Time
	settled                  bool
}

func readLotteryQuote(ctx context.Context, c *dbent.Client, orderID int64) (*lotteryQuote, error) {
	rows, err := c.QueryContext(ctx, `SELECT pool_id,currency,pay_base,quoted_total,multiplier,cutoff,settled_at IS NOT NULL
 FROM lottery_payment_bindings WHERE order_id=$1`, orderID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		return nil, rows.Err()
	}
	var q lotteryQuote
	err = rows.Scan(&q.poolID, &q.currency, &q.base, &q.quoted, &q.multiplier, &q.cutoff, &q.settled)
	return &q, err
}

// The provider amount includes fees and can differ by a minor unit. Remove the
// frozen fee first, never count an overpayment and round only in balance units.
func (q *lotteryQuote) principal(paid float64) decimal.Decimal {
	if !isFinitePositive(paid) || !q.base.IsPositive() || !q.quoted.IsPositive() || !q.multiplier.IsPositive() {
		return decimal.Zero
	}
	digits := int32(payment.CurrencyMaxFractionDigits(q.currency))
	base := q.base.Round(digits)
	fee := decimal.Max(decimal.Zero, q.quoted.Round(digits).Sub(base))
	actual := decimal.NewFromFloat(paid).Round(digits).Sub(fee)
	return decimal.Max(decimal.Zero, decimal.Min(base, actual)).Mul(q.multiplier).Round(2)
}

func (q *lotteryQuote) remaining(o *dbent.PaymentOrder, refunded float64) int64 {
	if !isFinitePositive(o.PayAmount) || o.Amount <= 0 || refunded >= o.Amount {
		return 0
	}
	paid := decimal.NewFromFloat(o.PayAmount)
	refund := decimal.NewFromFloat(calculateGatewayRefundAmount(o.Amount, o.PayAmount, refunded, q.currency))
	return q.principal(o.PayAmount).Mul(decimal.Max(decimal.Zero, paid.Sub(refund))).DivRound(paid, 2).Shift(8).IntPart()
}

func (s *LotteryService) settleCompleted(ctx context.Context, o *dbent.PaymentOrder) {
	if s == nil || !lotteryCheckout(o) {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()
	if err := s.settleOrder(ctx, o.ID); err != nil {
		slog.Error("lottery settlement deferred", "order_id", o.ID, "error", err)
	}
}

func (s *LotteryService) settleOrder(ctx context.Context, id int64) error {
	q, err := readLotteryQuote(ctx, s.client, id)
	if err != nil || q == nil || q.settled {
		return err
	}
	tx, err := s.client.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	c := tx.Client()
	order, err := c.PaymentOrder.Get(ctx, id)
	if err != nil {
		return err
	}
	if _, err = lotteryLockUser(ctx, c, order.UserID); err != nil {
		return err
	}
	enabled, err := lotteryEnabled(ctx, c, true)
	if err != nil {
		return err
	}
	pool, err := c.LotteryPool.Query().Where(lotterypool.ID(q.poolID)).ForUpdate().Only(ctx)
	if err != nil {
		return err
	}
	// After the lock, reload both cutoff and terminal state: disable/refund/retry
	// can race the initial lookup, but no second allocation may be committed.
	q, err = readLotteryQuote(ctx, c, id)
	if err != nil || q == nil || q.settled {
		return err
	}
	order, err = c.PaymentOrder.Get(ctx, id)
	if err != nil {
		return err
	}
	if order.Status != OrderStatusCompleted && order.Status != OrderStatusPartiallyRefunded && order.Status != OrderStatusRefunded {
		return nil
	}
	cancelled, _ := order.ProviderSnapshot["lottery_cancelled"].(bool)
	if !enabled {
		cancelled = true
	}
	outcome := "ineligible"
	if !cancelled && pool.DeletedAt == nil && order.PaidAt != nil && order.PaidAt.Before(q.cutoff) && lotteryCheckout(order) && PaymentOrderCurrency(order) == q.currency && order.Status != OrderStatusRefunded {
		amount := q.principal(order.PayAmount)
		units, e := lotteryUnits(amount.InexactFloat64())
		if e != nil {
			return e
		}
		if order.Status == OrderStatusPartiallyRefunded {
			units = min(units, q.remaining(order, order.RefundAmount))
		}
		if units > 0 {
			outcome, err = s.creditPool(ctx, c, pool, order.UserID, "paid_order", strconv.FormatInt(id, 10), units)
			if err != nil {
				return err
			}
		}
	}
	_, err = c.ExecContext(ctx, "UPDATE lottery_payment_bindings SET outcome=$2,settled_at=clock_timestamp() WHERE order_id=$1", id, outcome)
	if err != nil {
		return err
	}
	return tx.Commit()
}

// A durable binding doubles as a retry queue if the process exits after crediting
// balance. Only completed, already-bound orders are recoverable; never backfill.
func (s *LotteryService) recoverOrders(ctx context.Context, uid int64) error {
	rows, err := s.client.QueryContext(ctx, `SELECT b.order_id FROM lottery_payment_bindings b JOIN payment_orders o ON o.id=b.order_id
 WHERE b.settled_at IS NULL AND o.user_id=$1 AND o.status IN ($2,$3,$4) ORDER BY b.order_id LIMIT 25`, uid, OrderStatusCompleted, OrderStatusPartiallyRefunded, OrderStatusRefunded)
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
	_ = rows.Close()
	if err = rows.Err(); err != nil {
		return err
	}
	for _, id := range ids {
		if err = s.settleOrder(ctx, id); err != nil {
			return err
		}
	}
	return nil
}
