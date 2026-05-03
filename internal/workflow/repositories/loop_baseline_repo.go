package repositories

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/liqcui/cogninexus/internal/workflow/models"
)

// loopBaselineRepository implements loop baseline data access
type loopBaselineRepository struct {
	db *sql.DB
}

// NewLoopBaselineRepository creates a new loop baseline repository
func NewLoopBaselineRepository(db *sql.DB) *loopBaselineRepository {
	return &loopBaselineRepository{db: db}
}

// Create creates a new baseline
func (r *loopBaselineRepository) Create(ctx context.Context, baseline *models.LoopBaseline) error {
	query := `
		INSERT INTO loop_baselines (
			id, loop_id, tenant_id,
			baseline_name, baseline_type,
			parameters, metrics,
			source_iteration_id, source_description,
			is_active, metadata,
			created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, NOW(), NOW()
		)
	`

	_, err := r.db.ExecContext(ctx, query,
		baseline.ID,
		baseline.LoopID,
		baseline.TenantID,
		baseline.BaselineName,
		baseline.BaselineType,
		baseline.Parameters,
		baseline.Metrics,
		baseline.SourceIterationID,
		baseline.SourceDescription,
		baseline.IsActive,
		baseline.Metadata,
	)

	if err != nil {
		return fmt.Errorf("failed to create baseline: %w", err)
	}

	return nil
}

// GetByID retrieves a baseline by ID
func (r *loopBaselineRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.LoopBaseline, error) {
	query := `
		SELECT id, loop_id, tenant_id,
			   baseline_name, baseline_type,
			   parameters, metrics,
			   source_iteration_id, source_description,
			   is_active, metadata,
			   created_at, updated_at
		FROM loop_baselines
		WHERE id = $1
	`

	baseline := &models.LoopBaseline{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&baseline.ID,
		&baseline.LoopID,
		&baseline.TenantID,
		&baseline.BaselineName,
		&baseline.BaselineType,
		&baseline.Parameters,
		&baseline.Metrics,
		&baseline.SourceIterationID,
		&baseline.SourceDescription,
		&baseline.IsActive,
		&baseline.Metadata,
		&baseline.CreatedAt,
		&baseline.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("baseline not found: %s", id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get baseline: %w", err)
	}

	return baseline, nil
}

// GetActiveBaseline retrieves the active baseline for a loop
func (r *loopBaselineRepository) GetActiveBaseline(ctx context.Context, loopID uuid.UUID) (*models.LoopBaseline, error) {
	query := `
		SELECT id, loop_id, tenant_id,
			   baseline_name, baseline_type,
			   parameters, metrics,
			   source_iteration_id, source_description,
			   is_active, metadata,
			   created_at, updated_at
		FROM loop_baselines
		WHERE loop_id = $1 AND is_active = true
		LIMIT 1
	`

	baseline := &models.LoopBaseline{}
	err := r.db.QueryRowContext(ctx, query, loopID).Scan(
		&baseline.ID,
		&baseline.LoopID,
		&baseline.TenantID,
		&baseline.BaselineName,
		&baseline.BaselineType,
		&baseline.Parameters,
		&baseline.Metrics,
		&baseline.SourceIterationID,
		&baseline.SourceDescription,
		&baseline.IsActive,
		&baseline.Metadata,
		&baseline.CreatedAt,
		&baseline.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("no active baseline found for loop: %s", loopID)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get active baseline: %w", err)
	}

	return baseline, nil
}

// SetActiveBaseline sets a baseline as active and deactivates others
func (r *loopBaselineRepository) SetActiveBaseline(ctx context.Context, loopID uuid.UUID, baselineID uuid.UUID) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Deactivate all baselines for this loop
	_, err = tx.ExecContext(ctx,
		"UPDATE loop_baselines SET is_active = false, updated_at = NOW() WHERE loop_id = $1",
		loopID,
	)
	if err != nil {
		return fmt.Errorf("failed to deactivate baselines: %w", err)
	}

	// Activate the specified baseline
	result, err := tx.ExecContext(ctx,
		"UPDATE loop_baselines SET is_active = true, updated_at = NOW() WHERE id = $1 AND loop_id = $2",
		baselineID, loopID,
	)
	if err != nil {
		return fmt.Errorf("failed to activate baseline: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("baseline not found: %s", baselineID)
	}

	return tx.Commit()
}

// List lists all baselines for a loop
func (r *loopBaselineRepository) List(ctx context.Context, loopID uuid.UUID) ([]*models.LoopBaseline, error) {
	query := `
		SELECT id, loop_id, tenant_id,
			   baseline_name, baseline_type,
			   parameters, metrics,
			   source_iteration_id, source_description,
			   is_active, metadata,
			   created_at, updated_at
		FROM loop_baselines
		WHERE loop_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, loopID)
	if err != nil {
		return nil, fmt.Errorf("failed to query baselines: %w", err)
	}
	defer rows.Close()

	baselines := []*models.LoopBaseline{}
	for rows.Next() {
		baseline := &models.LoopBaseline{}
		err := rows.Scan(
			&baseline.ID,
			&baseline.LoopID,
			&baseline.TenantID,
			&baseline.BaselineName,
			&baseline.BaselineType,
			&baseline.Parameters,
			&baseline.Metrics,
			&baseline.SourceIterationID,
			&baseline.SourceDescription,
			&baseline.IsActive,
			&baseline.Metadata,
			&baseline.CreatedAt,
			&baseline.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan baseline: %w", err)
		}
		baselines = append(baselines, baseline)
	}

	return baselines, nil
}
