package service

const ExcelBPSOmitUnsupportedToolsKey = "openai_excel_bps_omit_unsupported_tools"

// IsExcelBPSOmitUnsupportedToolsEnabled opts into the bridge's hosted-tool
// omission and capability notice. Forced selections still fail validation.
func (a *Account) IsExcelBPSOmitUnsupportedToolsEnabled() bool {
	return a.IsExcelBPSEnabled() && a.Extra[ExcelBPSOmitUnsupportedToolsKey] == true
}

const ExcelBPSWebSearchKey = "openai_excel_bps_web_search"
const ExcelBPSWebSearchAutoKey = "openai_excel_bps_web_search_auto"

// Existing accounts opt in explicitly; enabling BPS alone never adds searches.
func (a *Account) IsExcelBPSSearchEnabled() bool {
	return a.IsExcelBPSEnabled() && a.Extra[ExcelBPSWebSearchKey] == true
}
func (a *Account) IsExcelBPSSearchAutoEnabled() bool {
	return a.IsExcelBPSSearchEnabled() && a.Extra[ExcelBPSWebSearchAutoKey] == true
}
