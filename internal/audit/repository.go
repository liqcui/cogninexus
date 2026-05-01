package audit

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Repository handles audit data persistence
type Repository struct {
	db *sql.DB
}

// NewRepository creates a new audit repository
func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// CreateAuditLog creates a new audit log entry
func (r *Repository) CreateAuditLog(ctx context.Context, log *AuditLog) error {
	query := `
		INSERT INTO audit_logs (
			id, tenant_id, user_id, username, action, resource_type, resource_id, resource_name,
			status, ip_address, user_agent, method, path, status_code, duration,
			request_body, response_body, error_message, metadata, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20)
	`

	log.ID = uuid.New().String()
	log.CreatedAt = time.Now()

	_, err := r.db.ExecContext(ctx, query,
		log.ID, log.TenantID, log.UserID, log.Username, log.Action,
		log.ResourceType, log.ResourceID, log.ResourceName, log.Status,
		log.IPAddress, log.UserAgent, log.Method, log.Path, log.StatusCode,
		log.Duration, log.RequestBody, log.ResponseBody, log.ErrorMessage,
		log.Metadata, log.CreatedAt,
	)

	return err
}

// ListAuditLogs lists audit logs with filters
func (r *Repository) ListAuditLogs(ctx context.Context, tenantID string, req *ListAuditLogsRequest) ([]*AuditLog, int, error) {
	query := `
		SELECT id, tenant_id, user_id, username, action, resource_type, resource_id,
		       status, ip_address, method, path, status_code, duration, created_at
		FROM audit_logs
		WHERE tenant_id = $1
	`
	args := []interface{}{tenantID}
	argCount := 1

	if req.UserID != "" {
		argCount++
		query += fmt.Sprintf(" AND user_id = $%d", argCount)
		args = append(args, req.UserID)
	}

	if req.Action != "" {
		argCount++
		query += fmt.Sprintf(" AND action = $%d", argCount)
		args = append(args, req.Action)
	}

	if req.ResourceType != "" {
		argCount++
		query += fmt.Sprintf(" AND resource_type = $%d", argCount)
		args = append(args, req.ResourceType)
	}

	if req.Status != "" {
		argCount++
		query += fmt.Sprintf(" AND status = $%d", argCount)
		args = append(args, req.Status)
	}

	if !req.StartDate.IsZero() {
		argCount++
		query += fmt.Sprintf(" AND created_at >= $%d", argCount)
		args = append(args, req.StartDate)
	}

	if !req.EndDate.IsZero() {
		argCount++
		query += fmt.Sprintf(" AND created_at <= $%d", argCount)
		args = append(args, req.EndDate)
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM audit_logs WHERE tenant_id = $1"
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

	logs := make([]*AuditLog, 0)
	for rows.Next() {
		log := &AuditLog{}
		err := rows.Scan(
			&log.ID, &log.TenantID, &log.UserID, &log.Username,
			&log.Action, &log.ResourceType, &log.ResourceID,
			&log.Status, &log.IPAddress, &log.Method, &log.Path,
			&log.StatusCode, &log.Duration, &log.CreatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		logs = append(logs, log)
	}

	return logs, total, rows.Err()
}

// CreateComplianceRule creates a compliance rule
func (r *Repository) CreateComplianceRule(ctx context.Context, rule *ComplianceRule) error {
	query := `
		INSERT INTO compliance_rules (
			id, tenant_id, name, description, category, severity, rule_type,
			conditions, is_active, created_by, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`

	rule.ID = uuid.New().String()
	rule.IsActive = true
	rule.CreatedAt = time.Now()
	rule.UpdatedAt = time.Now()

	_, err := r.db.ExecContext(ctx, query,
		rule.ID, rule.TenantID, rule.Name, rule.Description,
		rule.Category, rule.Severity, rule.RuleType, rule.Conditions,
		rule.IsActive, rule.CreatedBy, rule.CreatedAt, rule.UpdatedAt,
	)

	return err
}

// ListComplianceRules lists compliance rules
func (r *Repository) ListComplianceRules(ctx context.Context, tenantID string, req *ListComplianceRulesRequest) ([]*ComplianceRule, int, error) {
	query := `
		SELECT id, tenant_id, name, description, category, severity, rule_type,
		       is_active, created_by, created_at, updated_at
		FROM compliance_rules
		WHERE tenant_id = $1
	`
	args := []interface{}{tenantID}
	argCount := 1

	if req.Category != "" {
		argCount++
		query += fmt.Sprintf(" AND category = $%d", argCount)
		args = append(args, req.Category)
	}

	if req.IsActive != nil {
		argCount++
		query += fmt.Sprintf(" AND is_active = $%d", argCount)
		args = append(args, *req.IsActive)
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM compliance_rules WHERE tenant_id = $1"
	var total int
	err := r.db.QueryRowContext(ctx, countQuery, tenantID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Apply sorting and pagination
	query += " ORDER BY created_at DESC"
	if req.Limit > 0 {
		argCount++
		query += fmt.Sprintf(" LIMIT $%d", argCount)
		args = append(args, req.Limit)
	} else {
		query += " LIMIT 50"
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	rules := make([]*ComplianceRule, 0)
	for rows.Next() {
		rule := &ComplianceRule{}
		err := rows.Scan(
			&rule.ID, &rule.TenantID, &rule.Name, &rule.Description,
			&rule.Category, &rule.Severity, &rule.RuleType,
			&rule.IsActive, &rule.CreatedBy, &rule.CreatedAt, &rule.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		rules = append(rules, rule)
	}

	return rules, total, rows.Err()
}

// CreateViolation creates a compliance violation
func (r *Repository) CreateViolation(ctx context.Context, violation *ComplianceViolation) error {
	query := `
		INSERT INTO compliance_violations (
			id, tenant_id, rule_id, rule_name, severity, resource_type, resource_id,
			description, details, status, detected_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`

	violation.ID = uuid.New().String()
	violation.Status = "open"
	violation.DetectedAt = time.Now()

	_, err := r.db.ExecContext(ctx, query,
		violation.ID, violation.TenantID, violation.RuleID, violation.RuleName,
		violation.Severity, violation.ResourceType, violation.ResourceID,
		violation.Description, violation.Details, violation.Status, violation.DetectedAt,
	)

	return err
}

// ListViolations lists compliance violations
func (r *Repository) ListViolations(ctx context.Context, tenantID string, req *ListViolationsRequest) ([]*ComplianceViolation, int, error) {
	query := `
		SELECT id, tenant_id, rule_id, rule_name, severity, resource_type, resource_id,
		       description, status, detected_at
		FROM compliance_violations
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

	// Count total
	countQuery := "SELECT COUNT(*) FROM compliance_violations WHERE tenant_id = $1"
	var total int
	err := r.db.QueryRowContext(ctx, countQuery, tenantID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query += " ORDER BY detected_at DESC LIMIT 100"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	violations := make([]*ComplianceViolation, 0)
	for rows.Next() {
		v := &ComplianceViolation{}
		err := rows.Scan(
			&v.ID, &v.TenantID, &v.RuleID, &v.RuleName, &v.Severity,
			&v.ResourceType, &v.ResourceID, &v.Description, &v.Status, &v.DetectedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		violations = append(violations, v)
	}

	return violations, total, rows.Err()
}

// GetStatistics retrieves audit statistics
func (r *Repository) GetStatistics(ctx context.Context, tenantID string) (*AuditStatistics, error) {
	stats := &AuditStatistics{
		TenantID:       tenantID,
		ByAction:       make(map[string]int64),
		ByResourceType: make(map[string]int64),
		ByStatus:       make(map[string]int64),
		BySeverity:     make(map[string]int64),
		TopUsers:       make([]UserActivity, 0),
	}

	// Total audit logs
	err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM audit_logs WHERE tenant_id = $1
	`, tenantID).Scan(&stats.TotalAuditLogs)
	if err != nil {
		return nil, err
	}

	// Total violations
	err = r.db.QueryRowContext(ctx, `
		SELECT COUNT(*), SUM(CASE WHEN status = 'open' THEN 1 ELSE 0 END)
		FROM compliance_violations WHERE tenant_id = $1
	`, tenantID).Scan(&stats.TotalViolations, &stats.OpenViolations)
	if err != nil {
		return nil, err
	}

	// Failure rate
	var totalActions, failures int64
	err = r.db.QueryRowContext(ctx, `
		SELECT COUNT(*), SUM(CASE WHEN status = 'failure' THEN 1 ELSE 0 END)
		FROM audit_logs WHERE tenant_id = $1
	`, tenantID).Scan(&totalActions, &failures)
	if err != nil {
		return nil, err
	}

	if totalActions > 0 {
		stats.FailureRate = float64(failures) / float64(totalActions) * 100
	}

	return stats, nil
}
