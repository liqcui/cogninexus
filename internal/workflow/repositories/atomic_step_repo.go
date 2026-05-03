package repositories

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/lib/pq"
	"github.com/liqcui/cogninexus/internal/workflow/models"
)

// AtomicStepRepository defines the interface for atomic step data access
type AtomicStepRepository interface {
	Create(ctx context.Context, step *models.AtomicStep) error
	GetByID(ctx context.Context, id string) (*models.AtomicStep, error)
	List(ctx context.Context, filter *AtomicStepFilter) ([]*models.AtomicStep, int, error)
	Upsert(ctx context.Context, step *models.AtomicStep) error
	Delete(ctx context.Context, id string) error
}

// AtomicStepFilter represents filter criteria for listing atomic steps
type AtomicStepFilter struct {
	Category    string
	IsPublic    *bool
	IsVerified  *bool
	GPURequired *bool
	Limit       int
	Offset      int
}

// atomicStepRepository implements AtomicStepRepository
type atomicStepRepository struct {
	db *sql.DB
}

// NewAtomicStepRepository creates a new atomic step repository
func NewAtomicStepRepository(db *sql.DB) AtomicStepRepository {
	return &atomicStepRepository{db: db}
}

// Create creates a new atomic step
func (r *atomicStepRepository) Create(ctx context.Context, step *models.AtomicStep) error {
	query := `
		INSERT INTO atomic_steps (
			id, name, display_name, description, category, version,
			tenant_id, created_by,
			container_image, container_command, container_args, container_env,
			inputs, outputs, resources,
			icon, color,
			is_public, is_verified,
			gpu_required, privileged_required,
			usage_count, created_at, updated_at, metadata, tags
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15,
			$16, $17, $18, $19, $20, $21, $22, NOW(), NOW(), $23, $24
		)
	`

	_, err := r.db.ExecContext(ctx, query,
		step.ID,
		step.Name,
		step.DisplayName,
		step.Description,
		step.Category,
		step.Version,
		step.TenantID,
		step.CreatedBy,
		step.ContainerImage,
		string(step.ContainerCommand),
		string(step.ContainerArgs),
		string(step.ContainerEnv),
		string(step.Inputs),
		string(step.Outputs),
		string(step.Resources),
		step.Icon,
		step.Color,
		step.IsPublic,
		step.IsVerified,
		step.GPURequired,
		step.PrivilegedRequired,
		step.UsageCount,
		string(step.Metadata),
		pq.Array(step.Tags),
	)

	if err != nil {
		return fmt.Errorf("failed to create atomic step: %w", err)
	}

	return nil
}

// GetByID retrieves an atomic step by ID
func (r *atomicStepRepository) GetByID(ctx context.Context, id string) (*models.AtomicStep, error) {
	query := `
		SELECT id, name, display_name, description, category, version,
			   tenant_id, created_by,
			   container_image, container_command, container_args, container_env,
			   inputs, outputs, resources,
			   icon, color,
			   is_public, is_verified,
			   gpu_required, privileged_required,
			   usage_count, created_at, updated_at, metadata, tags
		FROM atomic_steps
		WHERE id = $1
	`

	step := &models.AtomicStep{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&step.ID,
		&step.Name,
		&step.DisplayName,
		&step.Description,
		&step.Category,
		&step.Version,
		&step.TenantID,
		&step.CreatedBy,
		&step.ContainerImage,
		&step.ContainerCommand,
		&step.ContainerArgs,
		&step.ContainerEnv,
		&step.Inputs,
		&step.Outputs,
		&step.Resources,
		&step.Icon,
		&step.Color,
		&step.IsPublic,
		&step.IsVerified,
		&step.GPURequired,
		&step.PrivilegedRequired,
		&step.UsageCount,
		&step.CreatedAt,
		&step.UpdatedAt,
		&step.Metadata,
		pq.Array(&step.Tags),
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("atomic step not found: %s", id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get atomic step: %w", err)
	}

	return step, nil
}

// List lists atomic steps with filtering and pagination
func (r *atomicStepRepository) List(ctx context.Context, filter *AtomicStepFilter) ([]*models.AtomicStep, int, error) {
	// Build WHERE clause
	where := "WHERE 1=1"
	args := []interface{}{}
	argPos := 1

	if filter.Category != "" {
		where += fmt.Sprintf(" AND category = $%d", argPos)
		args = append(args, filter.Category)
		argPos++
	}

	if filter.IsPublic != nil {
		where += fmt.Sprintf(" AND is_public = $%d", argPos)
		args = append(args, *filter.IsPublic)
		argPos++
	}

	if filter.IsVerified != nil {
		where += fmt.Sprintf(" AND is_verified = $%d", argPos)
		args = append(args, *filter.IsVerified)
		argPos++
	}

	if filter.GPURequired != nil {
		where += fmt.Sprintf(" AND gpu_required = $%d", argPos)
		args = append(args, *filter.GPURequired)
		argPos++
	}

	// Get total count
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM atomic_steps %s", where)
	var total int
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count atomic steps: %w", err)
	}

	// Get steps
	query := fmt.Sprintf(`
		SELECT id, name, display_name, description, category, version,
			   tenant_id, created_by,
			   container_image, container_command, container_args, container_env,
			   inputs, outputs, resources,
			   icon, color,
			   is_public, is_verified,
			   gpu_required, privileged_required,
			   usage_count, created_at, updated_at, metadata, tags
		FROM atomic_steps
		%s
		ORDER BY category, name
		LIMIT $%d OFFSET $%d
	`, where, argPos, argPos+1)

	args = append(args, filter.Limit, filter.Offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list atomic steps: %w", err)
	}
	defer rows.Close()

	steps := []*models.AtomicStep{}
	for rows.Next() {
		step := &models.AtomicStep{}
		err := rows.Scan(
			&step.ID,
			&step.Name,
			&step.DisplayName,
			&step.Description,
			&step.Category,
			&step.Version,
			&step.TenantID,
			&step.CreatedBy,
			&step.ContainerImage,
			&step.ContainerCommand,
			&step.ContainerArgs,
			&step.ContainerEnv,
			&step.Inputs,
			&step.Outputs,
			&step.Resources,
			&step.Icon,
			&step.Color,
			&step.IsPublic,
			&step.IsVerified,
			&step.GPURequired,
			&step.PrivilegedRequired,
			&step.UsageCount,
			&step.CreatedAt,
			&step.UpdatedAt,
			&step.Metadata,
			pq.Array(&step.Tags),
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan atomic step: %w", err)
		}
		steps = append(steps, step)
	}

	return steps, total, nil
}

// Upsert inserts or updates an atomic step
func (r *atomicStepRepository) Upsert(ctx context.Context, step *models.AtomicStep) error {
	query := `
		INSERT INTO atomic_steps (
			id, name, display_name, description, category, version,
			tenant_id, created_by,
			container_image, container_command, container_args, container_env,
			inputs, outputs, resources,
			icon, color,
			is_public, is_verified,
			gpu_required, privileged_required,
			usage_count, created_at, updated_at, metadata, tags
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15,
			$16, $17, $18, $19, $20, $21, $22, NOW(), NOW(), $23, $24
		)
		ON CONFLICT (id) DO UPDATE SET
			name = EXCLUDED.name,
			display_name = EXCLUDED.display_name,
			description = EXCLUDED.description,
			category = EXCLUDED.category,
			version = EXCLUDED.version,
			container_image = EXCLUDED.container_image,
			container_command = EXCLUDED.container_command,
			container_args = EXCLUDED.container_args,
			container_env = EXCLUDED.container_env,
			inputs = EXCLUDED.inputs,
			outputs = EXCLUDED.outputs,
			resources = EXCLUDED.resources,
			icon = EXCLUDED.icon,
			color = EXCLUDED.color,
			is_public = EXCLUDED.is_public,
			is_verified = EXCLUDED.is_verified,
			gpu_required = EXCLUDED.gpu_required,
			privileged_required = EXCLUDED.privileged_required,
			metadata = EXCLUDED.metadata,
			tags = EXCLUDED.tags,
			updated_at = NOW()
	`

	_, err := r.db.ExecContext(ctx, query,
		step.ID,
		step.Name,
		step.DisplayName,
		step.Description,
		step.Category,
		step.Version,
		step.TenantID,
		step.CreatedBy,
		step.ContainerImage,
		string(step.ContainerCommand),
		string(step.ContainerArgs),
		string(step.ContainerEnv),
		string(step.Inputs),
		string(step.Outputs),
		string(step.Resources),
		step.Icon,
		step.Color,
		step.IsPublic,
		step.IsVerified,
		step.GPURequired,
		step.PrivilegedRequired,
		step.UsageCount,
		string(step.Metadata),
		pq.Array(step.Tags),
	)

	if err != nil {
		return fmt.Errorf("failed to upsert atomic step: %w", err)
	}

	return nil
}

// Delete deletes an atomic step
func (r *atomicStepRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM atomic_steps WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete atomic step: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("atomic step not found: %s", id)
	}

	return nil
}
