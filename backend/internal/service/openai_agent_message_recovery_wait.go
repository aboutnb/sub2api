package service

import (
	"errors"
)

// Produced only by the scheduler after checking the proven owner's current
// route/policy and completed delivery fences. No upstream response or generic
// authentication/billing error can authorize this pre-dispatch rebuild.
type openAIInitialOwnerUnavailableError struct{ cause error }

func (e *openAIInitialOwnerUnavailableError) Error() string { return e.cause.Error() }
func (e *openAIInitialOwnerUnavailableError) Unwrap() error { return e.cause }
func OpenAIWSInitialOwnerCanRebuild(err error) bool {
	var unavailable *openAIInitialOwnerUnavailableError
	return errors.As(err, &unavailable)
}
