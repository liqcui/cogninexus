package monitor

import (
	"time"
)

// MetricType represents the type of metric
type MetricType string

const (
	MetricTypeGauge     MetricType = "gauge"
	MetricTypeCounter   MetricType = "counter"
	MetricTypeHistogram MetricType = "histogram"
)

// Metric represents a time-series metric
type Metric struct {
	Name      string            `json:"name"`
	Type      MetricType        `json:"type"`
	Value     float64           `json:"value"`
	Labels    map[string]string `json:"labels"`
	Timestamp time.Time         `json:"timestamp"`
}

// AlertSeverity represents the severity level of an alert
type AlertSeverity string

const (
	AlertSeverityInfo     AlertSeverity = "info"
	AlertSeverityWarning  AlertSeverity = "warning"
	AlertSeverityError    AlertSeverity = "error"
	AlertSeverityCritical AlertSeverity = "critical"
)

// AlertStatus represents the status of an alert
type AlertStatus string

const (
	AlertStatusFiring   AlertStatus = "firing"
	AlertStatusResolved AlertStatus = "resolved"
	AlertStatusAcked    AlertStatus = "acknowledged"
)

// Alert represents a monitoring alert
type Alert struct {
	ID          string                 `json:"id"`
	RuleID      string                 `json:"rule_id"`
	TenantID    string                 `json:"tenant_id"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Severity    AlertSeverity          `json:"severity"`
	Status      AlertStatus            `json:"status"`
	Labels      map[string]string      `json:"labels"`
	Annotations map[string]string      `json:"annotations"`
	Value       float64                `json:"value"`
	Threshold   float64                `json:"threshold"`
	StartsAt    time.Time              `json:"starts_at"`
	EndsAt      *time.Time             `json:"ends_at,omitempty"`
	AckedAt     *time.Time             `json:"acked_at,omitempty"`
	AckedBy     string                 `json:"acked_by,omitempty"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

// AlertRule defines conditions for triggering alerts
type AlertRule struct {
	ID          string                 `json:"id"`
	TenantID    string                 `json:"tenant_id"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Query       string                 `json:"query"`
	Duration    time.Duration          `json:"duration"`
	Severity    AlertSeverity          `json:"severity"`
	Threshold   float64                `json:"threshold"`
	Comparison  string                 `json:"comparison"` // >, <, >=, <=, ==, !=
	Labels      map[string]string      `json:"labels"`
	Annotations map[string]string      `json:"annotations"`
	Enabled     bool                   `json:"enabled"`
	CreatedBy   string                 `json:"created_by"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

// NotificationChannel represents a channel for alert notifications
type NotificationChannel struct {
	ID       string                 `json:"id"`
	TenantID string                 `json:"tenant_id"`
	Name     string                 `json:"name"`
	Type     string                 `json:"type"` // email, webhook, slack, dingtalk
	Config   map[string]interface{} `json:"config"`
	Enabled  bool                   `json:"enabled"`
}

// GPUMetrics represents GPU-specific metrics
type GPUMetrics struct {
	NodeID              string    `json:"node_id"`
	NodeName            string    `json:"node_name"`
	GPUID               string    `json:"gpu_id"`
	GPUIndex            int       `json:"gpu_index"`
	Utilization         float64   `json:"utilization_percent"`
	MemoryUsed          int64     `json:"memory_used_mb"`
	MemoryTotal         int64     `json:"memory_total_mb"`
	MemoryUtilization   float64   `json:"memory_utilization_percent"`
	Temperature         float64   `json:"temperature_celsius"`
	PowerUsage          float64   `json:"power_usage_watts"`
	PowerLimit          float64   `json:"power_limit_watts"`
	FanSpeed            float64   `json:"fan_speed_percent"`
	ClockSpeed          int       `json:"clock_speed_mhz"`
	ClockSpeedMax       int       `json:"clock_speed_max_mhz"`
	PCIeThroughputTx    float64   `json:"pcie_throughput_tx_mbps"`
	PCIeThroughputRx    float64   `json:"pcie_throughput_rx_mbps"`
	ECCErrors           int64     `json:"ecc_errors"`
	Timestamp           time.Time `json:"timestamp"`
}

// SystemMetrics represents system-level metrics
type SystemMetrics struct {
	CPUUtilization    float64   `json:"cpu_utilization_percent"`
	MemoryUsed        int64     `json:"memory_used_mb"`
	MemoryTotal       int64     `json:"memory_total_mb"`
	MemoryUtilization float64   `json:"memory_utilization_percent"`
	DiskUsed          int64     `json:"disk_used_gb"`
	DiskTotal         int64     `json:"disk_total_gb"`
	DiskUtilization   float64   `json:"disk_utilization_percent"`
	NetworkTx         float64   `json:"network_tx_mbps"`
	NetworkRx         float64   `json:"network_rx_mbps"`
	Timestamp         time.Time `json:"timestamp"`
}

// ServiceMetrics represents service-level metrics
type ServiceMetrics struct {
	ServiceName       string    `json:"service_name"`
	RequestCount      int64     `json:"request_count"`
	ErrorCount        int64     `json:"error_count"`
	ErrorRate         float64   `json:"error_rate_percent"`
	AvgResponseTime   float64   `json:"avg_response_time_ms"`
	P95ResponseTime   float64   `json:"p95_response_time_ms"`
	P99ResponseTime   float64   `json:"p99_response_time_ms"`
	ActiveConnections int       `json:"active_connections"`
	Timestamp         time.Time `json:"timestamp"`
}

// MetricsQuery represents a query for metrics
type MetricsQuery struct {
	Query     string            `json:"query" form:"query"`
	Start     time.Time         `json:"start" form:"start"`
	End       time.Time         `json:"end" form:"end"`
	Step      time.Duration     `json:"step" form:"step"`
	Labels    map[string]string `json:"labels" form:"labels"`
}

// MetricsQueryResult represents the result of a metrics query
type MetricsQueryResult struct {
	Metric map[string]string `json:"metric"`
	Values [][]interface{}   `json:"values"` // [[timestamp, value], ...]
}

// CreateAlertRuleRequest represents a request to create an alert rule
type CreateAlertRuleRequest struct {
	Name        string                 `json:"name" binding:"required"`
	Description string                 `json:"description"`
	Query       string                 `json:"query" binding:"required"`
	Duration    int                    `json:"duration" binding:"required"` // seconds
	Severity    AlertSeverity          `json:"severity" binding:"required"`
	Threshold   float64                `json:"threshold" binding:"required"`
	Comparison  string                 `json:"comparison" binding:"required"`
	Labels      map[string]string      `json:"labels"`
	Annotations map[string]string      `json:"annotations"`
}

// ListAlertsRequest represents filters for listing alerts
type ListAlertsRequest struct {
	Status    string `form:"status"`
	Severity  string `form:"severity"`
	RuleID    string `form:"rule_id"`
	Limit     int    `form:"limit"`
	Offset    int    `form:"offset"`
	SortBy    string `form:"sort_by"`
	SortOrder string `form:"sort_order"`
}

// ListAlertRulesRequest represents filters for listing alert rules
type ListAlertRulesRequest struct {
	Enabled   *bool  `form:"enabled"`
	Severity  string `form:"severity"`
	Limit     int    `form:"limit"`
	Offset    int    `form:"offset"`
	SortBy    string `form:"sort_by"`
	SortOrder string `form:"sort_order"`
}

// CreateNotificationChannelRequest represents a request to create a notification channel
type CreateNotificationChannelRequest struct {
	Name   string                 `json:"name" binding:"required"`
	Type   string                 `json:"type" binding:"required"`
	Config map[string]interface{} `json:"config" binding:"required"`
}

// AlertStatistics represents alert statistics
type AlertStatistics struct {
	TotalAlerts       int64                    `json:"total_alerts"`
	FiringAlerts      int64                    `json:"firing_alerts"`
	ResolvedAlerts    int64                    `json:"resolved_alerts"`
	SeverityBreakdown map[AlertSeverity]int64  `json:"severity_breakdown"`
	RuleBreakdown     map[string]int64         `json:"rule_breakdown"`
}

// HealthStatus represents the health status of a component
type HealthStatus struct {
	Component string    `json:"component"`
	Status    string    `json:"status"` // healthy, degraded, unhealthy
	Message   string    `json:"message,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}

// SystemHealth represents overall system health
type SystemHealth struct {
	Status     string         `json:"status"`
	Components []HealthStatus `json:"components"`
	Timestamp  time.Time      `json:"timestamp"`
}

// Dashboard represents a monitoring dashboard
type Dashboard struct {
	ID          string                   `json:"id"`
	TenantID    string                   `json:"tenant_id"`
	Name        string                   `json:"name"`
	Description string                   `json:"description"`
	Panels      []DashboardPanel         `json:"panels"`
	IsPublic    bool                     `json:"is_public"`
	CreatedBy   string                   `json:"created_by"`
	CreatedAt   time.Time                `json:"created_at"`
	UpdatedAt   time.Time                `json:"updated_at"`
}

// DashboardPanel represents a panel in a dashboard
type DashboardPanel struct {
	ID          string                 `json:"id"`
	Title       string                 `json:"title"`
	Type        string                 `json:"type"` // graph, stat, table, heatmap
	Query       string                 `json:"query"`
	Position    Position               `json:"position"`
	Options     map[string]interface{} `json:"options"`
}

// Position represents the position of a dashboard panel
type Position struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}
