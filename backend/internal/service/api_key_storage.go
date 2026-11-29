package service

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"unicode/utf8"
)

// StoredAPIKeyPrefix is not a valid custom credential alphabet. This versioned
// envelope fits the existing unique key column and contains no recoverable secret.
const StoredAPIKeyPrefix = "sha256$"

func HashAPIKey(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func APIKeyStorageValue(raw string) string {
	prefix := ""
	if utf8.RuneCountInString(raw) >= 13 {
		runes := []rune(raw)
		prefix = string(runes[:min(8, len(runes))])
	}
	return StoredAPIKeyPrefix + HashAPIKey(raw) + "$" + prefix
}

func StoredAPIKeyDigest(value string) (string, bool) {
	if !strings.HasPrefix(value, StoredAPIKeyPrefix) {
		return "", false
	}
	parts := strings.Split(value, "$")
	if len(parts) != 3 || len(parts[1]) != 64 || utf8.RuneCountInString(parts[2]) > 8 {
		return "", false
	}
	decoded, err := hex.DecodeString(parts[1])
	if err != nil || len(decoded) != 32 || parts[1] != strings.ToLower(parts[1]) {
		return "", false
	}
	return parts[1], true
}

func MaskAPIKey(value string) string {
	if _, stored := StoredAPIKeyDigest(value); stored {
		return strings.Split(value, "$")[2] + "****"
	}
	if utf8.RuneCountInString(value) >= 13 {
		runes := []rune(value)
		return string(runes[:min(8, len(runes))]) + "****"
	}
	return "****"
}

// Only invalidation paths accept stored digests. Authentication always hashes
// the presented plaintext and rejects envelope strings before cache lookup.
func APIKeyInvalidationDigest(value string) string {
	if digest, stored := StoredAPIKeyDigest(value); stored {
		return digest
	}
	return HashAPIKey(value)
}
