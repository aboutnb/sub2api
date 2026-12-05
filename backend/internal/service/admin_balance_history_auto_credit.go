package service

import (
	"time"
)

// This is a read-only history type, not a redeemable code type.
const BalanceHistoryTypeAutoCredit = "auto_credit"

// AutoCreditBalanceHistory preserves ledger precision and collection metadata
// without exposing the billing request identity in the balance history API.
type AutoCreditBalanceHistory struct {
	LedgerID      int64      `json:"ledger_id"`
	Amount        string     `json:"amount"`
	BalanceBefore string     `json:"balance_before"`
	BalanceAfter  string     `json:"balance_after"`
	Status        string     `json:"status"`
	SettledAt     *time.Time `json:"settled_at"`
	SettledBy     *int64     `json:"settled_by"`
}
