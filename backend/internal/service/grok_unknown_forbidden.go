package service

import (
	"encoding/json"
	"net/http"
)

func isGrokUnknownForbidden(statusCode int, responseBody []byte) bool {
	if statusCode != http.StatusForbidden {
		return false
	}
	if isGrokContentPolicyRejection(statusCode, responseBody) {
		return false
	}
	if grokRecognizedForbiddenAccountState(responseBody) {
		return false
	}
	return true
}

func grokRecognizedForbiddenAccountState(responseBody []byte) bool {
	if len(responseBody) == 0 {
		return false
	}
	if grokAccountAccessMessage(string(responseBody)) || isGrokSpendingLimitError(responseBody) ||
		isOpenAIHTTPUpstreamAccessStateError(http.StatusForbidden, "", responseBody) || openAIStreamCredentialAuthFailure(responseBody) {
		return true
	}
	decision := classifyGrokUpstreamFailure(http.StatusForbidden, responseBody, "")
	switch decision.Class {
	case GrokFailureFreeUsage, GrokFailureBilling, GrokFailureRateLimit:
		return true
	}
	var payload any
	if json.Unmarshal(responseBody, &payload) == nil && grokStructuredAccountAccessMarker(payload) {
		return true
	}
	return false
}
