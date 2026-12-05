package admin

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

// Fetch a minimal generation response using the same public-IP-pinned transport as the catalog.
func (h *ChannelHandler) verifySupplierModel(ctx context.Context, platform, model string, credentials map[string]any) error {
	key, _ := credentials["api_key"].(string)
	raw, _ := credentials["base_url"].(string)
	base, err := normalizeProviderURL(strings.TrimSuffix(strings.TrimRight(raw, "/"), "/v1"))
	if err != nil || key == "" || strings.TrimSpace(model) == "" || len(model) > 200 {
		return service.ErrMatureProviderValidation
	}
	var path, header, value, field string
	var payload any
	switch platform {
	case "openai":
		path, header, value, field = "/v1/responses", "Authorization", "Bearer "+key, "output"
		payload = map[string]any{"model": model, "input": "Reply OK", "max_output_tokens": 16}
	case "anthropic":
		path, header, value, field = "/v1/messages", "x-api-key", key, "content"
		payload = map[string]any{"model": model, "max_tokens": 8, "messages": []map[string]string{{"role": "user", "content": "Reply OK"}}}
	case "gemini":
		path, header, value, field = "/v1beta/models/"+url.PathEscape(model)+":generateContent", "x-goog-api-key", key, "candidates"
		payload = map[string]any{"contents": []any{map[string]any{"parts": []any{map[string]string{"text": "Reply OK"}}}}, "generationConfig": map[string]int{"maxOutputTokens": 8}}
	default:
		return service.ErrMatureProviderValidation
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+path, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set(header, value)
	req.Header.Set("Content-Type", "application/json")
	if platform == "anthropic" {
		req.Header.Set("anthropic-version", "2023-06-01")
	}
	client, err := h.matureProviderClient()
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return service.ErrMatureProviderValidation
	}
	defer func() { _ = resp.Body.Close() }()
	var result map[string]json.RawMessage
	if resp.StatusCode/100 != 2 || json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&result) != nil {
		return service.ErrMatureProviderValidation
	}
	var entries []json.RawMessage
	if json.Unmarshal(result[field], &entries) != nil || len(entries) == 0 {
		return service.ErrMatureProviderValidation
	}
	return nil
}
