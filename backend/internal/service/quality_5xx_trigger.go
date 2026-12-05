package service

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/qualityqueue"
)

const quality5xxSource = "upstream_5xx"

type qualityProbeContextKey struct{}

// Redis bridges request-serving replicas and the existing singleton test worker.
// Only account IDs enter this bounded, coalescing queue; never upstream bodies.
type quality5xxImmediateRepository interface {
	ApplyQuality5xx(context.Context, int64) error
}

type quality5xxTrigger struct {
	immediate quality5xxImmediateRepository
	queue     qualityqueue.Queue
}

func (s *quality5xxTrigger) signalIsCurrent(accountID int64, observedAt time.Time) bool {
	if s == nil || s.queue == nil || accountID <= 0 {
		return true
	}
	score, err := s.queue.Score(context.Background(), accountID)
	if err != nil {
		// Redis loss must fail closed: an old successful probe must not release
		// quarantine when the fencing signal cannot be read.
		return false
	}
	return !score.After(observedAt)
}

func (s *quality5xxTrigger) Observe(ctx context.Context, account *Account, status int) {
	if s == nil || s.queue == nil || account == nil || account.ID <= 0 || account.Type != AccountTypeOAuth || status < 500 || status > 599 || ctx.Value(qualityProbeContextKey{}) != nil {
		return
	}
	// Complete native account protection before retry/selection can continue.
	// This has no dependency on worker slots or a running probe's lease.
	if s.immediate != nil {
		actionCtx, stop := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
		err := s.immediate.ApplyQuality5xx(actionCtx, account.ID)
		stop()
		if err != nil {
			slog.Warn("quality 5xx immediate protection failed", "account_id", account.ID, "error", err)
		}
	}
	enqueueCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 150*time.Millisecond)
	defer cancel()
	if err := s.queue.Enqueue(enqueueCtx, account.ID, time.Now()); err != nil {
		slog.Warn("quality 5xx trigger could not be queued", "account_id", account.ID)
	}
}

// Called immediately after real transport responses, before protocol retry or
// status mapping. Stream failures also report their classified status separately.
func (s *RateLimitService) observeQualityResponse(ctx context.Context, account *Account, response *http.Response, err error) {
	if s == nil || err != nil || response == nil {
		return
	}
	s.observeQualityStatus(ctx, account, response.StatusCode)
}

// Both transport status and semantic failure status feed the same coalescing
// queue. Probe context is preserved to prevent recursive tests.
func (s *RateLimitService) observeQualityStatus(ctx context.Context, account *Account, status int) {
	if s != nil {
		s.qualityTrigger.Observe(ctx, account, status)
	}
}

// Select an execution-only test for the account's actual model route. Never
// bypass BPS to test direct ticket state when diagnosing the BPS route itself.
func quality5xxTestConfig(account *Account, model string, cfg PelicanTestConfig) (PelicanTestConfig, bool) {
	cfg.ParallelCount = 1
	if cfg.QuestionKind == QualityRandomQuestionKind {
		// Preserve the configured external judge. Never substitute the public
		// fixed candy answer or bypass judging for a random reasoning rule.
		return cfg, !cfg.BPSRecoveryPending
	}
	if len(cfg.ModelIDs) <= 1 && openAICodexStateProbeUnsupportedReason(account, model, false) == "" {
		cfg.QuestionKind = OpenAICodexStateProbeQuestionKind
		return cfg, true
	}
	cfg.QuestionKind = "candy"
	cfg.Prompt = CandyPrompt
	applyOutcome := true
	if cfg.Quality != nil {
		policy := *cfg.Quality
		policy.ExpectedAnswer = "21"
		policy.Judge = nil
		cfg.Quality = &policy
		// Only a direct state probe may advance an owned BPS recovery rule.
		// A correct BPS candy answer cannot prove direct routing has recovered.
		applyOutcome = policy.Action != QualityActionEnableBPS && !cfg.BPSRecoveryPending
	}
	return cfg, applyOutcome
}
