package billing

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/liqcui/cogninexus/pkg/logger"
)

// Handler handles HTTP requests for billing
type Handler struct {
	service *Service
	logger  *zap.Logger
}

// NewHandler creates a new billing handler
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
		logger:  logger.Get().With(zap.String("component", "billing-handler")),
	}
}

// RegisterRoutes registers billing routes
func (h *Handler) RegisterRoutes(r *gin.RouterGroup) {
	// Usage records endpoints
	usage := r.Group("/usage")
	{
		usage.POST("", h.RecordUsage)
		usage.GET("", h.ListUsageRecords)
	}

	// Bills endpoints
	bills := r.Group("/bills")
	{
		bills.POST("/generate", h.GenerateBill)
		bills.GET("", h.ListBills)
		bills.GET("/:id", h.GetBill)
		bills.POST("/:id/pay", h.MarkBillAsPaid)
	}

	// Pricing rules endpoints
	pricing := r.Group("/pricing-rules")
	{
		pricing.POST("", h.CreatePricingRule)
	}

	// Cost reports endpoints
	reports := r.Group("/reports")
	{
		reports.GET("/cost", h.GetCostReport)
	}

	// Budgets endpoints
	budgets := r.Group("/budgets")
	{
		budgets.POST("", h.CreateBudget)
		budgets.GET("", h.ListBudgets)
	}

	// Statistics endpoints
	r.GET("/statistics", h.GetBillingStatistics)
}

// RecordUsage handles usage record creation
func (h *Handler) RecordUsage(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	userID := c.GetString("user_id")

	var req CreateUsageRecordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	record, err := h.service.RecordUsage(c.Request.Context(), tenantID, userID, &req)
	if err != nil {
		h.logger.Error("Failed to record usage",
			zap.String("tenant_id", tenantID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to record usage"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"record":  record,
		"message": "Usage recorded successfully",
	})
}

// ListUsageRecords handles listing usage records
func (h *Handler) ListUsageRecords(c *gin.Context) {
	tenantID := c.GetString("tenant_id")

	var req ListUsageRecordsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	records, total, err := h.service.ListUsageRecords(c.Request.Context(), tenantID, &req)
	if err != nil {
		h.logger.Error("Failed to list usage records",
			zap.String("tenant_id", tenantID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list usage records"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"records": records,
		"total":   total,
		"limit":   req.Limit,
		"offset":  req.Offset,
	})
}

// GenerateBill handles bill generation
func (h *Handler) GenerateBill(c *gin.Context) {
	tenantID := c.GetString("tenant_id")

	var req GenerateBillRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	bill, err := h.service.GenerateBill(c.Request.Context(), tenantID, req.BillingMonth)
	if err != nil {
		h.logger.Error("Failed to generate bill",
			zap.String("tenant_id", tenantID),
			zap.String("billing_month", req.BillingMonth),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate bill"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"bill":    bill,
		"message": "Bill generated successfully",
	})
}

// ListBills handles listing bills
func (h *Handler) ListBills(c *gin.Context) {
	tenantID := c.GetString("tenant_id")

	var req ListBillsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	bills, total, err := h.service.ListBills(c.Request.Context(), tenantID, &req)
	if err != nil {
		h.logger.Error("Failed to list bills",
			zap.String("tenant_id", tenantID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list bills"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"bills":  bills,
		"total":  total,
		"limit":  req.Limit,
		"offset": req.Offset,
	})
}

// GetBill handles getting a bill by ID
func (h *Handler) GetBill(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	billID := c.Param("id")

	bill, err := h.service.GetBill(c.Request.Context(), billID, tenantID)
	if err != nil {
		h.logger.Error("Failed to get bill",
			zap.String("bill_id", billID),
			zap.Error(err),
		)
		c.JSON(http.StatusNotFound, gin.H{"error": "Bill not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"bill": bill,
	})
}

// MarkBillAsPaid handles marking a bill as paid
func (h *Handler) MarkBillAsPaid(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	billID := c.Param("id")

	if err := h.service.MarkBillAsPaid(c.Request.Context(), billID, tenantID); err != nil {
		h.logger.Error("Failed to mark bill as paid",
			zap.String("bill_id", billID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to mark bill as paid"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Bill marked as paid successfully",
	})
}

// CreatePricingRule handles pricing rule creation
func (h *Handler) CreatePricingRule(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	userID := c.GetString("user_id")

	var req CreatePricingRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	rule, err := h.service.CreatePricingRule(c.Request.Context(), tenantID, userID, &req)
	if err != nil {
		h.logger.Error("Failed to create pricing rule",
			zap.String("tenant_id", tenantID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create pricing rule"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"rule":    rule,
		"message": "Pricing rule created successfully",
	})
}

// GetCostReport handles getting cost report
func (h *Handler) GetCostReport(c *gin.Context) {
	tenantID := c.GetString("tenant_id")

	var req GetCostReportRequest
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

	report, err := h.service.GetCostReport(c.Request.Context(), tenantID, &req)
	if err != nil {
		h.logger.Error("Failed to get cost report",
			zap.String("tenant_id", tenantID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get cost report"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"report": report,
	})
}

// CreateBudget handles budget creation
func (h *Handler) CreateBudget(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	userID := c.GetString("user_id")

	var req CreateBudgetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	budget, err := h.service.CreateBudget(c.Request.Context(), tenantID, userID, &req)
	if err != nil {
		h.logger.Error("Failed to create budget",
			zap.String("tenant_id", tenantID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create budget"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"budget":  budget,
		"message": "Budget created successfully",
	})
}

// ListBudgets handles listing budgets
func (h *Handler) ListBudgets(c *gin.Context) {
	tenantID := c.GetString("tenant_id")

	budgets, err := h.service.ListBudgets(c.Request.Context(), tenantID)
	if err != nil {
		h.logger.Error("Failed to list budgets",
			zap.String("tenant_id", tenantID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list budgets"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"budgets": budgets,
	})
}

// GetBillingStatistics handles getting billing statistics
func (h *Handler) GetBillingStatistics(c *gin.Context) {
	tenantID := c.GetString("tenant_id")

	stats, err := h.service.GetBillingStatistics(c.Request.Context(), tenantID)
	if err != nil {
		h.logger.Error("Failed to get billing statistics",
			zap.String("tenant_id", tenantID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get billing statistics"})
		return
	}

	c.JSON(http.StatusOK, stats)
}
