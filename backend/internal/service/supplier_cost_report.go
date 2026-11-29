package service

import (
	"context"
	"time"
)

type SupplierCostRow struct {
	SupplierVariance *string    `json:"supplier_variance"`
	Supplier         string     `json:"supplier"`
	Billed           string     `json:"billed"`
	Estimate         *string    `json:"estimate"`
	Currency         *string    `json:"currency"`
	SupplierSpend    *string    `json:"supplier_spend"`
	ObservedAt       *time.Time `json:"observed_at"`
}

func (s *ChannelService) SupplierCosts(ctx context.Context, id int64, day string) ([]SupplierCostRow, error) {
	if _, err := time.Parse(time.DateOnly, day); err != nil || id <= 0 {
		return nil, ErrChannelOperationsValidation
	}
	repo, ok := s.repo.(interface {
		SupplierCosts(context.Context, int64, string) ([]SupplierCostRow, error)
	})
	if !ok {
		return nil, ErrChannelOperationsValidation
	}
	return repo.SupplierCosts(ctx, id, day)
}
