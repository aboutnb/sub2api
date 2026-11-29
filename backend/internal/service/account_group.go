package service

import "time"

type AccountGroup struct {
	AllowedModels []string
	AccountID     int64
	GroupID       int64
	Priority      int
	CreatedAt     time.Time

	Account *Account
	Group   *Group
}
