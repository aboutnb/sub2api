package admin

import (
	"net/http"
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// ScheduledTestHandler handles admin scheduled-test-plan management.
type ScheduledTestHandler struct {
	scheduledTestSvc *service.ScheduledTestService
}

// NewScheduledTestHandler creates a new ScheduledTestHandler.
func NewScheduledTestHandler(scheduledTestSvc *service.ScheduledTestService) *ScheduledTestHandler {
	return &ScheduledTestHandler{scheduledTestSvc: scheduledTestSvc}
}

type createScheduledTestPlanRequest struct {
	PelicanConfig   *service.PelicanTestConfig `json:"pelican_config"`
	LatencyBudgetMs *int                       `json:"latency_budget_ms" binding:"omitempty,gte=0,lte=300000"`
	AccountID       int64                      `json:"account_id" binding:"required"`
	ModelID         string                     `json:"model_id"`
	CronExpression  string                     `json:"cron_expression" binding:"required"`
	Enabled         *bool                      `json:"enabled"`
	MaxResults      int                        `json:"max_results"`
	AutoRecover     *bool                      `json:"auto_recover"`
}

type updateScheduledTestPlanRequest struct {
	PelicanConfig   *service.PelicanTestConfig `json:"pelican_config"`
	LatencyBudgetMs *int                       `json:"latency_budget_ms" binding:"omitempty,gte=0,lte=300000"`
	ModelID         string                     `json:"model_id"`
	CronExpression  string                     `json:"cron_expression"`
	Enabled         *bool                      `json:"enabled"`
	MaxResults      int                        `json:"max_results"`
	AutoRecover     *bool                      `json:"auto_recover"`
}

// ListByAccount GET /admin/accounts/:id/scheduled-test-plans
func (h *ScheduledTestHandler) ListByAccount(c *gin.Context) {
	accountID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid account id")
		return
	}

	plans, err := h.scheduledTestSvc.ListPlansByAccount(c.Request.Context(), accountID)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	c.JSON(http.StatusOK, plans)
}

// Create POST /admin/scheduled-test-plans
func (h *ScheduledTestHandler) Create(c *gin.Context) {
	var req createScheduledTestPlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if !qualityJudgeAccess(c, req.PelicanConfig) {
		return
	}

	plan := &service.ScheduledTestPlan{
		PelicanConfig:  req.PelicanConfig,
		AccountID:      req.AccountID,
		ModelID:        req.ModelID,
		CronExpression: req.CronExpression,
		Enabled:        true,
		MaxResults:     req.MaxResults,
	}
	if req.LatencyBudgetMs != nil {
		plan.LatencyBudgetMs = *req.LatencyBudgetMs
	}
	if req.Enabled != nil {
		plan.Enabled = *req.Enabled
	}
	if req.AutoRecover != nil {
		plan.AutoRecover = *req.AutoRecover
	}

	created, err := h.scheduledTestSvc.CreatePlan(c.Request.Context(), plan)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	c.JSON(http.StatusOK, created)
}

// Update PUT /admin/scheduled-test-plans/:id
func (h *ScheduledTestHandler) Update(c *gin.Context) {
	planID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid plan id")
		return
	}

	existing, err := h.scheduledTestSvc.GetPlan(c.Request.Context(), planID)
	if err != nil {
		response.NotFound(c, "plan not found")
		return
	}

	var req updateScheduledTestPlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if !qualityJudgeAccess(c, existing.PelicanConfig, req.PelicanConfig) {
		return
	}

	if req.LatencyBudgetMs != nil {
		existing.LatencyBudgetMs = *req.LatencyBudgetMs
	}
	if req.PelicanConfig != nil {
		if existing.PelicanConfig == nil || (existing.PelicanConfig.Quality == nil) != (req.PelicanConfig.Quality == nil) {
			response.BadRequest(c, "cannot change test type")
			return
		}
		existing.PelicanConfig = req.PelicanConfig
	}
	if req.ModelID != "" {
		existing.ModelID = req.ModelID
	}
	if req.CronExpression != "" {
		existing.CronExpression = req.CronExpression
	}
	if req.Enabled != nil {
		existing.Enabled = *req.Enabled
	}
	if req.MaxResults > 0 {
		existing.MaxResults = req.MaxResults
	}
	if req.AutoRecover != nil {
		existing.AutoRecover = *req.AutoRecover
	}

	updated, err := h.scheduledTestSvc.UpdatePlan(c.Request.Context(), existing)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	c.JSON(http.StatusOK, updated)
}

// Delete DELETE /admin/scheduled-test-plans/:id
func (h *ScheduledTestHandler) Delete(c *gin.Context) {
	planID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid plan id")
		return
	}

	if c.Request.ContentLength != 0 {
		var req service.QualityOwnershipRequest
		if c.ShouldBindJSON(&req) != nil {
			response.BadRequest(c, "invalid ownership deletion confirmation")
			return
		}
		if req.Fence != "" || req.Confirm {
			req.Delete = true
			if _, err := h.scheduledTestSvc.QualityOwnership(c.Request.Context(), planID, &req); err != nil {
				response.ErrorFrom(c, err)
				return
			}
			c.JSON(http.StatusOK, gin.H{"message": "deleted"})
			return
		}
	}
	if err := h.scheduledTestSvc.DeletePlan(c.Request.Context(), planID); err != nil {
		response.InternalError(c, err.Error())
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

// ListResults GET /admin/scheduled-test-plans/:id/results
func (h *ScheduledTestHandler) ListResults(c *gin.Context) {
	planID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid plan id")
		return
	}

	limit := 50
	if l, err := strconv.Atoi(c.Query("limit")); err == nil && l > 0 {
		limit = l
	}

	results, err := h.scheduledTestSvc.ListResults(c.Request.Context(), planID, limit)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	c.JSON(http.StatusOK, results)
}

func (h *ScheduledTestHandler) GetResult(c *gin.Context) {
	planID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || planID <= 0 {
		response.BadRequest(c, "invalid plan id")
		return
	}
	resultID, err := strconv.ParseInt(c.Param("resultID"), 10, 64)
	if err != nil || resultID <= 0 {
		response.BadRequest(c, "invalid result id")
		return
	}
	result, err := h.scheduledTestSvc.GetResult(c.Request.Context(), planID, resultID)
	if err != nil {
		response.NotFound(c, "result not found or expired")
		return
	}
	c.JSON(http.StatusOK, result)
}

func qualityJudgeAccess(c *gin.Context, configs ...*service.PelicanTestConfig) bool {
	if _, observer := service.ObserverGroupIDs(c.Request.Context()); observer {
		for _, cfg := range configs {
			if cfg != nil && cfg.Quality != nil && cfg.Quality.Judge != nil && cfg.Quality.Judge.Kind == "jev" {
				response.ErrorFrom(c, service.ErrObserverScope)
				return false
			}
		}
	}
	return true
}
