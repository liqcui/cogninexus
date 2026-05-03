package repositories

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/liqcui/cogninexus/internal/workflow/models"
	"github.com/lib/pq"
)

// loopIterationRepository implements loop iteration data access
type loopIterationRepository struct {
	db *sql.DB
}

// NewLoopIterationRepository creates a new loop iteration repository
func NewLoopIterationRepository(db *sql.DB) *loopIterationRepository {
	return &loopIterationRepository{db: db}
}

// Create creates a new loop iteration
func (r *loopIterationRepository) Create(ctx context.Context, iteration *models.LoopIteration) error {
	query := `
		INSERT INTO loop_iterations (
			id, loop_execution_id, iteration_number,
			input_parameters, stages_completed, current_stage,
			test_workflow_id, analysis_workflow_id,
			test_results, analysis_results, baseline_comparison, ai_suggestions,
			metrics, improvement_rate, next_parameters,
			status, started_at, completed_at, duration_seconds,
			metadata, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20,
			NOW(), NOW()
		)
	`

	_, err := r.db.ExecContext(ctx, query,
		iteration.ID,
		iteration.LoopExecutionID,
		iteration.IterationNumber,
		iteration.InputParameters,
		pq.Array(iteration.StagesCompleted),
		iteration.CurrentStage,
		iteration.TestWorkflowID,
		iteration.AnalysisWorkflowID,
		iteration.TestResults,
		iteration.AnalysisResults,
		iteration.BaselineComparison,
		iteration.AISuggestions,
		iteration.Metrics,
		iteration.ImprovementRate,
		iteration.NextParameters,
		iteration.Status,
		iteration.StartedAt,
		iteration.CompletedAt,
		iteration.DurationSeconds,
		iteration.Metadata,
	)

	if err != nil {
		return fmt.Errorf("failed to create iteration: %w", err)
	}

	return nil
}

// GetByID retrieves an iteration by ID
func (r *loopIterationRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.LoopIteration, error) {
	query := `
		SELECT id, loop_execution_id, iteration_number,
			   input_parameters, stages_completed, current_stage,
			   test_workflow_id, analysis_workflow_id,
			   test_results, analysis_results, baseline_comparison, ai_suggestions,
			   metrics, improvement_rate, next_parameters,
			   status, started_at, completed_at, duration_seconds,
			   metadata, created_at, updated_at
		FROM loop_iterations
		WHERE id = $1
	`

	iteration := &models.LoopIteration{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&iteration.ID,
		&iteration.LoopExecutionID,
		&iteration.IterationNumber,
		&iteration.InputParameters,
		pq.Array(&iteration.StagesCompleted),
		&iteration.CurrentStage,
		&iteration.TestWorkflowID,
		&iteration.AnalysisWorkflowID,
		&iteration.TestResults,
		&iteration.AnalysisResults,
		&iteration.BaselineComparison,
		&iteration.AISuggestions,
		&iteration.Metrics,
		&iteration.ImprovementRate,
		&iteration.NextParameters,
		&iteration.Status,
		&iteration.StartedAt,
		&iteration.CompletedAt,
		&iteration.DurationSeconds,
		&iteration.Metadata,
		&iteration.CreatedAt,
		&iteration.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("iteration not found: %s", id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get iteration: %w", err)
	}

	return iteration, nil
}

// Update updates an iteration
func (r *loopIterationRepository) Update(ctx context.Context, iteration *models.LoopIteration) error {
	query := `
		UPDATE loop_iterations
		SET input_parameters = $2, stages_completed = $3, current_stage = $4,
		    test_workflow_id = $5, analysis_workflow_id = $6,
		    test_results = $7, analysis_results = $8, baseline_comparison = $9, ai_suggestions = $10,
		    metrics = $11, improvement_rate = $12, next_parameters = $13,
		    status = $14, started_at = $15, completed_at = $16, duration_seconds = $17,
		    metadata = $18, updated_at = NOW()
		WHERE id = $1
	`

	result, err := r.db.ExecContext(ctx, query,
		iteration.ID,
		iteration.InputParameters,
		pq.Array(iteration.StagesCompleted),
		iteration.CurrentStage,
		iteration.TestWorkflowID,
		iteration.AnalysisWorkflowID,
		iteration.TestResults,
		iteration.AnalysisResults,
		iteration.BaselineComparison,
		iteration.AISuggestions,
		iteration.Metrics,
		iteration.ImprovementRate,
		iteration.NextParameters,
		iteration.Status,
		iteration.StartedAt,
		iteration.CompletedAt,
		iteration.DurationSeconds,
		iteration.Metadata,
	)

	if err != nil {
		return fmt.Errorf("failed to update iteration: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("iteration not found: %s", iteration.ID)
	}

	return nil
}

// GetByExecutionID retrieves all iterations for an execution
func (r *loopIterationRepository) GetByExecutionID(ctx context.Context, executionID uuid.UUID) ([]*models.LoopIteration, error) {
	query := `
		SELECT id, loop_execution_id, iteration_number,
			   input_parameters, stages_completed, current_stage,
			   test_workflow_id, analysis_workflow_id,
			   test_results, analysis_results, baseline_comparison, ai_suggestions,
			   metrics, improvement_rate, next_parameters,
			   status, started_at, completed_at, duration_seconds,
			   metadata, created_at, updated_at
		FROM loop_iterations
		WHERE loop_execution_id = $1
		ORDER BY iteration_number ASC
	`

	rows, err := r.db.QueryContext(ctx, query, executionID)
	if err != nil {
		return nil, fmt.Errorf("failed to query iterations: %w", err)
	}
	defer rows.Close()

	iterations := []*models.LoopIteration{}
	for rows.Next() {
		iteration := &models.LoopIteration{}
		err := rows.Scan(
			&iteration.ID,
			&iteration.LoopExecutionID,
			&iteration.IterationNumber,
			&iteration.InputParameters,
			pq.Array(&iteration.StagesCompleted),
			&iteration.CurrentStage,
			&iteration.TestWorkflowID,
			&iteration.AnalysisWorkflowID,
			&iteration.TestResults,
			&iteration.AnalysisResults,
			&iteration.BaselineComparison,
			&iteration.AISuggestions,
			&iteration.Metrics,
			&iteration.ImprovementRate,
			&iteration.NextParameters,
			&iteration.Status,
			&iteration.StartedAt,
			&iteration.CompletedAt,
			&iteration.DurationSeconds,
			&iteration.Metadata,
			&iteration.CreatedAt,
			&iteration.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan iteration: %w", err)
		}
		iterations = append(iterations, iteration)
	}

	return iterations, nil
}
