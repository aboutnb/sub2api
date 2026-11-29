package service

const (
	SettingKeySafetyPromptEnabled                  = "safety_prompt_enabled"        // 原生安全提示词注入模块总开关(默认关)
	SettingKeySafetyPromptSignalEnabled            = "safety_prompt_signal_enabled" // 原生独立拒绝识别(默认关，仅模块开启时生效)
	SettingKeySafetyPromptRetentionDays            = "safety_prompt_retention_days" // 命中事件保留天数(默认 30，范围 1-90)
	SettingKeyExcelBPSEnabled                      = "excel_bps_enabled"
	SettingKeyPrismBrowserEnabled                  = "prism_browser_enabled"
	SettingKeyPrismBrowserBaseURL                  = "prism_browser_base_url"
	SettingKeyPrismBrowserAPIKey                   = "prism_browser_api_key"
	SettingKeyOpenAI409OmitEncryptedHistoryEnabled = "openai_409_omit_encrypted_history_enabled"
	SettingKeyOpenAI400OmitEncryptedHistoryEnabled = "openai_400_omit_encrypted_history_enabled"
	SettingKeyPelicanShowcaseEnabled               = "pelican_showcase_enabled"
	SettingKeySupportTicketEnabled                 = "support_ticket_enabled"
	SettingKeyOpenAIResponseHeaderTimeoutSettings  = "openai_response_header_timeout_settings"
	SettingKeyOpenAIRequestTimezoneEnabled         = "openai_request_timezone_enabled"
	SettingKeyOpenAIRequestTimezoneAuto            = "openai_request_timezone_auto"
)
