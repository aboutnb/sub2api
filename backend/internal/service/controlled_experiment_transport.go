package service

import (
	"context"
	"errors"
	"net/http"
	"sync/atomic"
)

type controlledExperimentContextKey struct{}
type controlledExperimentMode struct {
	channel       string
	submissions   atomic.Int32
	actualChannel string
	prismIdentity string
	prismTurnID   string
	httpStatus    atomic.Int32
}

func controlledMode(ctx context.Context) *controlledExperimentMode {
	mode, _ := ctx.Value(controlledExperimentContextKey{}).(*controlledExperimentMode)
	return mode
}

func isControlledExperiment(ctx context.Context) bool { return controlledMode(ctx) != nil }

func controlledHTTPResponse(ctx context.Context, response *http.Response) {
	if mode := controlledMode(ctx); mode != nil && response != nil {
		mode.httpStatus.Store(int32(response.StatusCode))
	}
}

// The persistent caller reserves one slot before Forward. Every generation send
// below must pass this guard; compatibility recovery cannot spend a second slot.
func controlledSubmission(ctx context.Context, channel string) error {
	mode := controlledMode(ctx)
	if mode == nil {
		return nil
	}
	if mode.channel != channel {
		return errors.New("controlled experiment channel changed before submission")
	}
	if !mode.submissions.CompareAndSwap(0, 1) {
		return errors.New("controlled experiment blocks an additional submission")
	}
	mode.actualChannel = channel
	return nil
}
