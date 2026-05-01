package monitor

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Repository handles monitoring data persistence
type Repository struct {
	db *sql.DB
}

// NewRepository creates a new monitor repository
func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// CreateAlert creates a new alert
func (r *Repository) CreateAlert(ctx context.Context, alert *Alert) error {
	labelsJSON, err := json.Marshal(alert.Labels)
	if err != nil {
		return fmt.Errorf("failed to marshal labels: %w", err)
	}

	annotationsJSON, err := json.Marshal(alert.Annotations)
	if err != nil {
		return fmt.Errorf("failed to marshal annotations: %w", err)
	}

	query := `
		INSERT INTO alerts (
			id, rule_id, tenant_id, name, description, severity, status,
			labels, annotations, value, threshold, starts_at, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
	`

	alert.ID = uuid.New().String()
	alert.Status = AlertStatusFiring
	alert.CreatedAt = time.Now()
	alert.UpdatedAt = time.Now()

	_, err = r.db.ExecContext(ctx, query,
		alert.ID,
		alert.RuleID,
		alert.TenantID,
		alert.Name,
		alert.Description,
		alert.Severity,
		alert.Status,
		labelsJSON,
		annotationsJSON,
		alert.Value,
		alert.Threshold,
		alert.StartsAt,
		alert.CreatedAt,
		alert.UpdatedAt,
	)

	return err
}

// GetAlert retrieves an alert by ID
func (r *Repository) GetAlert(ctx context.Context, id, tenantID string) (*Alert, error) {
	query := `
		SELECT id, rule_id, tenant_id, name, description, severity, status,
			   labels, annotations, value, threshold, starts_at, ends_at,
			   acked_at, acked_by, created_at, updated_at
		FROM alerts
		WHERE id = $1 AND tenant_id = $2
	`

	alert := &Alert{}
	var labelsJSON, annotationsJSON []byte
	var endsAt, ackedAt sql.NullTime
	var ackedBy sql.NullString

	err := r.db.QueryRowContext(ctx, query, id, tenantID).Scan(
		&alert.ID,
		&alert.RuleID,
		&alert.TenantID,
		&alert.Name,
		&alert.Description,
		&alert.Severity,
		&alert.Status,
		&labelsJSON,
		&annotationsJSON,
		&alert.Value,
		&alert.Threshold,
		&alert.StartsAt,
		&endsAt,
		&ackedAt,
		&ackedBy,
		&alert.CreatedAt,
		&alert.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("alert not found")
		}
		return nil, err
	}

	if err := json.Unmarshal(labelsJSON, &alert.Labels); err != nil {
		return nil, fmt.Errorf("failed to unmarshal labels: %w", err)
	}

	if err := json.Unmarshal(annotationsJSON, &alert.Annotations); err != nil {
		return nil, fmt.Errorf("failed to unmarshal annotations: %w", err)
	}

	if endsAt.Valid {
		alert.EndsAt = &endsAt.Time
	}
	if ackedAt.Valid {
		alert.AckedAt = &ackedAt.Time
	}
	if ackedBy.Valid {
		alert.AckedBy = ackedBy.String
	}

	return alert, nil
}

// ListAlerts lists alerts with filters
func (r *Repository) ListAlerts(ctx context.Context, tenantID string, req *ListAlertsRequest) ([]*Alert, int, error) {
	query := `
		SELECT id, rule_id, tenant_id, name, description, severity, status,
			   labels, annotations, value, threshold, starts_at, ends_at,
			   acked_at, acked_by, created_at, updated_at
		FROM alerts
		WHERE tenant_id = $1
	`
	args := []interface{}{tenantID}
	argCount := 1

	if req.Status != "" {
		argCount++
		query += fmt.Sprintf(" AND status = $%d", argCount)
		args = append(args, req.Status)
	}

	if req.Severity != "" {
		argCount++
		query += fmt.Sprintf(" AND severity = $%d", argCount)
		args = append(args, req.Severity)
	}

	if req.RuleID != "" {
		argCount++
		query += fmt.Sprintf(" AND rule_id = $%d", argCount)
		args = append(args, req.RuleID)
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM alerts WHERE tenant_id = $1"
	countArgs := []interface{}{tenantID}
	if req.Status != "" {
		countQuery += " AND status = $2"
		countArgs = append(countArgs, req.Status)
	}
	if req.Severity != "" {
		if req.Status != "" {
			countQuery += " AND severity = $3"
		} else {
			countQuery += " AND severity = $2"
		}
		countArgs = append(countArgs, req.Severity)
	}

	var total int
	err := r.db.QueryRowContext(ctx, countQuery, countArgs...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Apply sorting
	sortBy := "starts_at"
	if req.SortBy != "" {
		sortBy = req.SortBy
	}
	sortOrder := "DESC"
	if req.SortOrder == "asc" {
		sortOrder = "ASC"
	}
	query += fmt.Sprintf(" ORDER BY %s %s", sortBy, sortOrder)

	// Apply pagination
	if req.Limit > 0 {
		argCount++
		query += fmt.Sprintf(" LIMIT $%d", argCount)
		args = append(args, req.Limit)
	} else {
		query += " LIMIT 100"
	}

	if req.Offset > 0 {
		argCount++
		query += fmt.Sprintf(" OFFSET $%d", argCount)
		args = append(args, req.Offset)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	alerts := make([]*Alert, 0)
	for rows.Next() {
		alert := &Alert{}
		var labelsJSON, annotationsJSON []byte
		var endsAt, ackedAt sql.NullTime
		var ackedBy sql.NullString

		err := rows.Scan(
			&alert.ID,
			&alert.RuleID,
			&alert.TenantID,
			&alert.Name,
			&alert.Description,
			&alert.Severity,
			&alert.Status,
			&labelsJSON,
			&annotationsJSON,
			&alert.Value,
			&alert.Threshold,
			&alert.StartsAt,
			&endsAt,
			&ackedAt,
			&ackedBy,
			&alert.CreatedAt,
			&alert.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}

		if err := json.Unmarshal(labelsJSON, &alert.Labels); err != nil {
			return nil, 0, fmt.Errorf("failed to unmarshal labels: %w", err)
		}

		if err := json.Unmarshal(annotationsJSON, &alert.Annotations); err != nil {
			return nil, 0, fmt.Errorf("failed to unmarshal annotations: %w", err)
		}

		if endsAt.Valid {
			alert.EndsAt = &endsAt.Time
		}
		if ackedAt.Valid {
			alert.AckedAt = &ackedAt.Time
		}
		if ackedBy.Valid {
			alert.AckedBy = ackedBy.String
		}

		alerts = append(alerts, alert)
	}

	return alerts, total, rows.Err()
}

// UpdateAlertStatus updates an alert's status
func (r *Repository) UpdateAlertStatus(ctx context.Context, id string, status AlertStatus, endsAt *time.Time) error {
	query := `
		UPDATE alerts
		SET status = $1, ends_at = $2, updated_at = $3
		WHERE id = $4
	`

	_, err := r.db.ExecContext(ctx, query, status, endsAt, time.Now(), id)
	return err
}

// AcknowledgeAlert acknowledges an alert
func (r *Repository) AcknowledgeAlert(ctx context.Context, id, userID string) error {
	query := `
		UPDATE alerts
		SET status = $1, acked_at = $2, acked_by = $3, updated_at = $4
		WHERE id = $5
	`

	now := time.Now()
	_, err := r.db.ExecContext(ctx, query, AlertStatusAcked, now, userID, now, id)
	return err
}

// CreateAlertRule creates a new alert rule
func (r *Repository) CreateAlertRule(ctx context.Context, rule *AlertRule) error {
	labelsJSON, err := json.Marshal(rule.Labels)
	if err != nil {
		return fmt.Errorf("failed to marshal labels: %w", err)
	}

	annotationsJSON, err := json.Marshal(rule.Annotations)
	if err != nil {
		return fmt.Errorf("failed to marshal annotations: %w", err)
	}

	query := `
		INSERT INTO alert_rules (
			id, tenant_id, name, description, query, duration, severity,
			threshold, comparison, labels, annotations, enabled, created_by, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
	`

	rule.ID = uuid.New().String()
	rule.Enabled = true
	rule.CreatedAt = time.Now()
	rule.UpdatedAt = time.Now()

	_, err = r.db.ExecContext(ctx, query,
		rule.ID,
		rule.TenantID,
		rule.Name,
		rule.Description,
		rule.Query,
		int(rule.Duration.Seconds()),
		rule.Severity,
		rule.Threshold,
		rule.Comparison,
		labelsJSON,
		annotationsJSON,
		rule.Enabled,
		rule.CreatedBy,
		rule.CreatedAt,
		rule.UpdatedAt,
	)

	return err
}

// GetAlertRule retrieves an alert rule by ID
func (r *Repository) GetAlertRule(ctx context.Context, id, tenantID string) (*AlertRule, error) {
	query := `
		SELECT id, tenant_id, name, description, query, duration, severity,
			   threshold, comparison, labels, annotations, enabled, created_by, created_at, updated_at
		FROM alert_rules
		WHERE id = $1 AND tenant_id = $2
	`

	rule := &AlertRule{}
	var labelsJSON, annotationsJSON []byte
	var durationSeconds int

	err := r.db.QueryRowContext(ctx, query, id, tenantID).Scan(
		&rule.ID,
		&rule.TenantID,
		&rule.Name,
		&rule.Description,
		&rule.Query,
		&durationSeconds,
		&rule.Severity,
		&rule.Threshold,
		&rule.Comparison,
		&labelsJSON,
		&annotationsJSON,
		&rule.Enabled,
		&rule.CreatedBy,
		&rule.CreatedAt,
		&rule.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("alert rule not found")
		}
		return nil, err
	}

	rule.Duration = time.Duration(durationSeconds) * time.Second

	if err := json.Unmarshal(labelsJSON, &rule.Labels); err != nil {
		return nil, fmt.Errorf("failed to unmarshal labels: %w", err)
	}

	if err := json.Unmarshal(annotationsJSON, &rule.Annotations); err != nil {
		return nil, fmt.Errorf("failed to unmarshal annotations: %w", err)
	}

	return rule, nil
}

// ListAlertRules lists alert rules with filters
func (r *Repository) ListAlertRules(ctx context.Context, tenantID string, req *ListAlertRulesRequest) ([]*AlertRule, int, error) {
	query := `
		SELECT id, tenant_id, name, description, query, duration, severity,
			   threshold, comparison, labels, annotations, enabled, created_by, created_at, updated_at
		FROM alert_rules
		WHERE tenant_id = $1
	`
	args := []interface{}{tenantID}
	argCount := 1

	if req.Enabled != nil {
		argCount++
		query += fmt.Sprintf(" AND enabled = $%d", argCount)
		args = append(args, *req.Enabled)
	}

	if req.Severity != "" {
		argCount++
		query += fmt.Sprintf(" AND severity = $%d", argCount)
		args = append(args, req.Severity)
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM alert_rules WHERE tenant_id = $1"
	var total int
	err := r.db.QueryRowContext(ctx, countQuery, tenantID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Apply sorting
	sortBy := "created_at"
	if req.SortBy != "" {
		sortBy = req.SortBy
	}
	sortOrder := "DESC"
	if req.SortOrder == "asc" {
		sortOrder = "ASC"
	}
	query += fmt.Sprintf(" ORDER BY %s %s", sortBy, sortOrder)

	// Apply pagination
	if req.Limit > 0 {
		argCount++
		query += fmt.Sprintf(" LIMIT $%d", argCount)
		args = append(args, req.Limit)
	} else {
		query += " LIMIT 50"
	}

	if req.Offset > 0 {
		argCount++
		query += fmt.Sprintf(" OFFSET $%d", argCount)
		args = append(args, req.Offset)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	rules := make([]*AlertRule, 0)
	for rows.Next() {
		rule := &AlertRule{}
		var labelsJSON, annotationsJSON []byte
		var durationSeconds int

		err := rows.Scan(
			&rule.ID,
			&rule.TenantID,
			&rule.Name,
			&rule.Description,
			&rule.Query,
			&durationSeconds,
			&rule.Severity,
			&rule.Threshold,
			&rule.Comparison,
			&labelsJSON,
			&annotationsJSON,
			&rule.Enabled,
			&rule.CreatedBy,
			&rule.CreatedAt,
			&rule.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}

		rule.Duration = time.Duration(durationSeconds) * time.Second

		if err := json.Unmarshal(labelsJSON, &rule.Labels); err != nil {
			return nil, 0, fmt.Errorf("failed to unmarshal labels: %w", err)
		}

		if err := json.Unmarshal(annotationsJSON, &rule.Annotations); err != nil {
			return nil, 0, fmt.Errorf("failed to unmarshal annotations: %w", err)
		}

		rules = append(rules, rule)
	}

	return rules, total, rows.Err()
}

// UpdateAlertRule updates an alert rule
func (r *Repository) UpdateAlertRule(ctx context.Context, id string, enabled bool) error {
	query := `
		UPDATE alert_rules
		SET enabled = $1, updated_at = $2
		WHERE id = $3
	`

	_, err := r.db.ExecContext(ctx, query, enabled, time.Now(), id)
	return err
}

// DeleteAlertRule deletes an alert rule
func (r *Repository) DeleteAlertRule(ctx context.Context, id, tenantID string) error {
	query := "DELETE FROM alert_rules WHERE id = $1 AND tenant_id = $2"
	result, err := r.db.ExecContext(ctx, query, id, tenantID)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return fmt.Errorf("alert rule not found")
	}

	return nil
}

// GetAlertStatistics retrieves alert statistics for a tenant
func (r *Repository) GetAlertStatistics(ctx context.Context, tenantID string) (*AlertStatistics, error) {
	stats := &AlertStatistics{
		SeverityBreakdown: make(map[AlertSeverity]int64),
		RuleBreakdown:     make(map[string]int64),
	}

	// Total alerts
	err := r.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM alerts WHERE tenant_id = $1",
		tenantID,
	).Scan(&stats.TotalAlerts)
	if err != nil {
		return nil, err
	}

	// Status breakdown
	rows, err := r.db.QueryContext(ctx,
		"SELECT status, COUNT(*) FROM alerts WHERE tenant_id = $1 GROUP BY status",
		tenantID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var status AlertStatus
		var count int64
		if err := rows.Scan(&status, &count); err != nil {
			return nil, err
		}
		if status == AlertStatusFiring {
			stats.FiringAlerts = count
		} else if status == AlertStatusResolved {
			stats.ResolvedAlerts = count
		}
	}

	// Severity breakdown
	rows, err = r.db.QueryContext(ctx,
		"SELECT severity, COUNT(*) FROM alerts WHERE tenant_id = $1 GROUP BY severity",
		tenantID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var severity AlertSeverity
		var count int64
		if err := rows.Scan(&severity, &count); err != nil {
			return nil, err
		}
		stats.SeverityBreakdown[severity] = count
	}

	// Rule breakdown
	rows, err = r.db.QueryContext(ctx,
		"SELECT rule_id, COUNT(*) FROM alerts WHERE tenant_id = $1 GROUP BY rule_id",
		tenantID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var ruleID string
		var count int64
		if err := rows.Scan(&ruleID, &count); err != nil {
			return nil, err
		}
		stats.RuleBreakdown[ruleID] = count
	}

	return stats, nil
}

// CreateNotificationChannel creates a new notification channel
func (r *Repository) CreateNotificationChannel(ctx context.Context, channel *NotificationChannel) error {
	configJSON, err := json.Marshal(channel.Config)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	query := `
		INSERT INTO notification_channels (id, tenant_id, name, type, config, enabled)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	channel.ID = uuid.New().String()
	channel.Enabled = true

	_, err = r.db.ExecContext(ctx, query,
		channel.ID,
		channel.TenantID,
		channel.Name,
		channel.Type,
		configJSON,
		channel.Enabled,
	)

	return err
}

// ListNotificationChannels lists notification channels
func (r *Repository) ListNotificationChannels(ctx context.Context, tenantID string) ([]*NotificationChannel, error) {
	query := `
		SELECT id, tenant_id, name, type, config, enabled
		FROM notification_channels
		WHERE tenant_id = $1
		ORDER BY name
	`

	rows, err := r.db.QueryContext(ctx, query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	channels := make([]*NotificationChannel, 0)
	for rows.Next() {
		channel := &NotificationChannel{}
		var configJSON []byte

		err := rows.Scan(
			&channel.ID,
			&channel.TenantID,
			&channel.Name,
			&channel.Type,
			&configJSON,
			&channel.Enabled,
		)
		if err != nil {
			return nil, err
		}

		if err := json.Unmarshal(configJSON, &channel.Config); err != nil {
			return nil, fmt.Errorf("failed to unmarshal config: %w", err)
		}

		channels = append(channels, channel)
	}

	return channels, rows.Err()
}

// DeleteNotificationChannel deletes a notification channel
func (r *Repository) DeleteNotificationChannel(ctx context.Context, id, tenantID string) error {
	query := "DELETE FROM notification_channels WHERE id = $1 AND tenant_id = $2"
	result, err := r.db.ExecContext(ctx, query, id, tenantID)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return fmt.Errorf("notification channel not found")
	}

	return nil
}
