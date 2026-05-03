package billing

import (
	"time"
)

// DashboardStats 计费统计信息（仪表盘用）
type DashboardStats struct {
	MonthlyTotal    float64 `json:"monthly_total"`
	DailyAverage    float64 `json:"daily_average"`
	ActiveResources int     `json:"active_resources"`
	CostTrend       string  `json:"cost_trend"` // up, down, stable
}

// TrendPoint 计费趋势数据点
type TrendPoint struct {
	Month string  `json:"month"`
	Cost  float64 `json:"cost"`
}

// DashboardResource 计费资源（仪表盘用）
type DashboardResource struct {
	ID            int       `json:"id" db:"id"`
	TenantID      string    `json:"tenant_id" db:"tenant_id"`
	ResourceType  string    `json:"resource_type" db:"resource_type"` // gpu, storage, network
	ResourceName  string    `json:"resource_name" db:"resource_name"`
	UsageAmount   string    `json:"usage_amount" db:"usage_amount"`
	Cost          float64   `json:"cost" db:"cost"`
	BillingPeriod string    `json:"billing_period" db:"billing_period"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
}

// OptimizationSuggestion 成本优化建议
type OptimizationSuggestion struct {
	ID              int        `json:"id" db:"id"`
	TenantID        string     `json:"tenant_id" db:"tenant_id"`
	SuggestionType  string     `json:"type" db:"suggestion_type"` // saving, warning, info
	Title           string     `json:"title" db:"title"`
	Description     string     `json:"description" db:"description"`
	Impact          string     `json:"impact" db:"impact"` // high, medium, low
	PotentialSaving float64    `json:"potential_saving" db:"potential_saving"`
	Status          string     `json:"status" db:"status"` // active, applied, dismissed
	CreatedAt       time.Time  `json:"created_at" db:"created_at"`
	AppliedAt       *time.Time `json:"applied_at,omitempty" db:"applied_at"`
}

// ExportRequest 导出请求
type ExportRequest struct {
	Format      string `json:"format" binding:"required,oneof=csv json"`
	StartPeriod string `json:"start_period" binding:"required"` // YYYY-MM
	EndPeriod   string `json:"end_period" binding:"required"`   // YYYY-MM
}

// ApplyOptimizationRequest 应用优化建议请求
type ApplyOptimizationRequest struct {
	SuggestionID int    `json:"suggestion_id" binding:"required"`
	Action       string `json:"action" binding:"required,oneof=apply dismiss"`
}
