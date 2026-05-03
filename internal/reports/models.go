package reports

import (
	"time"
)

// ReportTemplate 报告模板
type ReportTemplate struct {
	ID          string    `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Description string    `json:"description" db:"description"`
	Category    string    `json:"category" db:"category"` // workflow, gpu, billing
	Type        string    `json:"type" db:"type"`         // performance, summary, detailed
	Content     string    `json:"content" db:"content"`   // JSON template content
	IsActive    bool      `json:"is_active" db:"is_active"`
	CreatedBy   string    `json:"created_by" db:"created_by"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// Report 报告
type Report struct {
	ID         string    `json:"id" db:"id"`
	TemplateID string    `json:"template_id" db:"template_id"`
	Name       string    `json:"name" db:"name"`
	Format     string    `json:"format" db:"format"` // PDF, HTML, CSV
	Status     string    `json:"status" db:"status"` // generating, completed, failed
	FileURL    string    `json:"file_url,omitempty" db:"file_url"`
	FileSize   int64     `json:"file_size,omitempty" db:"file_size"`
	GeneratedBy string   `json:"generated_by" db:"generated_by"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty" db:"completed_at"`
	ErrorMsg   string    `json:"error_msg,omitempty" db:"error_msg"`
}

// ScheduledReport 定时报告
type ScheduledReport struct {
	ID         string     `json:"id" db:"id"`
	Name       string     `json:"name" db:"name"`
	TemplateID string     `json:"template_id" db:"template_id"`
	WorkflowID string     `json:"workflow_id" db:"workflow_id"`
	Frequency  string     `json:"frequency" db:"frequency"` // cron expression
	NextRun    time.Time  `json:"next_run" db:"next_run"`
	Recipients []string   `json:"recipients" db:"recipients"`
	Status     string     `json:"status" db:"status"` // active, paused
	CreatedAt  time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at" db:"updated_at"`
	LastRun    *time.Time `json:"last_run,omitempty" db:"last_run"`
}

// CreateTemplateRequest 创建模板请求
type CreateTemplateRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	Category    string `json:"category" binding:"required,oneof=workflow gpu billing"`
	Type        string `json:"type" binding:"required,oneof=performance summary detailed"`
	Content     string `json:"content" binding:"required"`
}

// UpdateTemplateRequest 更新模板请求
type UpdateTemplateRequest struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
	Category    *string `json:"category"`
	Type        *string `json:"type"`
	Content     *string `json:"content"`
	IsActive    *bool   `json:"is_active"`
}

// GenerateReportRequest 生成报告请求
type GenerateReportRequest struct {
	TemplateID string   `json:"template_id" binding:"required"`
	WorkflowID string   `json:"workflow_id"`
	Format     string   `json:"format" binding:"required,oneof=PDF HTML CSV"`
	Name       string   `json:"name"`
}

// CreateScheduledReportRequest 创建定时报告请求
type CreateScheduledReportRequest struct {
	Name       string   `json:"name" binding:"required"`
	TemplateID string   `json:"template_id" binding:"required"`
	WorkflowID string   `json:"workflow_id"`
	Frequency  string   `json:"frequency" binding:"required"`
	Recipients []string `json:"recipients"`
}

// UpdateScheduledReportRequest 更新定时报告请求
type UpdateScheduledReportRequest struct {
	Name       *string   `json:"name"`
	TemplateID *string   `json:"template_id"`
	WorkflowID *string   `json:"workflow_id"`
	Frequency  *string   `json:"frequency"`
	Recipients *[]string `json:"recipients"`
	Status     *string   `json:"status"`
}

// ListTemplatesRequest 列表查询请求
type ListTemplatesRequest struct {
	Category string `form:"category"`
	Type     string `form:"type"`
	Limit    int    `form:"limit"`
	Offset   int    `form:"offset"`
}

// ListReportsRequest 报告列表查询请求
type ListReportsRequest struct {
	TemplateID string `form:"template_id"`
	Status     string `form:"status"`
	Limit      int    `form:"limit"`
	Offset     int    `form:"offset"`
}

// ReportStats 报告统计
type ReportStats struct {
	TotalReports       int `json:"total_reports"`
	CompletedReports   int `json:"completed_reports"`
	FailedReports      int `json:"failed_reports"`
	ScheduledReports   int `json:"scheduled_reports"`
}

// CompareReportsRequest 对比报告请求
type CompareReportsRequest struct {
	ReportIDs []string `json:"report_ids" binding:"required,min=2,max=5"`
}

// ReportComparison 报告对比结果
type ReportComparison struct {
	Reports      []ReportSummary      `json:"reports"`
	Metrics      []MetricComparison   `json:"metrics"`
	Differences  []string             `json:"differences"`
}

// ReportSummary 报告摘要
type ReportSummary struct {
	ID          string    `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Format      string    `json:"format" db:"format"`
	Status      string    `json:"status" db:"status"`
	FileSize    int64     `json:"file_size" db:"file_size"`
	GeneratedBy string    `json:"generated_by" db:"generated_by"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

// MetricComparison 指标对比
type MetricComparison struct {
	MetricName  string                 `json:"metric_name"`
	Values      map[string]interface{} `json:"values"` // report_id -> value
}
