package monitor

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/liqcui/cogninexus/pkg/logger"
)

// Handler handles HTTP requests for monitoring
type Handler struct {
	service *Service
	logger  *zap.Logger
}

// NewHandler creates a new monitor handler
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
		logger:  logger.Get().With(zap.String("component", "monitor-handler")),
	}
}

// RegisterRoutes registers monitoring routes
func (h *Handler) RegisterRoutes(r *gin.RouterGroup) {
	// Stats endpoint (Dashboard API compatibility)
	r.GET("/stats", h.GetStats)

	// Metrics endpoints
	metrics := r.Group("/metrics")
	{
		metrics.POST("/query", h.QueryMetrics)
		metrics.GET("/gpu", h.GetGPUMetrics)
		metrics.GET("/system", h.GetSystemMetrics)
		metrics.GET("/service/:name", h.GetServiceMetrics)
	}

	// Alert rules endpoints (unified from monitoring service)
	rules := r.Group("/alert-rules")
	{
		rules.POST("", h.CreateAlertRule)
		rules.GET("", h.ListAlertRules)
		rules.GET("/:id", h.GetAlertRule)
		rules.PUT("/:id", h.UpdateAlertRule)
		rules.PATCH("/:id", h.UpdateAlertRule)
		rules.DELETE("/:id", h.DeleteAlertRule)
	}

	// Alert history endpoints (from monitoring service)
	r.GET("/alert-history", h.GetAlertHistory)

	// Alerts endpoints
	alerts := r.Group("/alerts")
	{
		alerts.GET("", h.ListAlerts)
		alerts.GET("/:id", h.GetAlert)
		alerts.POST("/:id/acknowledge", h.AcknowledgeAlert)
		alerts.GET("/statistics", h.GetAlertStatistics)
	}

	// Export endpoint (from monitoring service)
	r.POST("/export", h.ExportAlertHistory)

	// Notification channels endpoints
	channels := r.Group("/notification-channels")
	{
		channels.POST("", h.CreateNotificationChannel)
		channels.GET("", h.ListNotificationChannels)
		channels.DELETE("/:id", h.DeleteNotificationChannel)
	}

	// Health endpoint
	r.GET("/health", h.GetSystemHealth)
}

// QueryMetrics handles metrics query
func (h *Handler) QueryMetrics(c *gin.Context) {
	var req MetricsQuery
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	results, err := h.service.QueryMetrics(c.Request.Context(), &req)
	if err != nil {
		h.logger.Error("Failed to query metrics", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to query metrics"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"results": results,
	})
}

// GetGPUMetrics handles getting GPU metrics
func (h *Handler) GetGPUMetrics(c *gin.Context) {
	metrics, err := h.service.GetGPUMetrics(c.Request.Context())
	if err != nil {
		h.logger.Error("Failed to get GPU metrics", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get GPU metrics"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"metrics": metrics,
	})
}

// GetSystemMetrics handles getting system metrics
func (h *Handler) GetSystemMetrics(c *gin.Context) {
	metrics, err := h.service.GetSystemMetrics(c.Request.Context())
	if err != nil {
		h.logger.Error("Failed to get system metrics", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get system metrics"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"metrics": metrics,
	})
}

// GetServiceMetrics handles getting service metrics
func (h *Handler) GetServiceMetrics(c *gin.Context) {
	serviceName := c.Param("name")

	metrics, err := h.service.GetServiceMetrics(c.Request.Context(), serviceName)
	if err != nil {
		h.logger.Error("Failed to get service metrics",
			zap.String("service", serviceName),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get service metrics"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"metrics": metrics,
	})
}

// CreateAlertRule handles alert rule creation
func (h *Handler) CreateAlertRule(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	userID := c.GetString("user_id")

	var req CreateAlertRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	rule, err := h.service.CreateAlertRule(c.Request.Context(), tenantID, userID, &req)
	if err != nil {
		h.logger.Error("Failed to create alert rule",
			zap.String("tenant_id", tenantID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create alert rule"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"rule":    rule,
		"message": "Alert rule created successfully",
	})
}

// ListAlertRules handles listing alert rules
func (h *Handler) ListAlertRules(c *gin.Context) {
	tenantID := c.GetString("tenant_id")

	var req ListAlertRulesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	rules, total, err := h.service.ListAlertRules(c.Request.Context(), tenantID, &req)
	if err != nil {
		h.logger.Error("Failed to list alert rules",
			zap.String("tenant_id", tenantID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list alert rules"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"rules":  rules,
		"total":  total,
		"limit":  req.Limit,
		"offset": req.Offset,
	})
}

// GetAlertRule handles getting an alert rule by ID
func (h *Handler) GetAlertRule(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	ruleID := c.Param("id")

	rule, err := h.service.GetAlertRule(c.Request.Context(), ruleID, tenantID)
	if err != nil {
		h.logger.Error("Failed to get alert rule",
			zap.String("rule_id", ruleID),
			zap.Error(err),
		)
		c.JSON(http.StatusNotFound, gin.H{"error": "Alert rule not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"rule": rule,
	})
}

// UpdateAlertRule handles updating an alert rule
func (h *Handler) UpdateAlertRule(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	ruleID := c.Param("id")

	var req struct {
		Enabled bool `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.UpdateAlertRule(c.Request.Context(), ruleID, tenantID, req.Enabled); err != nil {
		h.logger.Error("Failed to update alert rule",
			zap.String("rule_id", ruleID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update alert rule"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Alert rule updated successfully",
	})
}

// DeleteAlertRule handles alert rule deletion
func (h *Handler) DeleteAlertRule(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	ruleID := c.Param("id")

	if err := h.service.DeleteAlertRule(c.Request.Context(), ruleID, tenantID); err != nil {
		h.logger.Error("Failed to delete alert rule",
			zap.String("rule_id", ruleID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete alert rule"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Alert rule deleted successfully",
	})
}

// ListAlerts handles listing alerts
func (h *Handler) ListAlerts(c *gin.Context) {
	tenantID := c.GetString("tenant_id")

	var req ListAlertsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	alerts, total, err := h.service.ListAlerts(c.Request.Context(), tenantID, &req)
	if err != nil {
		h.logger.Error("Failed to list alerts",
			zap.String("tenant_id", tenantID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list alerts"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"alerts": alerts,
		"total":  total,
		"limit":  req.Limit,
		"offset": req.Offset,
	})
}

// GetAlert handles getting an alert by ID
func (h *Handler) GetAlert(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	alertID := c.Param("id")

	alert, err := h.service.GetAlert(c.Request.Context(), alertID, tenantID)
	if err != nil {
		h.logger.Error("Failed to get alert",
			zap.String("alert_id", alertID),
			zap.Error(err),
		)
		c.JSON(http.StatusNotFound, gin.H{"error": "Alert not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"alert": alert,
	})
}

// AcknowledgeAlert handles acknowledging an alert
func (h *Handler) AcknowledgeAlert(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	userID := c.GetString("user_id")
	alertID := c.Param("id")

	if err := h.service.AcknowledgeAlert(c.Request.Context(), alertID, tenantID, userID); err != nil {
		h.logger.Error("Failed to acknowledge alert",
			zap.String("alert_id", alertID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to acknowledge alert"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Alert acknowledged successfully",
	})
}

// GetAlertStatistics handles getting alert statistics
func (h *Handler) GetAlertStatistics(c *gin.Context) {
	tenantID := c.GetString("tenant_id")

	stats, err := h.service.GetAlertStatistics(c.Request.Context(), tenantID)
	if err != nil {
		h.logger.Error("Failed to get alert statistics",
			zap.String("tenant_id", tenantID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get alert statistics"})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// CreateNotificationChannel handles notification channel creation
func (h *Handler) CreateNotificationChannel(c *gin.Context) {
	tenantID := c.GetString("tenant_id")

	var req CreateNotificationChannelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	channel, err := h.service.CreateNotificationChannel(c.Request.Context(), tenantID, &req)
	if err != nil {
		h.logger.Error("Failed to create notification channel",
			zap.String("tenant_id", tenantID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create notification channel"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"channel": channel,
		"message": "Notification channel created successfully",
	})
}

// ListNotificationChannels handles listing notification channels
func (h *Handler) ListNotificationChannels(c *gin.Context) {
	tenantID := c.GetString("tenant_id")

	channels, err := h.service.ListNotificationChannels(c.Request.Context(), tenantID)
	if err != nil {
		h.logger.Error("Failed to list notification channels",
			zap.String("tenant_id", tenantID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list notification channels"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"channels": channels,
	})
}

// DeleteNotificationChannel handles notification channel deletion
func (h *Handler) DeleteNotificationChannel(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	channelID := c.Param("id")

	if err := h.service.DeleteNotificationChannel(c.Request.Context(), channelID, tenantID); err != nil {
		h.logger.Error("Failed to delete notification channel",
			zap.String("channel_id", channelID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete notification channel"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Notification channel deleted successfully",
	})
}

// GetSystemHealth handles getting system health
func (h *Handler) GetSystemHealth(c *gin.Context) {
	// Add timeout to health check
	ctx := c.Request.Context()
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	health, err := h.service.CheckSystemHealth(ctxWithTimeout)
	if err != nil {
		h.logger.Error("Failed to check system health", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check system health"})
		return
	}

	status := http.StatusOK
	if health.Status == "degraded" {
		status = http.StatusMultiStatus
	} else if health.Status == "unhealthy" {
		status = http.StatusServiceUnavailable
	}

	c.JSON(status, health)
}

// GetStats handles getting monitoring statistics (Dashboard API)
func (h *Handler) GetStats(c *gin.Context) {
	stats, err := h.service.GetStats(c.Request.Context())
	if err != nil {
		h.logger.Error("Failed to get stats", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed_to_get_stats",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// GetAlertHistory handles getting alert history with pagination
func (h *Handler) GetAlertHistory(c *gin.Context) {
	var req struct {
		Limit  int `form:"limit"`
		Offset int `form:"offset"`
	}

	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Limit <= 0 || req.Limit > 100 {
		req.Limit = 20
	}

	history, total, err := h.service.GetAlertHistory(c.Request.Context(), req.Limit, req.Offset)
	if err != nil {
		h.logger.Error("Failed to get alert history", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed_to_get_alert_history",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":   history,
		"total":  total,
		"limit":  req.Limit,
		"offset": req.Offset,
	})
}

// ExportAlertHistory handles exporting alert history
func (h *Handler) ExportAlertHistory(c *gin.Context) {
	var req struct {
		Format string `json:"format" binding:"required,oneof=csv json"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid_request",
			"message": err.Error(),
		})
		return
	}

	data, contentType, filename, err := h.service.ExportAlertHistory(c.Request.Context(), req.Format)
	if err != nil {
		h.logger.Error("Failed to export alert history", zap.Error(err))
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
