package reports

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/liqcui/cogninexus/pkg/middleware"
)

// Handler 报告HTTP处理器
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
	reports := r.Group("/reports")
	{
		// 统计信息
		reports.GET("/stats",
			middleware.RequirePermission(middleware.PermissionReportsView),
			h.GetStats)

		// 模板管理
		templates := reports.Group("/templates")
		{
			templates.GET("",
				middleware.RequirePermission(middleware.PermissionReportsView),
				h.ListTemplates)

			templates.GET("/:id",
				middleware.RequirePermission(middleware.PermissionReportsView),
				h.GetTemplate)

			templates.POST("",
				middleware.RequirePermission(middleware.PermissionReportsManageTemplates),
				h.CreateTemplate)

			templates.PUT("/:id",
				middleware.RequirePermission(middleware.PermissionReportsManageTemplates),
				h.UpdateTemplate)

			templates.DELETE("/:id",
				middleware.RequirePermission(middleware.PermissionReportsManageTemplates),
				h.DeleteTemplate)
		}

		// 报告生成和历史
		reportHistory := reports.Group("/history")
		{
			reportHistory.GET("",
				middleware.RequirePermission(middleware.PermissionReportsView),
				h.ListReports)

			reportHistory.GET("/:id",
				middleware.RequirePermission(middleware.PermissionReportsView),
				h.GetReport)

			reportHistory.DELETE("/:id",
				middleware.RequirePermission(middleware.PermissionReportsManageScheduled),
				h.DeleteReport)
		}

		// 生成报告
		reports.POST("/generate",
			middleware.RequirePermission(middleware.PermissionReportsGenerate),
			h.GenerateReport)

		// 对比报告
		reports.POST("/compare",
			middleware.RequirePermission(middleware.PermissionReportsView),
			h.CompareReports)

		// 定时报告
		scheduled := reports.Group("/scheduled")
		{
			scheduled.GET("",
				middleware.RequirePermission(middleware.PermissionReportsView),
				h.ListScheduledReports)

			scheduled.GET("/:id",
				middleware.RequirePermission(middleware.PermissionReportsView),
				h.GetScheduledReport)

			scheduled.POST("",
				middleware.RequirePermission(middleware.PermissionReportsManageScheduled),
				h.CreateScheduledReport)

			scheduled.PUT("/:id",
				middleware.RequirePermission(middleware.PermissionReportsManageScheduled),
				h.UpdateScheduledReport)

			scheduled.DELETE("/:id",
				middleware.RequirePermission(middleware.PermissionReportsManageScheduled),
				h.DeleteScheduledReport)
		}
	}
}

// GetStats 获取统计信息
func (h *Handler) GetStats(c *gin.Context) {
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

// ListTemplates 获取模板列表
func (h *Handler) ListTemplates(c *gin.Context) {
	var req ListTemplatesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid_request",
			"message": err.Error(),
		})
		return
	}

	if req.Limit <= 0 || req.Limit > 100 {
		req.Limit = 20
	}

	templates, total, err := h.service.ListTemplates(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed_to_list_templates",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":   templates,
		"total":  total,
		"limit":  req.Limit,
		"offset": req.Offset,
	})
}

// GetTemplate 获取模板详情
func (h *Handler) GetTemplate(c *gin.Context) {
	id := c.Param("id")

	template, err := h.service.GetTemplate(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "template_not_found",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, template)
}

// CreateTemplate 创建模板
func (h *Handler) CreateTemplate(c *gin.Context) {
	user := c.MustGet("user").(*middleware.UserClaims)

	var req CreateTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid_request",
			"message": err.Error(),
		})
		return
	}

	template, err := h.service.CreateTemplate(c.Request.Context(), user.UserID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed_to_create_template",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, template)
}

// UpdateTemplate 更新模板
func (h *Handler) UpdateTemplate(c *gin.Context) {
	id := c.Param("id")

	var req UpdateTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid_request",
			"message": err.Error(),
		})
		return
	}

	template, err := h.service.UpdateTemplate(c.Request.Context(), id, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed_to_update_template",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, template)
}

// DeleteTemplate 删除模板
func (h *Handler) DeleteTemplate(c *gin.Context) {
	id := c.Param("id")

	if err := h.service.DeleteTemplate(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed_to_delete_template",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "template deleted successfully",
	})
}

// ListReports 获取报告列表
func (h *Handler) ListReports(c *gin.Context) {
	var req ListReportsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid_request",
			"message": err.Error(),
		})
		return
	}

	if req.Limit <= 0 || req.Limit > 100 {
		req.Limit = 20
	}

	reports, total, err := h.service.ListReports(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed_to_list_reports",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":   reports,
		"total":  total,
		"limit":  req.Limit,
		"offset": req.Offset,
	})
}

// GetReport 获取报告详情
func (h *Handler) GetReport(c *gin.Context) {
	id := c.Param("id")

	report, err := h.service.GetReport(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "report_not_found",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, report)
}

// GenerateReport 生成报告
func (h *Handler) GenerateReport(c *gin.Context) {
	user := c.MustGet("user").(*middleware.UserClaims)

	var req GenerateReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid_request",
			"message": err.Error(),
		})
		return
	}

	reportID, err := h.service.GenerateReport(c.Request.Context(), user.UserID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed_to_generate_report",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"report_id": reportID,
		"message":   "report generation started",
	})
}

// DeleteReport 删除报告
func (h *Handler) DeleteReport(c *gin.Context) {
	id := c.Param("id")

	if err := h.service.DeleteReport(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed_to_delete_report",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "report deleted successfully",
	})
}

// ListScheduledReports 获取定时报告列表
func (h *Handler) ListScheduledReports(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	if limit <= 0 || limit > 100 {
		limit = 20
	}

	reports, total, err := h.service.ListScheduledReports(c.Request.Context(), limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed_to_list_scheduled_reports",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":   reports,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// GetScheduledReport 获取定时报告详情
func (h *Handler) GetScheduledReport(c *gin.Context) {
	id := c.Param("id")

	report, err := h.service.GetScheduledReport(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "scheduled_report_not_found",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, report)
}

// CreateScheduledReport 创建定时报告
func (h *Handler) CreateScheduledReport(c *gin.Context) {
	var req CreateScheduledReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid_request",
			"message": err.Error(),
		})
		return
	}

	report, err := h.service.CreateScheduledReport(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed_to_create_scheduled_report",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, report)
}

// UpdateScheduledReport 更新定时报告
func (h *Handler) UpdateScheduledReport(c *gin.Context) {
	id := c.Param("id")

	var req UpdateScheduledReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid_request",
			"message": err.Error(),
		})
		return
	}

	report, err := h.service.UpdateScheduledReport(c.Request.Context(), id, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed_to_update_scheduled_report",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, report)
}

// DeleteScheduledReport 删除定时报告
func (h *Handler) DeleteScheduledReport(c *gin.Context) {
	id := c.Param("id")

	if err := h.service.DeleteScheduledReport(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed_to_delete_scheduled_report",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "scheduled report deleted successfully",
	})
}

// CompareReports 对比报告
func (h *Handler) CompareReports(c *gin.Context) {
	var req CompareReportsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid_request",
			"message": err.Error(),
		})
		return
	}

	user := c.MustGet("user").(*middleware.UserClaims)

	comparison, err := h.service.CompareReports(c.Request.Context(), user.TenantID, req.ReportIDs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed_to_compare_reports",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, comparison)
}
