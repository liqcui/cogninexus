package workflow

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Repository handles workflow data persistence
type Repository struct {
	db *sql.DB
}

// NewRepository creates a new workflow repository
func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// CreateWorkflow creates a new workflow record
func (r *Repository) CreateWorkflow(ctx context.Context, workflow *Workflow) error {
	specJSON, err := json.Marshal(workflow.Spec)
	if err != nil {
		return fmt.Errorf("failed to marshal spec: %w", err)
	}

	parametersJSON, err := json.Marshal(workflow.Parameters)
	if err != nil {
		return fmt.Errorf("failed to marshal parameters: %w", err)
	}

	query := `
		INSERT INTO workflows (
			id, name, tenant_id, user_id, template_id, argo_workflow_name,
			argo_namespace, status, spec, parameters, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`

	workflow.ID = uuid.New().String()
	workflow.Status = WorkflowStatusPending
	workflow.CreatedAt = time.Now()
	workflow.UpdatedAt = time.Now()

	_, err = r.db.ExecContext(ctx, query,
		workflow.ID,
		workflow.Name,
		workflow.TenantID,
		workflow.UserID,
		workflow.TemplateID,
		workflow.ArgoWorkflowName,
		workflow.ArgoNamespace,
		workflow.Status,
		specJSON,
		parametersJSON,
		workflow.CreatedAt,
		workflow.UpdatedAt,
	)

	return err
}

// GetWorkflow retrieves a workflow by ID
func (r *Repository) GetWorkflow(ctx context.Context, id, tenantID string) (*Workflow, error) {
	query := `
		SELECT id, name, tenant_id, user_id, template_id, argo_workflow_name,
			   argo_namespace, status, spec, parameters, started_at, finished_at,
			   message, progress, created_at, updated_at
		FROM workflows
		WHERE id = $1 AND tenant_id = $2
	`

	workflow := &Workflow{}
	var specJSON, parametersJSON []byte
	var startedAt, finishedAt sql.NullTime
	var templateID, argoWorkflowName, message, progress sql.NullString

	err := r.db.QueryRowContext(ctx, query, id, tenantID).Scan(
		&workflow.ID,
		&workflow.Name,
		&workflow.TenantID,
		&workflow.UserID,
		&templateID,
		&argoWorkflowName,
		&workflow.ArgoNamespace,
		&workflow.Status,
		&specJSON,
		&parametersJSON,
		&startedAt,
		&finishedAt,
		&message,
		&progress,
		&workflow.CreatedAt,
		&workflow.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("workflow not found")
		}
		return nil, err
	}

	if err := json.Unmarshal(specJSON, &workflow.Spec); err != nil {
		return nil, fmt.Errorf("failed to unmarshal spec: %w", err)
	}

	if err := json.Unmarshal(parametersJSON, &workflow.Parameters); err != nil {
		return nil, fmt.Errorf("failed to unmarshal parameters: %w", err)
	}

	if templateID.Valid {
		workflow.TemplateID = templateID.String
	}
	if argoWorkflowName.Valid {
		workflow.ArgoWorkflowName = argoWorkflowName.String
	}
	if message.Valid {
		workflow.Message = message.String
	}
	if progress.Valid {
		workflow.Progress = progress.String
	}
	if startedAt.Valid {
		workflow.StartedAt = &startedAt.Time
	}
	if finishedAt.Valid {
		workflow.FinishedAt = &finishedAt.Time
	}

	return workflow, nil
}

// ListWorkflows lists workflows with filters
func (r *Repository) ListWorkflows(ctx context.Context, tenantID string, req *ListWorkflowsRequest) ([]*Workflow, int, error) {
	// Build query with filters
	whereClause := ""
	var args []interface{}
	argCount := 0

	// Only filter by tenant_id if it's a valid UUID
	// In development mode, tenantID might be "default-tenant" which is not a UUID
	if tenantID != "" && tenantID != "default-tenant" {
		whereClause = "WHERE tenant_id = $1"
		args = append(args, tenantID)
		argCount = 1
	}

	query := fmt.Sprintf(`
		SELECT id, name, tenant_id, user_id, template_id, argo_workflow_name,
			   argo_namespace, status, spec, created_at, updated_at,
			   started_at, finished_at
		FROM workflows
		%s
	`, whereClause)

	if req.Status != "" {
		argCount++
		if whereClause == "" {
			query += fmt.Sprintf(" WHERE status = $%d", argCount)
		} else {
			query += fmt.Sprintf(" AND status = $%d", argCount)
		}
		args = append(args, req.Status)
	}

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM workflows %s", whereClause)
	if req.Status != "" {
		if whereClause == "" {
			countQuery += " WHERE status = $1"
		} else {
			countQuery += " AND status = $2"
		}
	}

	var total int
	err := r.db.QueryRowContext(ctx, countQuery, args[:len(args)]...).Scan(&total)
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
		query += " LIMIT 50" // Default limit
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

	workflows := make([]*Workflow, 0)
	for rows.Next() {
		workflow := &Workflow{}
		var specJSON []byte
		var startedAt, completedAt sql.NullTime
		var templateID, argoWorkflowName, argoNamespace sql.NullString

		err := rows.Scan(
			&workflow.ID,
			&workflow.Name,
			&workflow.TenantID,
			&workflow.UserID,
			&templateID,
			&argoWorkflowName,
			&argoNamespace,
			&workflow.Status,
			&specJSON,
			&workflow.CreatedAt,
			&workflow.UpdatedAt,
			&startedAt,
			&completedAt,
		)
		if err != nil {
			return nil, 0, err
		}

		// Set nullable fields
		if templateID.Valid {
			workflow.TemplateID = templateID.String
		}
		if argoWorkflowName.Valid {
			workflow.ArgoWorkflowName = argoWorkflowName.String
		}
		if argoNamespace.Valid {
			workflow.ArgoNamespace = argoNamespace.String
		}

		if err := json.Unmarshal(specJSON, &workflow.Spec); err != nil {
			return nil, 0, fmt.Errorf("failed to unmarshal spec: %w", err)
		}

		if startedAt.Valid {
			workflow.StartedAt = &startedAt.Time
		}
		if completedAt.Valid {
			workflow.FinishedAt = &completedAt.Time
		}

		workflows = append(workflows, workflow)
	}

	return workflows, total, rows.Err()
}

// UpdateWorkflowStatus updates a workflow's status and related fields
func (r *Repository) UpdateWorkflowStatus(ctx context.Context, id string, status WorkflowStatus, message string) error {
	query := `
		UPDATE workflows
		SET status = $1, message = $2, updated_at = $3
		WHERE id = $4
	`

	_, err := r.db.ExecContext(ctx, query, status, message, time.Now(), id)
	return err
}

// UpdateWorkflowArgoName updates a workflow's Argo workflow name
func (r *Repository) UpdateWorkflowArgoName(ctx context.Context, id, argoWorkflowName string) error {
	query := `
		UPDATE workflows
		SET argo_workflow_name = $1, updated_at = $2
		WHERE id = $3
	`

	_, err := r.db.ExecContext(ctx, query, argoWorkflowName, time.Now(), id)
	return err
}

// UpdateWorkflowProgress updates a workflow's execution progress
func (r *Repository) UpdateWorkflowProgress(ctx context.Context, id string, progress string, startedAt, finishedAt *time.Time) error {
	query := `
		UPDATE workflows
		SET progress = $1, started_at = $2, finished_at = $3, updated_at = $4
		WHERE id = $5
	`

	_, err := r.db.ExecContext(ctx, query, progress, startedAt, finishedAt, time.Now(), id)
	return err
}

// DeleteWorkflow deletes a workflow
func (r *Repository) DeleteWorkflow(ctx context.Context, id, tenantID string) error {
	query := "DELETE FROM workflows WHERE id = $1 AND tenant_id = $2"
	result, err := r.db.ExecContext(ctx, query, id, tenantID)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return fmt.Errorf("workflow not found")
	}

	return nil
}

// CreateTemplate creates a new workflow template
func (r *Repository) CreateTemplate(ctx context.Context, template *WorkflowTemplate) error {
	specJSON, err := json.Marshal(template.Spec)
	if err != nil {
		return fmt.Errorf("failed to marshal spec: %w", err)
	}

	query := `
		INSERT INTO workflow_templates (
			id, name, tenant_id, description, spec, is_public, created_by, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`

	template.ID = uuid.New().String()
	template.CreatedAt = time.Now()
	template.UpdatedAt = time.Now()

	_, err = r.db.ExecContext(ctx, query,
		template.ID,
		template.Name,
		template.TenantID,
		template.Description,
		specJSON,
		template.IsPublic,
		template.CreatedBy,
		template.CreatedAt,
		template.UpdatedAt,
	)

	return err
}

// GetTemplate retrieves a template by ID
func (r *Repository) GetTemplate(ctx context.Context, id string) (*WorkflowTemplate, error) {
	query := `
		SELECT id, name, tenant_id, description, spec, is_public, created_by, created_at, updated_at
		FROM workflow_templates
		WHERE id = $1
	`

	template := &WorkflowTemplate{}
	var specJSON []byte
	var tenantID sql.NullString

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&template.ID,
		&template.Name,
		&tenantID,
		&template.Description,
		&specJSON,
		&template.IsPublic,
		&template.CreatedBy,
		&template.CreatedAt,
		&template.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("template not found")
		}
		return nil, err
	}

	if err := json.Unmarshal(specJSON, &template.Spec); err != nil {
		return nil, fmt.Errorf("failed to unmarshal spec: %w", err)
	}

	if tenantID.Valid {
		template.TenantID = tenantID.String
	}

	return template, nil
}

// ListTemplates lists workflow templates
func (r *Repository) ListTemplates(ctx context.Context, tenantID string, req *ListTemplatesRequest) ([]*WorkflowTemplate, int, error) {
	query := `
		SELECT id, name, tenant_id, description, spec, is_public, created_by, created_at, updated_at
		FROM workflow_templates
		WHERE (tenant_id = $1 OR is_public = true)
	`
	args := []interface{}{tenantID}
	argCount := 1

	if req.IsPublic != nil {
		argCount++
		query += fmt.Sprintf(" AND is_public = $%d", argCount)
		args = append(args, *req.IsPublic)
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM workflow_templates WHERE (tenant_id = $1 OR is_public = true)"
	if req.IsPublic != nil {
		countQuery += " AND is_public = $2"
	}

	var total int
	err := r.db.QueryRowContext(ctx, countQuery, args[:len(args)]...).Scan(&total)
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

	templates := make([]*WorkflowTemplate, 0)
	for rows.Next() {
		template := &WorkflowTemplate{}
		var specJSON []byte
		var tenantID sql.NullString

		err := rows.Scan(
			&template.ID,
			&template.Name,
			&tenantID,
			&template.Description,
			&specJSON,
			&template.IsPublic,
			&template.CreatedBy,
			&template.CreatedAt,
			&template.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}

		if err := json.Unmarshal(specJSON, &template.Spec); err != nil {
			return nil, 0, fmt.Errorf("failed to unmarshal spec: %w", err)
		}

		if tenantID.Valid {
			template.TenantID = tenantID.String
		}

		templates = append(templates, template)
	}

	return templates, total, rows.Err()
}

// DeleteTemplate deletes a workflow template
func (r *Repository) DeleteTemplate(ctx context.Context, id, tenantID string) error {
	query := "DELETE FROM workflow_templates WHERE id = $1 AND tenant_id = $2"
	result, err := r.db.ExecContext(ctx, query, id, tenantID)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return fmt.Errorf("template not found or access denied")
	}

	return nil
}

// GetWorkflowStatistics retrieves workflow statistics for a tenant
func (r *Repository) GetWorkflowStatistics(ctx context.Context, tenantID string) (*WorkflowStatistics, error) {
	stats := &WorkflowStatistics{
		StatusBreakdown: make(map[WorkflowStatus]int64),
		TemplateUsage:   make(map[string]int64),
	}

	// Build WHERE clause based on tenant_id
	whereClause := ""
	var args []interface{}
	if tenantID != "" {
		whereClause = "WHERE tenant_id = $1"
		args = append(args, tenantID)
	}

	// Total workflows
	query := fmt.Sprintf("SELECT COUNT(*) FROM workflows %s", whereClause)
	err := r.db.QueryRowContext(ctx, query, args...).Scan(&stats.TotalWorkflows)
	if err != nil {
		return nil, err
	}

	// Status breakdown
	query = fmt.Sprintf("SELECT status, COUNT(*) FROM workflows %s GROUP BY status", whereClause)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var status WorkflowStatus
		var count int64
		if err := rows.Scan(&status, &count); err != nil {
			return nil, err
		}
		stats.StatusBreakdown[status] = count

		switch status {
		case WorkflowStatusRunning:
			stats.RunningWorkflows = count
		case WorkflowStatusSucceeded:
			stats.SucceededWorkflows = count
		case WorkflowStatusFailed, WorkflowStatusError:
			stats.FailedWorkflows += count
		}
	}

	// Average duration
	whereClauseWithTime := whereClause
	if whereClauseWithTime == "" {
		whereClauseWithTime = "WHERE started_at IS NOT NULL AND finished_at IS NOT NULL"
	} else {
		whereClauseWithTime = whereClause + " AND started_at IS NOT NULL AND finished_at IS NOT NULL"
	}
	query = fmt.Sprintf(`
		SELECT COALESCE(AVG(EXTRACT(EPOCH FROM (finished_at - started_at))), 0)
		FROM workflows
		%s
	`, whereClauseWithTime)
	err = r.db.QueryRowContext(ctx, query, args...).Scan(&stats.AverageDuration)
	if err != nil {
		return nil, err
	}

	// Template usage
	whereClauseWithTemplate := whereClause
	if whereClauseWithTemplate == "" {
		whereClauseWithTemplate = "WHERE template_id IS NOT NULL"
	} else {
		whereClauseWithTemplate = whereClause + " AND template_id IS NOT NULL"
	}
	query = fmt.Sprintf(`
		SELECT template_id, COUNT(*)
		FROM workflows
		%s
		GROUP BY template_id
	`, whereClauseWithTemplate)
	rows, err = r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var templateID string
		var count int64
		if err := rows.Scan(&templateID, &count); err != nil {
			return nil, err
		}
		stats.TemplateUsage[templateID] = count
	}

	return stats, nil
}
