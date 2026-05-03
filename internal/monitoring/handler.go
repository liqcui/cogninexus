package monitoring

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/liqcui/cogninexus/pkg/errors"
)

// Handler 监控告警处理器
type Handler struct {
	service *Service
}

// NewHandler 创建监控告警处理器
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

// RegisterRoutes 注册路由
func (h *Handler) RegisterRoutes(r *gin.RouterGroup) {
	monitoring := r.Group("/monitoring")
	{
		// 监控统计
		monitoring.GET("/stats", h.GetStats)

		// 告警规则
		monitoring.GET("/alert-rules", h.GetAlertRules)
		monitoring.POST("/alert-rules", h.CreateAlertRule)
		monitoring.PUT("/alert-rules/:id", h.UpdateAlertRule)
		monitoring.DELETE("/alert-rules/:id", h.DeleteAlertRule)

		// 告警历史
		monitoring.GET("/alert-history", h.GetAlertHistory)
		monitoring.POST("/alert-history/export", h.ExportAlertHistory)
	}
}

// GetStats 获取监控统计
// @Summary 获取监控统计
// @Tags Monitoring
// @Produce json
// @Success 200 {object} MonitoringStats
// @Router /api/v1/monitoring/stats [get]
func (h *Handler) GetStats(c *gin.Context) {
	stats, err := h.service.GetStats(c.Request.Context())
	if err != nil {
		errors.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, stats)
}

// GetAlertRules 获取告警规则列表
// @Summary 获取告警规则列表
// @Tags Monitoring
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Router /api/v1/monitoring/alert-rules [get]
func (h *Handler) GetAlertRules(c *gin.Context) {
	rules, err := h.service.GetAlertRules(c.Request.Context())
	if err != nil {
		errors.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"rules": rules,
		"total": len(rules),
	})
}

// CreateAlertRule 创建告警规则
// @Summary 创建告警规则
// @Tags Monitoring
// @Accept json
// @Produce json
// @Param request body CreateAlertRuleRequest true "告警规则"
// @Success 201 {object} AlertRule
// @Router /api/v1/monitoring/alert-rules [post]
func (h *Handler) CreateAlertRule(c *gin.Context) {
	var req CreateAlertRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		errors.HandleError(c, errors.NewValidationError("invalid request body", err))
		return
	}

	rule, err := h.service.CreateAlertRule(c.Request.Context(), &req)
	if err != nil {
		errors.HandleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, rule)
}

// UpdateAlertRule 更新告警规则
// @Summary 更新告警规则
// @Tags Monitoring
// @Accept json
// @Produce json
// @Param id path string true "规则ID"
// @Param request body UpdateAlertRuleRequest true "告警规则"
// @Success 200 {object} AlertRule
// @Router /api/v1/monitoring/alert-rules/{id} [put]
func (h *Handler) UpdateAlertRule(c *gin.Context) {
	id := c.Param("id")

	var req UpdateAlertRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		errors.HandleError(c, errors.NewValidationError("invalid request body", err))
		return
	}

	rule, err := h.service.UpdateAlertRule(c.Request.Context(), id, &req)
	if err != nil {
		errors.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, rule)
}

// DeleteAlertRule 删除告警规则
// @Summary 删除告警规则
// @Tags Monitoring
// @Param id path string true "规则ID"
// @Success 204
// @Router /api/v1/monitoring/alert-rules/{id} [delete]
func (h *Handler) DeleteAlertRule(c *gin.Context) {
	id := c.Param("id")

	if err := h.service.DeleteAlertRule(c.Request.Context(), id); err != nil {
		errors.HandleError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

// GetAlertHistory 获取告警历史
// @Summary 获取告警历史
// @Tags Monitoring
// @Produce json
// @Param limit query int false "每页数量" default(100)
// @Param offset query int false "偏移量" default(0)
// @Success 200 {object} map[string]interface{}
// @Router /api/v1/monitoring/alert-history [get]
func (h *Handler) GetAlertHistory(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	history, total, err := h.service.GetAlertHistory(c.Request.Context(), limit, offset)
	if err != nil {
		errors.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"history": history,
		"total":   total,
		"limit":   limit,
		"offset":  offset,
	})
}

// ExportAlertHistory 导出告警历史
// @Summary 导出告警历史
// @Tags Monitoring
// @Produce text/csv,application/json
// @Param format query string false "导出格式" Enums(csv, json) default(csv)
// @Success 200 {file} file
// @Router /api/v1/monitoring/alert-history/export [post]
func (h *Handler) ExportAlertHistory(c *gin.Context) {
	format := c.DefaultQuery("format", "csv")

	data, contentType, filename, err := h.service.ExportAlertHistory(c.Request.Context(), format)
	if err != nil {
		errors.HandleError(c, err)
		return
	}

	c.Header("Content-Type", contentType)
	c.Header("Content-Disposition", "attachment; filename="+filename)
	c.Data(http.StatusOK, contentType, data)
}
