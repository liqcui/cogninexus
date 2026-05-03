package workflow

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/liqcui/cogninexus/pkg/logger"
)

// DEPRECATED: This handler is deprecated in favor of the v2 API.
// Use internal/workflow/api/v2/workflow_handler.go instead.
// This file will be removed in a future release.
//
// Migration guide:
// - CreateWorkflow -> v2/builder_handler.go::BuildFromTemplate/BuildFromAtomic
// - CreateWorkflowFromDAG -> v2/builder_handler.go::BuildFromDAG
// - ListWorkflows -> v2/workflow_handler.go::ListWorkflows
// - GetWorkflow -> v2/workflow_handler.go::GetWorkflow
// - DeleteWorkflow -> v2/workflow_handler.go::DeleteWorkflow
// - Templates -> v2/template_handler.go

// Handler handles HTTP requests for workflow management
// DEPRECATED: Use internal/workflow/api/v2/workflow_handler.go instead
type Handler struct {
	service *Service
	logger  *zap.Logger
}

// NewHandler creates a new workflow handler
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
		logger:  logger.Get().With(zap.String("component", "workflow-handler")),
	}
}

// getTenantID gets tenant ID from context, with fallback for development mode
func (h *Handler) getTenantID(c *gin.Context) string {
	tenantID := c.GetString("tenant_id")
	if tenantID == "" {
		// Default tenant UUID for development mode
		return "00000000-0000-0000-0000-000000000001"
	}
	return tenantID
}

// getUserID gets user ID from context, with fallback for development mode
func (h *Handler) getUserID(c *gin.Context) string {
	userID := c.GetString("user_id")
	if userID == "" {
		// Default user UUID for development mode
		return "10000000-0000-0000-0000-000000000001"
	}
	return userID
}

// RegisterRoutes registers workflow routes
// DEPRECATED: Use internal/workflow/api/v2/routes_with_auth.go::RegisterRoutesWithAuth instead
func (h *Handler) RegisterRoutes(r *gin.RouterGroup) {
	workflows := r.Group("/workflows")
	{
		workflows.POST("", h.CreateWorkflow)
		workflows.POST("/from-dag", h.CreateWorkflowFromDAG)
		workflows.GET("", h.ListWorkflows)
		workflows.GET("/:id", h.GetWorkflow)
		workflows.DELETE("/:id", h.DeleteWorkflow)
		workflows.POST("/:id/stop", h.StopWorkflow)
		workflows.POST("/:id/retry", h.RetryWorkflow)
		workflows.GET("/:id/dag", h.GetWorkflowDAG)
		workflows.GET("/:id/logs/:node_id", h.GetWorkflowLogs)
		workflows.POST("/:id/sync", h.SyncWorkflowStatus)
		workflows.GET("/statistics", h.GetStatistics)
	}

	templates := r.Group("/workflow-templates")
	{
		templates.POST("", h.CreateTemplate)
		templates.GET("", h.ListTemplates)
		templates.GET("/:id", h.GetTemplate)
		templates.DELETE("/:id", h.DeleteTemplate)
	}
}

// CreateWorkflow handles workflow creation
// DEPRECATED: Use v2/builder_handler.go::BuildFromTemplate or BuildFromAtomic instead
func (h *Handler) CreateWorkflow(c *gin.Context) {
	tenantID := h.getTenantID(c)
	userID := h.getUserID(c)

	var req CreateWorkflowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	workflow, err := h.service.CreateWorkflow(c.Request.Context(), tenantID, userID, &req)
	if err != nil {
		h.logger.Error("Failed to create workflow",
			zap.String("tenant_id", tenantID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create workflow"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"workflow": workflow,
		"message":  "Workflow created and submitted to Argo",
	})
}

// ListWorkflows handles listing workflows
func (h *Handler) ListWorkflows(c *gin.Context) {
	tenantID := h.getTenantID(c)

	var req ListWorkflowsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	workflows, total, err := h.service.ListWorkflows(c.Request.Context(), tenantID, &req)
	if err != nil {
		h.logger.Error("Failed to list workflows",
			zap.String("tenant_id", tenantID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list workflows"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"workflows": workflows,
		"total":     total,
		"limit":     req.Limit,
		"offset":    req.Offset,
	})
}

// GetWorkflow handles getting a workflow by ID
func (h *Handler) GetWorkflow(c *gin.Context) {
	tenantID := h.getTenantID(c)
	workflowID := c.Param("id")

	workflow, err := h.service.GetWorkflow(c.Request.Context(), workflowID, tenantID)
	if err != nil {
		h.logger.Error("Failed to get workflow",
			zap.String("workflow_id", workflowID),
			zap.Error(err),
		)
		c.JSON(http.StatusNotFound, gin.H{"error": "Workflow not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"workflow": workflow,
	})
}

// DeleteWorkflow handles workflow deletion
func (h *Handler) DeleteWorkflow(c *gin.Context) {
	tenantID := h.getTenantID(c)
	workflowID := c.Param("id")

	if err := h.service.DeleteWorkflow(c.Request.Context(), workflowID, tenantID); err != nil {
		h.logger.Error("Failed to delete workflow",
			zap.String("workflow_id", workflowID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete workflow"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Workflow deleted successfully",
	})
}

// StopWorkflow handles stopping a running workflow
func (h *Handler) StopWorkflow(c *gin.Context) {
	tenantID := h.getTenantID(c)
	workflowID := c.Param("id")

	if err := h.service.StopWorkflow(c.Request.Context(), workflowID, tenantID); err != nil {
		h.logger.Error("Failed to stop workflow",
			zap.String("workflow_id", workflowID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Workflow stopped successfully",
	})
}

// RetryWorkflow handles retrying a failed workflow
func (h *Handler) RetryWorkflow(c *gin.Context) {
	tenantID := h.getTenantID(c)
	workflowID := c.Param("id")

	if err := h.service.RetryWorkflow(c.Request.Context(), workflowID, tenantID); err != nil {
		h.logger.Error("Failed to retry workflow",
			zap.String("workflow_id", workflowID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Workflow retry initiated successfully",
	})
}

// GetWorkflowDAG handles getting workflow execution DAG
func (h *Handler) GetWorkflowDAG(c *gin.Context) {
	tenantID := h.getTenantID(c)
	workflowID := c.Param("id")

	dag, err := h.service.GetWorkflowDAG(c.Request.Context(), workflowID, tenantID)
	if err != nil {
		h.logger.Error("Failed to get workflow DAG",
			zap.String("workflow_id", workflowID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get workflow DAG"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"dag": dag,
	})
}

// GetWorkflowLogs handles getting workflow step logs
func (h *Handler) GetWorkflowLogs(c *gin.Context) {
	tenantID := h.getTenantID(c)
	workflowID := c.Param("id")
	nodeID := c.Param("node_id")

	logs, err := h.service.GetWorkflowLogs(c.Request.Context(), workflowID, tenantID, nodeID)
	if err != nil {
		h.logger.Error("Failed to get workflow logs",
			zap.String("workflow_id", workflowID),
			zap.String("node_id", nodeID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get workflow logs"})
		return
	}

	c.JSON(http.StatusOK, logs)
}

// SyncWorkflowStatus handles syncing workflow status from Argo
func (h *Handler) SyncWorkflowStatus(c *gin.Context) {
	tenantID := h.getTenantID(c)
	workflowID := c.Param("id")

	if err := h.service.SyncWorkflowStatus(c.Request.Context(), workflowID, tenantID); err != nil {
		h.logger.Error("Failed to sync workflow status",
			zap.String("workflow_id", workflowID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to sync workflow status"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Workflow status synced successfully",
	})
}

// GetStatistics handles getting workflow statistics
func (h *Handler) GetStatistics(c *gin.Context) {
	tenantID := h.getTenantID(c)

	stats, err := h.service.GetStatistics(c.Request.Context(), tenantID)
	if err != nil {
		h.logger.Error("Failed to get workflow statistics",
			zap.String("tenant_id", tenantID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get workflow statistics"})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// CreateTemplate handles workflow template creation
func (h *Handler) CreateTemplate(c *gin.Context) {
	tenantID := h.getTenantID(c)
	userID := h.getUserID(c)

	var req CreateTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	template, err := h.service.CreateTemplate(c.Request.Context(), tenantID, userID, &req)
	if err != nil {
		h.logger.Error("Failed to create workflow template",
			zap.String("tenant_id", tenantID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create workflow template"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"template": template,
		"message":  "Workflow template created successfully",
	})
}

// ListTemplates handles listing workflow templates
func (h *Handler) ListTemplates(c *gin.Context) {
	tenantID := h.getTenantID(c)

	var req ListTemplatesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	templates, total, err := h.service.ListTemplates(c.Request.Context(), tenantID, &req)
	if err != nil {
		h.logger.Error("Failed to list workflow templates",
			zap.String("tenant_id", tenantID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list workflow templates"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"templates": templates,
		"total":     total,
		"limit":     req.Limit,
		"offset":    req.Offset,
	})
}

// GetTemplate handles getting a workflow template by ID
func (h *Handler) GetTemplate(c *gin.Context) {
	templateID := c.Param("id")

	template, err := h.service.GetTemplate(c.Request.Context(), templateID)
	if err != nil {
		h.logger.Error("Failed to get workflow template",
			zap.String("template_id", templateID),
			zap.Error(err),
		)
		c.JSON(http.StatusNotFound, gin.H{"error": "Workflow template not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"template": template,
	})
}

// DeleteTemplate handles workflow template deletion
func (h *Handler) DeleteTemplate(c *gin.Context) {
	tenantID := h.getTenantID(c)
	templateID := c.Param("id")

	if err := h.service.DeleteTemplate(c.Request.Context(), templateID, tenantID); err != nil {
		h.logger.Error("Failed to delete workflow template",
			zap.String("template_id", templateID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete workflow template"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Workflow template deleted successfully",
	})
}

// CreateWorkflowFromDAG handles workflow creation from DAG structure
// POST /api/v1/workflows/from-dag
// DEPRECATED: Use v2/builder_handler.go::BuildFromDAG instead (POST /api/v2/workflows/build/from-dag)
func (h *Handler) CreateWorkflowFromDAG(c *gin.Context) {
	tenantID := h.getTenantID(c)
	userID := h.getUserID(c)

	var req CreateWorkflowFromDAGRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Set tenant and user from context
	req.TenantID = tenantID
	req.UserID = userID

	workflow, err := h.service.CreateWorkflowFromDAG(c.Request.Context(), &req)
	if err != nil {
		h.logger.Error("Failed to create workflow from DAG",
			zap.String("tenant_id", tenantID),
			zap.String("name", req.Name),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"workflow": workflow,
		"message":  "Workflow created from DAG and submitted to Argo",
	})
}
