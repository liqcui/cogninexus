package aigateway

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/liqcui/cogninexus/pkg/middleware"
)

// Handler AI网关HTTP处理器
type Handler struct {
	service *Service
}

// NewHandler 创建处理器
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

// RegisterRoutes 注册路由
func (h *Handler) RegisterRoutes(r *gin.RouterGroup) {
	ai := r.Group("/ai-insights")
	{
		// 统计信息
		ai.GET("/stats",
			middleware.RequirePermission(middleware.PermissionAIInsightsView),
			h.GetStats)

		// 模型统计
		ai.GET("/models",
			middleware.RequirePermission(middleware.PermissionAIInsightsView),
			h.GetModelStats)

		// 热门提示词
		ai.GET("/prompts",
			middleware.RequirePermission(middleware.PermissionAIInsightsView),
			h.GetPopularPrompts)

		// 错误分析
		ai.GET("/errors",
			middleware.RequirePermission(middleware.PermissionAIInsightsView),
			h.GetErrors)

		// 使用趋势
		ai.GET("/trend",
			middleware.RequirePermission(middleware.PermissionAIInsightsView),
			h.GetModelUsageTrend)

		// 成本分析
		ai.GET("/cost",
			middleware.RequirePermission(middleware.PermissionAIInsightsView),
			h.GetCostAnalysis)

		// 更新模型统计（内部API）
		ai.POST("/models/stats",
			middleware.RequirePermission(middleware.PermissionAIInsightsExport), // 需要导出权限
			h.UpdateModelStats)

		// 记录提示词使用（内部API）
		ai.POST("/prompts/usage",
			h.RecordPromptUsage)

		// 记录错误（内部API）
		ai.POST("/errors/record",
			h.RecordError)
	}
}

// GetStats 获取统计信息
func (h *Handler) GetStats(c *gin.Context) {
	stats, err := h.service.GetStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed_to_get_stats",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// GetModelStats 获取模型统计
func (h *Handler) GetModelStats(c *gin.Context) {
	stats, err := h.service.GetModelStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed_to_get_model_stats",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"models": stats,
	})
}

// GetPopularPrompts 获取热门提示词
func (h *Handler) GetPopularPrompts(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if limit <= 0 || limit > 100 {
		limit = 10
	}

	prompts, err := h.service.GetPopularPrompts(c.Request.Context(), limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed_to_get_prompts",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"prompts": prompts,
	})
}

// GetErrors 获取错误分析
func (h *Handler) GetErrors(c *gin.Context) {
	aiErrors, err := h.service.GetErrors(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed_to_get_errors",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"errors": aiErrors,
	})
}

// GetModelUsageTrend 获取使用趋势
func (h *Handler) GetModelUsageTrend(c *gin.Context) {
	days, _ := strconv.Atoi(c.DefaultQuery("days", "30"))
	if days <= 0 || days > 365 {
		days = 30
	}

	trend, err := h.service.GetModelUsageTrend(c.Request.Context(), days)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed_to_get_trend",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, trend)
}

// UpdateModelStats 更新模型统计
func (h *Handler) UpdateModelStats(c *gin.Context) {
	var req UpdateModelStatsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid_request",
			"message": err.Error(),
		})
		return
	}

	if err := h.service.UpdateModelStats(c.Request.Context(), &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed_to_update_stats",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "model stats updated successfully",
	})
}

// RecordPromptUsage 记录提示词使用
func (h *Handler) RecordPromptUsage(c *gin.Context) {
	var req RecordPromptUsageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid_request",
			"message": err.Error(),
		})
		return
	}

	if err := h.service.RecordPromptUsage(c.Request.Context(), &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed_to_record_usage",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "prompt usage recorded successfully",
	})
}

// RecordError 记录错误
func (h *Handler) RecordError(c *gin.Context) {
	var req RecordErrorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid_request",
			"message": err.Error(),
		})
		return
	}

	if err := h.service.RecordError(c.Request.Context(), &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed_to_record_error",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "error recorded successfully",
	})
}

// GetCostAnalysis 获取成本分析
func (h *Handler) GetCostAnalysis(c *gin.Context) {
	analysis, err := h.service.GetCostAnalysis(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed_to_get_cost_analysis",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, analysis)
}
