package v2

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/liqcui/cogninexus/internal/workflow/modules/template"
	"github.com/liqcui/cogninexus/internal/workflow/repositories"
	"go.uber.org/zap"
)

// TemplateHandler handles template-related API requests
type TemplateHandler struct {
	templateRepo repositories.TemplateRepository
	syncService  *template.SyncService
	logger       *zap.Logger
}

// NewTemplateHandler creates a new template handler
func NewTemplateHandler(
	templateRepo repositories.TemplateRepository,
	syncService *template.SyncService,
	logger *zap.Logger,
) *TemplateHandler {
	return &TemplateHandler{
		templateRepo: templateRepo,
		syncService:  syncService,
		logger:       logger,
	}
}

// ListTemplates lists workflow templates with filtering
// GET /api/v2/templates
func (h *TemplateHandler) ListTemplates(c *gin.Context) {
	// Get pagination params
	pagination := GetPaginationParams(c)

	// Get filter params
	var filter repositories.TemplateFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		BadRequestResponse(c, fmt.Errorf("invalid query parameters: %w", err))
		return
	}

	filter.Limit = pagination.PerPage
	filter.Offset = CalculateOffset(pagination.Page, pagination.PerPage)

	// Get templates
	templates, total, err := h.templateRepo.List(c.Request.Context(), &filter)
	if err != nil {
		h.logger.Error("Failed to list templates", zap.Error(err))
		InternalErrorResponse(c, err)
		return
	}

	PaginatedSuccessResponse(c, templates, total, pagination.Page, pagination.PerPage)
}

// GetTemplate retrieves a template by ID
// GET /api/v2/templates/:id
func (h *TemplateHandler) GetTemplate(c *gin.Context) {
	id := c.Param("id")

	template, err := h.templateRepo.GetByID(c.Request.Context(), id)
	if err != nil {
		NotFoundResponse(c, err)
		return
	}

	SuccessResponse(c, template)
}

// SyncTemplates synchronizes templates from code registry to database
// POST /api/v2/templates/sync
func (h *TemplateHandler) SyncTemplates(c *gin.Context) {
	h.logger.Info("Starting template sync from API request")

	if err := h.syncService.SyncFromRegistry(c.Request.Context()); err != nil {
		h.logger.Error("Template sync failed", zap.Error(err))
		InternalErrorResponse(c, fmt.Errorf("sync failed: %w", err))
		return
	}

	SuccessMessageResponse(c, "Templates synced successfully from code registry", nil)
}
