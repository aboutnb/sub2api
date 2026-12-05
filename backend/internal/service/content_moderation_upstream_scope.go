package service

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/gin-gonic/gin"
)

const (
	ModerationUpstreamAll      = "all"
	ModerationUpstreamSelected = "selected"
)

// Bindings are server-owned snapshots, never accepted from an update DTO.
// Keeping membership as well as ID prevents account moves from widening scope.
type ModerationUpstreamBinding struct {
	Platform string  `json:"platform"`
	Type     string  `json:"type"`
	GroupIDs []int64 `json:"group_ids"`
}

func moderationUpstreamBinding(a *Account) ModerationUpstreamBinding {
	groups := append([]int64(nil), a.GroupIDs...)
	slices.Sort(groups)
	return ModerationUpstreamBinding{Platform: a.Platform, Type: a.Type, GroupIDs: slices.Compact(groups)}
}

func ModerationUpstreamAccountEligible(a *Account) bool {
	if a == nil || a.ID <= 0 {
		return false
	}
	switch a.Platform {
	case PlatformAnthropic:
		return a.Type == AccountTypeOAuth || a.Type == AccountTypeSetupToken || a.Type == AccountTypeAPIKey || a.Type == AccountTypeBedrock || a.Type == AccountTypeServiceAccount || a.Type == AccountTypeUpstream
	case PlatformOpenAI:
		return a.Type == AccountTypeOAuth || a.Type == AccountTypeSetupToken || a.Type == AccountTypeAPIKey || a.Type == AccountTypeUpstream
	case PlatformGemini:
		return a.Type == AccountTypeOAuth || a.Type == AccountTypeAPIKey || a.Type == AccountTypeServiceAccount || a.Type == AccountTypeUpstream
	case PlatformAntigravity, PlatformGrok:
		return a.Type == AccountTypeOAuth || a.Type == AccountTypeAPIKey
	case PlatformDeepseek, PlatformKimi, PlatformZhipu, PlatformMiniMax, PlatformQwen, PlatformTypeSafe, PlatformOpenCodeGo, PlatformCommandCode, PlatformCline, PlatformMistral:
		return a.Type == AccountTypeAPIKey
	default:
		return false
	}
}

// UpstreamModerationConfig returns an owned snapshot for one logical request or
// WS turn. A failover must reuse that snapshot and original content/identity.
func (s *ContentModerationService) UpstreamModerationConfig(ctx context.Context) (*ContentModerationConfig, error) {
	if s == nil || s.settingRepo == nil {
		return nil, nil
	}
	snapshot, err := s.loadRuntimeSnapshot(ctx)
	if err != nil {
		return nil, err
	}
	cfg := snapshot.config
	if !snapshot.riskControlEnabled || !cfg.Enabled || cfg.Mode == ContentModerationModeOff || cfg.UpstreamAccountScope == ModerationUpstreamAll || cfg.UpstreamAccountScope == "" {
		return nil, nil
	}
	return cloneContentModerationConfig(cfg), nil
}

// UpstreamModerationApplies checks every actual selection, including on a cached
// audit. Stale scheduler data is never sufficient to validate the binding.
func (s *ContentModerationService) UpstreamModerationApplies(ctx context.Context, cfg *ContentModerationConfig, input ContentModerationCheckInput) (bool, error) {
	if cfg == nil {
		return false, nil
	}
	if cfg.UpstreamAccountScope != ModerationUpstreamSelected {
		return false, fmt.Errorf("unknown upstream account scope %q", cfg.UpstreamAccountScope)
	}
	if !cfg.includesGroup(input.GroupID) || !cfg.includesModel(input.Model) {
		return false, nil
	}
	a := input.UpstreamAccount
	if a == nil || !slices.Contains(cfg.UpstreamAccountIDs, a.ID) {
		return false, nil
	}
	binding, ok := cfg.UpstreamAccountBindings[a.ID]
	if !ok || s.accountRepo == nil {
		return false, fmt.Errorf("missing upstream binding for account %d", a.ID)
	}
	current, err := s.accountRepo.GetByID(ctx, a.ID)
	if err != nil || !ModerationUpstreamAccountEligible(current) {
		return false, fmt.Errorf("upstream account %d is unavailable", a.ID)
	}
	for _, candidate := range []*Account{a, current} {
		actual := moderationUpstreamBinding(candidate)
		if actual.Platform != binding.Platform || actual.Type != binding.Type || !slices.Equal(actual.GroupIDs, binding.GroupIDs) {
			return false, fmt.Errorf("upstream account %d binding changed; review scope", a.ID)
		}
	}
	return true, nil
}

const upstreamModerationGateKey = "content_moderation.selected_upstream_gate"

type upstreamModerationGate func(context.Context, *Account) error

func SetUpstreamModerationGate(c *gin.Context, gate func(context.Context, *Account) error) {
	if c != nil {
		c.Set(upstreamModerationGateKey, upstreamModerationGate(gate))
	}
}

// CheckUpstreamModeration runs after scheduling/admission and before any provider
// generation write. Protocol adapters may nest; the registered gate deduplicates.
func CheckUpstreamModeration(ctx context.Context, c *gin.Context, account *Account) error {
	if c != nil {
		if value, ok := c.Get(upstreamModerationGateKey); ok {
			if gate, ok := value.(upstreamModerationGate); ok && gate != nil {
				return gate(ctx, account)
			}
		}
	}
	return nil
}

// UpstreamModerationDeniedError marks a local policy response already written
// by the ingress gate. It must never enter provider retry/health/usage handling.
type UpstreamModerationDeniedError struct{ Message string }

func (e *UpstreamModerationDeniedError) Error() string { return e.Message }
func IsUpstreamModerationDenied(err error) bool {
	var denied *UpstreamModerationDeniedError
	return errors.As(err, &denied)
}
