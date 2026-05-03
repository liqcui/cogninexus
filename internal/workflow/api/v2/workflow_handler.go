package v2

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/liqcui/cogninexus/internal/workflow/models"
	"github.com/liqcui/cogninexus/internal/workflow/repositories"
	"go.uber.org/zap"
)

// WorkflowHandler handles workflow-related API requests
type WorkflowHandler struct {
	workflowRepo repositories.WorkflowRepository
	stepRepo     repositories.StepRepository
	logger       *zap.Logger
}

// NewWorkflowHandler creates a new workflow handler
func NewWorkflowHandler(
	workflowRepo repositories.WorkflowRepository,
	stepRepo repositories.StepRepository,
	logger *zap.Logger,
) *WorkflowHandler {
	return &WorkflowHandler{
		workflowRepo: workflowRepo,
		stepRepo:     stepRepo,
		logger:       logger,
	}
}

// ListWorkflows lists workflows with filtering and pagination
// GET /api/v2/workflows
func (h *WorkflowHandler) ListWorkflows(c *gin.Context) {
	// Get pagination params
	pagination := GetPaginationParams(c)

	// Get filter params
	var filter repositories.WorkflowFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		BadRequestResponse(c, fmt.Errorf("invalid query parameters: %w", err))
		return
	}

	filter.Limit = pagination.PerPage
	filter.Offset = CalculateOffset(pagination.Page, pagination.PerPage)

	// Get workflows
	workflows, total, err := h.workflowRepo.List(c.Request.Context(), &filter)
	if err != nil {
		h.logger.Error("Failed to list workflows", zap.Error(err))
		InternalErrorResponse(c, err)
		return
	}

	PaginatedSuccessResponse(c, workflows, total, pagination.Page, pagination.PerPage)
}

// GetWorkflow retrieves a workflow by ID
// GET /api/v2/workflows/:id
func (h *WorkflowHandler) GetWorkflow(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		BadRequestResponse(c, fmt.Errorf("invalid workflow ID: %w", err))
		return
	}

	workflow, err := h.workflowRepo.GetByID(c.Request.Context(), id)
	if err != nil {
		NotFoundResponse(c, err)
		return
	}

	SuccessResponse(c, workflow)
}

// GetWorkflowSteps retrieves steps for a workflow
// GET /api/v2/workflows/:id/steps
func (h *WorkflowHandler) GetWorkflowSteps(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		BadRequestResponse(c, fmt.Errorf("invalid workflow ID: %w", err))
		return
	}

	steps, err := h.stepRepo.GetByWorkflowID(c.Request.Context(), id)
	if err != nil {
		h.logger.Error("Failed to get workflow steps", zap.Error(err))
		InternalErrorResponse(c, err)
		return
	}

	SuccessResponse(c, steps)
}

// GetWorkflowDAG retrieves DAG structure for a workflow
// GET /api/v2/workflows/:id/dag
func (h *WorkflowHandler) GetWorkflowDAG(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		BadRequestResponse(c, fmt.Errorf("invalid workflow ID: %w", err))
		return
	}

	// Get workflow steps
	steps, err := h.stepRepo.GetByWorkflowID(c.Request.Context(), id)
	if err != nil {
		h.logger.Error("Failed to get workflow steps", zap.Error(err))
		InternalErrorResponse(c, err)
		return
	}

	// Build DAG structure
	dag := buildDAGStructure(steps)

	SuccessResponse(c, dag)
}

// DeleteWorkflow deletes a workflow
// DELETE /api/v2/workflows/:id
func (h *WorkflowHandler) DeleteWorkflow(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		BadRequestResponse(c, fmt.Errorf("invalid workflow ID: %w", err))
		return
	}

	if err := h.workflowRepo.Delete(c.Request.Context(), id); err != nil {
		h.logger.Error("Failed to delete workflow", zap.Error(err))
		InternalErrorResponse(c, err)
		return
	}

	SuccessMessageResponse(c, "Workflow deleted successfully", nil)
}

// DAGNode represents a node in the DAG
type DAGNode struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	DisplayName  string   `json:"display_name"`
	Type         string   `json:"type"`
	Order        int      `json:"order"`
	Dependencies []string `json:"dependencies"`
	Status       string   `json:"status"`
}

// DAGStructure represents the DAG structure
type DAGStructure struct {
	Nodes []DAGNode          `json:"nodes"`
	Edges []DAGEdge          `json:"edges"`
	Stats map[string]int     `json:"stats"`
}

// DAGEdge represents an edge in the DAG
type DAGEdge struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// buildDAGStructure builds DAG structure from steps
func buildDAGStructure(steps []*models.WorkflowStep) *DAGStructure {
	nodes := make([]DAGNode, len(steps))
	edges := []DAGEdge{}
	stats := map[string]int{
		"total":     len(steps),
		"pending":   0,
		"running":   0,
		"completed": 0,
		"failed":    0,
	}

	for i, step := range steps {
		nodes[i] = DAGNode{
			ID:           step.ID.String(),
			Name:         step.StepName,
			DisplayName:  step.DisplayName,
			Type:         step.StepType,
			Order:        step.StepOrder,
			Dependencies: step.Dependencies,
			Status:       step.Status,
		}

		// Count status
		if count, ok := stats[step.Status]; ok {
			stats[step.Status] = count + 1
		}

		// Build edges from dependencies
		for _, dep := range step.Dependencies {
			edges = append(edges, DAGEdge{
				From: dep,
				To:   step.StepName,
			})
		}
	}

	return &DAGStructure{
		Nodes: nodes,
		Edges: edges,
		Stats: stats,
	}
}

