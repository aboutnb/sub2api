package repository

import (
	"context"
	"database/sql"
	"errors"
	"math"
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

func insertUsageBillingQuote(ctx context.Context, tx *sql.Tx, cmd *service.UsageBillingCommand) error {
	if cmd.QuotedActualCost == nil {
		return nil
	}
	if math.IsNaN(*cmd.QuotedActualCost) || math.IsInf(*cmd.QuotedActualCost, 0) {
		return errors.New("non-finite usage quotation")
	}
	// Keep the shortest decimal round-trip without imposing a second rounding.
	quoted := strconv.FormatFloat(*cmd.QuotedActualCost, 'f', -1, 64)
	canonical := max(cmd.BalanceCost, cmd.SubscriptionCost, cmd.APIKeyQuotaCost, cmd.APIKeyRateLimitCost)
	var payer, debit any
	if cmd.BalanceCost > 0 {
		payer, debit = cmd.UserID, cmd.BalanceCost
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO usage_billing_quotes
		(request_id,api_key_id,request_fingerprint,quoted_actual_cost,canonical_actual_cost,quote_encoding_version,debited_user_id,wallet_debit)
		VALUES($1,$2,$3,$4::numeric,$5,1,$6,$7)`, cmd.RequestID, cmd.APIKeyID, cmd.RequestFingerprint, quoted, canonical, payer, debit)
	return err
}
