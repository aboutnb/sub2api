package service

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/tidwall/gjson"
)

// Account presets can include a text-protocol suffix. Only first-party bases
// select V2; custom relays keep their configured prefix and Videos contract.
func miniMaxH3NativeOrigin(base string) string {
	u, err := url.Parse(base)
	if err != nil || u.Scheme != "https" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return ""
	}
	switch strings.ToLower(u.Host) {
	case "api.minimax.io", "api.minimaxi.com":
	default:
		return ""
	}
	switch strings.TrimRight(u.EscapedPath(), "/") {
	case "", "/v1", "/v2", "/anthropic":
		return "https://" + u.Host
	}
	return ""
}

func miniMaxH3NativeCreate(body []byte, info GrokMediaRequestInfo, model string) ([]byte, string, error) {
	if info.DurationSeconds < 4 {
		return nil, "", &GrokMediaInputValidationError{Reason: "MiniMax-H3 V2 requires 4 to 15 seconds"}
	}
	meta := gjson.GetBytes(body, "metadata")
	resolution := strings.ToUpper(meta.Get("resolution").String())
	if resolution == "" && info.Size != "" {
		var w, h int
		if _, err := fmt.Sscanf(info.Size, "%dx%d", &w, &h); err != nil || info.Size != fmt.Sprintf("%dx%d", w, h) || w <= 0 || h <= 0 {
			return nil, "", &GrokMediaInputValidationError{Reason: "invalid MiniMax-H3 size"}
		}
		resolution = fmt.Sprintf("%dP", min(w, h))
	}
	switch resolution {
	case "", "720P", "768P":
		resolution = "768P"
	case "2048P":
		resolution = "2K"
	case "480P", "2K":
	default:
		return nil, "", &GrokMediaInputValidationError{Reason: "MiniMax-H3 V2 supports 480P, 768P and 2K"}
	}
	content := []any{map[string]string{"type": "text", "text": info.Prompt}}
	items := meta.Get("content")
	if items.Exists() && !items.IsArray() {
		return nil, "", &GrokMediaInputValidationError{Reason: "metadata.content must be an array"}
	}
	for _, item := range items.Array() {
		kind := item.Get("type").String()
		switch kind {
		case "image_url", "audio_url", "video_url":
			entry := map[string]any{"type": kind, kind: map[string]string{"url": item.Get(kind + ".url").String()}}
			if role := item.Get("role").String(); role != "" {
				entry["role"] = role
			}
			content = append(content, entry)
		default:
			return nil, "", &GrokMediaInputValidationError{Reason: "metadata.content supports image, audio and video references"}
		}
	}
	ratio := meta.Get("ratio").String()
	if ratio == "" || ratio == "auto" || ratio == "adaptive" {
		ratio = "adaptive"
		if len(content) == 1 {
			ratio = "16:9"
		}
	}
	data := map[string]any{"model": model, "content": content, "duration": info.DurationSeconds, "resolution": resolution, "ratio": ratio}
	if audio := meta.Get("generate_audio"); audio.Exists() {
		if audio.Type != gjson.True && audio.Type != gjson.False {
			return nil, "", &GrokMediaInputValidationError{Reason: "generate_audio must be a boolean"}
		}
		data["generate_audio"] = audio.Bool()
	}
	payload, err := json.Marshal(data)
	return payload, resolution, err
}

func miniMaxH3NativeStatus(body []byte, taskID string) (string, string, error) {
	task := gjson.GetBytes(body, "task")
	if task.Get("id").String() != taskID {
		return "", "", fmt.Errorf("MiniMax-H3 response task ID mismatch")
	}
	switch task.Get("status").String() {
	case "queued":
		return "queued", "", nil
	case "running":
		return "in_progress", "", nil
	case "failed", "cancelled":
		return "failed", "", nil
	case "succeeded":
		if link := task.Get("content.url").String(); validMiniMaxH3OutputURL(link) {
			return "completed", link, nil
		}
	}
	return "", "", fmt.Errorf("invalid MiniMax-H3 task status or output")
}
