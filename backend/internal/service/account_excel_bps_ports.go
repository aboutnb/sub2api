package service

import "context"

type AccountExcelBPSRepository interface {
	DisableExcelBPSOn403(context.Context, *Account) (bool, error)
}

type AccountExcelBPSGroupRepository interface {
	MoveExcelBPSOn403(context.Context, *Account) (bool, error)
}
