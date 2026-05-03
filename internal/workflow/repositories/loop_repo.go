package repositories

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/liqcui/cogninexus/internal/workflow/models"
	"github.com/lib/pq"
)

// LoopRepository implements loop data access
type loopRepository struct {
	db *sql.DB
}

// NewLoopRepository creates a new loop repository
func NewLoopRepository(db *sql.DB) *loopRepository {
	return &loopRepository{db: db}
}

// Create creates a new workflow loop
func (r *loopRepository) Create(ctx context.Context, loop *models.WorkflowLoop) error {
	query := `
		INSERT INTO workflow_loops (
			id, name, description, tenant_id, created_by,
			loop_type, stage_sequence,
			max_iterations, convergence_threshold, timeout_minutes, termination_conditions,
			initial_parameters, parameter_constraints, optimization_objective,
			test_template_id, analysis_template_id,
			is_active, metadata, tags,
			created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19,
			NOW(), NOW()
		)
	`

	_, err := r.db.ExecContext(ctx, query,
		loop.ID,
		loop.Name,
		loop.Description,
		loop.TenantID,
		loop.CreatedBy,
		loop.LoopType,
		pq.Array(loop.StageSequence),
		loop.MaxIterations,
		loop.ConvergenceThreshold,
		loop.TimeoutMinutes,
		loop.TerminationConditions,
		loop.InitialParameters,
		loop.ParameterConstraints,
		loop.OptimizationObjective,
		loop.TestTemplateID,
		loop.AnalysisTemplateID,
		loop.IsActive,
		loop.Metadata,
		pq.Array(loop.Tags),
	)

	if err != nil {
		return fmt.Errorf("failed to create loop: %w", err)
	}

	return nil
}

// GetByID retrieves a loop by ID
func (r *loopRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.WorkflowLoop, error) {
	query := `
		SELECT id, name, description, tenant_id, created_by,
			   loop_type, stage_sequence,
			   max_iterations, convergence_threshold, timeout_minutes, termination_conditions,
			   initial_parameters, parameter_constraints, optimization_objective,
			   test_template_id, analysis_template_id,
			   is_active, metadata, tags,
			   created_at, updated_at
		FROM workflow_loops
		WHERE id = $1
	`

	loop := &models.WorkflowLoop{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&loop.ID,
		&loop.Name,
		&loop.Description,
		&loop.TenantID,
		&loop.CreatedBy,
		&loop.LoopType,
		pq.Array(&loop.StageSequence),
		&loop.MaxIterations,
		&loop.ConvergenceThreshold,
		&loop.TimeoutMinutes,
		&loop.TerminationConditions,
		&loop.InitialParameters,
		&loop.ParameterConstraints,
		&loop.OptimizationObjective,
		&loop.TestTemplateID,
		&loop.AnalysisTemplateID,
		&loop.IsActive,
		&loop.Metadata,
		pq.Array(&loop.Tags),
		&loop.CreatedAt,
		&loop.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("loop not found: %s", id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get loop: %w", err)
	}

	return loop, nil
}

// Update updates a workflow loop
func (r *loopRepository) Update(ctx context.Context, loop *models.WorkflowLoop) error {
	query := `
		UPDATE workflow_loops
		SET name = $2, description = $3,
		    stage_sequence = $4,
		    max_iterations = $5, convergence_threshold = $6, timeout_minutes = $7,
		    termination_conditions = $8,
		    initial_parameters = $9, parameter_constraints = $10, optimization_objective = $11,
		    test_template_id = $12, analysis_template_id = $13,
		    is_active = $14, metadata = $15, tags = $16,
		    updated_at = NOW()
		WHERE id = $1
	`

	result, err := r.db.ExecContext(ctx, query,
		loop.ID,
		loop.Name,
		loop.Description,
		pq.Array(loop.StageSequence),
		loop.MaxIterations,
		loop.ConvergenceThreshold,
		loop.TimeoutMinutes,
		loop.TerminationConditions,
		loop.InitialParameters,
		loop.ParameterConstraints,
		loop.OptimizationObjective,
		loop.TestTemplateID,
		loop.AnalysisTemplateID,
		loop.IsActive,
		loop.Metadata,
		pq.Array(loop.Tags),
	)

	if err != nil {
		return fmt.Errorf("failed to update loop: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("loop not found: %s", loop.ID)
	}

	return nil
}

// Delete deletes a workflow loop
func (r *loopRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM workflow_loops WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete loop: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("loop not found: %s", id)
	}

	return nil
}

// List lists workflow loops with filtering
func (r *loopRepository) List(ctx context.Context, filter *LoopFilter) ([]*models.WorkflowLoop, int, error) {
	where := "WHERE 1=1"
	args := []interface{}{}
	argPos := 1

	if filter.TenantID != nil {
		where += fmt.Sprintf(" AND tenant_id = $%d", argPos)
		args = append(args, *filter.TenantID)
		argPos++
	}

	if filter.LoopType != "" {
		where += fmt.Sprintf(" AND loop_type = $%d", argPos)
		args = append(args, filter.LoopType)
		argPos++
	}

	if filter.IsActive != nil {
		where += fmt.Sprintf(" AND is_active = $%d", argPos)
		args = append(args, *filter.IsActive)
		argPos++
	}

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM workflow_loops %s", where)
	var total int
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count loops: %w", err)
	}

	// Get loops
	query := fmt.Sprintf(`
		SELECT id, name, description, tenant_id, created_by,
			   loop_type, stage_sequence,
			   max_iterations, convergence_threshold, timeout_minutes, termination_conditions,
			   initial_parameters, parameter_constraints, optimization_objective,
			   test_template_id, analysis_template_id,
			   is_active, metadata, tags,
			   created_at, updated_at
		FROM workflow_loops
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, where, argPos, argPos+1)

	args = append(args, filter.Limit, filter.Offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list loops: %w", err)
	}
	defer rows.Close()

	loops := []*models.WorkflowLoop{}
	for rows.Next() {
		loop := &models.WorkflowLoop{}
		err := rows.Scan(
			&loop.ID,
			&loop.Name,
			&loop.Description,
			&loop.TenantID,
			&loop.CreatedBy,
			&loop.LoopType,
			pq.Array(&loop.StageSequence),
			&loop.MaxIterations,
			&loop.ConvergenceThreshold,
			&loop.TimeoutMinutes,
			&loop.TerminationConditions,
			&loop.InitialParameters,
			&loop.ParameterConstraints,
			&loop.OptimizationObjective,
			&loop.TestTemplateID,
			&loop.AnalysisTemplateID,
			&loop.IsActive,
			&loop.Metadata,
			pq.Array(&loop.Tags),
			&loop.CreatedAt,
			&loop.UpdatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan loop: %w", err)
		}
		loops = append(loops, loop)
	}

	return loops, total, nil
}

// LoopFilter represents filter criteria for listing loops
type LoopFilter struct {
	TenantID *uuid.UUID
	LoopType string
	IsActive *bool
	Limit    int
	Offset   int
}
