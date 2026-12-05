package qqbot

import "context"

// Site settlement owns ticket spending, inventory and prize delivery transactions.
type SiteLotteryProvider interface {
	Draw(context.Context, int64, int64, string, int) (string, error)
	Info(context.Context, int64, int64, bool) (string, error)
	State(context.Context, int64, int64) (LotteryState, error)
}

func (s *Service) SetSiteLotteryProvider(p SiteLotteryProvider) { s.siteLottery = p }
