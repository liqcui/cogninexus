package repositories

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"github.com/liqcui/cogninexus/internal/workflow/models"
)

// WorkflowRepository defines the interface for workflow data access
type WorkflowRepository interface {
	Create(ctx context.Context, workflow *models.Workflow) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Workflow, error)
	Update(ctx context.Context, workflow *models.Workflow) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, filter *WorkflowFilter) ([]*models.Workflow, int, error)

	// Transaction support
	BeginTx(ctx context.Context) (*sql.Tx, error)
	CreateWithTx(tx *sql.Tx, workflow *models.Workflow) error
	UpdateWithTx(tx *sql.Tx, workflow *models.Workflow) error
}

// WorkflowFilter represents filter criteria for listing workflows
type WorkflowFilter struct {
	TenantID     *uuid.UUID
	Status       string
	WorkflowType string
	SourceType   string
	Limit        int
	Offset       int
}

// workflowRepository implements WorkflowRepository
type workflowRepository struct {
	db *sql.DB
}

// NewWorkflowRepository creates a new workflow repository
func NewWorkflowRepository(db *sql.DB) WorkflowRepository {
	return &workflowRepository{db: db}
}

// Create creates a new workflow
func (r *workflowRepository) Create(ctx context.Context, workflow *models.Workflow) error {
	query := `
		INSERT INTO workflows (
			id, tenant_id, name, display_name, workflow_type, source_type, source_id,
			namespace, argo_workflow_name, argo_uid, status, phase,
			spec, parameters, loop_config, metadata, tags, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, NOW(), NOW())
	`

	_, err := r.db.ExecContext(ctx, query,
		workflow.ID,
		workflow.TenantID,
		workflow.Name,
		workflow.DisplayName,
		workflow.WorkflowType,
		workflow.SourceType,
		workflow.SourceID,
		workflow.Namespace,
		workflow.ArgoWorkflowName,
		workflow.ArgoUID,
		workflow.Status,
		workflow.Phase,
		workflow.Spec,
		workflow.Parameters,
		workflow.LoopConfig,
		workflow.Metadata,
		pq.Array(workflow.Tags),
	)

	if err != nil {
		return fmt.Errorf("failed to create workflow: %w", err)
	}

	return nil
}

// CreateWithTx creates a workflow within a transaction
func (r *workflowRepository) CreateWithTx(tx *sql.Tx, workflow *models.Workflow) error {
	query := `
		INSERT INTO workflows (
			id, tenant_id, name, display_name, workflow_type, source_type, source_id,
			namespace, argo_workflow_name, argo_uid, status, phase,
			spec, parameters, loop_config, metadata, tags, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, NOW(), NOW())
	`

	_, err := tx.Exec(query,
		workflow.ID,
		workflow.TenantID,
		workflow.Name,
		workflow.DisplayName,
		workflow.WorkflowType,
		workflow.SourceType,
		workflow.SourceID,
		workflow.Namespace,
		workflow.ArgoWorkflowName,
		workflow.ArgoUID,
		workflow.Status,
		workflow.Phase,
		workflow.Spec,
		workflow.Parameters,
		workflow.LoopConfig,
		workflow.Metadata,
		workflow.Tags,
	)

	if err != nil {
		return fmt.Errorf("failed to create workflow in transaction: %w", err)
	}

	return nil
}

// GetByID retrieves a workflow by ID
func (r *workflowRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Workflow, error) {
	query := `
		SELECT id, tenant_id, name, display_name, workflow_type, source_type, source_id,
			   namespace, argo_workflow_name, argo_uid, status, phase,
			   spec, parameters, loop_config, metadata, tags, created_at, updated_at
		FROM workflows
		WHERE id = $1
	`

	workflow := &models.Workflow{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&workflow.ID,
		&workflow.TenantID,
		&workflow.Name,
		&workflow.DisplayName,
		&workflow.WorkflowType,
		&workflow.SourceType,
		&workflow.SourceID,
		&workflow.Namespace,
		&workflow.ArgoWorkflowName,
		&workflow.ArgoUID,
		&workflow.Status,
		&workflow.Phase,
		&workflow.Spec,
		&workflow.Parameters,
		&workflow.LoopConfig,
		&workflow.Metadata,
		pq.Array(&workflow.Tags),
		&workflow.CreatedAt,
		&workflow.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("workflow not found: %s", id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get workflow: %w", err)
	}

	return workflow, nil
}

// Update updates a workflow
func (r *workflowRepository) Update(ctx context.Context, workflow *models.Workflow) error {
	query := `
		UPDATE workflows
		SET display_name = $2, status = $3, phase = $4, argo_uid = $5,
		    spec = $6, parameters = $7, loop_config = $8, metadata = $9,
		    tags = $10, updated_at = NOW()
		WHERE id = $1
	`

	result, err := r.db.ExecContext(ctx, query,
		workflow.ID,
		workflow.DisplayName,
		workflow.Status,
		workflow.Phase,
		workflow.ArgoUID,
		workflow.Spec,
		workflow.Parameters,
		workflow.LoopConfig,
		workflow.Metadata,
		pq.Array(workflow.Tags),
	)

	if err != nil {
		return fmt.Errorf("failed to update workflow: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("workflow not found: %s", workflow.ID)
	}

	return nil
}

// UpdateWithTx updates a workflow within a transaction
func (r *workflowRepository) UpdateWithTx(tx *sql.Tx, workflow *models.Workflow) error {
	query := `
		UPDATE workflows
		SET display_name = $2, status = $3, phase = $4, argo_uid = $5,
		    spec = $6, parameters = $7, loop_config = $8, metadata = $9,
		    tags = $10, updated_at = NOW()
		WHERE id = $1
	`

	result, err := tx.Exec(query,
		workflow.ID,
		workflow.DisplayName,
		workflow.Status,
		workflow.Phase,
		workflow.ArgoUID,
		workflow.Spec,
		workflow.Parameters,
		workflow.LoopConfig,
		workflow.Metadata,
		workflow.Tags,
	)

	if err != nil {
		return fmt.Errorf("failed to update workflow in transaction: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("workflow not found: %s", workflow.ID)
	}

	return nil
}

// Delete deletes a workflow
func (r *workflowRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM workflows WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete workflow: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("workflow not found: %s", id)
	}

	return nil
}

// List lists workflows with filtering and pagination
func (r *workflowRepository) List(ctx context.Context, filter *WorkflowFilter) ([]*models.Workflow, int, error) {
	// Build WHERE clause
	where := "WHERE 1=1"
	args := []interface{}{}
	argPos := 1

	if filter.TenantID != nil {
		where += fmt.Sprintf(" AND tenant_id = $%d", argPos)
		args = append(args, *filter.TenantID)
		argPos++
	}

	if filter.Status != "" {
		where += fmt.Sprintf(" AND status = $%d", argPos)
		args = append(args, filter.Status)
		argPos++
	}

	if filter.WorkflowType != "" {
		where += fmt.Sprintf(" AND workflow_type = $%d", argPos)
		args = append(args, filter.WorkflowType)
		argPos++
	}

	if filter.SourceType != "" {
		where += fmt.Sprintf(" AND source_type = $%d", argPos)
		args = append(args, filter.SourceType)
		argPos++
	}

	// Get total count
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM workflows %s", where)
	var total int
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count workflows: %w", err)
	}

	// Get workflows
	query := fmt.Sprintf(`
		SELECT id, tenant_id, name, display_name, workflow_type, source_type, source_id,
			   namespace, argo_workflow_name, argo_uid, status, phase,
			   spec, parameters, loop_config, metadata, tags, created_at, updated_at
		FROM workflows
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, where, argPos, argPos+1)

	args = append(args, filter.Limit, filter.Offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list workflows: %w", err)
	}
	defer rows.Close()

	workflows := []*models.Workflow{}
	for rows.Next() {
		workflow := &models.Workflow{}
		err := rows.Scan(
			&workflow.ID,
			&workflow.TenantID,
			&workflow.Name,
			&workflow.DisplayName,
			&workflow.WorkflowType,
			&workflow.SourceType,
			&workflow.SourceID,
			&workflow.Namespace,
			&workflow.ArgoWorkflowName,
			&workflow.ArgoUID,
			&workflow.Status,
			&workflow.Phase,
			&workflow.Spec,
			&workflow.Parameters,
			&workflow.LoopConfig,
			&workflow.Metadata,
			pq.Array(&workflow.Tags),
			&workflow.CreatedAt,
			&workflow.UpdatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan workflow: %w", err)
		}
		workflows = append(workflows, workflow)
	}

	return workflows, total, nil
}

// BeginTx begins a new transaction
func (r *workflowRepository) BeginTx(ctx context.Context) (*sql.Tx, error) {
	return r.db.BeginTx(ctx, nil)
}
