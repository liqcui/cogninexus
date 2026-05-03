package v2

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/liqcui/cogninexus/internal/workflow/modules/builder"
	"go.uber.org/zap"
)

// getTenantIDFromContext extracts tenant_id from context (set by auth middleware)
// Returns a new UUID if not found (development mode fallback)
func getTenantIDFromContext(c *gin.Context) uuid.UUID {
	tenantIDValue, exists := c.Get("tenant_id")
	if !exists {
		// Development mode or unauthenticated request - generate temporary tenant ID
		return uuid.New()
	}

	// tenant_id is stored as string in context
	tenantIDStr, ok := tenantIDValue.(string)
	if !ok {
		return uuid.New()
	}

	// Parse UUID from string
	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		return uuid.New()
	}

	return tenantID
}

// BuilderHandler handles workflow building from different sources
type BuilderHandler struct {
	templateBuilder *builder.TemplateWorkflowBuilder
	atomicBuilder   *builder.AtomicWorkflowBuilder
	dagBuilder      *builder.DAGWorkflowBuilder
	logger          *zap.Logger
}

// NewBuilderHandler creates a new builder handler
func NewBuilderHandler(
	templateBuilder *builder.TemplateWorkflowBuilder,
	atomicBuilder *builder.AtomicWorkflowBuilder,
	dagBuilder *builder.DAGWorkflowBuilder,
	logger *zap.Logger,
) *BuilderHandler {
	return &BuilderHandler{
		templateBuilder: templateBuilder,
		atomicBuilder:   atomicBuilder,
		dagBuilder:      dagBuilder,
		logger:          logger,
	}
}

// BuildFromTemplateRequest represents a request to build workflow from template
type BuildFromTemplateRequest struct {
	TemplateID   string                 `json:"template_id" binding:"required"`
	WorkflowName string                 `json:"workflow_name" binding:"required"`
	Namespace    string                 `json:"namespace"`
	Parameters   map[string]interface{} `json:"parameters"`
	LoopConfig   map[string]interface{} `json:"loop_config"`
}

// BuildFromAtomicRequest represents a request to build workflow from atomic step
type BuildFromAtomicRequest struct {
	AtomicStepID string                 `json:"atomic_step_id" binding:"required"`
	WorkflowName string                 `json:"workflow_name" binding:"required"`
	Namespace    string                 `json:"namespace"`
	Parameters   map[string]interface{} `json:"parameters"`
	LoopConfig   map[string]interface{} `json:"loop_config"`
}

// BuildFromTemplate builds a workflow from a template
// POST /api/v2/workflows/build/from-template
func (h *BuilderHandler) BuildFromTemplate(c *gin.Context) {
	var req BuildFromTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequestResponse(c, fmt.Errorf("invalid request: %w", err))
		return
	}

	// Set defaults
	if req.Namespace == "" {
		req.Namespace = "default"
	}

	// Get tenant_id from context (set by auth middleware)
	tenantID := getTenantIDFromContext(c)

	// Build request
	buildReq := &builder.BuildFromTemplateRequest{
		TemplateID: req.TemplateID,
		BuildRequest: &builder.BuildRequest{
			WorkflowName: req.WorkflowName,
			TenantID:     tenantID,
			Namespace:    req.Namespace,
			Parameters:   req.Parameters,
			LoopConfig:   req.LoopConfig,
		},
	}

	// Build workflow
	result, err := h.templateBuilder.Build(c.Request.Context(), buildReq)
	if err != nil {
		h.logger.Error("Failed to build workflow from template",
			zap.String("template_id", req.TemplateID),
			zap.Error(err),
		)
		InternalErrorResponse(c, err)
		return
	}

	// Build response
	response := map[string]interface{}{
		"workflow": result.Workflow,
		"steps":    result.Steps,
		"message":  "Workflow created successfully from template",
	}

	SuccessResponse(c, response)
}

// BuildFromAtomic builds a workflow from an atomic step
// POST /api/v2/workflows/build/from-atomic
func (h *BuilderHandler) BuildFromAtomic(c *gin.Context) {
	var req BuildFromAtomicRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequestResponse(c, fmt.Errorf("invalid request: %w", err))
		return
	}

	// Set defaults
	if req.Namespace == "" {
		req.Namespace = "default"
	}

	// Get tenant_id from context (set by auth middleware)
	tenantID := getTenantIDFromContext(c)

	// Build request
	buildReq := &builder.BuildFromAtomicRequest{
		AtomicStepID: req.AtomicStepID,
		BuildRequest: &builder.BuildRequest{
			WorkflowName: req.WorkflowName,
			TenantID:     tenantID,
			Namespace:    req.Namespace,
			Parameters:   req.Parameters,
			LoopConfig:   req.LoopConfig,
		},
	}

	// Build workflow
	result, err := h.atomicBuilder.Build(c.Request.Context(), buildReq)
	if err != nil {
		h.logger.Error("Failed to build workflow from atomic step",
			zap.String("atomic_step_id", req.AtomicStepID),
			zap.Error(err),
		)
		InternalErrorResponse(c, err)
		return
	}

	// Build response
	response := map[string]interface{}{
		"workflow": result.Workflow,
		"steps":    result.Steps,
		"message":  "Workflow created successfully from atomic step",
	}

	SuccessResponse(c, response)
}

// BuildFromDAGRequest represents a request to build workflow from DAG definition
type BuildFromDAGRequest struct {
	WorkflowName string                   `json:"workflow_name" binding:"required"`
	Namespace    string                   `json:"namespace"`
	Steps        []DAGStepDefinition      `json:"steps" binding:"required,min=1"`
	Parameters   map[string]interface{}   `json:"parameters"`
}

// DAGStepDefinition represents a step in DAG definition
type DAGStepDefinition struct {
	Name         string                 `json:"name" binding:"required"`
	AtomicStepID string                 `json:"atomic_step_id" binding:"required"`
	Dependencies []string               `json:"dependencies"`
	Parameters   map[string]interface{} `json:"parameters"`
}

// BuildFromDAG builds a workflow from DAG definition
// POST /api/v2/workflows/build/from-dag
func (h *BuilderHandler) BuildFromDAG(c *gin.Context) {
	var req BuildFromDAGRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequestResponse(c, fmt.Errorf("invalid request: %w", err))
		return
	}

	// Set defaults
	if req.Namespace == "" {
		req.Namespace = "default"
	}

	// Get tenant_id from context (set by auth middleware)
	tenantID := getTenantIDFromContext(c)

	// Convert API request to builder request
	dagSteps := make([]builder.DAGStepDefinition, len(req.Steps))
	for i, step := range req.Steps {
		dagSteps[i] = builder.DAGStepDefinition{
			Name:         step.Name,
			AtomicStepID: step.AtomicStepID,
			Dependencies: step.Dependencies,
			Parameters:   step.Parameters,
		}
	}

	// Build request
	buildReq := &builder.BuildFromDAGRequest{
		Steps: dagSteps,
		BuildRequest: &builder.BuildRequest{
			WorkflowName: req.WorkflowName,
			TenantID:     tenantID,
			Namespace:    req.Namespace,
			Parameters:   req.Parameters,
		},
	}

	// Build workflow
	result, err := h.dagBuilder.Build(c.Request.Context(), buildReq)
	if err != nil {
		h.logger.Error("Failed to build workflow from DAG",
			zap.String("workflow_name", req.WorkflowName),
			zap.Int("step_count", len(req.Steps)),
			zap.Error(err),
		)
		InternalErrorResponse(c, err)
		return
	}

	// Build response
	response := map[string]interface{}{
		"workflow": result.Workflow,
		"steps":    result.Steps,
		"message":  "Workflow created successfully from DAG",
	}

	SuccessResponse(c, response)
}
