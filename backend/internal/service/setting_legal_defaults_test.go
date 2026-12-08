//go:build unit

package service

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAivozaLegalDefaults(t *testing.T) {
	docs := defaultLoginAgreementDocuments()
	require.Len(t, docs, 8)
	seen := make(map[string]bool)
	for _, doc := range docs {
		require.False(t, seen[doc.ID])
		seen[doc.ID] = true
		require.NotEmpty(t, doc.Title)
		require.Contains(t, doc.ContentMD, "Aivoza")
		require.NotContains(t, strings.ToLower(doc.ContentMD), "kedaya")
	}
	require.Equal(t, docs, parseLoginAgreementDocuments(""))
}

func TestAivozaLegalLegacyPlaceholders(t *testing.T) {
	legacy := []LoginAgreementDocument{
		{ID: "terms", Title: "服务条款"},
		{ID: "usage-policy", Title: "使用政策"},
		{ID: "supported-regions", Title: "支持的国家和地区"},
		{ID: "service-specific-terms", Title: "服务特定条款"},
	}
	raw, err := json.Marshal(legacy)
	require.NoError(t, err)
	require.Equal(t, defaultLoginAgreementDocuments(), parseLoginAgreementDocuments(string(raw)))
	legacy[0].ContentMD = "Existing operator policy"
	raw, err = json.Marshal(legacy)
	require.NoError(t, err)
	require.Equal(t, legacy, parseLoginAgreementDocuments(string(raw)))
}
