package service

import (
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"strings"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/upstreamstats"
	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
)

func normalizeRefusalBilling(mode string, price float64) (string, float64, error) {
	switch mode {
	case "", "free":
		return "free", 0, nil
	case "usage":
		return mode, 0, nil
	case "fixed":
		if price >= 0.00000001 && price < 1e10 && math.Abs(price*1e8-math.Round(price*1e8)) < 0.00001 {
			return mode, price, nil
		}
	}
	return "", 0, infraerrors.BadRequest("INVALID_REFUSAL_BILLING", "Invalid refusal billing mode or fixed price")
}

// Only explicit provider errors qualify. Do not infer a refusal from HTTP status alone.
func providerRefusalUsage(platform string, status int, body []byte) (OpenAIUsage, bool) {
	var data struct {
		Error struct {
			Message string
			Code    string
			Type    string
		}
		Message string
		Code    string
		Usage   json.RawMessage
	}
	if json.Unmarshal(body, &data) != nil {
		return OpenAIUsage{}, false
	}
	msg := strings.TrimSpace(data.Error.Message)
	if msg == "" {
		msg = strings.TrimSpace(data.Message)
	}
	code := firstNonEmpty(data.Error.Code, data.Code)
	if data.Error.Code != "" && data.Code != "" && data.Error.Code != data.Code {
		return OpenAIUsage{}, false
	}
	for _, field := range []string{code, data.Error.Type} {
		switch strings.ToLower(strings.TrimSpace(field)) {
		case "rate_limit_error", "rate_limit_exceeded", "invalid_api_key", "authentication_error", "permission_denied", "insufficient_quota", "server_error", "cyber_policy", "overloaded_error", "timeout":
			return OpenAIUsage{}, false
		}
	}
	switch platform {
	case PlatformDeepseek:
		if status != 400 || !strings.EqualFold(msg, "Content Exists Risk") {
			return OpenAIUsage{}, false
		}
	case PlatformGrok:
		if status != 403 || !(code == "SAFETY_CHECK_TYPE" || msg == "Failed check: SAFETY_CHECK_TYPE" || msg == "I'm sorry, I can't help with that request. Failed check: SAFETY_CHECK_TYPE") {
			return OpenAIUsage{}, false
		}
	default:
		return OpenAIUsage{}, false
	}
	var u struct {
		Prompt     *int `json:"prompt_tokens"`
		Input      *int `json:"input_tokens"`
		Completion *int `json:"completion_tokens"`
		Output     *int `json:"output_tokens"`
		Details    struct {
			Cached int `json:"cached_tokens"`
		} `json:"prompt_tokens_details"`
		InputDetails struct {
			Cached int `json:"cached_tokens"`
		} `json:"input_tokens_details"`
	}
	if json.Unmarshal(data.Usage, &u) != nil {
		return OpenAIUsage{}, true
	}
	if u.Prompt == nil {
		u.Prompt = u.Input
		u.Details.Cached = u.InputDetails.Cached
	}
	if u.Completion == nil {
		u.Completion = u.Output
	}
	if u.Prompt == nil || *u.Prompt < 0 || *u.Prompt > math.MaxInt32 {
		return OpenAIUsage{}, true
	}
	tokens := OpenAIUsage{InputTokens: *u.Prompt}
	if platform == PlatformDeepseek {
		tokens.CacheReadInputTokens = tokens.InputTokens
	} else {
		if u.Details.Cached < 0 || u.Details.Cached > tokens.InputTokens {
			return OpenAIUsage{}, true
		}
		tokens.CacheReadInputTokens = u.Details.Cached
		if u.Completion != nil {
			if *u.Completion < 0 || *u.Completion > math.MaxInt32 {
				return OpenAIUsage{}, true
			}
			tokens.OutputTokens = *u.Completion
		}
	}
	return tokens, true
}

var errProviderRefusal = errors.New("upstream content policy refusal")

func providerRefusal(c *gin.Context, account *Account, resp *http.Response, payload, request []byte, model, billingModel, upstreamModel string) *OpenAIForwardResult {
	if account == nil || (account.Platform != PlatformDeepseek && account.Platform != PlatformGrok) {
		return nil
	}
	usage, ok := providerRefusalUsage(account.Platform, resp.StatusCode, payload)
	if !ok {
		return nil
	}
	upstreamstats.ExcludeRefusal(resp)
	if !c.Writer.Written() {
		c.JSON(resp.StatusCode, gin.H{"error": gin.H{"type": "invalid_request_error", "code": "content_policy_violation", "message": "Request rejected by upstream safety policy"}})
	}
	return &OpenAIForwardResult{ProviderRefusal: true, Model: model, BillingModel: billingModel, UpstreamModel: upstreamModel,
		RequestID: resp.Header.Get("X-Request-Id"), Usage: usage, Stream: gjson.GetBytes(request, "stream").Bool()}
}

// Never charge a per-request fallback price when the provider omitted usage.
func refusalCost(group *Group, usage OpenAIUsage, metered *CostBreakdown) *CostBreakdown {
	if group != nil {
		switch group.RefusalBillingMode {
		case "fixed":
			if _, price, err := normalizeRefusalBilling("fixed", group.RefusalPrice); err == nil {
				return &CostBreakdown{TotalCost: price, ActualCost: price, BillingMode: string(BillingModePerRequest)}
			}
		case "usage":
			if (usage.InputTokens > 0 || usage.OutputTokens > 0) && metered != nil && (metered.BillingMode == "" || metered.BillingMode == string(BillingModeToken)) {
				return metered
			}
		}
	}
	return &CostBreakdown{BillingMode: string(BillingModeToken)}
}
