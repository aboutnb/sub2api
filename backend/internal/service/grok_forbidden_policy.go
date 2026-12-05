package service

import (
	"net/http"
)

const GrokUnknownForbiddenReason GatewayFailureReason = "grok_unknown_forbidden"

// Realtime handshake refusals use the same body-aware terminal verdict as HTTP
// inference; a content rejection must not visit every account in the pool.
func GrokRealtimeFailoverError(account *Account, status int, headers http.Header, body []byte) *UpstreamFailoverError {
	err := (&UpstreamFailoverError{StatusCode: status, ResponseHeaders: headers, ResponseBody: body}).WithGrokForbiddenPolicy(account)
	if isGrokContentPolicyRejection(status, body) {
		err.NextAccountAction = NextAccountStop
		err.Scope = GatewayFailureScopeRequest
	}
	return err
}

// WithGrokForbiddenPolicy keeps ambiguous inference refusals out of account
// health. The handler owns the request-local alternate-account budget.
func (e *UpstreamFailoverError) WithGrokForbiddenPolicy(account *Account) *UpstreamFailoverError {
	if e == nil || e.IsCredentialFailure() || account == nil || !account.IsGrok() || !account.SkipGrokForbiddenPause() || !isGrokUnknownForbidden(e.StatusCode, e.ResponseBody) {
		return e
	}
	// An explicit administrator cooldown rule remains an account decision.
	if len(matchTempUnschedulableRules(account, e.StatusCode, e.ResponseBody)) > 0 {
		return e
	}
	e.Stage = GatewayFailureStageInference
	e.Scope = GatewayFailureScopeRequest
	e.Reason = GrokUnknownForbiddenReason
	e.RetryableOnSameAccount = false
	e.RequestScopedTransient = true
	return e
}
