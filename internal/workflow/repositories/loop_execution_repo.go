package repositories

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/liqcui/cogninexus/internal/workflow/models"
)

// loopExecutionRepository implements loop execution data access
type loopExecutionRepository struct {
	db *sql.DB
}

// NewLoopExecutionRepository creates a new loop execution repository
func NewLoopExecutionRepository(db *sql.DB) *loopExecutionRepository {
	return &loopExecutionRepository{db: db}
}

// Create creates a new loop execution
func (r *loopExecutionRepository) Create(ctx context.Context, execution *models.LoopExecution) error {
	query := `
		INSERT INTO loop_executions (
			id, loop_id, tenant_id,
			execution_name, triggered_by, trigger_type,
			status, current_iteration, total_iterations,
			current_stage, progress_percentage,
			best_iteration, best_parameters, best_metrics,
			termination_reason,
			started_at, completed_at, total_duration_seconds,
			metadata, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19,
			NOW(), NOW()
		)
	`

	_, err := r.db.ExecContext(ctx, query,
		execution.ID,
		execution.LoopID,
		execution.TenantID,
		execution.ExecutionName,
		execution.TriggeredBy,
		execution.TriggerType,
		execution.Status,
		execution.CurrentIteration,
		execution.TotalIterations,
		execution.CurrentStage,
		execution.ProgressPercentage,
		execution.BestIteration,
		execution.BestParameters,
		execution.BestMetrics,
		execution.TerminationReason,
		execution.StartedAt,
		execution.CompletedAt,
		execution.TotalDurationSeconds,
		execution.Metadata,
	)

	if err != nil {
		return fmt.Errorf("failed to create loop execution: %w", err)
	}

	return nil
}

// GetByID retrieves a loop execution by ID
func (r *loopExecutionRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.LoopExecution, error) {
	query := `
		SELECT id, loop_id, tenant_id,
			   execution_name, triggered_by, trigger_type,
			   status, current_iteration, total_iterations,
			   current_stage, progress_percentage,
			   best_iteration, best_parameters, best_metrics,
			   termination_reason,
			   started_at, completed_at, total_duration_seconds,
			   metadata, created_at, updated_at
		FROM loop_executions
		WHERE id = $1
	`

	execution := &models.LoopExecution{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&execution.ID,
		&execution.LoopID,
		&execution.TenantID,
		&execution.ExecutionName,
		&execution.TriggeredBy,
		&execution.TriggerType,
		&execution.Status,
		&execution.CurrentIteration,
		&execution.TotalIterations,
		&execution.CurrentStage,
		&execution.ProgressPercentage,
		&execution.BestIteration,
		&execution.BestParameters,
		&execution.BestMetrics,
		&execution.TerminationReason,
		&execution.StartedAt,
		&execution.CompletedAt,
		&execution.TotalDurationSeconds,
		&execution.Metadata,
		&execution.CreatedAt,
		&execution.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("loop execution not found: %s", id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get loop execution: %w", err)
	}

	return execution, nil
}

// Update updates a loop execution
func (r *loopExecutionRepository) Update(ctx context.Context, execution *models.LoopExecution) error {
	query := `
		UPDATE loop_executions
		SET status = $2, current_iteration = $3, total_iterations = $4,
		    current_stage = $5, progress_percentage = $6,
		    best_iteration = $7, best_parameters = $8, best_metrics = $9,
		    termination_reason = $10,
		    started_at = $11, completed_at = $12, total_duration_seconds = $13,
		    metadata = $14, updated_at = NOW()
		WHERE id = $1
	`

	result, err := r.db.ExecContext(ctx, query,
		execution.ID,
		execution.Status,
		execution.CurrentIteration,
		execution.TotalIterations,
		execution.CurrentStage,
		execution.ProgressPercentage,
		execution.BestIteration,
		execution.BestParameters,
		execution.BestMetrics,
		execution.TerminationReason,
		execution.StartedAt,
		execution.CompletedAt,
		execution.TotalDurationSeconds,
		execution.Metadata,
	)

	if err != nil {
		return fmt.Errorf("failed to update loop execution: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("loop execution not found: %s", execution.ID)
	}

	return nil
}

// List lists loop executions with filtering
func (r *loopExecutionRepository) List(ctx context.Context, filter *ExecutionFilter) ([]*models.LoopExecution, int, error) {
	where := "WHERE 1=1"
	args := []interface{}{}
	argPos := 1

	if filter.LoopID != nil {
		where += fmt.Sprintf(" AND loop_id = $%d", argPos)
		args = append(args, *filter.LoopID)
		argPos++
	}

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

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM loop_executions %s", where)
	var total int
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count executions: %w", err)
	}

	// Get executions
	query := fmt.Sprintf(`
		SELECT id, loop_id, tenant_id,
			   execution_name, triggered_by, trigger_type,
			   status, current_iteration, total_iterations,
			   current_stage, progress_percentage,
			   best_iteration, best_parameters, best_metrics,
			   termination_reason,
			   started_at, completed_at, total_duration_seconds,
			   metadata, created_at, updated_at
		FROM loop_executions
		%s
		ORDER BY started_at DESC
		LIMIT $%d OFFSET $%d
	`, where, argPos, argPos+1)

	args = append(args, filter.Limit, filter.Offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list executions: %w", err)
	}
	defer rows.Close()

	executions := []*models.LoopExecution{}
	for rows.Next() {
		execution := &models.LoopExecution{}
		err := rows.Scan(
			&execution.ID,
			&execution.LoopID,
			&execution.TenantID,
			&execution.ExecutionName,
			&execution.TriggeredBy,
			&execution.TriggerType,
			&execution.Status,
			&execution.CurrentIteration,
			&execution.TotalIterations,
			&execution.CurrentStage,
			&execution.ProgressPercentage,
			&execution.BestIteration,
			&execution.BestParameters,
			&execution.BestMetrics,
			&execution.TerminationReason,
			&execution.StartedAt,
			&execution.CompletedAt,
			&execution.TotalDurationSeconds,
			&execution.Metadata,
			&execution.CreatedAt,
			&execution.UpdatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan execution: %w", err)
		}
		executions = append(executions, execution)
	}

	return executions, total, nil
}

// ExecutionFilter represents filter criteria for listing executions
type ExecutionFilter struct {
	LoopID   *uuid.UUID
	TenantID *uuid.UUID
	Status   string
	Limit    int
	Offset   int
}
