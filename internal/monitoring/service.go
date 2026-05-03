package monitoring

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/liqcui/cogninexus/pkg/database"
	"github.com/liqcui/cogninexus/pkg/errors"
)

// Service 监控服务
type Service struct {
	db *database.DB
}

// NewService 创建监控服务
func NewService(db *database.DB) *Service {
	return &Service{
		db: db,
	}
}

// GetStats 获取监控统计
func (s *Service) GetStats(ctx context.Context) (*MonitoringStats, error) {
	// TODO: 从实际监控系统获取数据
	// 这里返回模拟数据
	stats := &MonitoringStats{
		SystemAvailability: 99.9,
		GPUUtilization:     78.5,
		AlertsCount:        3,
		AvgResponseTime:    245,
	}

	return stats, nil
}

// GetAlertRules 获取告警规则列表
func (s *Service) GetAlertRules(ctx context.Context) ([]*AlertRule, error) {
	query := `
		SELECT id, name, metric, condition, threshold, severity, enabled,
		       notify_channels, created_at, updated_at
		FROM alert_rules
		ORDER BY created_at DESC
	`

	var rules []*AlertRule
	if err := s.db.Select(&rules, query); err != nil {
		return nil, errors.NewDatabaseError("failed to get alert rules", err)
	}

	return rules, nil
}

// CreateAlertRule 创建告警规则
func (s *Service) CreateAlertRule(ctx context.Context, req *CreateAlertRuleRequest) (*AlertRule, error) {
	rule := &AlertRule{
		ID:             uuid.New().String(),
		Name:           req.Name,
		Metric:         req.Metric,
		Condition:      req.Condition,
		Threshold:      req.Threshold,
		Severity:       req.Severity,
		Enabled:        req.Enabled,
		NotifyChannels: req.NotifyChannels,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	query := `
		INSERT INTO alert_rules (id, name, metric, condition, threshold, severity,
		                        enabled, notify_channels, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`

	_, err := s.db.Exec(query, rule.ID, rule.Name, rule.Metric, rule.Condition,
		rule.Threshold, rule.Severity, rule.Enabled, rule.NotifyChannels,
		rule.CreatedAt, rule.UpdatedAt)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to create alert rule", err)
	}

	return rule, nil
}

// UpdateAlertRule 更新告警规则
func (s *Service) UpdateAlertRule(ctx context.Context, id string, req *UpdateAlertRuleRequest) (*AlertRule, error) {
	// 构建动态更新SQL
	updates := []string{}
	args := []interface{}{}
	argID := 1

	if req.Name != nil {
		updates = append(updates, fmt.Sprintf("name = $%d", argID))
		args = append(args, *req.Name)
		argID++
	}
	if req.Metric != nil {
		updates = append(updates, fmt.Sprintf("metric = $%d", argID))
		args = append(args, *req.Metric)
		argID++
	}
	if req.Condition != nil {
		updates = append(updates, fmt.Sprintf("condition = $%d", argID))
		args = append(args, *req.Condition)
		argID++
	}
	if req.Threshold != nil {
		updates = append(updates, fmt.Sprintf("threshold = $%d", argID))
		args = append(args, *req.Threshold)
		argID++
	}
	if req.Severity != nil {
		updates = append(updates, fmt.Sprintf("severity = $%d", argID))
		args = append(args, *req.Severity)
		argID++
	}
	if req.Enabled != nil {
		updates = append(updates, fmt.Sprintf("enabled = $%d", argID))
		args = append(args, *req.Enabled)
		argID++
	}
	if req.NotifyChannels != nil {
		updates = append(updates, fmt.Sprintf("notify_channels = $%d", argID))
		args = append(args, *req.NotifyChannels)
		argID++
	}

	if len(updates) == 0 {
		return nil, errors.NewValidationError("no fields to update", nil)
	}

	updates = append(updates, fmt.Sprintf("updated_at = $%d", argID))
	args = append(args, time.Now())
	argID++

	args = append(args, id)

	query := fmt.Sprintf(`
		UPDATE alert_rules
		SET %s
		WHERE id = $%d
	`, strings.Join(updates, ", "), argID)

	result, err := s.db.Exec(query, args...)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to update alert rule", err)
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return nil, errors.NewNotFoundError("alert rule not found")
	}

	// 获取更新后的规则
	var rule AlertRule
	getQuery := `
		SELECT id, name, metric, condition, threshold, severity, enabled,
		       notify_channels, created_at, updated_at
		FROM alert_rules
		WHERE id = $1
	`
	if err := s.db.Get(&rule, getQuery, id); err != nil {
		return nil, errors.NewDatabaseError("failed to get updated alert rule", err)
	}

	return &rule, nil
}

// DeleteAlertRule 删除告警规则
func (s *Service) DeleteAlertRule(ctx context.Context, id string) error {
	query := `DELETE FROM alert_rules WHERE id = $1`

	result, err := s.db.Exec(query, id)
	if err != nil {
		return errors.NewDatabaseError("failed to delete alert rule", err)
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return errors.NewNotFoundError("alert rule not found")
	}

	return nil
}

// GetAlertHistory 获取告警历史
func (s *Service) GetAlertHistory(ctx context.Context, limit, offset int) ([]*AlertHistory, int, error) {
	// 获取总数
	var total int
	countQuery := `SELECT COUNT(*) FROM alert_history`
	if err := s.db.Get(&total, countQuery); err != nil {
		return nil, 0, errors.NewDatabaseError("failed to count alert history", err)
	}

	// 获取分页数据
	query := `
		SELECT id, rule_id, rule_name, severity, message, status,
		       acknowledged_by, timestamp, resolved_at
		FROM alert_history
		ORDER BY timestamp DESC
		LIMIT $1 OFFSET $2
	`

	var history []*AlertHistory
	if err := s.db.Select(&history, query, limit, offset); err != nil {
		return nil, 0, errors.NewDatabaseError("failed to get alert history", err)
	}

	return history, total, nil
}

// ExportAlertHistory 导出告警历史
func (s *Service) ExportAlertHistory(ctx context.Context, format string) ([]byte, string, string, error) {
	// 获取所有历史记录
	history, _, err := s.GetAlertHistory(ctx, 10000, 0) // 最多导出10000条
	if err != nil {
		return nil, "", "", err
	}

	switch format {
	case "csv":
		return s.exportToCSV(history)
	case "json":
		return s.exportToJSON(history)
	default:
		return nil, "", "", errors.NewValidationError("invalid export format", nil)
	}
}

func (s *Service) exportToCSV(history []*AlertHistory) ([]byte, string, string, error) {
	var buf strings.Builder
	writer := csv.NewWriter(&buf)

	// 写入表头
	headers := []string{"ID", "Rule ID", "Rule Name", "Severity", "Message", "Status", "Acknowledged By", "Timestamp", "Resolved At"}
	if err := writer.Write(headers); err != nil {
		return nil, "", "", errors.NewInternalError("failed to write CSV header", err)
	}

	// 写入数据
	for _, h := range history {
		acknowledgedBy := ""
		if h.AcknowledgedBy != nil {
			acknowledgedBy = *h.AcknowledgedBy
		}
		resolvedAt := ""
		if h.ResolvedAt != nil {
			resolvedAt = h.ResolvedAt.Format(time.RFC3339)
		}

		row := []string{
			h.ID,
			h.RuleID,
			h.RuleName,
			h.Severity,
			h.Message,
			h.Status,
			acknowledgedBy,
			h.Timestamp.Format(time.RFC3339),
			resolvedAt,
		}
		if err := writer.Write(row); err != nil {
			return nil, "", "", errors.NewInternalError("failed to write CSV row", err)
		}
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, "", "", errors.NewInternalError("failed to flush CSV writer", err)
	}

	filename := fmt.Sprintf("alert_history_%s.csv", time.Now().Format("20060102_150405"))
	return []byte(buf.String()), "text/csv", filename, nil
}

func (s *Service) exportToJSON(history []*AlertHistory) ([]byte, string, string, error) {
	data, err := json.MarshalIndent(history, "", "  ")
	if err != nil {
		return nil, "", "", errors.NewInternalError("failed to marshal JSON", err)
	}

	filename := fmt.Sprintf("alert_history_%s.json", time.Now().Format("20060102_150405"))
	return data, "application/json", filename, nil
}
