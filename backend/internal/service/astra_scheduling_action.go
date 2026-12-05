package service

import (
	"context"

	"github.com/Wei-Shaw/sub2api/internal/config"
)

type AstraSchedulingActionResult struct {
	Changed bool
	Allowed bool
	Action  string
}
type AstraSchedulingActionRepository interface {
	ApplyAstraScheduling(context.Context, int64, config.AstraRoutingSettings, bool) (AstraSchedulingActionResult, error)
}
