package service

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
)

// Carry only billing evidence through adapters, never raw upstream messages.
type streamRefusal struct {
	usage                                OpenAIUsage
	requestID, upstreamModel, responseID string
}

func (e *streamRefusal) Error() string { return errProviderRefusal.Error() }

func detectStreamRefusal(account *Account, data []byte, event, requestID, model string) *streamRefusal {
	if account == nil || (account.Platform != PlatformDeepseek && account.Platform != PlatformGrok) {
		return nil
	}
	if event != "" && event != "error" && event != "response.failed" {
		return nil
	}
	if !bytes.Contains(data, []byte(`"error"`)) || !json.Valid(data) {
		return nil
	}
	typ := gjson.GetBytes(data, "type").String()
	if typ != "" && typ != "error" && typ != "response.failed" {
		return nil
	}
	if event != "" && typ != "" && typ != event {
		return nil
	}
	if typ != "" {
		event = typ
	}
	envelope := data
	if event == "response.failed" {
		response := gjson.GetBytes(data, "response")
		if !response.IsObject() {
			return nil
		}
		if status := response.Get("status"); status.Exists() && status.String() != "failed" {
			return nil
		}
		envelope = []byte(response.Raw)
	}
	if !gjson.GetBytes(envelope, "error").IsObject() && event != "error" {
		return nil
	}
	if gjson.GetBytes(envelope, "choices").IsArray() {
		return nil
	}
	expected := http.StatusBadRequest
	if account.Platform == PlatformGrok {
		expected = http.StatusForbidden
	}
	for _, key := range []string{"status_code", "error.status_code", "response.error.status_code", "error.status"} {
		if status := gjson.GetBytes(data, key); status.Exists() && status.Int() != int64(expected) {
			return nil
		}
	}
	usage, ok := providerRefusalUsage(account.Platform, expected, envelope)
	if !ok {
		return nil
	}
	return &streamRefusal{usage: usage, requestID: requestID, upstreamModel: model, responseID: gjson.GetBytes(envelope, "id").String()}
}

const refusalMessage = "Request rejected by upstream safety policy"

// Resolve once at the outer protocol boundary, even if an adapter dropped its partial result.
func finishStreamRefusal(c *gin.Context, body []byte, protocol string, result **OpenAIForwardResult, forwardErr *error) {
	var refusal *streamRefusal
	if *forwardErr == nil || !errors.As(*forwardErr, &refusal) {
		return
	}
	model := gjson.GetBytes(body, "model").String()
	upstream := firstNonEmpty(refusal.upstreamModel, model)
	r := &OpenAIForwardResult{ProviderRefusal: true, RequestID: refusal.requestID, Model: model, BillingModel: upstream, UpstreamModel: upstream, Usage: refusal.usage, Stream: gjson.GetBytes(body, "stream").Bool(), UpstreamTerminalEvent: "response.failed"}
	if prev := *result; prev != nil {
		r.BillingModel = firstNonEmpty(prev.BillingModel, upstream)
		r.Duration, r.FirstTokenMs = prev.Duration, prev.FirstTokenMs
	}
	*result = r
	*forwardErr = errProviderRefusal
	if !c.Writer.Written() && !r.Stream {
		if protocol == "messages" {
			writeAnthropicError(c, 403, "permission_error", refusalMessage)
		} else {
			writeChatCompletionsError(c, 403, "content_policy_violation", refusalMessage)
		}
		return
	}
	if !c.Writer.Written() {
		c.Header("Content-Type", "text/event-stream")
	}
	switch protocol {
	case "messages":
		fmt.Fprintf(c.Writer, "event: error\ndata: {\"type\":\"error\",\"error\":{\"type\":\"permission_error\",\"message\":%q}}\n\n", refusalMessage)
	case "chat":
		fmt.Fprint(c.Writer, buildChatStreamErrorSSE("content_policy_violation", refusalMessage))
	default:
		fmt.Fprintf(c.Writer, "event: response.failed\ndata: %s\n\n", refusalEvent(refusal.responseID, model))
	}
	c.Writer.Flush()
}

func refusalEvent(id, model string) []byte {
	event, _ := json.Marshal(gin.H{"type": "response.failed", "response": gin.H{"id": strings.TrimSpace(id), "model": model, "status": "failed", "error": gin.H{"code": "content_policy_violation", "message": refusalMessage}}})
	return event
}
