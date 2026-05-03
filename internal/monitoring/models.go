package monitoring

import "time"

// MonitoringStats 监控统计
type MonitoringStats struct {
	SystemAvailability float64 `json:"system_availability"`
	GPUUtilization     float64 `json:"gpu_utilization"`
	AlertsCount        int     `json:"alerts_count"`
	AvgResponseTime    int     `json:"avg_response_time"`
}

// AlertRule 告警规则
type AlertRule struct {
	ID             string    `json:"id" db:"id"`
	Name           string    `json:"name" db:"name"`
	Metric         string    `json:"metric" db:"metric"`
	Condition      string    `json:"condition" db:"condition"`
	Threshold      float64   `json:"threshold" db:"threshold"`
	Severity       string    `json:"severity" db:"severity"`
	Enabled        bool      `json:"enabled" db:"enabled"`
	NotifyChannels []string  `json:"notify_channels" db:"notify_channels"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time `json:"updated_at" db:"updated_at"`
}

// AlertHistory 告警历史
type AlertHistory struct {
	ID              string     `json:"id" db:"id"`
	RuleID          string     `json:"rule_id" db:"rule_id"`
	RuleName        string     `json:"rule_name" db:"rule_name"`
	Severity        string     `json:"severity" db:"severity"`
	Message         string     `json:"message" db:"message"`
	Status          string     `json:"status" db:"status"` // active, acknowledged, resolved
	AcknowledgedBy  *string    `json:"acknowledged_by,omitempty" db:"acknowledged_by"`
	Timestamp       time.Time  `json:"timestamp" db:"timestamp"`
	ResolvedAt      *time.Time `json:"resolved_at,omitempty" db:"resolved_at"`
}

// CreateAlertRuleRequest 创建告警规则请求
type CreateAlertRuleRequest struct {
	Name           string   `json:"name" binding:"required"`
	Metric         string   `json:"metric" binding:"required"`
	Condition      string   `json:"condition" binding:"required,oneof=> < >= <="`
	Threshold      float64  `json:"threshold" binding:"required"`
	Severity       string   `json:"severity" binding:"required,oneof=critical warning info"`
	Enabled        bool     `json:"enabled"`
	NotifyChannels []string `json:"notify_channels" binding:"required,min=1"`
}

// UpdateAlertRuleRequest 更新告警规则请求
type UpdateAlertRuleRequest struct {
	Name           *string   `json:"name,omitempty"`
	Metric         *string   `json:"metric,omitempty"`
	Condition      *string   `json:"condition,omitempty"`
	Threshold      *float64  `json:"threshold,omitempty"`
	Severity       *string   `json:"severity,omitempty"`
	Enabled        *bool     `json:"enabled,omitempty"`
	NotifyChannels *[]string `json:"notify_channels,omitempty"`
}
