package dto

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

func TestAPIKeyDTOAlwaysRedactsCredential(t *testing.T) {
	for _, secret := range []string{"sk-0123456789abcdef0123456789", "short", ""} {
		key := &service.APIKey{Key: secret}
		out := APIKeyFromService(key)
		raw, err := json.Marshal(out)
		if err != nil {
			t.Fatal(err)
		}
		if secret != "" && strings.Contains(string(raw), secret) {
			t.Fatal("credential leaked in DTO")
		}
		if key.Key != secret {
			t.Fatal("mapper changed authentication credential")
		}
	}
}
