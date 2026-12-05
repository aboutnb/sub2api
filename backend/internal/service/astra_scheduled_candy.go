package service

import (
	"strings"

	"github.com/tidwall/gjson"
)

func astraCandyStreamAnswer(data []byte) string {
	for _, event := range openAICodexStateStreamEvents(data) {
		if gjson.GetBytes(event, "type").String() != "response.completed" {
			continue
		}
		var answer strings.Builder
		for _, item := range gjson.GetBytes(event, "response.output").Array() {
			if item.Get("type").String() != "message" || item.Get("role").String() != "assistant" {
				continue
			}
			for _, content := range item.Get("content").Array() {
				if content.Get("type").String() == "output_text" {
					_, _ = answer.WriteString(content.Get("text").String())
				}
			}
		}
		return answer.String()
	}
	return ""
}
