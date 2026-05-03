package workflow

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/liqcui/cogninexus/pkg/logger"
)

// AnalysisHandler handles workflow analysis requests
type AnalysisHandler struct {
	service        *Service
	analysisService *AnalysisService
	logger         *zap.Logger
}

// NewAnalysisHandler creates a new analysis handler
func NewAnalysisHandler(service *Service, analysisService *AnalysisService) *AnalysisHandler {
	return &AnalysisHandler{
		service:        service,
		analysisService: analysisService,
		logger:         logger.Get().With(zap.String("component", "analysis-handler")),
	}
}

// AnalyzeWorkflowRequest represents a request to analyze workflow results
type AnalyzeWorkflowRequest struct {
	LLMProvider string `json:"llm_provider,omitempty"`
}

// AnalyzeWorkflow analyzes a completed workflow
// POST /api/v1/workflows/:id/analyze
func (h *AnalysisHandler) AnalyzeWorkflow(c *gin.Context) {
	workflowID := c.Param("id")
	tenantID := c.GetString("tenant_id")
	if tenantID == "" {
		tenantID = "00000000-0000-0000-0000-000000000001"
	}

	var req AnalyzeWorkflowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		// Use default LLM provider if not specified
		req.LLMProvider = "ollama-granite"
	}

	h.logger.Info("Starting workflow analysis",
		zap.String("workflow_id", workflowID),
		zap.String("llm_provider", req.LLMProvider),
	)

	// Get workflow
	workflow, err := h.service.GetWorkflow(c.Request.Context(), workflowID, tenantID)
	if err != nil {
		h.logger.Error("Failed to get workflow", zap.Error(err))
		c.JSON(http.StatusNotFound, gin.H{"error": "Workflow not found"})
		return
	}

	// Check if workflow is completed
	if workflow.Status != WorkflowStatusSucceeded && workflow.Status != WorkflowStatusFailed {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Workflow must be completed before analysis"})
		return
	}

	// Perform analysis
	result, err := h.analysisService.AnalyzeWorkflow(c.Request.Context(), workflowID, req.LLMProvider)
	if err != nil {
		h.logger.Error("Failed to analyze workflow", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Analysis failed: %v", err)})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"analysis": result,
		"message":  "Workflow analysis completed successfully",
	})
}

// GetAnalysisResult retrieves existing analysis result
// GET /api/v1/workflows/:id/analysis
func (h *AnalysisHandler) GetAnalysisResult(c *gin.Context) {
	workflowID := c.Param("id")

	result, err := h.analysisService.GetAnalysisResult(c.Request.Context(), workflowID)
	if err != nil {
		h.logger.Error("Failed to get analysis result", zap.Error(err))
		c.JSON(http.StatusNotFound, gin.H{"error": "Analysis result not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"analysis": result,
	})
}

// CompareWithStandards compares workflow performance with industry standards
// POST /api/v1/workflows/:id/compare-standards
func (h *AnalysisHandler) CompareWithStandards(c *gin.Context) {
	workflowID := c.Param("id")

	comparison, err := h.analysisService.CompareWithStandards(c.Request.Context(), workflowID)
	if err != nil {
		h.logger.Error("Failed to compare with standards", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Comparison failed: %v", err)})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"comparison": comparison,
		"message":    "Standards comparison completed successfully",
	})
}

// GetOptimizationSuggestions gets AI-powered optimization suggestions
// POST /api/v1/workflows/:id/optimize
func (h *AnalysisHandler) GetOptimizationSuggestions(c *gin.Context) {
	workflowID := c.Param("id")

	var req AnalyzeWorkflowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		req.LLMProvider = "ollama-granite"
	}

	suggestions, err := h.analysisService.GetOptimizationSuggestions(c.Request.Context(), workflowID, req.LLMProvider)
	if err != nil {
		h.logger.Error("Failed to get optimization suggestions", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Optimization failed: %v", err)})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"suggestions": suggestions,
		"message":     "Optimization suggestions generated successfully",
	})
}

// RegisterRoutes registers analysis routes
func (h *AnalysisHandler) RegisterRoutes(rg *gin.RouterGroup) {
	workflows := rg.Group("/workflows")
	{
		workflows.POST("/:id/analyze", h.AnalyzeWorkflow)
		workflows.GET("/:id/analysis", h.GetAnalysisResult)
		workflows.POST("/:id/compare-standards", h.CompareWithStandards)
		workflows.POST("/:id/optimize", h.GetOptimizationSuggestions)
	}
}
