package openai

import (
	"net/url"
	"time"
)

const (
	ExcelClientID     = "app_fnr0pYvVwwFDocDumLG3H2Bp"
	ExcelAuthorizeURL = "https://auth.openai.com/api/accounts/authorize"
	ExcelRedirectURI  = "https://bps.openai.com/basispoints/extension/360590d7-f8f9-4d88-bf75-0edfe0a4b9f3/auth/callback"
)

func (s *SessionStore) Take(id string) (*OAuthSession, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	session, ok := s.sessions[id]
	delete(s.sessions, id)
	if !ok || time.Since(session.CreatedAt) > SessionTTL {
		return nil, false
	}
	return session, true
}

func BuildExcelAuthorizationURL(state, codeChallenge string) string {
	params := url.Values{
		"client_id": {ExcelClientID}, "response_type": {"code"},
		"redirect_uri": {ExcelRedirectURI}, "scope": {"openid offline_access email profile organization.read"},
		"state": {state}, "code_challenge_method": {"S256"}, "code_challenge": {codeChallenge},
		"audience": {"https://api.openai.com/v1"}, "platform": {"PC"},
	}
	return ExcelAuthorizeURL + "?" + params.Encode()
}
