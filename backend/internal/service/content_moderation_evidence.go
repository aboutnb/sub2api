package service

import "github.com/Wei-Shaw/sub2api/internal/cyberevidence"

func (s *ContentModerationService) CyberEvidence() *cyberevidence.Service {
	if s == nil {
		return nil
	}
	return s.cyberEvidence
}

// WithCyberEvidence configures the evidence recorder before serving requests.
func (s *ContentModerationService) WithCyberEvidence(e *cyberevidence.Service) *ContentModerationService {
	s.cyberEvidence = e
	return s
}
