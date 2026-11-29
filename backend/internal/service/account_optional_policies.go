package service

func (a *Account) IsAnthropicMimicClaudeCodeEnabled() bool {
	if a == nil || a.Platform != PlatformAnthropic || a.Type != AccountTypeAPIKey {
		return false
	}
	strip, _ := a.Extra["anthropic_strip_claude_code_identity"].(bool)
	mimic, _ := a.Extra["anthropic_mimic_claude_code"].(bool)
	return mimic && !strip
}

func (a *Account) SkipGrokForbiddenPause() bool {
	if a == nil || !a.IsGrok() {
		return false
	}
	enabled, _ := a.Extra["grok_skip_forbidden_pause"].(bool)
	return enabled
}

func (a *Account) IsAnthropicMimicClaudeCodeDeductTokensEnabled() bool {
	if a == nil || !a.IsAnthropicMimicClaudeCodeEnabled() {
		return false
	}
	enabled, _ := a.Extra["anthropic_mimic_claude_code_deduct_tokens"].(bool)
	return enabled
}
