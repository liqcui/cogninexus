package workflow

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/liqcui/cogninexus/pkg/logger"
)

// StepHandler handles HTTP requests for step definitions
type StepHandler struct {
	manager *StepManager
	logger  *zap.Logger
}

// NewStepHandler creates a new step handler
func NewStepHandler(manager *StepManager) *StepHandler {
	return &StepHandler{
		manager: manager,
		logger:  logger.Get().With(zap.String("component", "step-handler")),
	}
}

// CreateStepRequest represents a request to create a step definition
type CreateStepRequest struct {
	Name       string                 `json:"name" binding:"required"`
	Type       string                 `json:"type" binding:"required"`
	Icon       string                 `json:"icon"`
	Category   string                 `json:"category" binding:"required"`
	Image      string                 `json:"image" binding:"required"`
	Command    []string               `json:"command"`
	Args       []string               `json:"args"`
	Parameters []ParameterDefinition  `json:"parameters"`
	Outputs    []OutputDefinition     `json:"outputs"`
	Env        map[string]string      `json:"env"`
	Resources  *ResourceRequirements  `json:"resources"`
}

// CreateStep creates a new step definition
// POST /api/v1/workflow/steps
func (h *StepHandler) CreateStep(c *gin.Context) {
	var req CreateStepRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get tenant ID and user ID from context (set by auth middleware)
	// For development mode without auth, leave empty (will be stored as NULL)
	tenantID := c.GetString("tenant_id")
	userID := c.GetString("user_id")

	step := &StepDefinition{
		Name:       req.Name,
		Type:       req.Type,
		Icon:       req.Icon,
		Category:   req.Category,
		Image:      req.Image,
		Command:    req.Command,
		Args:       req.Args,
		Parameters: req.Parameters,
		Outputs:    req.Outputs,
		Env:        req.Env,
		Resources:  req.Resources,
		IsCustom:   true,
		TenantID:   tenantID,
		CreatedBy:  userID,
	}

	created, err := h.manager.CreateStepDefinition(c.Request.Context(), step)
	if err != nil {
		h.logger.Error("Failed to create step", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create step definition"})
		return
	}

	c.JSON(http.StatusCreated, created)
}

// ListSteps lists step definitions
// GET /api/v1/workflow/steps?category=training
func (h *StepHandler) ListSteps(c *gin.Context) {
	category := c.Query("category")

	// Get tenant ID from context (use empty string for default/system steps in dev mode)
	tenantID := c.GetString("tenant_id")
	// In development mode without auth, use empty string which will match NULL tenant_id
	if tenantID == "" {
		tenantID = ""
	}

	steps, err := h.manager.ListStepDefinitions(c.Request.Context(), tenantID, category)
	if err != nil {
		h.logger.Error("Failed to list steps", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list step definitions"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"steps": steps,
		"total": len(steps),
	})
}

// GetStep retrieves a step definition by ID
// GET /api/v1/workflow/steps/:id
func (h *StepHandler) GetStep(c *gin.Context) {
	id := c.Param("id")

	step, err := h.manager.GetStepDefinition(c.Request.Context(), id)
	if err != nil {
		h.logger.Error("Failed to get step", zap.String("id", id), zap.Error(err))
		c.JSON(http.StatusNotFound, gin.H{"error": "Step definition not found"})
		return
	}

	c.JSON(http.StatusOK, step)
}

// UpdateStep updates a step definition
// PUT /api/v1/workflow/steps/:id
func (h *StepHandler) UpdateStep(c *gin.Context) {
	id := c.Param("id")

	var req CreateStepRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updates := &StepDefinition{
		Name:       req.Name,
		Type:       req.Type,
		Icon:       req.Icon,
		Category:   req.Category,
		Image:      req.Image,
		Command:    req.Command,
		Args:       req.Args,
		Parameters: req.Parameters,
		Outputs:    req.Outputs,
		Env:        req.Env,
		Resources:  req.Resources,
	}

	updated, err := h.manager.UpdateStepDefinition(c.Request.Context(), id, updates)
	if err != nil {
		h.logger.Error("Failed to update step", zap.String("id", id), zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update step definition"})
		return
	}

	c.JSON(http.StatusOK, updated)
}

// DeleteStep deletes a step definition
// DELETE /api/v1/workflow/steps/:id
func (h *StepHandler) DeleteStep(c *gin.Context) {
	id := c.Param("id")

	if err := h.manager.DeleteStepDefinition(c.Request.Context(), id); err != nil {
		h.logger.Error("Failed to delete step", zap.String("id", id), zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete step definition"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Step definition deleted"})
}

// RegisterRoutes registers step-related routes
func (h *StepHandler) RegisterRoutes(rg *gin.RouterGroup) {
	steps := rg.Group("/workflow/steps")
	{
		steps.POST("", h.CreateStep)
		steps.GET("", h.ListSteps)
		steps.GET("/:id", h.GetStep)
		steps.PUT("/:id", h.UpdateStep)
		steps.DELETE("/:id", h.DeleteStep)
	}
}
