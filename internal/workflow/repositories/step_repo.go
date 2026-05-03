package repositories

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/liqcui/cogninexus/internal/workflow/models"
)

// StepRepository defines the interface for workflow step data access
type StepRepository interface {
	Create(ctx context.Context, step *models.WorkflowStep) error
	BatchCreate(ctx context.Context, steps []*models.WorkflowStep) error
	GetByWorkflowID(ctx context.Context, workflowID uuid.UUID) ([]*models.WorkflowStep, error)
	Update(ctx context.Context, step *models.WorkflowStep) error
	BatchUpdate(ctx context.Context, steps []*models.WorkflowStep) error

	// Transaction support
	BatchCreateWithTx(tx *sql.Tx, steps []*models.WorkflowStep) error
	BatchUpdateWithTx(tx *sql.Tx, steps []*models.WorkflowStep) error
}

// stepRepository implements StepRepository
type stepRepository struct {
	db *sql.DB
}

// NewStepRepository creates a new step repository
func NewStepRepository(db *sql.DB) StepRepository {
	return &stepRepository{db: db}
}

// Create creates a new workflow step
func (r *stepRepository) Create(ctx context.Context, step *models.WorkflowStep) error {
	query := `
		INSERT INTO workflow_steps (
			id, workflow_id, step_name, display_name, step_order, step_type,
			atomic_step_id, argo_node_id, argo_template_name,
			container_spec, inputs, outputs, resources, dependencies,
			status, phase, created_at, started_at, completed_at,
			result, error_message, metadata
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14,
			$15, $16, NOW(), $17, $18, $19, $20, $21
		)
	`

	_, err := r.db.ExecContext(ctx, query,
		step.ID,
		step.WorkflowID,
		step.StepName,
		step.DisplayName,
		step.StepOrder,
		step.StepType,
		step.AtomicStepID,
		step.ArgoNodeID,
		step.ArgoTemplateName,
		step.ContainerSpec,
		step.Inputs,
		step.Outputs,
		step.Resources,
		step.Dependencies,
		step.Status,
		step.Phase,
		step.StartedAt,
		step.CompletedAt,
		step.Result,
		step.ErrorMessage,
		step.Metadata,
	)

	if err != nil {
		return fmt.Errorf("failed to create step: %w", err)
	}

	return nil
}

// BatchCreate creates multiple workflow steps
func (r *stepRepository) BatchCreate(ctx context.Context, steps []*models.WorkflowStep) error {
	if len(steps) == 0 {
		return nil
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	if err := r.BatchCreateWithTx(tx, steps); err != nil {
		return err
	}

	return tx.Commit()
}

// BatchCreateWithTx creates multiple steps within a transaction
func (r *stepRepository) BatchCreateWithTx(tx *sql.Tx, steps []*models.WorkflowStep) error {
	query := `
		INSERT INTO workflow_steps (
			id, workflow_id, step_name, display_name, step_order, step_type,
			atomic_step_id, argo_node_id, argo_template_name,
			container_spec, inputs, outputs, resources, dependencies,
			status, phase, created_at, started_at, completed_at,
			result, error_message, metadata
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14,
			$15, $16, NOW(), $17, $18, $19, $20, $21
		)
	`

	stmt, err := tx.Prepare(query)
	if err != nil {
		return fmt.Errorf("failed to prepare statement: %w", err)
	}
	defer stmt.Close()

	for _, step := range steps {
		_, err := stmt.Exec(
			step.ID,
			step.WorkflowID,
			step.StepName,
			step.DisplayName,
			step.StepOrder,
			step.StepType,
			step.AtomicStepID,
			step.ArgoNodeID,
			step.ArgoTemplateName,
			step.ContainerSpec,
			step.Inputs,
			step.Outputs,
			step.Resources,
			step.Dependencies,
			step.Status,
			step.Phase,
			step.StartedAt,
			step.CompletedAt,
			step.Result,
			step.ErrorMessage,
			step.Metadata,
		)
		if err != nil {
			return fmt.Errorf("failed to create step %s: %w", step.StepName, err)
		}
	}

	return nil
}

// GetByWorkflowID retrieves all steps for a workflow
func (r *stepRepository) GetByWorkflowID(ctx context.Context, workflowID uuid.UUID) ([]*models.WorkflowStep, error) {
	query := `
		SELECT id, workflow_id, step_name, display_name, step_order, step_type,
			   atomic_step_id, argo_node_id, argo_template_name,
			   container_spec, inputs, outputs, resources, dependencies,
			   status, phase, created_at, started_at, completed_at,
			   result, error_message, metadata
		FROM workflow_steps
		WHERE workflow_id = $1
		ORDER BY step_order ASC
	`

	rows, err := r.db.QueryContext(ctx, query, workflowID)
	if err != nil {
		return nil, fmt.Errorf("failed to query steps: %w", err)
	}
	defer rows.Close()

	steps := []*models.WorkflowStep{}
	for rows.Next() {
		step := &models.WorkflowStep{}
		err := rows.Scan(
			&step.ID,
			&step.WorkflowID,
			&step.StepName,
			&step.DisplayName,
			&step.StepOrder,
			&step.StepType,
			&step.AtomicStepID,
			&step.ArgoNodeID,
			&step.ArgoTemplateName,
			&step.ContainerSpec,
			&step.Inputs,
			&step.Outputs,
			&step.Resources,
			&step.Dependencies,
			&step.Status,
			&step.Phase,
			&step.CreatedAt,
			&step.StartedAt,
			&step.CompletedAt,
			&step.Result,
			&step.ErrorMessage,
			&step.Metadata,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan step: %w", err)
		}
		steps = append(steps, step)
	}

	return steps, nil
}

// Update updates a workflow step
func (r *stepRepository) Update(ctx context.Context, step *models.WorkflowStep) error {
	query := `
		UPDATE workflow_steps
		SET display_name = $2, argo_node_id = $3, status = $4, phase = $5,
		    started_at = $6, completed_at = $7, result = $8, error_message = $9,
		    metadata = $10
		WHERE id = $1
	`

	result, err := r.db.ExecContext(ctx, query,
		step.ID,
		step.DisplayName,
		step.ArgoNodeID,
		step.Status,
		step.Phase,
		step.StartedAt,
		step.CompletedAt,
		step.Result,
		step.ErrorMessage,
		step.Metadata,
	)

	if err != nil {
		return fmt.Errorf("failed to update step: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("step not found: %s", step.ID)
	}

	return nil
}

// BatchUpdate updates multiple workflow steps
func (r *stepRepository) BatchUpdate(ctx context.Context, steps []*models.WorkflowStep) error {
	if len(steps) == 0 {
		return nil
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	if err := r.BatchUpdateWithTx(tx, steps); err != nil {
		return err
	}

	return tx.Commit()
}

// BatchUpdateWithTx updates multiple steps within a transaction
func (r *stepRepository) BatchUpdateWithTx(tx *sql.Tx, steps []*models.WorkflowStep) error {
	query := `
		UPDATE workflow_steps
		SET display_name = $2, argo_node_id = $3, status = $4, phase = $5,
		    started_at = $6, completed_at = $7, result = $8, error_message = $9,
		    metadata = $10
		WHERE id = $1
	`

	stmt, err := tx.Prepare(query)
	if err != nil {
		return fmt.Errorf("failed to prepare statement: %w", err)
	}
	defer stmt.Close()

	for _, step := range steps {
		_, err := stmt.Exec(
			step.ID,
			step.DisplayName,
			step.ArgoNodeID,
			step.Status,
			step.Phase,
			step.StartedAt,
			step.CompletedAt,
			step.Result,
			step.ErrorMessage,
			step.Metadata,
		)
		if err != nil {
			return fmt.Errorf("failed to update step %s: %w", step.StepName, err)
		}
	}

	return nil
}
