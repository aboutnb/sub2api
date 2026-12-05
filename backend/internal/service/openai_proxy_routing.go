package service

const (
	OpenAIProxyModeKey     = "openai_proxy_mode"
	OpenAIProxyIDsKey      = "openai_proxy_ids"
	OpenAIProxyModeSingle  = "single"
	OpenAIProxyModeRequest = "request"
)

func (a *Account) supportsOpenAIRequestProxies() bool {
	return a != nil && a.Platform == PlatformOpenAI && a.Type == AccountTypeOAuth &&
		!a.IsShadow() && !a.IsOpenAIAgentIdentity() && !a.IsOpenAIPersonalAccessToken()
}

// OpenAIProxyMode returns saved routing configuration. A legacy group remains
// saved when BPS is off, but OpenAIRequestProxyEnabled does not activate it.
func (a *Account) OpenAIProxyMode() string {
	if a == nil {
		return OpenAIProxyModeSingle
	}
	if raw, ok := a.Extra[OpenAIProxyModeKey]; ok {
		if mode, valid := raw.(string); valid {
			return mode
		}
		return "invalid"
	}
	if a.Extra[ExcelBPSProxyModeKey] == ExcelBPSProxyModeRequest {
		return OpenAIProxyModeRequest
	}
	return OpenAIProxyModeSingle
}

// OpenAIRequestProxyEnabled keeps invalid explicit configuration on the
// fail-closed route instead of silently reverting to a single/direct exit.
func (a *Account) OpenAIRequestProxyEnabled() bool {
	if !a.supportsOpenAIRequestProxies() {
		return false
	}
	if _, explicit := a.Extra[OpenAIProxyModeKey]; explicit {
		return a.OpenAIProxyMode() != OpenAIProxyModeSingle
	}
	return a.IsExcelBPSEnabled() && a.OpenAIProxyMode() == OpenAIProxyModeRequest
}

func (a *Account) OpenAIRequestProxyIDs() []int64 {
	if a == nil {
		return nil
	}
	key := ExcelBPSProxyIDsKey
	if _, explicit := a.Extra[OpenAIProxyModeKey]; explicit {
		if mode := a.OpenAIProxyMode(); mode != OpenAIProxyModeSingle && mode != OpenAIProxyModeRequest {
			return nil
		}
		key = OpenAIProxyIDsKey
	}
	ids, _ := parseExcelBPSProxyIDs(a.Extra[key])
	return ids
}
