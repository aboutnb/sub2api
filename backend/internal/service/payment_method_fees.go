package service

import (
	dbent "github.com/Wei-Shaw/sub2api/ent"
)

// PaymentOrderSubtype is read from the immutable order snapshot, including when
// an existing payment is resumed after provider configuration changes.
func PaymentOrderSubtype(order *dbent.PaymentOrder) string {
	if order == nil {
		return ""
	}
	return psSnapshotStringValue(order.ProviderSnapshot["payment_subtype"])
}
