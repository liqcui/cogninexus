package audit

import (
	"time"
)

// AuditLog represents an audit log entry
type AuditLog struct {
	ID           string    `json:"id"`
	TenantID     string    `json:"tenant_id"`
	UserID       string    `json:"user_id"`
	Username     string    `json:"username"`
	Action       string    `json:"action"`
	ResourceType string    `json:"resource_type"`
	ResourceID   string    `json:"resource_id"`
	ResourceName string    `json:"resource_name"`
	Status       string    `json:"status"` // success, failure
	IPAddress    string    `json:"ip_address"`
	UserAgent    string    `json:"user_agent"`
	Method       string    `json:"method"` // GET, POST, PUT, DELETE
	Path         string    `json:"path"`
	StatusCode   int       `json:"status_code"`
	Duration     int64     `json:"duration"` // milliseconds
	RequestBody  string    `json:"request_body,omitempty"`
	ResponseBody string    `json:"response_body,omitempty"`
	ErrorMessage string    `json:"error_message,omitempty"`
	Metadata     string    `json:"metadata"` // JSON metadata
	CreatedAt    time.Time `json:"created_at"`
}

// AccessLog represents a resource access log
type AccessLog struct {
	ID           string    `json:"id"`
	TenantID     string    `json:"tenant_id"`
	UserID       string    `json:"user_id"`
	ResourceType string    `json:"resource_type"`
	ResourceID   string    `json:"resource_id"`
	AccessType   string    `json:"access_type"` // read, write, execute, delete
	Granted      bool      `json:"granted"`
	Reason       string    `json:"reason,omitempty"`
	IPAddress    string    `json:"ip_address"`
	CreatedAt    time.Time `json:"created_at"`
}

// ComplianceRule represents a compliance rule
type ComplianceRule struct {
	ID          string    `json:"id"`
	TenantID    string    `json:"tenant_id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Category    string    `json:"category"` // security, privacy, data_retention, access_control
	Severity    string    `json:"severity"` // critical, high, medium, low
	RuleType    string    `json:"rule_type"` // policy, threshold, pattern
	Conditions  string    `json:"conditions"` // JSON conditions
	IsActive    bool      `json:"is_active"`
	CreatedBy   string    `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ComplianceViolation represents a compliance violation
type ComplianceViolation struct {
	ID          string    `json:"id"`
	TenantID    string    `json:"tenant_id"`
	RuleID      string    `json:"rule_id"`
	RuleName    string    `json:"rule_name"`
	Severity    string    `json:"severity"`
	ResourceType string   `json:"resource_type"`
	ResourceID  string    `json:"resource_id"`
	Description string    `json:"description"`
	Details     string    `json:"details"` // JSON details
	Status      string    `json:"status"` // open, acknowledged, resolved, ignored
	DetectedAt  time.Time `json:"detected_at"`
	ResolvedAt  *time.Time `json:"resolved_at,omitempty"`
	ResolvedBy  string    `json:"resolved_by,omitempty"`
	Resolution  string    `json:"resolution,omitempty"`
}

// DataRetention represents data retention policy
type DataRetention struct {
	ID           string    `json:"id"`
	TenantID     string    `json:"tenant_id"`
	ResourceType string    `json:"resource_type"`
	RetentionDays int      `json:"retention_days"`
	ArchiveEnabled bool    `json:"archive_enabled"`
	ArchivePath  string    `json:"archive_path,omitempty"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// SecurityEvent represents a security event
type SecurityEvent struct {
	ID          string    `json:"id"`
	TenantID    string    `json:"tenant_id"`
	EventType   string    `json:"event_type"` // login_failure, unauthorized_access, privilege_escalation, data_exfiltration
	Severity    string    `json:"severity"` // critical, high, medium, low
	UserID      string    `json:"user_id,omitempty"`
	IPAddress   string    `json:"ip_address"`
	Description string    `json:"description"`
	Details     string    `json:"details"` // JSON details
	Status      string    `json:"status"` // investigating, resolved, false_positive
	DetectedAt  time.Time `json:"detected_at"`
	ResolvedAt  *time.Time `json:"resolved_at,omitempty"`
}

// ListAuditLogsRequest represents filters for listing audit logs
type ListAuditLogsRequest struct {
	UserID       string    `form:"user_id"`
	Action       string    `form:"action"`
	ResourceType string    `form:"resource_type"`
	ResourceID   string    `form:"resource_id"`
	Status       string    `form:"status"`
	StartDate    time.Time `form:"start_date"`
	EndDate      time.Time `form:"end_date"`
	IPAddress    string    `form:"ip_address"`
	Limit        int       `form:"limit"`
	Offset       int       `form:"offset"`
	SortBy       string    `form:"sort_by"`
	SortOrder    string    `form:"sort_order"`
}

// ListAccessLogsRequest represents filters for listing access logs
type ListAccessLogsRequest struct {
	UserID       string    `form:"user_id"`
	ResourceType string    `form:"resource_type"`
	ResourceID   string    `form:"resource_id"`
	AccessType   string    `form:"access_type"`
	Granted      *bool     `form:"granted"`
	StartDate    time.Time `form:"start_date"`
	EndDate      time.Time `form:"end_date"`
	Limit        int       `form:"limit"`
	Offset       int       `form:"offset"`
	SortBy       string    `form:"sort_by"`
	SortOrder    string    `form:"sort_order"`
}

// CreateComplianceRuleRequest represents a request to create a compliance rule
type CreateComplianceRuleRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	Category    string `json:"category" binding:"required"`
	Severity    string `json:"severity" binding:"required"`
	RuleType    string `json:"rule_type" binding:"required"`
	Conditions  map[string]interface{} `json:"conditions" binding:"required"`
}

// UpdateComplianceRuleRequest represents a request to update a compliance rule
type UpdateComplianceRuleRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Severity    string `json:"severity"`
	Conditions  map[string]interface{} `json:"conditions"`
	IsActive    *bool  `json:"is_active"`
}

// ListComplianceRulesRequest represents filters for listing compliance rules
type ListComplianceRulesRequest struct {
	Category  string `form:"category"`
	Severity  string `form:"severity"`
	IsActive  *bool  `form:"is_active"`
	Limit     int    `form:"limit"`
	Offset    int    `form:"offset"`
	SortBy    string `form:"sort_by"`
	SortOrder string `form:"sort_order"`
}

// ListViolationsRequest represents filters for listing violations
type ListViolationsRequest struct {
	RuleID       string    `form:"rule_id"`
	Severity     string    `form:"severity"`
	ResourceType string    `form:"resource_type"`
	Status       string    `form:"status"`
	StartDate    time.Time `form:"start_date"`
	EndDate      time.Time `form:"end_date"`
	Limit        int       `form:"limit"`
	Offset       int       `form:"offset"`
	SortBy       string    `form:"sort_by"`
	SortOrder    string    `form:"sort_order"`
}

// ResolveViolationRequest represents a request to resolve a violation
type ResolveViolationRequest struct {
	Resolution string `json:"resolution" binding:"required"`
}

// CreateDataRetentionRequest represents a request to create data retention policy
type CreateDataRetentionRequest struct {
	ResourceType   string `json:"resource_type" binding:"required"`
	RetentionDays  int    `json:"retention_days" binding:"required"`
	ArchiveEnabled bool   `json:"archive_enabled"`
	ArchivePath    string `json:"archive_path"`
}

// ListSecurityEventsRequest represents filters for listing security events
type ListSecurityEventsRequest struct {
	EventType  string    `form:"event_type"`
	Severity   string    `form:"severity"`
	Status     string    `form:"status"`
	StartDate  time.Time `form:"start_date"`
	EndDate    time.Time `form:"end_date"`
	Limit      int       `form:"limit"`
	Offset     int       `form:"offset"`
	SortBy     string    `form:"sort_by"`
	SortOrder  string    `form:"sort_order"`
}

// AuditStatistics represents audit statistics
type AuditStatistics struct {
	TenantID            string         `json:"tenant_id"`
	TotalAuditLogs      int64          `json:"total_audit_logs"`
	TotalAccessLogs     int64          `json:"total_access_logs"`
	TotalViolations     int64          `json:"total_violations"`
	OpenViolations      int64          `json:"open_violations"`
	TotalSecurityEvents int64          `json:"total_security_events"`
	ByAction            map[string]int64 `json:"by_action"`
	ByResourceType      map[string]int64 `json:"by_resource_type"`
	ByStatus            map[string]int64 `json:"by_status"`
	BySeverity          map[string]int64 `json:"by_severity"`
	FailureRate         float64        `json:"failure_rate"`
	TopUsers            []UserActivity `json:"top_users"`
}

// UserActivity represents user activity summary
type UserActivity struct {
	UserID    string `json:"user_id"`
	Username  string `json:"username"`
	Actions   int64  `json:"actions"`
	Failures  int64  `json:"failures"`
}

// ComplianceReport represents a compliance report
type ComplianceReport struct {
	TenantID         string                  `json:"tenant_id"`
	StartDate        time.Time               `json:"start_date"`
	EndDate          time.Time               `json:"end_date"`
	TotalRules       int                     `json:"total_rules"`
	ActiveRules      int                     `json:"active_rules"`
	TotalViolations  int                     `json:"total_violations"`
	ByCategory       map[string]int          `json:"by_category"`
	BySeverity       map[string]int          `json:"by_severity"`
	ComplianceScore  float64                 `json:"compliance_score"` // 0-100
	ViolationTrend   []ViolationTrendPoint   `json:"violation_trend"`
	TopViolations    []ComplianceViolation   `json:"top_violations"`
}

// ViolationTrendPoint represents a point in violation trend
type ViolationTrendPoint struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}

// GenerateReportRequest represents a request to generate compliance report
type GenerateReportRequest struct {
	StartDate time.Time `json:"start_date" binding:"required"`
	EndDate   time.Time `json:"end_date" binding:"required"`
}

// ExportAuditLogsRequest represents a request to export audit logs
type ExportAuditLogsRequest struct {
	Format    string    `json:"format" binding:"required"` // json, csv
	StartDate time.Time `json:"start_date" binding:"required"`
	EndDate   time.Time `json:"end_date" binding:"required"`
	Filters   map[string]interface{} `json:"filters"`
}
