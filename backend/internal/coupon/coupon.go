package coupon

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/shopspring/decimal"
)

type DB interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

type Template struct {
	ID           int64   `json:"id"`
	Name         string  `json:"name"`
	Kind         string  `json:"kind"`
	Currency     string  `json:"currency"`
	MinAmount    float64 `json:"min_amount"`
	Value        float64 `json:"value"`
	MaxDiscount  float64 `json:"max_discount"`
	ValidDays    int     `json:"valid_days"`
	Stackable    bool    `json:"stackable"`
	Enabled      bool    `json:"enabled"`
	MaxIssues    int     `json:"max_issues"`
	PerUserLimit int     `json:"per_user_limit"`
	IssuedCount  int     `json:"issued_count"`
}

func (t *Template) Validate() error {
	t.Name = strings.TrimSpace(t.Name)
	t.Currency = strings.ToUpper(strings.TrimSpace(t.Currency))
	if t.Name == "" || utf8.RuneCountInString(t.Name) > 100 || strings.ContainsAny(t.Name, "\r\n\t") ||
		t.ValidDays < 1 || t.ValidDays > 3650 || t.MaxIssues < 0 || t.PerUserLimit < 0 {
		return ErrInvalid
	}
	switch t.Currency {
	case "CNY", "USD", "EUR", "HKD", "JPY", "GBP", "SGD", "AUD", "CAD":
	default:
		return ErrInvalid
	}
	for _, value := range []float64{t.MinAmount, t.Value, t.MaxDiscount} {
		if math.IsNaN(value) || math.IsInf(value, 0) || value < 0 || value > 1e9 ||
			!decimal.NewFromFloat(value).Equal(decimal.NewFromFloat(value).Round(2)) {
			return ErrInvalid
		}
	}
	if t.Value <= 0 {
		return ErrInvalid
	}
	switch t.Kind {
	case "fixed":
		if t.MinAmount <= t.Value {
			return ErrInvalid
		}
	case "percent":
		if t.Value >= 100 {
			return ErrInvalid
		}
	case "bonus":
		if t.Value > 1000 {
			return ErrInvalid
		}
	default:
		return ErrInvalid
	}
	return nil
}

type Snapshot struct {
	Template
}

type Item struct {
	ID         int64     `json:"id"`
	TemplateID int64     `json:"template_id"`
	UserID     int64     `json:"user_id"`
	Snapshot   Template  `json:"snapshot"`
	Source     string    `json:"source"`
	Status     string    `json:"status"`
	OrderID    *int64    `json:"order_id,omitempty"`
	ExpiresAt  time.Time `json:"expires_at"`
}

var (
	ErrInvalid     = fmt.Errorf("coupon: invalid coupon")
	ErrUnavailable = fmt.Errorf("coupon: unavailable, expired, or already reserved")
	ErrIssueLimit  = fmt.Errorf("coupon: issue limit reached")
)

func ReadTemplate(ctx context.Context, db DB, id int64, lock bool) (Template, error) {
	query := `SELECT id,name,kind,currency,min_amount,value,max_discount,valid_days,stackable,enabled,max_issues,per_user_limit,issued_count FROM recharge_coupon_templates WHERE id=$1`
	if lock {
		query += ` FOR UPDATE`
	}
	rows, err := db.QueryContext(ctx, query, id)
	if err != nil {
		return Template{}, err
	}
	defer func() { _ = rows.Close() }()
	var result Template
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return Template{}, err
		}
		return Template{}, ErrUnavailable
	}
	err = rows.Scan(&result.ID, &result.Name, &result.Kind, &result.Currency, &result.MinAmount, &result.Value, &result.MaxDiscount, &result.ValidDays, &result.Stackable, &result.Enabled, &result.MaxIssues, &result.PerUserLimit, &result.IssuedCount)
	return result, err
}

// Issue must be called inside the caller's transaction. A stable source key makes retries idempotent.
func Issue(ctx context.Context, db DB, templateID, userID int64, quantity int, source, key string, now time.Time) ([]int64, error) {
	if templateID <= 0 || userID <= 0 || quantity < 1 || quantity > 100 || len(source) > 40 || key == "" || len(key) > 220 {
		return nil, ErrInvalid
	}
	if _, err := db.ExecContext(ctx, `SELECT id FROM users WHERE id=$1 FOR UPDATE`, userID); err != nil {
		return nil, err
	}
	template, err := ReadTemplate(ctx, db, templateID, true)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, 0, quantity)
	for i := 0; i < quantity; i++ {
		sourceKey := fmt.Sprintf("%s:%d", key, i)
		rows, err := db.QueryContext(ctx, `SELECT id,user_id,template_id FROM user_recharge_coupons WHERE source_key=$1`, sourceKey)
		if err != nil {
			return nil, err
		}
		var couponID, ownerID, actualTemplateID int64
		found := rows.Next()
		if found {
			err = rows.Scan(&couponID, &ownerID, &actualTemplateID)
		} else {
			err = rows.Err()
		}
		closeErr := rows.Close()
		if err == nil {
			err = closeErr
		}
		if err != nil {
			return nil, err
		}
		if found {
			if ownerID != userID || actualTemplateID != templateID {
				return nil, ErrInvalid
			}
			ids = append(ids, couponID)
			continue
		}
		if !template.Enabled || (template.MaxIssues > 0 && template.IssuedCount >= template.MaxIssues) {
			return nil, ErrIssueLimit
		}
		if template.PerUserLimit > 0 {
			rows, err = db.QueryContext(ctx, `SELECT COUNT(*) FROM user_recharge_coupons WHERE template_id=$1 AND user_id=$2`, templateID, userID)
			if err != nil {
				return nil, err
			}
			var count int
			if rows.Next() {
				err = rows.Scan(&count)
			} else {
				err = rows.Err()
			}
			closeErr = rows.Close()
			if err == nil {
				err = closeErr
			}
			if err != nil {
				return nil, err
			}
			if count >= template.PerUserLimit {
				return nil, ErrIssueLimit
			}
		}
		snapshot, err := json.Marshal(template)
		if err != nil {
			return nil, err
		}
		rows, err = db.QueryContext(ctx, `INSERT INTO user_recharge_coupons(template_id,user_id,snapshot,source,source_key,expires_at,created_at) SELECT $1,id,$3,$4,$5,$6,$7 FROM users WHERE id=$2 AND status='active' AND deleted_at IS NULL RETURNING id`, templateID, userID, string(snapshot), source, sourceKey, now.AddDate(0, 0, template.ValidDays), now)
		if err != nil {
			return nil, err
		}
		if rows.Next() {
			err = rows.Scan(&couponID)
		} else if rows.Err() != nil {
			err = rows.Err()
		} else {
			err = ErrUnavailable
		}
		closeErr = rows.Close()
		if err == nil {
			err = closeErr
		}
		if err != nil {
			return nil, err
		}
		if _, err = db.ExecContext(ctx, `UPDATE recharge_coupon_templates SET issued_count=issued_count+1,updated_at=NOW() WHERE id=$1`, templateID); err != nil {
			return nil, err
		}
		template.IssuedCount++
		ids = append(ids, couponID)
	}
	return ids, nil
}

func ReadOwned(ctx context.Context, db DB, couponID, userID int64, lock bool) (Item, error) {
	query := `SELECT id,template_id,user_id,snapshot,source,status,order_id,expires_at FROM user_recharge_coupons WHERE id=$1 AND user_id=$2`
	if lock {
		query += ` FOR UPDATE`
	}
	rows, err := db.QueryContext(ctx, query, couponID, userID)
	if err != nil {
		return Item{}, err
	}
	defer func() { _ = rows.Close() }()
	var item Item
	var snapshot []byte
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return Item{}, err
		}
		return Item{}, ErrUnavailable
	}
	if err := rows.Scan(&item.ID, &item.TemplateID, &item.UserID, &snapshot, &item.Source, &item.Status, &item.OrderID, &item.ExpiresAt); err != nil {
		return Item{}, err
	}
	if err := json.Unmarshal(snapshot, &item.Snapshot); err != nil {
		return Item{}, err
	}
	return item, nil
}

// Calculate returns discount in the payment currency and bonus in the site's USD balance units.
func Calculate(t Template, amount, payBase, credited float64, currency string, fractionDigits int32) (discount, bonus float64, err error) {
	if err = t.Validate(); err != nil {
		return
	}
	if !strings.EqualFold(t.Currency, currency) {
		return 0, 0, ErrCurrencyMismatch
	}
	if amount < t.MinAmount {
		return 0, 0, ErrMinimumAmount
	}
	value := decimal.NewFromFloat(t.Value)
	base := decimal.NewFromFloat(payBase)
	switch t.Kind {
	case "fixed":
		discount = value.Round(fractionDigits).InexactFloat64()
	case "percent":
		discount = base.Mul(value).Div(decimal.NewFromInt(100)).Round(fractionDigits).InexactFloat64()
	case "bonus":
		bonus = decimal.NewFromFloat(credited).Mul(value).Div(decimal.NewFromInt(100)).Round(2).InexactFloat64()
	}
	if t.Kind != "bonus" && t.MaxDiscount > 0 {
		discount = decimal.Min(decimal.NewFromFloat(discount), decimal.NewFromFloat(t.MaxDiscount)).Round(fractionDigits).InexactFloat64()
	}
	if discount >= payBase || discount < 0 || (discount == 0 && bonus == 0) {
		return 0, 0, ErrNoBenefit
	}
	return discount, bonus, nil
}

var (
	ErrCurrencyMismatch = fmt.Errorf("coupon: currency mismatch")
	ErrMinimumAmount    = fmt.Errorf("coupon: minimum amount not reached")
	ErrNoBenefit        = fmt.Errorf("coupon: no benefit for this amount")
)
