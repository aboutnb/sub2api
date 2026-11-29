package service

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

func nextPlanRun(plan *ScheduledTestPlan, now time.Time) (time.Time, error) {
	if plan == nil {
		return time.Time{}, fmt.Errorf("scheduled test plan is required")
	}
	if cfg := plan.PelicanConfig; cfg != nil {
		cfg.RuleName = strings.TrimSpace(cfg.RuleName)
		if utf8.RuneCountInString(cfg.RuleName) > 100 {
			return time.Time{}, fmt.Errorf("rule name must be at most 100 characters")
		}
		cfg.QualityRestoreDiagnostic = nil
		cfg.QualityModelOutcomes = nil
		cfg.QualityModelActions = nil
		cfg.RandomQuestion = nil
		cfg.QualityBatch = nil
		cfg.PelicanQuestion = nil
		cfg.ActualPrompt = ""
		if err := validatePelicanPromptMode(cfg); err != nil {
			return time.Time{}, err
		}
		if cfg.QuestionKind == QualityRandomQuestionKind {
			if cfg.Quality == nil {
				return time.Time{}, fmt.Errorf("random questions require a quality rule")
			}
			// Generated data belongs to results, never to reusable rule/template JSON.
			cfg.Prompt = ""
			cfg.Quality.ExpectedAnswer = ""
		}
		if cfg.TestChannel != "" && cfg.TestChannel != "account" && cfg.TestChannel != "bps" {
			return time.Time{}, fmt.Errorf("invalid test channel")
		}
		if cfg.TestChannel == "bps" && (!isQualityAnswerQuestion(cfg.QuestionKind) || cfg.Quality == nil || cfg.Quality.Action != QualityActionObserveOnly) {
			return time.Time{}, fmt.Errorf("BPS channel tests require an answer question and observation-only policy")
		}
		if len(cfg.ModelIDs) > 0 {
			if cfg.Quality == nil {
				return time.Time{}, fmt.Errorf("multiple models require a quality rule")
			}
			if len(cfg.ModelIDs) > 50 {
				return time.Time{}, fmt.Errorf("select at most 50 quality models")
			}
			models := make([]string, 0, len(cfg.ModelIDs))
			seen := map[string]bool{}
			for _, raw := range cfg.ModelIDs {
				model := strings.TrimSpace(raw)
				if model == "" || len(model) > 100 {
					return time.Time{}, fmt.Errorf("quality model must be 1–100 bytes")
				}
				if !seen[model] {
					models = append(models, model)
					seen[model] = true
				}
			}
			if isOpenAICodexStateProbePlan(cfg) && len(models) > 1 {
				return time.Time{}, fmt.Errorf("state probe supports only one model")
			}
			if len(models)*cfg.ParallelCount > 100 {
				return time.Time{}, fmt.Errorf("quality round supports at most 100 samples")
			}
			cfg.ModelIDs = models
			plan.ModelID = models[0]
		}
		// 探针题型不需要题目文本；其余题型题目必填。
		if isOpenAICodexStateProbePlan(cfg) || cfg.QuestionKind == QualityRandomQuestionKind || cfg.PromptMode == PelicanPromptModeRandom {
			if len(cfg.Prompt) > 32000 || strings.TrimSpace(plan.ModelID) == "" || len(plan.ModelID) > 100 {
				return time.Time{}, fmt.Errorf("probe model is required (maximum 32000/100 bytes)")
			}
		} else if strings.TrimSpace(cfg.Prompt) == "" || len(cfg.Prompt) > 32000 || strings.TrimSpace(plan.ModelID) == "" || len(plan.ModelID) > 100 {
			return time.Time{}, fmt.Errorf("pelican prompt and model are required (maximum 32000/100 bytes)")
		}
		if err := validateQualityPolicy(plan); err != nil {
			return time.Time{}, err
		}
		if cfg.QuestionKind != "" && cfg.QuestionKind != "pelican" && !isQualityAnswerQuestion(cfg.QuestionKind) && cfg.QuestionKind != OpenAICodexStateProbeQuestionKind {
			return time.Time{}, fmt.Errorf("invalid question kind")
		}
		// 同一账号同一时刻只允许一次探针，并行只会互相挤掉，直接禁止。
		if isOpenAICodexStateProbePlan(cfg) && cfg.ParallelCount != 1 {
			return time.Time{}, fmt.Errorf("state probe does not support parallel runs")
		}
		if cfg.ParallelCount < 1 || cfg.ParallelCount > 8 {
			return time.Time{}, fmt.Errorf("parallel count must be 1–8")
		}
		if normalizePelicanReasoningEffort(cfg.ReasoningEffort) == "" {
			return time.Time{}, fmt.Errorf("invalid reasoning effort")
		}
		if plan.MaxResults == 0 {
			plan.MaxResults = 100
		}
		if plan.MaxResults < 1 || plan.MaxResults > 200 {
			return time.Time{}, fmt.Errorf("pelican history retention must be 1–200 results")
		}
		if len(cfg.ModelIDs) > 1 && plan.MaxResults < len(cfg.ModelIDs)*cfg.ParallelCount {
			return time.Time{}, fmt.Errorf("history retention must hold every sample in a quality round")
		}
		cfg.ModelID = plan.ModelID
	}
	return computeNextRun(plan.CronExpression, now)
}
