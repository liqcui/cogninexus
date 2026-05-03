package v2

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/liqcui/cogninexus/internal/workflow/modules/loop"
	"github.com/liqcui/cogninexus/internal/workflow/repositories"
	"go.uber.org/zap"
)

// LoopHandler handles loop-related API requests
type LoopHandler struct {
	loopRepo      loop.LoopRepository
	executionRepo loop.ExecutionRepository
	iterationRepo loop.IterationRepository
	baselineRepo  loop.BaselineRepository
	orchestrator  *loop.Orchestrator
	logger        *zap.Logger
}

// NewLoopHandler creates a new loop handler
func NewLoopHandler(
	loopRepo loop.LoopRepository,
	executionRepo loop.ExecutionRepository,
	iterationRepo loop.IterationRepository,
	baselineRepo loop.BaselineRepository,
	orchestrator *loop.Orchestrator,
	logger *zap.Logger,
) *LoopHandler {
	return &LoopHandler{
		loopRepo:      loopRepo,
		executionRepo: executionRepo,
		iterationRepo: iterationRepo,
		baselineRepo:  baselineRepo,
		orchestrator:  orchestrator,
		logger:        logger,
	}
}

// ListLoops lists workflow loops
// GET /api/v2/loops
func (h *LoopHandler) ListLoops(c *gin.Context) {
	// Get pagination params
	pagination := GetPaginationParams(c)

	// Get filter params
	var filter repositories.LoopFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		BadRequestResponse(c, fmt.Errorf("invalid query parameters: %w", err))
		return
	}

	filter.Limit = pagination.PerPage
	filter.Offset = CalculateOffset(pagination.Page, pagination.PerPage)

	// Get loops
	loops, total, err := h.loopRepo.List(c.Request.Context(), &filter)
	if err != nil {
		h.logger.Error("Failed to list loops", zap.Error(err))
		InternalErrorResponse(c, err)
		return
	}

	PaginatedSuccessResponse(c, loops, total, pagination.Page, pagination.PerPage)
}

// GetLoop retrieves a loop by ID
// GET /api/v2/loops/:id
func (h *LoopHandler) GetLoop(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		BadRequestResponse(c, fmt.Errorf("invalid loop ID: %w", err))
		return
	}

	loop, err := h.loopRepo.GetByID(c.Request.Context(), id)
	if err != nil {
		NotFoundResponse(c, err)
		return
	}

	SuccessResponse(c, loop)
}

// ExecuteLoopRequest represents a request to execute a loop
type ExecuteLoopRequest struct {
	TriggeredBy string `json:"triggered_by"`
}

// ExecuteLoop starts a loop execution
// POST /api/v2/loops/:id/execute
func (h *LoopHandler) ExecuteLoop(c *gin.Context) {
	idStr := c.Param("id")
	loopID, err := uuid.Parse(idStr)
	if err != nil {
		BadRequestResponse(c, fmt.Errorf("invalid loop ID: %w", err))
		return
	}

	var req ExecuteLoopRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		// Use default if not provided
		req.TriggeredBy = "api"
	}

	// TODO: Get user ID from context/auth
	triggeredBy := uuid.New()

	// Start execution
	execution, err := h.orchestrator.StartLoopExecution(c.Request.Context(), loopID, triggeredBy)
	if err != nil {
		h.logger.Error("Failed to start loop execution",
			zap.String("loop_id", loopID.String()),
			zap.Error(err),
		)
		InternalErrorResponse(c, err)
		return
	}

	response := map[string]interface{}{
		"execution_id":   execution.ID,
		"execution_name": execution.ExecutionName,
		"status":         execution.Status,
		"message":        "Loop execution started successfully",
	}

	SuccessResponse(c, response)
}

// ListExecutions lists loop executions
// GET /api/v2/loop-executions
func (h *LoopHandler) ListExecutions(c *gin.Context) {
	// Get pagination params
	pagination := GetPaginationParams(c)

	// Get filter params
	var filter repositories.ExecutionFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		BadRequestResponse(c, fmt.Errorf("invalid query parameters: %w", err))
		return
	}

	filter.Limit = pagination.PerPage
	filter.Offset = CalculateOffset(pagination.Page, pagination.PerPage)

	// Get executions
	executions, total, err := h.executionRepo.List(c.Request.Context(), &filter)
	if err != nil {
		h.logger.Error("Failed to list executions", zap.Error(err))
		InternalErrorResponse(c, err)
		return
	}

	PaginatedSuccessResponse(c, executions, total, pagination.Page, pagination.PerPage)
}

// GetExecution retrieves an execution by ID
// GET /api/v2/loop-executions/:id
func (h *LoopHandler) GetExecution(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		BadRequestResponse(c, fmt.Errorf("invalid execution ID: %w", err))
		return
	}

	execution, err := h.executionRepo.GetByID(c.Request.Context(), id)
	if err != nil {
		NotFoundResponse(c, err)
		return
	}

	SuccessResponse(c, execution)
}

// GetExecutionIterations retrieves iterations for an execution
// GET /api/v2/loop-executions/:id/iterations
func (h *LoopHandler) GetExecutionIterations(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		BadRequestResponse(c, fmt.Errorf("invalid execution ID: %w", err))
		return
	}

	iterations, err := h.iterationRepo.GetByExecutionID(c.Request.Context(), id)
	if err != nil {
		h.logger.Error("Failed to get iterations", zap.Error(err))
		InternalErrorResponse(c, err)
		return
	}

	SuccessResponse(c, iterations)
}

// GetExecutionBest retrieves the best result for an execution
// GET /api/v2/loop-executions/:id/best
func (h *LoopHandler) GetExecutionBest(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		BadRequestResponse(c, fmt.Errorf("invalid execution ID: %w", err))
		return
	}

	execution, err := h.executionRepo.GetByID(c.Request.Context(), id)
	if err != nil {
		NotFoundResponse(c, err)
		return
	}

	best := map[string]interface{}{
		"best_iteration":  execution.BestIteration,
		"best_parameters": execution.BestParameters,
		"best_metrics":    execution.BestMetrics,
	}

	SuccessResponse(c, best)
}

// ListBaselines lists baselines for a loop
// GET /api/v2/loops/:id/baselines
func (h *LoopHandler) ListBaselines(c *gin.Context) {
	idStr := c.Param("id")
	loopID, err := uuid.Parse(idStr)
	if err != nil {
		BadRequestResponse(c, fmt.Errorf("invalid loop ID: %w", err))
		return
	}

	baselines, err := h.baselineRepo.List(c.Request.Context(), loopID)
	if err != nil {
		h.logger.Error("Failed to list baselines", zap.Error(err))
		InternalErrorResponse(c, err)
		return
	}

	SuccessResponse(c, baselines)
}

// ActivateBaseline activates a baseline
// PUT /api/v2/loops/:id/baselines/:baseline_id/activate
func (h *LoopHandler) ActivateBaseline(c *gin.Context) {
	loopIDStr := c.Param("id")
	loopID, err := uuid.Parse(loopIDStr)
	if err != nil {
		BadRequestResponse(c, fmt.Errorf("invalid loop ID: %w", err))
		return
	}

	baselineIDStr := c.Param("baseline_id")
	baselineID, err := uuid.Parse(baselineIDStr)
	if err != nil {
		BadRequestResponse(c, fmt.Errorf("invalid baseline ID: %w", err))
		return
	}

	if err := h.baselineRepo.SetActiveBaseline(c.Request.Context(), loopID, baselineID); err != nil {
		h.logger.Error("Failed to activate baseline", zap.Error(err))
		InternalErrorResponse(c, err)
		return
	}

	SuccessMessageResponse(c, "Baseline activated successfully", nil)
}
