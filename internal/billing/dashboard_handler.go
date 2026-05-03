package billing

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/liqcui/cogninexus/pkg/middleware"
)

// DashboardHandler 计费仪表盘HTTP处理器
type DashboardHandler struct {
	service *DashboardService
}

// NewDashboardHandler 创建处理器
func NewDashboardHandler(service *DashboardService) *DashboardHandler {
	return &DashboardHandler{
		service: service,
	}
}

// RegisterRoutes 注册路由
func (h *DashboardHandler) RegisterRoutes(r *gin.RouterGroup) {
	billing := r.Group("/billing")
	{
		// 统计信息
		billing.GET("/stats",
			middleware.RequirePermission(middleware.PermissionBillingView),
			h.GetStats)

		// 趋势数据
		billing.GET("/trend",
			middleware.RequirePermission(middleware.PermissionBillingView),
			h.GetTrend)

		// 资源列表
		billing.GET("/resources",
			middleware.RequirePermission(middleware.PermissionBillingView),
			h.GetResources)

		// 优化建议
		billing.GET("/optimization",
			middleware.RequirePermission(middleware.PermissionBillingView),
			h.GetOptimizationSuggestions)

		billing.POST("/optimization/apply",
			middleware.RequirePermission(middleware.PermissionBillingManage),
			h.ApplyOptimization)

		// 导出数据
		billing.POST("/export",
			middleware.RequirePermission(middleware.PermissionBillingExport),
			h.ExportData)
	}
}

// GetStats 获取统计信息
func (h *DashboardHandler) GetStats(c *gin.Context) {
	user := c.MustGet("user").(*middleware.UserClaims)

	stats, err := h.service.GetStats(c.Request.Context(), user.TenantID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed_to_get_stats",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// GetTrend 获取趋势数据
func (h *DashboardHandler) GetTrend(c *gin.Context) {
	user := c.MustGet("user").(*middleware.UserClaims)

	months := 6
	if m := c.Query("months"); m != "" {
		if parsed, err := strconv.Atoi(m); err == nil && parsed > 0 && parsed <= 24 {
			months = parsed
		}
	}

	trend, err := h.service.GetTrend(c.Request.Context(), user.TenantID, months)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed_to_get_trend",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, trend)
}

// GetResources 获取资源列表
func (h *DashboardHandler) GetResources(c *gin.Context) {
	user := c.MustGet("user").(*middleware.UserClaims)

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	if limit <= 0 || limit > 100 {
		limit = 20
	}

	resources, total, err := h.service.GetResources(c.Request.Context(), user.TenantID, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed_to_get_resources",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  resources,
		"total": total,
		"limit": limit,
		"offset": offset,
	})
}

// GetOptimizationSuggestions 获取优化建议
func (h *DashboardHandler) GetOptimizationSuggestions(c *gin.Context) {
	user := c.MustGet("user").(*middleware.UserClaims)

	suggestions, err := h.service.GetOptimizationSuggestions(c.Request.Context(), user.TenantID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed_to_get_suggestions",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, suggestions)
}

// ApplyOptimization 应用优化建议
func (h *DashboardHandler) ApplyOptimization(c *gin.Context) {
	user := c.MustGet("user").(*middleware.UserClaims)

	var req ApplyOptimizationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid_request",
			"message": err.Error(),
		})
		return
	}

	if err := h.service.ApplyOptimization(c.Request.Context(), user.TenantID, &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed_to_apply_optimization",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "optimization applied successfully",
	})
}

// ExportData 导出数据
func (h *DashboardHandler) ExportData(c *gin.Context) {
	user := c.MustGet("user").(*middleware.UserClaims)

	var req ExportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid_request",
			"message": err.Error(),
		})
		return
	}

	data, contentType, filename, err := h.service.ExportBillingData(c.Request.Context(), user.TenantID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed_to_export_data",
			"message": err.Error(),
		})
		return
	}

	c.Header("Content-Type", contentType)
	c.Header("Content-Disposition", "attachment; filename="+filename)
	c.Data(http.StatusOK, contentType, data)
}
