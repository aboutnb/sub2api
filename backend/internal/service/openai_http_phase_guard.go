package service

import (
	"context"
)

type openAIHTTPPhaseTimeout struct {
	phase string
	cause error
}

func (e *openAIHTTPPhaseTimeout) Error() string {
	if e.phase == "response_header_timeout" {
		return "OpenAI upstream response header timeout; request may still complete upstream; automatic replay disabled"
	}
	return "OpenAI upstream " + e.phase + " deadline exceeded"
}
func (e *openAIHTTPPhaseTimeout) Unwrap() error {
	if e.cause != nil {
		return e.cause
	}
	return context.DeadlineExceeded
}
