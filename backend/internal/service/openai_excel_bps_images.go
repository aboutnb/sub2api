package service

import (
	"strings"
)

// excelBPSImagesSupportedModel lists the models the BPS image endpoints accept.
// Every other direct-image model got 422 for 'model' in testing, so unlisted
// models stay on Codex instead of wasting a BPS round trip per request.
func excelBPSImagesSupportedModel(model string) bool {
	return strings.TrimSpace(model) == "gpt-image-2"
}
