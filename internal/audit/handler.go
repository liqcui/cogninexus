package audit

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/liqcui/cogninexus/pkg/logger"
)

// Handler handles HTTP requests for audit
type Handler struct {
	service *Service
	logger  *zap.Logger
}

// NewHandler creates a new audit handler
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
		logger:  logger.Get().With(zap.String("component", "audit-handler")),
	}
}

// RegisterRoutes registers audit routes
func (h *Handler) RegisterRoutes(r *gin.RouterGroup) {
	// Audit logs endpoints
	logs := r.Group("/logs")
	{
		logs.GET("", h.ListAuditLogs)
	}

	// Compliance rules endpoints
	rules := r.Group("/compliance-rules")
	{
		rules.POST("", h.CreateComplianceRule)
		rules.GET("", h.ListComplianceRules)
	}

	// Violations endpoints
	violations := r.Group("/violations")
	{
		violations.GET("", h.ListViolations)
	}

	// Reports endpoints
	reports := r.Group("/reports")
	{
		reports.POST("/compliance", h.GenerateComplianceReport)
	}

	// Statistics endpoint
	r.GET("/statistics", h.GetStatistics)
}

// ListAuditLogs handles listing audit logs
func (h *Handler) ListAuditLogs(c *gin.Context) {
	tenantID := c.GetString("tenant_id")

	var req ListAuditLogsRequest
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

	logs, total, err := h.service.ListAuditLogs(c.Request.Context(), tenantID, &req)
	if err != nil {
		h.logger.Error("Failed to list audit logs",
			zap.String("tenant_id", tenantID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list audit logs"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"logs":   logs,
		"total":  total,
		"limit":  req.Limit,
		"offset": req.Offset,
	})
}

// CreateComplianceRule handles compliance rule creation
func (h *Handler) CreateComplianceRule(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	userID := c.GetString("user_id")

	var req CreateComplianceRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	rule, err := h.service.CreateComplianceRule(c.Request.Context(), tenantID, userID, &req)
	if err != nil {
		h.logger.Error("Failed to create compliance rule",
			zap.String("tenant_id", tenantID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create compliance rule"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"rule":    rule,
		"message": "Compliance rule created successfully",
	})
}

// ListComplianceRules handles listing compliance rules
func (h *Handler) ListComplianceRules(c *gin.Context) {
	tenantID := c.GetString("tenant_id")

	var req ListComplianceRulesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	rules, total, err := h.service.ListComplianceRules(c.Request.Context(), tenantID, &req)
	if err != nil {
		h.logger.Error("Failed to list compliance rules",
			zap.String("tenant_id", tenantID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list compliance rules"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"rules":  rules,
		"total":  total,
		"limit":  req.Limit,
		"offset": req.Offset,
	})
}

// ListViolations handles listing compliance violations
func (h *Handler) ListViolations(c *gin.Context) {
	tenantID := c.GetString("tenant_id")

	var req ListViolationsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	violations, total, err := h.service.ListViolations(c.Request.Context(), tenantID, &req)
	if err != nil {
		h.logger.Error("Failed to list violations",
			zap.String("tenant_id", tenantID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list violations"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"violations": violations,
		"total":      total,
		"limit":      req.Limit,
		"offset":     req.Offset,
	})
}

// GenerateComplianceReport handles compliance report generation
func (h *Handler) GenerateComplianceReport(c *gin.Context) {
	tenantID := c.GetString("tenant_id")

	var req GenerateReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	report, err := h.service.GenerateComplianceReport(c.Request.Context(), tenantID, &req)
	if err != nil {
		h.logger.Error("Failed to generate compliance report",
			zap.String("tenant_id", tenantID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate compliance report"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"report": report,
	})
}

// GetStatistics handles getting audit statistics
func (h *Handler) GetStatistics(c *gin.Context) {
	tenantID := c.GetString("tenant_id")

	stats, err := h.service.GetStatistics(c.Request.Context(), tenantID)
	if err != nil {
		h.logger.Error("Failed to get statistics",
			zap.String("tenant_id", tenantID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get statistics"})
		return
	}

	c.JSON(http.StatusOK, stats)
}
