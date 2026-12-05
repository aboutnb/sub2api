package service

// IsMistral 报告账号是否为 Mistral 平台账号。
func (a *Account) IsMistral() bool {
	return a != nil && a.Platform == PlatformMistral
}
