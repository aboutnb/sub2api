package handler

import (
	pkghttputil "github.com/Wei-Shaw/sub2api/internal/pkg/httputil"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
	"io"
	"mime"
	"net/http"
	"strings"
)

func (h *OpenAIGatewayHandler) DeepSeekTools(c *gin.Context) {
	labels := map[string]string{"search": service.DeepSeekToolsLabelSearch, "fetch": service.DeepSeekToolsLabelFetch, "ocr": service.DeepSeekToolsLabelOCR, "tts": service.DeepSeekToolsLabelTTS, "asr": service.DeepSeekToolsLabelASR}
	tool := c.Param("tool")
	label, found := labels[tool]
	if !found {
		h.errorResponse(c, 404, "not_found_error", "Unknown tool")
		return
	}
	path := "/v1/tools/" + tool
	key, ok := middleware2.GetAPIKeyFromContext(c)
	if !ok || key.Group == nil {
		h.errorResponse(c, 401, "authentication_error", "Invalid API key")
		return
	}
	if key.Group.Platform != service.PlatformDeepseek {
		h.errorResponse(c, 404, "not_found_error", "DeepSeek group required")
		return
	}
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		h.errorResponse(c, 401, "authentication_error", "Missing user")
		return
	}
	log := requestLogger(c, "handler.deepseek_tools")
	if !h.ensureResponsesDependencies(c, log) {
		return
	}
	body, err := readDeepSeekToolBody(c, path)
	if err != nil {
		h.errorResponse(c, 400, "invalid_request_error", "Invalid tool request body")
		return
	}
	if (tool == "search" || tool == "fetch") && (!gjson.ValidBytes(body) || !gjson.ParseBytes(body).IsObject()) {
		h.errorResponse(c, 400, "invalid_request_error", "JSON object required")
		return
	}
	model := strings.TrimSpace(c.Query("model"))
	if gjson.ValidBytes(body) {
		if value := gjson.GetBytes(body, "model"); value.Type == gjson.String {
			model = strings.TrimSpace(value.String())
		}
	}
	if service.IsDeepSeekStandaloneModel(model) {
		if service.DeepSeekStandaloneKind(model) != tool {
			h.errorResponse(c, http.StatusBadRequest, "invalid_request_error", "Model does not match the requested endpoint")
			return
		}
		label = strings.ToLower(model)
		// model selects this gateway's price card; it is not a native tool field.
		if gjson.ValidBytes(body) {
			body, err = sjson.DeleteBytes(body, "model")
			if err != nil {
				h.errorResponse(c, http.StatusBadRequest, "invalid_request_error", "Invalid model selector")
				return
			}
		}
	}
	if key.Group.ModelAllowlistEnabled() && (!key.Group.ModelAllowlist.Allows(label) || (model != "" && !key.Group.ModelAllowlist.Allows(model))) {
		h.errorResponse(c, 403, "permission_error", "Model is not allowed for this group")
		return
	}
	setOpsRequestContext(c, label, false)
	auditBody := body
	if tool == "asr" || tool == "ocr" {
		// Binary uploads have no client text prompt; never persist their bytes
		// as prompt audit text or attempt to parse multipart content as JSON.
		auditBody = []byte(`{}`)
	}
	if decision := h.checkSecurityAudit(c, log, key, subject, "deepseek_tools", label, auditBody); decision != nil && !decision.AllowNextStage {
		h.openAISecurityAuditError(c, decision)
		return
	}
	subscription, _ := middleware2.GetSubscriptionFromContext(c)
	if err := h.billingCacheService.CheckBillingEligibility(c.Request.Context(), key.User, key, key.Group, subscription, service.QuotaPlatform(c.Request.Context(), key)); err != nil {
		status, code, message, _ := billingErrorDetails(err)
		h.errorResponse(c, status, code, message)
		return
	}
	estimate := service.InflightEstimateRequest{Model: label, Kind: service.InflightEstimatePerRequest, Units: 1}
	switch tool {
	case "ocr":
		estimate.Units = service.EstimateDeepSeekOCRPages(c.GetHeader("Content-Type"), body)
	case "tts":
		estimate.Kind = service.InflightEstimateAudio
		estimate.AudioUnits = float64(service.DeepSeekTTSBillableCharacters(gjson.GetBytes(body, "text").String())) / 1_000_000
	case "asr":
		estimate.Kind = service.InflightEstimateAudio
		estimate.AudioUnits = 120.0 / 3600
	}
	reservationDone, err := reserveInflightBalance(c, h.billingCacheService, h.gatewayService, key, subscription, estimate)
	if err != nil {
		status, code, message, _ := billingErrorDetails(err)
		h.errorResponse(c, status, code, message)
		return
	}
	defer reservationDone()
	started := false
	defer h.recoverResponsesPanic(c, &started)
	releaseUser, acquired := h.acquireResponsesUserSlot(c, subject.UserID, subject.Concurrency, false, &started, log)
	if !acquired {
		return
	}
	if releaseUser != nil {
		defer releaseUser()
	}
	ctx := service.WithOpenAIProfitControlSuppressed(c.Request.Context())
	selection, _, err := h.gatewayService.SelectAccountWithSchedulerForCapability(ctx, key.GroupID, "", "", model, nil, service.OpenAIUpstreamTransportHTTPSSE, service.OpenAIEndpointCapabilityDeepSeekTools, false, false, false, service.PlatformDeepseek)
	if err != nil || selection == nil || selection.Account == nil {
		h.errorResponse(c, 503, "upstream_error", "No eligible DeepSeek account")
		return
	}
	releaseAccount, slot := h.acquireResponsesAccountSlot(c, key.GroupID, "", selection, false, &started, log)
	if slot != openAISlotAcquireOK {
		return
	}
	if releaseAccount != nil {
		defer releaseAccount()
	}
	account := selection.Account
	setOpsSelectedAccount(c, account.ID, account.Platform)
	var result *service.OpenAIForwardResult
	if tool == "search" || tool == "fetch" {
		result, err = h.gatewayService.ForwardDeepSeekTools(ctx, c, account, key.Group, path, label, body)
	} else {
		result, err = h.gatewayService.ForwardDeepSeekMedia(ctx, c, account, path, label, body)
	}
	if err != nil {
		if !c.Writer.Written() {
			h.errorResponse(c, 502, "upstream_error", "Tool provider request failed")
		}
		return
	}
	if result != nil {
		h.recordAlphaSearchUsage(c, key, account, subscription, service.ChannelMappingResult{}, label, body, result, subject.UserID)
	}
}

type deepSeekToolBodyError struct{ message string }

func (e *deepSeekToolBodyError) Error() string { return e.message }

func readDeepSeekToolBody(c *gin.Context, path string) ([]byte, error) {
	limit := int64(0)
	switch path {
	case service.DeepSeekToolsPathASR, service.DeepSeekToolsPathOCR:
		mediaType, params, err := mime.ParseMediaType(c.GetHeader("Content-Type"))
		if err != nil || mediaType != "multipart/form-data" || params["boundary"] == "" {
			return nil, &deepSeekToolBodyError{"Content-Type must be multipart/form-data with a boundary"}
		}
		limit = 9 << 20 // 8 MiB file plus 1 MiB multipart envelope
		if path == service.DeepSeekToolsPathOCR {
			limit = 101 << 20
		}
	case service.DeepSeekToolsPathTTS:
		mediaType, _, err := mime.ParseMediaType(c.GetHeader("Content-Type"))
		if err != nil || mediaType != "application/json" {
			return nil, &deepSeekToolBodyError{"Content-Type must be application/json"}
		}
		limit = 64 << 10
	}
	var body []byte
	var err error
	if limit > 0 {
		body, err = io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, limit))
	} else {
		body, err = pkghttputil.ReadRequestBodyWithPrealloc(c.Request)
	}
	if err != nil {
		return nil, err
	}
	if len(body) == 0 {
		return nil, &deepSeekToolBodyError{"Request body is empty"}
	}
	if path == service.DeepSeekToolsPathTTS {
		if !gjson.ValidBytes(body) {
			return nil, &deepSeekToolBodyError{"Invalid JSON request body"}
		}
		textFields := 0
		gjson.ParseBytes(body).ForEach(func(key, _ gjson.Result) bool {
			if strings.EqualFold(key.String(), "text") {
				textFields++
			}
			return true
		})
		if textFields != 1 {
			return nil, &deepSeekToolBodyError{"text must occur exactly once"}
		}
		text := gjson.GetBytes(body, "text")
		if text.Type != gjson.String || strings.TrimSpace(text.String()) == "" {
			return nil, &deepSeekToolBodyError{"text is required and must not be empty"}
		}
		if service.DeepSeekTTSBillableCharacters(text.String()) > 10_000 {
			return nil, &deepSeekToolBodyError{"text exceeds the 10,000 billable character limit"}
		}
	}
	return body, nil
}
