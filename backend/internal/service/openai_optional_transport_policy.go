package service

import (
	"context"
	"strings"
)

func accountHasPrismBrowser(account *Account) bool {
	if account == nil || account.Platform != PlatformOpenAI || account.Type != AccountTypeOAuth || account.IsShadow() {
		return false
	}
	enabled, _ := account.Extra["openai_prism_browser"].(bool)
	return enabled
}

func (s *OpenAIGatewayService) prismBrowserGloballyEnabled(ctx context.Context) bool {
	if s == nil || s.settingService == nil {
		return s != nil && s.cfg != nil && s.cfg.Gateway.PrismBrowser.Enabled
	}
	return s.settingService.GetPrismBrowserRuntime(ctx).Enabled
}

func (s *OpenAIGatewayService) excelBPSGloballyEnabled(ctx context.Context) bool {
	if s == nil || s.settingService == nil {
		return true
	}
	enabled, err := s.settingService.GetProtocolFeatureEnabled(ctx, SettingKeyExcelBPSEnabled)
	return err == nil && enabled
}

func prismBrowserResponsesURL(baseURL string) string {
	base := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if base == "" {
		return ""
	}
	if strings.HasSuffix(base, "/responses") {
		return base
	}
	return base + "/responses"
}
