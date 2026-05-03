package monitor

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"go.uber.org/zap"

	"github.com/liqcui/cogninexus/pkg/logger"
)

// Service handles monitoring business logic
type Service struct {
	repo      *Repository
	collector *MetricsCollector
	notifier  *Notifier
	logger    *zap.Logger
}

// NewService creates a new monitoring service
func NewService(db *sql.DB, collector *MetricsCollector, notifier *Notifier) *Service {
	return &Service{
		repo:      NewRepository(db),
		collector: collector,
		notifier:  notifier,
		logger:    logger.Get().With(zap.String("component", "monitor-service")),
	}
}

// QueryMetrics executes a metrics query
func (s *Service) QueryMetrics(ctx context.Context, req *MetricsQuery) ([]MetricsQueryResult, error) {
	if req.End.IsZero() {
		// Instant query
		return s.collector.Query(ctx, req.Query)
	}

	// Range query
	step := req.Step
	if step == 0 {
		step = 15 * time.Second // Default step
	}

	return s.collector.QueryRange(ctx, req.Query, req.Start, req.End, step)
}

// GetGPUMetrics retrieves current GPU metrics
func (s *Service) GetGPUMetrics(ctx context.Context) ([]*GPUMetrics, error) {
	return s.collector.GetGPUMetrics(ctx)
}

// GetSystemMetrics retrieves current system metrics
func (s *Service) GetSystemMetrics(ctx context.Context) (*SystemMetrics, error) {
	return s.collector.GetSystemMetrics(ctx)
}

// GetServiceMetrics retrieves service-level metrics
func (s *Service) GetServiceMetrics(ctx context.Context, serviceName string) (*ServiceMetrics, error) {
	return s.collector.GetServiceMetrics(ctx, serviceName)
}

// CreateAlertRule creates a new alert rule
func (s *Service) CreateAlertRule(ctx context.Context, tenantID, userID string, req *CreateAlertRuleRequest) (*AlertRule, error) {
	s.logger.Info("Creating alert rule",
		zap.String("name", req.Name),
		zap.String("tenant_id", tenantID),
	)

	rule := &AlertRule{
		TenantID:    tenantID,
		Name:        req.Name,
		Description: req.Description,
		Query:       req.Query,
		Duration:    time.Duration(req.Duration) * time.Second,
		Severity:    req.Severity,
		Threshold:   req.Threshold,
		Comparison:  req.Comparison,
		Labels:      req.Labels,
		Annotations: req.Annotations,
		CreatedBy:   userID,
	}

	if err := s.repo.CreateAlertRule(ctx, rule); err != nil {
		return nil, fmt.Errorf("failed to create alert rule: %w", err)
	}

	return rule, nil
}

// GetAlertRule retrieves an alert rule by ID
func (s *Service) GetAlertRule(ctx context.Context, id, tenantID string) (*AlertRule, error) {
	return s.repo.GetAlertRule(ctx, id, tenantID)
}

// ListAlertRules lists alert rules with filters
func (s *Service) ListAlertRules(ctx context.Context, tenantID string, req *ListAlertRulesRequest) ([]*AlertRule, int, error) {
	return s.repo.ListAlertRules(ctx, tenantID, req)
}

// UpdateAlertRule updates an alert rule
func (s *Service) UpdateAlertRule(ctx context.Context, id, tenantID string, enabled bool) error {
	// Verify ownership
	rule, err := s.repo.GetAlertRule(ctx, id, tenantID)
	if err != nil {
		return err
	}

	if rule.TenantID != tenantID {
		return fmt.Errorf("unauthorized")
	}

	return s.repo.UpdateAlertRule(ctx, id, enabled)
}

// DeleteAlertRule deletes an alert rule
func (s *Service) DeleteAlertRule(ctx context.Context, id, tenantID string) error {
	return s.repo.DeleteAlertRule(ctx, id, tenantID)
}

// ListAlerts lists alerts with filters
func (s *Service) ListAlerts(ctx context.Context, tenantID string, req *ListAlertsRequest) ([]*Alert, int, error) {
	return s.repo.ListAlerts(ctx, tenantID, req)
}

// GetAlert retrieves an alert by ID
func (s *Service) GetAlert(ctx context.Context, id, tenantID string) (*Alert, error) {
	return s.repo.GetAlert(ctx, id, tenantID)
}

// AcknowledgeAlert acknowledges an alert
func (s *Service) AcknowledgeAlert(ctx context.Context, id, tenantID, userID string) error {
	// Verify ownership
	alert, err := s.repo.GetAlert(ctx, id, tenantID)
	if err != nil {
		return err
	}

	if alert.TenantID != tenantID {
		return fmt.Errorf("unauthorized")
	}

	return s.repo.AcknowledgeAlert(ctx, id, userID)
}

// GetAlertStatistics retrieves alert statistics
func (s *Service) GetAlertStatistics(ctx context.Context, tenantID string) (*AlertStatistics, error) {
	return s.repo.GetAlertStatistics(ctx, tenantID)
}

// CreateNotificationChannel creates a new notification channel
func (s *Service) CreateNotificationChannel(ctx context.Context, tenantID string, req *CreateNotificationChannelRequest) (*NotificationChannel, error) {
	s.logger.Info("Creating notification channel",
		zap.String("name", req.Name),
		zap.String("type", req.Type),
	)

	channel := &NotificationChannel{
		TenantID: tenantID,
		Name:     req.Name,
		Type:     req.Type,
		Config:   req.Config,
	}

	if err := s.repo.CreateNotificationChannel(ctx, channel); err != nil {
		return nil, fmt.Errorf("failed to create notification channel: %w", err)
	}

	return channel, nil
}

// ListNotificationChannels lists notification channels
func (s *Service) ListNotificationChannels(ctx context.Context, tenantID string) ([]*NotificationChannel, error) {
	return s.repo.ListNotificationChannels(ctx, tenantID)
}

// DeleteNotificationChannel deletes a notification channel
func (s *Service) DeleteNotificationChannel(ctx context.Context, id, tenantID string) error {
	return s.repo.DeleteNotificationChannel(ctx, id, tenantID)
}

// CheckSystemHealth checks the health of all system components
func (s *Service) CheckSystemHealth(ctx context.Context) (*SystemHealth, error) {
	health := &SystemHealth{
		Status:     "healthy",
		Components: []HealthStatus{},
		Timestamp:  time.Now(),
	}

	// Check Prometheus connectivity
	promHealth := s.checkPrometheusHealth(ctx)
	health.Components = append(health.Components, promHealth)
	if promHealth.Status != "healthy" {
		health.Status = "degraded"
	}

	// Check database connectivity
	dbHealth := s.checkDatabaseHealth(ctx)
	health.Components = append(health.Components, dbHealth)
	if dbHealth.Status != "healthy" {
		health.Status = "degraded"
	}

	// Overall status
	unhealthyCount := 0
	for _, comp := range health.Components {
		if comp.Status == "unhealthy" {
			unhealthyCount++
		}
	}

	if unhealthyCount > 0 {
		if unhealthyCount == len(health.Components) {
			health.Status = "unhealthy"
		} else {
			health.Status = "degraded"
		}
	}

	return health, nil
}

// checkPrometheusHealth checks Prometheus connectivity
func (s *Service) checkPrometheusHealth(ctx context.Context) HealthStatus {
	status := HealthStatus{
		Component: "prometheus",
		Timestamp: time.Now(),
	}

	// Try a simple query
	_, err := s.collector.Query(ctx, "up")
	if err != nil {
		status.Status = "unhealthy"
		status.Message = fmt.Sprintf("Prometheus query failed: %v", err)
	} else {
		status.Status = "healthy"
		status.Message = "Prometheus is accessible"
	}

	return status
}

// checkDatabaseHealth checks database connectivity
func (s *Service) checkDatabaseHealth(ctx context.Context) HealthStatus {
	status := HealthStatus{
		Component: "database",
		Timestamp: time.Now(),
	}

	// Try a simple query
	_, err := s.repo.GetAlertStatistics(ctx, "health-check")
	if err != nil && err.Error() != "alert not found" {
		status.Status = "unhealthy"
		status.Message = fmt.Sprintf("Database query failed: %v", err)
	} else {
		status.Status = "healthy"
		status.Message = "Database is accessible"
	}

	return status
}

// EvaluateAlertRules evaluates all enabled alert rules
func (s *Service) EvaluateAlertRules(ctx context.Context) error {
	s.logger.Debug("Evaluating alert rules")

	// This would typically query all enabled rules across tenants
	// For simplicity, we'll implement a basic version

	// TODO: Implement bulk rule evaluation
	// 1. Query all enabled rules
	// 2. Evaluate each rule against current metrics
	// 3. Create/update alerts based on evaluation
	// 4. Send notifications for new/resolved alerts

	return nil
}

// StartAlertEvaluationLoop starts a background loop to evaluate alert rules
func (s *Service) StartAlertEvaluationLoop(ctx context.Context, interval time.Duration) {
	s.logger.Info("Starting alert evaluation loop",
		zap.Duration("interval", interval),
	)

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			s.logger.Info("Stopping alert evaluation loop")
			return
		case <-ticker.C:
			if err := s.evaluateAllRules(ctx); err != nil {
				s.logger.Error("Alert evaluation failed", zap.Error(err))
			}
		}
	}
}

// evaluateAllRules evaluates all enabled alert rules
func (s *Service) evaluateAllRules(ctx context.Context) error {
	s.logger.Debug("Evaluating all alert rules")

	// TODO: Implement actual rule evaluation
	// This would query all tenants' enabled rules and evaluate them

	return nil
}

// GetStats retrieves monitoring statistics for dashboard
func (s *Service) GetStats(ctx context.Context) (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// Get system health
	health, err := s.CheckSystemHealth(ctx)
	if err != nil {
		s.logger.Error("Failed to get system health", zap.Error(err))
	} else {
		stats["system_health"] = health
	}

	// Get alert statistics for a default tenant (simplified for now)
	// In production, this would aggregate across all tenants or use tenant from context
	alertStats, err := s.repo.GetAlertStatistics(ctx, "system")
	if err != nil {
		s.logger.Debug("No alert statistics available", zap.Error(err))
		stats["alerts"] = map[string]int{
			"total":    0,
			"firing":   0,
			"resolved": 0,
		}
	} else {
		stats["alerts"] = alertStats
	}

	return stats, nil
}

// GetAlertHistory retrieves alert history with pagination
func (s *Service) GetAlertHistory(ctx context.Context, limit, offset int) ([]*Alert, int, error) {
	// For now, return empty list
	// In production, this would query the database for historical alerts
	return []*Alert{}, 0, nil
}

// ExportAlertHistory exports alert history in the specified format
func (s *Service) ExportAlertHistory(ctx context.Context, format string) ([]byte, string, string, error) {
	// Get alert history
	alerts, _, err := s.GetAlertHistory(ctx, 1000, 0)
	if err != nil {
		return nil, "", "", fmt.Errorf("failed to get alert history: %w", err)
	}

	switch format {
	case "csv":
		return exportAlertsToCSV(alerts), "text/csv", "alert_history.csv", nil
	case "json":
		return exportAlertsToJSON(alerts), "application/json", "alert_history.json", nil
	default:
		return nil, "", "", fmt.Errorf("unsupported export format: %s", format)
	}
}

// Helper functions for export
func exportAlertsToCSV(alerts []*Alert) []byte {
	csv := "ID,Name,Severity,Status,Created At\n"
	for _, alert := range alerts {
		csv += fmt.Sprintf("%s,%s,%s,%s,%s\n",
			alert.ID,
			alert.Name,
			alert.Severity,
			alert.Status,
			alert.CreatedAt.Format(time.RFC3339),
		)
	}
	return []byte(csv)
}

func exportAlertsToJSON(alerts []*Alert) []byte {
	// Simple JSON export
	if len(alerts) == 0 {
		return []byte("[]")
	}
	return []byte(fmt.Sprintf("%v", alerts))
}
