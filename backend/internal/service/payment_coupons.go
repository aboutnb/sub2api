package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/paymentorder"
	"github.com/Wei-Shaw/sub2api/internal/coupon"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/shopspring/decimal"
)

type CouponIssueRequest struct {
	TemplateID int64   `json:"template_id"`
	UserIDs    []int64 `json:"user_ids"`
	Quantity   int     `json:"quantity"`
	RequestID  string  `json:"request_id"`
}

type CouponQuote struct {
	CouponID       int64   `json:"coupon_id"`
	Name           string  `json:"name"`
	Currency       string  `json:"currency"`
	OriginalAmount float64 `json:"original_amount"`
	PayBase        float64 `json:"pay_base"`
	PayAmount      float64 `json:"pay_amount"`
	Credited       float64 `json:"credited"`
	BonusAmount    float64 `json:"bonus_amount"`
	DiscountAmount float64 `json:"discount_amount"`
	CouponBonus    float64 `json:"coupon_bonus"`
}

func (s *PaymentService) ListCouponTemplates(ctx context.Context) ([]coupon.Template, error) {
	rows, err := s.entClient.QueryContext(ctx, `SELECT id,name,kind,currency,min_amount,value,max_discount,valid_days,stackable,enabled,max_issues,per_user_limit,issued_count FROM recharge_coupon_templates ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	items := make([]coupon.Template, 0)
	for rows.Next() {
		var item coupon.Template
		if err := rows.Scan(&item.ID, &item.Name, &item.Kind, &item.Currency, &item.MinAmount, &item.Value, &item.MaxDiscount, &item.ValidDays, &item.Stackable, &item.Enabled, &item.MaxIssues, &item.PerUserLimit, &item.IssuedCount); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *PaymentService) SaveCouponTemplate(ctx context.Context, id int64, item coupon.Template) (coupon.Template, error) {
	if err := item.Validate(); err != nil {
		return item, err
	}
	args := []any{item.Name, item.Kind, item.Currency, item.MinAmount, item.Value, item.MaxDiscount, item.ValidDays, item.Stackable, item.Enabled, item.MaxIssues, item.PerUserLimit}
	query := `INSERT INTO recharge_coupon_templates(name,kind,currency,min_amount,value,max_discount,valid_days,stackable,enabled,max_issues,per_user_limit) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) RETURNING id`
	if id > 0 {
		args = append(args, id)
		query = `UPDATE recharge_coupon_templates SET name=$1,kind=$2,currency=$3,min_amount=$4,value=$5,max_discount=$6,valid_days=$7,stackable=$8,enabled=$9,max_issues=$10,per_user_limit=$11,updated_at=NOW() WHERE id=$12 RETURNING id`
	}
	rows, err := s.entClient.QueryContext(ctx, query, args...)
	if err != nil {
		return item, err
	}
	if rows.Next() {
		err = rows.Scan(&id)
	} else if rows.Err() != nil {
		err = rows.Err()
	} else {
		err = coupon.ErrUnavailable
	}
	if closeErr := rows.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return item, err
	}
	return coupon.ReadTemplate(ctx, s.entClient, id, false)
}

// IssueCoupons is transactionally idempotent for an unchanged request ID and payload.
func (s *PaymentService) IssueCoupons(ctx context.Context, req CouponIssueRequest) ([]int64, error) {
	if len(req.UserIDs) == 0 || len(req.UserIDs) > 100 || req.Quantity < 1 || req.Quantity > 100 || len(req.UserIDs)*req.Quantity > 1000 || len(req.RequestID) < 16 || len(req.RequestID) > 80 {
		return nil, coupon.ErrInvalid
	}
	sort.Slice(req.UserIDs, func(i, j int) bool { return req.UserIDs[i] < req.UserIDs[j] })
	for i, id := range req.UserIDs {
		if id <= 0 || (i > 0 && id == req.UserIDs[i-1]) {
			return nil, coupon.ErrInvalid
		}
	}
	payload, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	hashBytes := sha256.Sum256(payload)
	hash := hex.EncodeToString(hashBytes[:])
	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err = tx.ExecContext(ctx, `INSERT INTO recharge_coupon_issuances(request_id,request_hash) VALUES($1,$2) ON CONFLICT DO NOTHING`, req.RequestID, hash); err != nil {
		return nil, err
	}
	rows, err := tx.QueryContext(ctx, `SELECT request_hash,coupon_ids FROM recharge_coupon_issuances WHERE request_id=$1 FOR UPDATE`, req.RequestID)
	if err != nil {
		return nil, err
	}
	var savedHash string
	var savedIDs []byte
	if rows.Next() {
		err = rows.Scan(&savedHash, &savedIDs)
	} else if rows.Err() != nil {
		err = rows.Err()
	} else {
		err = coupon.ErrInvalid
	}
	if closeErr := rows.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return nil, err
	}
	if savedHash != hash {
		return nil, infraerrors.Conflict("COUPON_REQUEST_CHANGED", "同一发放请求不能修改内容")
	}
	if len(savedIDs) != 0 {
		var result []int64
		if err = json.Unmarshal(savedIDs, &result); err != nil {
			return nil, err
		}
		return result, tx.Commit()
	}
	issued := make([]int64, 0, len(req.UserIDs)*req.Quantity)
	for _, userID := range req.UserIDs {
		ids, issueErr := coupon.Issue(ctx, tx.Client(), req.TemplateID, userID, req.Quantity, "admin", fmt.Sprintf("admin:%s:%d", req.RequestID, userID), time.Now())
		if issueErr != nil {
			return nil, issueErr
		}
		issued = append(issued, ids...)
	}
	resultJSON, err := json.Marshal(issued)
	if err != nil {
		return nil, err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE recharge_coupon_issuances SET coupon_ids=$2 WHERE request_id=$1`, req.RequestID, string(resultJSON)); err != nil {
		return nil, err
	}
	return issued, tx.Commit()
}

func (s *PaymentService) ListCoupons(ctx context.Context, userID int64) ([]coupon.Item, error) {
	rows, err := s.entClient.QueryContext(ctx, `SELECT id,template_id,user_id,snapshot,source,status,expires_at FROM user_recharge_coupons WHERE user_id=$1 ORDER BY id DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	items := make([]coupon.Item, 0)
	for rows.Next() {
		var item coupon.Item
		var snapshot []byte
		if err := rows.Scan(&item.ID, &item.TemplateID, &item.UserID, &snapshot, &item.Source, &item.Status, &item.ExpiresAt); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(snapshot, &item.Snapshot); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *PaymentService) RevokeCoupon(ctx context.Context, id int64) error {
	result, err := s.entClient.ExecContext(ctx, `UPDATE user_recharge_coupons SET status='revoked' WHERE id=$1 AND status='available'`, id)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count != 1 {
		return coupon.ErrUnavailable
	}
	return nil
}

func couponRechargeQuote(item coupon.Item, cfg *PaymentConfig, amount float64, currency string) (*CouponQuote, error) {
	if cfg == nil || item.Status != "available" || !item.ExpiresAt.After(time.Now()) {
		return nil, coupon.ErrUnavailable
	}
	quoteConfig := *cfg
	if !item.Snapshot.Stackable {
		quoteConfig.RechargeBonusTiers = nil
	}
	base := quoteRechargeBonus(&quoteConfig, amount, currency)
	discount, couponBonus, err := coupon.Calculate(item.Snapshot, amount, base.PayBase, base.Credited, currency, int32(payment.CurrencyMaxFractionDigits(currency)))
	if err != nil {
		return nil, err
	}
	payBase := decimal.NewFromFloat(base.PayBase).Sub(decimal.NewFromFloat(discount)).InexactFloat64()
	credited := decimal.NewFromFloat(base.Credited).Add(decimal.NewFromFloat(couponBonus)).Round(2).InexactFloat64()
	bonus := decimal.NewFromFloat(credited).Sub(decimal.NewFromFloat(calculateCreditedBalance(payBase, cfg.BalanceRechargeMultiplier))).Round(2).InexactFloat64()
	_, payAmount, err := calculateCreateOrderPayAmountForOrderType(payBase, cfg.RechargeFeeRate, currency, payment.OrderTypeBalance, cfg.SubscriptionUSDToCNYRate)
	if err != nil {
		return nil, err
	}
	if cfg.RechargeFeeCredited {
		credited = addCreditedRechargeFee(credited, payAmount, payBase, cfg.BalanceRechargeMultiplier)
		bonus = decimal.NewFromFloat(credited).Sub(decimal.NewFromFloat(calculateCreditedBalance(payBase, cfg.BalanceRechargeMultiplier))).Round(2).InexactFloat64()
	}
	return &CouponQuote{CouponID: item.ID, Name: item.Snapshot.Name, Currency: currency, OriginalAmount: amount, PayBase: payBase, PayAmount: payAmount, Credited: credited, BonusAmount: bonus, DiscountAmount: discount, CouponBonus: couponBonus}, nil
}

func (s *PaymentService) reserveOrderCoupon(ctx context.Context, tx *dbent.Tx, req CreateOrderRequest, order *dbent.PaymentOrder, cfg *PaymentConfig) error {
	if req.CouponID == 0 {
		return nil
	}
	item, err := coupon.ReadOwned(ctx, tx.Client(), req.CouponID, req.UserID, true)
	if err != nil {
		return err
	}
	feeConfig := *cfg
	feeConfig.RechargeFeeRate = order.FeeRate
	quote, err := couponRechargeQuote(item, &feeConfig, req.Amount, req.couponQuote.Currency)
	if err != nil {
		return err
	}
	if quote.PayAmount != order.PayAmount || quote.Credited != order.Amount || quote.BonusAmount != order.BonusAmount {
		return infraerrors.Conflict("COUPON_QUOTE_CHANGED", "优惠金额已变化，请重新下单")
	}
	if _, err = tx.ExecContext(ctx, `UPDATE user_recharge_coupons SET status='reserved',order_id=$2 WHERE id=$1 AND status='available'`, item.ID, order.ID); err != nil {
		return err
	}
	result, err := tx.ExecContext(ctx, `INSERT INTO recharge_coupon_orders(order_id,coupon_id,user_id,original_amount,discount_amount,bonus_amount,currency) VALUES($1,$2,$3,$4,$5,$6,$7)`, order.ID, item.ID, req.UserID, req.Amount, quote.DiscountAmount, quote.CouponBonus, quote.Currency)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count != 1 {
		return coupon.ErrUnavailable
	}
	return nil
}

func releaseOrderCoupon(ctx context.Context, db coupon.DB, orderID int64) error {
	if _, err := db.ExecContext(ctx, `UPDATE user_recharge_coupons SET status='available',order_id=NULL WHERE order_id=$1 AND status='reserved'`, orderID); err != nil {
		return err
	}
	_, err := db.ExecContext(ctx, `UPDATE recharge_coupon_orders SET status='released' WHERE order_id=$1 AND status='reserved'`, orderID)
	return err
}

func (s *PaymentService) releaseFailedOrderCoupon(ctx context.Context, orderID int64) error {
	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	rows, err := tx.QueryContext(ctx, `SELECT status,paid_at FROM payment_orders WHERE id=$1 FOR UPDATE`, orderID)
	if err != nil {
		return err
	}
	var status string
	var paidAt *time.Time
	if rows.Next() {
		err = rows.Scan(&status, &paidAt)
	} else if rows.Err() != nil {
		err = rows.Err()
	} else {
		err = coupon.ErrUnavailable
	}
	if closeErr := rows.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if paidAt == nil && (status == OrderStatusPending || status == OrderStatusFailed || status == OrderStatusCancelled || status == OrderStatusExpired) {
		if err = releaseOrderCoupon(ctx, tx.Client(), orderID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

var errCouponPaymentConflict = errors.New("coupon payment requires administrator review")

func orderHasCoupon(order *dbent.PaymentOrder) bool {
	if order == nil {
		return false
	}
	_, exists := order.ProviderSnapshot["recharge_coupon_id"]
	return exists
}

func consumeOrderCoupon(ctx context.Context, db coupon.DB, order *dbent.PaymentOrder) error {
	rows, err := db.QueryContext(ctx, `SELECT coupon_id,status FROM recharge_coupon_orders WHERE order_id=$1`, order.ID)
	if err != nil {
		return err
	}
	var couponID int64
	var couponOrderStatus string
	found := rows.Next()
	if found {
		err = rows.Scan(&couponID, &couponOrderStatus)
	} else {
		err = rows.Err()
	}
	if closeErr := rows.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if !found {
		return coupon.ErrUnavailable
	}
	if couponOrderStatus == "used" || couponOrderStatus == "honored" {
		return nil
	}
	item, err := coupon.ReadOwned(ctx, db, couponID, order.UserID, true)
	if err != nil {
		return err
	}
	reservationMatches := item.OrderID != nil && *item.OrderID == order.ID
	reservationStatus := item.Status == "reserved" || item.Status == "used"
	if item.Status != "available" && (!reservationStatus || !reservationMatches) {
		if _, err = db.ExecContext(ctx, `UPDATE recharge_coupon_orders SET status='conflict' WHERE order_id=$1`, order.ID); err != nil {
			return err
		}
		return errCouponPaymentConflict
	}
	if _, err = db.ExecContext(ctx, `UPDATE user_recharge_coupons SET status='used',order_id=$2,used_at=NOW() WHERE id=$1`, couponID, order.ID); err != nil {
		return err
	}
	_, err = db.ExecContext(ctx, `UPDATE recharge_coupon_orders SET status='used',used_at=NOW() WHERE order_id=$1`, order.ID)
	return err
}

func (s *PaymentService) toPaidWithCoupon(ctx context.Context, order *dbent.PaymentOrder, tradeNo string, paid float64, providerKey string) error {
	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	now := time.Now()
	grace := now.Add(-paymentGraceMinutes * time.Minute)
	if providerKey == payment.TypeBEpusdt {
		grace = now.Add(-3 * time.Hour)
	}
	updated, err := tx.PaymentOrder.Update().Where(
		paymentorder.IDEQ(order.ID),
		paymentorder.Or(
			paymentorder.StatusEQ(OrderStatusPending),
			paymentorder.StatusEQ(OrderStatusCancelled),
			paymentorder.And(paymentorder.StatusEQ(OrderStatusExpired), paymentorder.UpdatedAtGTE(grace)),
		),
	).SetStatus(OrderStatusPaid).SetPayAmount(paid).SetPaymentTradeNo(tradeNo).SetPaidAt(now).ClearFailedAt().ClearFailedReason().Save(ctx)
	if err != nil {
		return err
	}
	if updated == 0 {
		if err := tx.Commit(); err != nil {
			return err
		}
		return s.alreadyProcessed(ctx, order)
	}
	consumeErr := consumeOrderCoupon(ctx, tx.Client(), order)
	if errors.Is(consumeErr, errCouponPaymentConflict) {
		snapshot := make(map[string]any, len(order.ProviderSnapshot)+1)
		for key, value := range order.ProviderSnapshot {
			snapshot[key] = value
		}
		snapshot["coupon_review_required"] = true
		if _, err = tx.PaymentOrder.UpdateOneID(order.ID).SetStatus(OrderStatusFailed).SetFailedAt(now).SetFailedReason("优惠券已被其他订单占用或作废，付款已收到，请联系管理员审核到账").SetProviderSnapshot(snapshot).Save(ctx); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO payment_audit_logs(order_id,action,operator,detail,created_at) VALUES($1,'COUPON_LATE_PAYMENT_CONFLICT','system',$2,NOW())`, fmt.Sprint(order.ID), `{"reason":"coupon was no longer available at payment confirmation"}`); err != nil {
			return err
		}
		return tx.Commit()
	}
	if consumeErr != nil {
		return consumeErr
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	s.writeAuditLog(ctx, order.ID, "ORDER_PAID", providerKey, map[string]any{"tradeNo": tradeNo, "paidAmount": paid, "coupon": true})
	return s.executeFulfillment(ctx, order.ID)
}

func (s *PaymentService) QuoteCoupon(ctx context.Context, userID, couponID int64, amount float64, method string) (*CouponQuote, error) {
	cfg, err := s.configService.GetPaymentConfig(ctx)
	if err != nil {
		return nil, err
	}
	if !cfg.Enabled {
		return nil, infraerrors.Forbidden("PAYMENT_DISABLED", "payment system is disabled")
	}
	method = NormalizeVisibleMethod(method)
	if _, err = s.validateOrderInput(ctx, CreateOrderRequest{UserID: userID, Amount: amount, PaymentType: method, OrderType: payment.OrderTypeBalance}, cfg); err != nil {
		return nil, err
	}
	currency, err := s.configService.ValidateMethodCurrencyConsistency(ctx, method)
	if err != nil {
		return nil, err
	}
	item, err := coupon.ReadOwned(ctx, s.entClient, couponID, userID, false)
	if err != nil {
		return nil, err
	}
	return couponRechargeQuote(item, cfg, amount, currency)
}

// Keep a compile-time assertion that the transaction client satisfies the coupon DB contract.
var _ coupon.DB = (*dbent.Tx)(nil)
