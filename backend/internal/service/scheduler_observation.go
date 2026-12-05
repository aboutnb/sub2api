package service

import (
	"context"
	"github.com/Wei-Shaw/sub2api/internal/pkg/requesttiming"
	"strings"
)

type observationEffortKey struct{}

func WithObservationEffort(ctx context.Context, effort string) context.Context {
	return context.WithValue(ctx, observationEffortKey{}, requesttiming.NormalizeObservationEffort(effort))
}
func observationEffort(ctx context.Context) (string, bool) {
	value, ok := ctx.Value(observationEffortKey{}).(string)
	return value, ok
}
func WithObservationRequestEffort(ctx context.Context, body []byte) context.Context {
	value := ""
	if effort := CanonicalRequestedReasoningEffort(body); effort != nil {
		value = *effort
	}
	return WithObservationEffort(ctx, value)
}

// Observation identity is captured before channel routing. It must never drive
// upstream model support, account mapping, pricing, or response ownership.
type priorityObservationContextKey struct{}
type priorityObservationIdentity struct {
	model, endpoint string
	groupID         int64
	hasGroup        bool
}

func WithSchedulerObservation(ctx context.Context, group *int64, publicModel, endpoint string) context.Context {
	identity := priorityObservationIdentity{model: strings.TrimSpace(publicModel), endpoint: strings.TrimSpace(endpoint)}
	if group != nil {
		identity.groupID, identity.hasGroup = *group, true
	}
	return context.WithValue(ctx, priorityObservationContextKey{}, identity)
}

func priorityObservationFromContext(ctx context.Context, fallback string) priorityObservationIdentity {
	identity, _ := ctx.Value(priorityObservationContextKey{}).(priorityObservationIdentity)
	if identity.model == "" {
		identity.model = strings.TrimSpace(fallback)
		if public, ok := RequestedPublicModelFromContext(ctx); ok {
			identity.model = strings.TrimSpace(public)
		}
	}
	return identity
}
