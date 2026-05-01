package ai

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/liqcui/cogninexus/pkg/logger"
)

// Handler handles HTTP requests for AI gateway
type Handler struct {
	service *Service
	logger  *zap.Logger
}

// NewHandler creates a new AI gateway handler
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
		logger:  logger.Get().With(zap.String("component", "ai-handler")),
	}
}

// RegisterRoutes registers AI gateway routes
func (h *Handler) RegisterRoutes(r *gin.RouterGroup) {
	// Model management endpoints
	models := r.Group("/models")
	{
		models.POST("", h.CreateModel)
		models.GET("", h.ListModels)
		models.GET("/:id", h.GetModel)
		models.PATCH("/:id", h.UpdateModel)
		models.DELETE("/:id", h.DeleteModel)
	}

	// LLM API endpoints (OpenAI-compatible)
	llm := r.Group("/llm")
	{
		llm.POST("/chat/completions", h.ChatCompletion)
		llm.POST("/completions", h.TextCompletion)
		llm.POST("/embeddings", h.Embedding)
	}

	// AI-powered features
	ai := r.Group("/ai")
	{
		ai.POST("/recommend-gpu", h.GPURecommendation)
		ai.POST("/analyze-performance", h.PerformanceAnalysis)
	}

	// Request logs endpoints
	logs := r.Group("/logs")
	{
		logs.GET("", h.ListRequestLogs)
	}

	// Quota management endpoints
	quotas := r.Group("/quotas")
	{
		quotas.POST("", h.CreateTokenQuota)
		quotas.GET("", h.ListTokenQuotas)
	}

	// Statistics endpoint
	r.GET("/statistics", h.GetUsageStatistics)
}

// CreateModel handles model creation
func (h *Handler) CreateModel(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	userID := c.GetString("user_id")

	var req CreateModelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	model, err := h.service.CreateModel(c.Request.Context(), tenantID, userID, &req)
	if err != nil {
		h.logger.Error("Failed to create model",
			zap.String("tenant_id", tenantID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create model"})
		return
	}

	// Don't expose API key in response
	model.APIKey = ""

	c.JSON(http.StatusCreated, gin.H{
		"model":   model,
		"message": "Model created successfully",
	})
}

// ListModels handles listing models
func (h *Handler) ListModels(c *gin.Context) {
	tenantID := c.GetString("tenant_id")

	var req ListModelsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	models, total, err := h.service.ListModels(c.Request.Context(), tenantID, &req)
	if err != nil {
		h.logger.Error("Failed to list models",
			zap.String("tenant_id", tenantID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list models"})
		return
	}

	// Don't expose API keys
	for _, model := range models {
		model.APIKey = ""
	}

	c.JSON(http.StatusOK, gin.H{
		"models": models,
		"total":  total,
		"limit":  req.Limit,
		"offset": req.Offset,
	})
}

// GetModel handles getting a model by ID
func (h *Handler) GetModel(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	modelID := c.Param("id")

	model, err := h.service.GetModel(c.Request.Context(), modelID, tenantID)
	if err != nil {
		h.logger.Error("Failed to get model",
			zap.String("model_id", modelID),
			zap.Error(err),
		)
		c.JSON(http.StatusNotFound, gin.H{"error": "Model not found"})
		return
	}

	// Don't expose API key
	model.APIKey = ""

	c.JSON(http.StatusOK, gin.H{
		"model": model,
	})
}

// UpdateModel handles updating a model
func (h *Handler) UpdateModel(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	modelID := c.Param("id")

	var req UpdateModelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.UpdateModel(c.Request.Context(), modelID, tenantID, &req); err != nil {
		h.logger.Error("Failed to update model",
			zap.String("model_id", modelID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update model"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Model updated successfully",
	})
}

// DeleteModel handles model deletion
func (h *Handler) DeleteModel(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	modelID := c.Param("id")

	if err := h.service.DeleteModel(c.Request.Context(), modelID, tenantID); err != nil {
		h.logger.Error("Failed to delete model",
			zap.String("model_id", modelID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete model"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Model deleted successfully",
	})
}

// ChatCompletion handles chat completion requests
func (h *Handler) ChatCompletion(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	userID := c.GetString("user_id")

	var req ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.service.ChatCompletion(c.Request.Context(), tenantID, userID, &req)
	if err != nil {
		h.logger.Error("Chat completion failed",
			zap.String("tenant_id", tenantID),
			zap.String("model", req.Model),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// TextCompletion handles text completion requests
func (h *Handler) TextCompletion(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	userID := c.GetString("user_id")

	var req CompletionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.service.TextCompletion(c.Request.Context(), tenantID, userID, &req)
	if err != nil {
		h.logger.Error("Text completion failed",
			zap.String("tenant_id", tenantID),
			zap.String("model", req.Model),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// Embedding handles embedding requests
func (h *Handler) Embedding(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	userID := c.GetString("user_id")

	var req EmbeddingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.service.Embedding(c.Request.Context(), tenantID, userID, &req)
	if err != nil {
		h.logger.Error("Embedding failed",
			zap.String("tenant_id", tenantID),
			zap.String("model", req.Model),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// GPURecommendation handles GPU recommendation requests
func (h *Handler) GPURecommendation(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	userID := c.GetString("user_id")

	var req GPURecommendationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	recommendation, err := h.service.GPURecommendation(c.Request.Context(), tenantID, userID, &req)
	if err != nil {
		h.logger.Error("GPU recommendation failed",
			zap.String("tenant_id", tenantID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate recommendation"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"recommendation": recommendation,
	})
}

// PerformanceAnalysis handles performance analysis requests
func (h *Handler) PerformanceAnalysis(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	userID := c.GetString("user_id")

	var req PerformanceAnalysisRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	analysis, err := h.service.PerformanceAnalysis(c.Request.Context(), tenantID, userID, &req)
	if err != nil {
		h.logger.Error("Performance analysis failed",
			zap.String("tenant_id", tenantID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to analyze performance"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"analysis": analysis,
	})
}

// ListRequestLogs handles listing request logs
func (h *Handler) ListRequestLogs(c *gin.Context) {
	tenantID := c.GetString("tenant_id")

	var req ListRequestLogsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Parse dates if provided as strings
	if startDateStr := c.Query("start_date"); startDateStr != "" {
		if startDate, err := time.Parse("2006-01-02", startDateStr); err == nil {
			req.StartDate = startDate
		}
	}
	if endDateStr := c.Query("end_date"); endDateStr != "" {
		if endDate, err := time.Parse("2006-01-02", endDateStr); err == nil {
			req.EndDate = endDate
		}
	}

	logs, total, err := h.service.ListRequestLogs(c.Request.Context(), tenantID, &req)
	if err != nil {
		h.logger.Error("Failed to list request logs",
			zap.String("tenant_id", tenantID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list request logs"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"logs":   logs,
		"total":  total,
		"limit":  req.Limit,
		"offset": req.Offset,
	})
}

// CreateTokenQuota handles token quota creation
func (h *Handler) CreateTokenQuota(c *gin.Context) {
	tenantID := c.GetString("tenant_id")

	var req CreateQuotaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	quota, err := h.service.CreateTokenQuota(c.Request.Context(), tenantID, &req)
	if err != nil {
		h.logger.Error("Failed to create token quota",
			zap.String("tenant_id", tenantID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create token quota"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"quota":   quota,
		"message": "Token quota created successfully",
	})
}

// ListTokenQuotas handles listing token quotas
func (h *Handler) ListTokenQuotas(c *gin.Context) {
	tenantID := c.GetString("tenant_id")

	quotas, err := h.service.ListTokenQuotas(c.Request.Context(), tenantID)
	if err != nil {
		h.logger.Error("Failed to list token quotas",
			zap.String("tenant_id", tenantID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list token quotas"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"quotas": quotas,
	})
}

// GetUsageStatistics handles getting usage statistics
func (h *Handler) GetUsageStatistics(c *gin.Context) {
	tenantID := c.GetString("tenant_id")

	stats, err := h.service.GetUsageStatistics(c.Request.Context(), tenantID)
	if err != nil {
		h.logger.Error("Failed to get usage statistics",
			zap.String("tenant_id", tenantID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get usage statistics"})
		return
	}

	c.JSON(http.StatusOK, stats)
}
