package service

import (
	_ "embed"
	"slices"
	"strings"
)

//go:embed legal/terms.md
var termsPolicy string

//go:embed legal/usage-policy.md
var acceptableUsePolicy string

//go:embed legal/supported-regions.md
var regionsPolicy string

//go:embed legal/service-specific-terms.md
var serviceSpecificPolicy string

//go:embed legal/privacy.md
var privacyPolicy string

//go:embed legal/refund.md
var refundPolicy string

//go:embed legal/dpa.md
var dataProcessingPolicy string

//go:embed legal/compliance.md
var businessCompliancePolicy string

func defaultLoginAgreementDocuments() []LoginAgreementDocument {
	docs := []LoginAgreementDocument{
		{ID: "terms", Title: "服务条款", ContentMD: termsPolicy},
		{ID: "usage-policy", Title: "可接受使用政策", ContentMD: acceptableUsePolicy},
		{ID: "supported-regions", Title: "服务地区说明", ContentMD: regionsPolicy},
		{ID: "service-specific-terms", Title: "服务特定条款", ContentMD: serviceSpecificPolicy},
		{ID: "privacy", Title: "隐私政策", ContentMD: privacyPolicy},
		{ID: "refund", Title: "退款政策", ContentMD: refundPolicy},
		{ID: "dpa", Title: "数据处理协议", ContentMD: dataProcessingPolicy},
		{ID: "compliance", Title: "合规与业务说明", ContentMD: businessCompliancePolicy},
	}
	for i := range docs {
		docs[i].ContentMD = strings.TrimSpace(docs[i].ContentMD)
	}
	return docs
}

// Replace only the original empty defaults. Configured titles or text are retained.
func isLegacyLoginAgreementPlaceholder(docs []LoginAgreementDocument) bool {
	return slices.Equal(docs, []LoginAgreementDocument{
		{ID: "terms", Title: "服务条款"},
		{ID: "usage-policy", Title: "使用政策"},
		{ID: "supported-regions", Title: "支持的国家和地区"},
		{ID: "service-specific-terms", Title: "服务特定条款"},
	})
}
