package v2

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/liqcui/cogninexus/internal/workflow/modules/atomic_step"
	"github.com/liqcui/cogninexus/internal/workflow/repositories"
	"go.uber.org/zap"
)

// AtomicStepHandler handles atomic step-related API requests
type AtomicStepHandler struct {
	atomicStepRepo repositories.AtomicStepRepository
	syncService    *atomic_step.SyncService
	logger         *zap.Logger
}

// NewAtomicStepHandler creates a new atomic step handler
func NewAtomicStepHandler(
	atomicStepRepo repositories.AtomicStepRepository,
	syncService *atomic_step.SyncService,
	logger *zap.Logger,
) *AtomicStepHandler {
	return &AtomicStepHandler{
		atomicStepRepo: atomicStepRepo,
		syncService:    syncService,
		logger:         logger,
	}
}

// ListAtomicSteps lists atomic steps with filtering
// GET /api/v2/atomic-steps
func (h *AtomicStepHandler) ListAtomicSteps(c *gin.Context) {
	// Get pagination params
	pagination := GetPaginationParams(c)

	// Get filter params
	var filter repositories.AtomicStepFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		BadRequestResponse(c, fmt.Errorf("invalid query parameters: %w", err))
		return
	}

	filter.Limit = pagination.PerPage
	filter.Offset = CalculateOffset(pagination.Page, pagination.PerPage)

	// Get atomic steps
	steps, total, err := h.atomicStepRepo.List(c.Request.Context(), &filter)
	if err != nil {
		h.logger.Error("Failed to list atomic steps", zap.Error(err))
		InternalErrorResponse(c, err)
		return
	}

	PaginatedSuccessResponse(c, steps, total, pagination.Page, pagination.PerPage)
}

// GetAtomicStep retrieves an atomic step by ID
// GET /api/v2/atomic-steps/:id
func (h *AtomicStepHandler) GetAtomicStep(c *gin.Context) {
	id := c.Param("id")

	step, err := h.atomicStepRepo.GetByID(c.Request.Context(), id)
	if err != nil {
		NotFoundResponse(c, err)
		return
	}

	SuccessResponse(c, step)
}

// SyncAtomicSteps synchronizes atomic steps from code registry to database
// POST /api/v2/atomic-steps/sync
func (h *AtomicStepHandler) SyncAtomicSteps(c *gin.Context) {
	h.logger.Info("Starting atomic step sync from API request")

	if err := h.syncService.SyncFromRegistry(c.Request.Context()); err != nil {
		h.logger.Error("Atomic step sync failed", zap.Error(err))
		InternalErrorResponse(c, fmt.Errorf("sync failed: %w", err))
		return
	}

	SuccessMessageResponse(c, "Atomic steps synced successfully from code registry", nil)
}
