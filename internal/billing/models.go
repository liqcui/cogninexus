package billing

import (
	"time"
)

// ResourceType represents the type of billable resource
type ResourceType string

const (
	ResourceTypeGPU       ResourceType = "gpu"
	ResourceTypeGPUMemory ResourceType = "gpu_memory"
	ResourceTypeStorage   ResourceType = "storage"
	ResourceTypeCPU       ResourceType = "cpu"
	ResourceTypeMemory    ResourceType = "memory"
	ResourceTypeNetwork   ResourceType = "network"
)

// UsageRecord represents a resource usage record
type UsageRecord struct {
	ID           string       `json:"id"`
	TenantID     string       `json:"tenant_id"`
	UserID       string       `json:"user_id"`
	ResourceType ResourceType `json:"resource_type"`
	ResourceID   string       `json:"resource_id"`
	ResourceName string       `json:"resource_name"`
	Quantity     float64      `json:"quantity"` // Hours for GPU, GB for storage, etc.
	Unit         string       `json:"unit"`
	UnitPrice    float64      `json:"unit_price"`
	TotalCost    float64      `json:"total_cost"`
	StartTime    time.Time    `json:"start_time"`
	EndTime      time.Time    `json:"end_time"`
	Metadata     string       `json:"metadata"` // JSON metadata
	CreatedAt    time.Time    `json:"created_at"`
}

// BillingCycle represents a billing cycle (monthly)
type BillingCycle struct {
	TenantID  string    `json:"tenant_id"`
	Year      int       `json:"year"`
	Month     int       `json:"month"`
	StartDate time.Time `json:"start_date"`
	EndDate   time.Time `json:"end_date"`
}

// Bill represents a monthly bill
type Bill struct {
	ID              string            `json:"id"`
	TenantID        string            `json:"tenant_id"`
	BillingMonth    string            `json:"billing_month"` // YYYY-MM format
	StartDate       time.Time         `json:"start_date"`
	EndDate         time.Time         `json:"end_date"`
	TotalCost       float64           `json:"total_cost"`
	GPUCost         float64           `json:"gpu_cost"`
	StorageCost     float64           `json:"storage_cost"`
	NetworkCost     float64           `json:"network_cost"`
	OtherCost       float64           `json:"other_cost"`
	Status          BillStatus        `json:"status"`
	DueDate         time.Time         `json:"due_date"`
	PaidAt          *time.Time        `json:"paid_at,omitempty"`
	CostBreakdown   map[string]float64 `json:"cost_breakdown"`
	UsageRecordCount int              `json:"usage_record_count"`
	CreatedAt       time.Time         `json:"created_at"`
	UpdatedAt       time.Time         `json:"updated_at"`
}

// BillStatus represents the status of a bill
type BillStatus string

const (
	BillStatusPending  BillStatus = "pending"
	BillStatusDue      BillStatus = "due"
	BillStatusPaid     BillStatus = "paid"
	BillStatusOverdue  BillStatus = "overdue"
	BillStatusCanceled BillStatus = "canceled"
)

// PricingRule represents a pricing rule for resources
type PricingRule struct {
	ID           string       `json:"id"`
	TenantID     string       `json:"tenant_id"` // Empty for global rules
	ResourceType ResourceType `json:"resource_type"`
	Name         string       `json:"name"`
	Description  string       `json:"description"`
	UnitPrice    float64      `json:"unit_price"`
	Unit         string       `json:"unit"` // hour, GB, GB-month, etc.
	Currency     string       `json:"currency"`
	Conditions   string       `json:"conditions"` // JSON conditions
	Priority     int          `json:"priority"`
	ValidFrom    time.Time    `json:"valid_from"`
	ValidUntil   *time.Time   `json:"valid_until,omitempty"`
	IsActive     bool         `json:"is_active"`
	CreatedAt    time.Time    `json:"created_at"`
	UpdatedAt    time.Time    `json:"updated_at"`
}

// CostReport represents a cost analysis report
type CostReport struct {
	TenantID      string                       `json:"tenant_id"`
	StartDate     time.Time                    `json:"start_date"`
	EndDate       time.Time                    `json:"end_date"`
	TotalCost     float64                      `json:"total_cost"`
	ByResourceType map[ResourceType]float64    `json:"by_resource_type"`
	ByUser        map[string]float64           `json:"by_user"`
	ByProject     map[string]float64           `json:"by_project"`
	DailyCost     []DailyCost                  `json:"daily_cost"`
	TopResources  []ResourceCost               `json:"top_resources"`
}

// DailyCost represents cost for a single day
type DailyCost struct {
	Date time.Time `json:"date"`
	Cost float64   `json:"cost"`
}

// ResourceCost represents cost for a specific resource
type ResourceCost struct {
	ResourceID   string  `json:"resource_id"`
	ResourceName string  `json:"resource_name"`
	ResourceType string  `json:"resource_type"`
	Cost         float64 `json:"cost"`
	Usage        float64 `json:"usage"`
}

// Budget represents a spending budget
type Budget struct {
	ID          string     `json:"id"`
	TenantID    string     `json:"tenant_id"`
	Name        string     `json:"name"`
	Amount      float64    `json:"amount"`
	Period      string     `json:"period"` // monthly, quarterly, yearly
	StartDate   time.Time  `json:"start_date"`
	EndDate     *time.Time `json:"end_date,omitempty"`
	AlertAt     float64    `json:"alert_at"` // Alert when reaching this percentage
	CurrentSpent float64   `json:"current_spent"`
	IsActive    bool       `json:"is_active"`
	CreatedBy   string     `json:"created_by"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// CreateUsageRecordRequest represents a request to create a usage record
type CreateUsageRecordRequest struct {
	ResourceType ResourceType `json:"resource_type" binding:"required"`
	ResourceID   string       `json:"resource_id" binding:"required"`
	ResourceName string       `json:"resource_name"`
	Quantity     float64      `json:"quantity" binding:"required"`
	Unit         string       `json:"unit" binding:"required"`
	StartTime    time.Time    `json:"start_time" binding:"required"`
	EndTime      time.Time    `json:"end_time" binding:"required"`
	Metadata     string       `json:"metadata"`
}

// ListUsageRecordsRequest represents filters for listing usage records
type ListUsageRecordsRequest struct {
	ResourceType string    `form:"resource_type"`
	ResourceID   string    `form:"resource_id"`
	UserID       string    `form:"user_id"`
	StartDate    time.Time `form:"start_date"`
	EndDate      time.Time `form:"end_date"`
	Limit        int       `form:"limit"`
	Offset       int       `form:"offset"`
	SortBy       string    `form:"sort_by"`
	SortOrder    string    `form:"sort_order"`
}

// GenerateBillRequest represents a request to generate a bill
type GenerateBillRequest struct {
	BillingMonth string `json:"billing_month" binding:"required"` // YYYY-MM
}

// ListBillsRequest represents filters for listing bills
type ListBillsRequest struct {
	Status    string `form:"status"`
	Year      int    `form:"year"`
	Month     int    `form:"month"`
	Limit     int    `form:"limit"`
	Offset    int    `form:"offset"`
	SortBy    string `form:"sort_by"`
	SortOrder string `form:"sort_order"`
}

// CreatePricingRuleRequest represents a request to create a pricing rule
type CreatePricingRuleRequest struct {
	ResourceType ResourceType `json:"resource_type" binding:"required"`
	Name         string       `json:"name" binding:"required"`
	Description  string       `json:"description"`
	UnitPrice    float64      `json:"unit_price" binding:"required"`
	Unit         string       `json:"unit" binding:"required"`
	Currency     string       `json:"currency"`
	Conditions   string       `json:"conditions"`
	ValidFrom    time.Time    `json:"valid_from"`
	ValidUntil   *time.Time   `json:"valid_until"`
}

// GetCostReportRequest represents a request for cost report
type GetCostReportRequest struct {
	StartDate time.Time `form:"start_date" binding:"required"`
	EndDate   time.Time `form:"end_date" binding:"required"`
	GroupBy   string    `form:"group_by"` // resource_type, user, project, day
}

// CreateBudgetRequest represents a request to create a budget
type CreateBudgetRequest struct {
	Name      string     `json:"name" binding:"required"`
	Amount    float64    `json:"amount" binding:"required"`
	Period    string     `json:"period" binding:"required"`
	StartDate time.Time  `json:"start_date" binding:"required"`
	EndDate   *time.Time `json:"end_date"`
	AlertAt   float64    `json:"alert_at"` // Default 80%
}

// BillingStatistics represents billing statistics
type BillingStatistics struct {
	TenantID           string             `json:"tenant_id"`
	CurrentMonthCost   float64            `json:"current_month_cost"`
	LastMonthCost      float64            `json:"last_month_cost"`
	YearToDateCost     float64            `json:"year_to_date_cost"`
	TotalUnpaid        float64            `json:"total_unpaid"`
	UnpaidBillCount    int                `json:"unpaid_bill_count"`
	AverageMonthlyCost float64            `json:"average_monthly_cost"`
	CostTrend          []MonthlyCost      `json:"cost_trend"`
}

// MonthlyCost represents cost for a month
type MonthlyCost struct {
	Month string  `json:"month"` // YYYY-MM
	Cost  float64 `json:"cost"`
}

// PaymentRecord represents a payment record
type PaymentRecord struct {
	ID            string     `json:"id"`
	BillID        string     `json:"bill_id"`
	TenantID      string     `json:"tenant_id"`
	Amount        float64    `json:"amount"`
	PaymentMethod string     `json:"payment_method"`
	TransactionID string     `json:"transaction_id"`
	Status        string     `json:"status"`
	PaidAt        time.Time  `json:"paid_at"`
	CreatedAt     time.Time  `json:"created_at"`
}
