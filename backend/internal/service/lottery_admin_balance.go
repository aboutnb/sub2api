package service

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/shopspring/decimal"
)

type adminBalanceOperationKey struct{}

// Persist the operation identity with the adjustment so a process restart
// between balance commit and HTTP response cannot credit the same request twice.
func WithAdminBalanceOperation(ctx context.Context, actor, key string) context.Context {
	if key == "" {
		return ctx
	}
	hash := sha256.Sum256([]byte(actor + ":" + key))
	return context.WithValue(ctx, adminBalanceOperationKey{}, "ADM-"+base64.RawURLEncoding.EncodeToString(hash[:21]))
}

// ValidateAdminBalanceBonus applies the site's recharge percentage limits to a
// manual grant. A missing or zero bonus keeps the original adjustment behavior.
func ValidateAdminBalanceBonus(operation string, amount, percent float64) error {
	if percent == 0 {
		return nil
	}
	if operation != "add" || !rechargeBonusValueValid(percent, maxRechargeBonusPercent) {
		return infraerrors.BadRequest("INVALID_ADMIN_BALANCE_BONUS", "bonus_percent is only valid for add and must be between 0 and 1000 with at most two decimal places")
	}
	if !isFinitePositive(amount) {
		return infraerrors.BadRequest("INVALID_ADMIN_BALANCE_AMOUNT", "bonus requires positive principal")
	}
	_, err := lotteryUnits(amount)
	return err
}

type adminBalanceCredit struct {
	principal float64
	percent   float64
	bonus     float64
}

func (credit adminBalanceCredit) total() float64 {
	if credit.bonus == 0 {
		return credit.principal
	}
	return decimal.NewFromFloat(credit.principal).Add(decimal.NewFromFloat(credit.bonus)).InexactFloat64()
}

func (credit adminBalanceCredit) auditNotes(notes string) string {
	if credit.percent == 0 {
		return notes
	}
	summary := fmt.Sprintf("[principal=%v; bonus_percent=%v; bonus=%.2f]", credit.principal, credit.percent, credit.bonus)
	if notes == "" {
		return summary
	}
	return summary + " " + notes
}

func (s *adminServiceImpl) updateUserBalanceLottery(ctx context.Context, uid int64, credit adminBalanceCredit, operation, notes string) (*User, error) {
	amount := credit.principal
	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	txCtx := dbent.NewTxContext(ctx, tx)
	if _, err = lotteryLockUser(txCtx, tx.Client(), uid); err != nil {
		return nil, err
	}
	code, _ := ctx.Value(adminBalanceOperationKey{}).(string)
	fingerprint, err := BuildIdempotencyFingerprint("POST", "admin.balance", "", struct {
		UserID       int64
		Amount       float64
		Operation    string
		Notes        string
		BonusPercent float64 `json:"bonus_percent,omitempty"`
	}{uid, amount, operation, notes, credit.percent})
	if err != nil {
		return nil, err
	}
	operationKey := code
	if code != "" {
		rows, e := tx.Client().QueryContext(txCtx, "SELECT request_fingerprint FROM admin_balance_operations WHERE operation_key=$1", code)
		if e != nil {
			return nil, e
		}
		exists := rows.Next()
		var previous string
		if exists {
			e = rows.Scan(&previous)
		}
		if e == nil {
			e = rows.Err()
		}
		closeErr := rows.Close()
		if e != nil {
			return nil, e
		}
		if closeErr != nil {
			return nil, closeErr
		}
		if exists {
			if previous != fingerprint {
				return nil, ErrIdempotencyKeyConflict
			}
			return s.userRepo.GetByID(txCtx, uid)
		}
	} else {
		code, err = GenerateRedeemCode()
		if err != nil {
			return nil, err
		}
	}
	var change BalanceChange
	switch operation {
	case "set":
		change, err = s.userRepo.SetBalance(txCtx, uid, amount)
	case "add":
		change, err = s.userRepo.AdjustBalance(txCtx, uid, credit.total())
	case "subtract":
		change, err = s.userRepo.AdjustBalance(txCtx, uid, -amount)
	default:
		return nil, fmt.Errorf("unsupported balance operation: %q", operation)
	}
	if err != nil {
		return nil, err
	}
	delta := decimal.NewFromFloat(change.New).Sub(decimal.NewFromFloat(change.Old)).Round(8).InexactFloat64()
	now := time.Now()
	record := &RedeemCode{Code: code, Type: AdjustmentTypeAdminBalance, Value: delta, Status: StatusUsed, UsedBy: &uid, UsedAt: &now, Notes: credit.auditNotes(notes)}
	if err = s.redeemCodeRepo.Create(txCtx, record); err != nil {
		return nil, err
	}
	if operationKey != "" {
		if _, err = tx.Client().ExecContext(txCtx, "INSERT INTO admin_balance_operations(operation_key,request_fingerprint,user_id,redeem_code_id) VALUES($1,$2,$3,$4)", operationKey, fingerprint, uid, record.ID); err != nil {
			return nil, err
		}
	}
	// Preserve the booked delta for ordinary adjustments. A bonus-bearing
	// credit counts only its principal, never the amount including the gift.
	principal := delta
	if credit.percent > 0 {
		principal = amount
	}
	if principal > 0 {
		if err = s.lottery.RecordRechargeTx(txCtx, uid, "admin", fmt.Sprint(record.ID), principal); err != nil {
			return nil, err
		}
	}
	u, err := s.userRepo.GetByID(txCtx, uid)
	if err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	// GetByID can read through a separate connection before commit.
	u.Balance = change.New
	s.lottery.invalidateAwardCaches(context.WithoutCancel(ctx), uid, &LotteryPrizeView{Kind: "balance"})
	s.tryAccrueAffiliateRebateForAdminRecharge(ctx, uid, operation, amount)
	return u, nil
}
