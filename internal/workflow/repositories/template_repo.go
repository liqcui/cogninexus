package repositories

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/liqcui/cogninexus/internal/workflow/models"
	"github.com/lib/pq"
)

// TemplateRepository defines the interface for workflow template data access
type TemplateRepository interface {
	Create(ctx context.Context, template *models.WorkflowTemplate) error
	GetByID(ctx context.Context, id string) (*models.WorkflowTemplate, error)
	Update(ctx context.Context, template *models.WorkflowTemplate) error
	Upsert(ctx context.Context, template *models.WorkflowTemplate) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, filter *TemplateFilter) ([]*models.WorkflowTemplate, int, error)
}

// TemplateFilter represents filter criteria for listing templates
type TemplateFilter struct {
	Category   string
	Type       string
	IsPublic   *bool
	IsVerified *bool
	Limit      int
	Offset     int
}

// WorkflowTemplate represents a workflow template model
type WorkflowTemplate struct {
	ID                 string `json:"id" db:"id"`
	Name               string `json:"name" db:"name"`
	DisplayName        string `json:"display_name" db:"display_name"`
	Description        string `json:"description" db:"description"`
	LongDescription    string `json:"long_description" db:"long_description"`
	Category           string `json:"category" db:"category"`
	Type               string `json:"type" db:"type"`
	Version            string `json:"version" db:"version"`
	Spec               []byte `json:"spec" db:"spec"`
	DefaultParameters  []byte `json:"default_parameters" db:"default_parameters"`
	ParameterSchema    []byte `json:"parameter_schema" db:"parameter_schema"`
	AtomicSteps        []string `json:"atomic_steps" db:"atomic_steps"`
	Icon               string `json:"icon" db:"icon"`
	Color              string `json:"color" db:"color"`
	VisualConfig       []byte `json:"visual_config" db:"visual_config"`
	IsPublic           bool   `json:"is_public" db:"is_public"`
	IsVerified         bool   `json:"is_verified" db:"is_verified"`
	IsDeprecated       bool   `json:"is_deprecated" db:"is_deprecated"`
	UsageCount         int    `json:"usage_count" db:"usage_count"`
	Metadata           []byte `json:"metadata" db:"metadata"`
	Tags               []string `json:"tags" db:"tags"`
}

// templateRepository implements TemplateRepository
type templateRepository struct {
	db *sql.DB
}

// NewTemplateRepository creates a new template repository
func NewTemplateRepository(db *sql.DB) TemplateRepository {
	return &templateRepository{db: db}
}

// Create creates a new workflow template
func (r *templateRepository) Create(ctx context.Context, template *models.WorkflowTemplate) error {
	query := `
		INSERT INTO workflow_templates (
			id, name, display_name, description, long_description,
			category, type, version, spec,
			default_parameters, parameter_schema, atomic_steps,
			icon, color, visual_config,
			is_public, is_verified, is_deprecated, usage_count,
			metadata, tags,
			created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21,
			NOW(), NOW()
		)
	`

	_, err := r.db.ExecContext(ctx, query,
		template.ID,
		template.Name,
		template.DisplayName,
		template.Description,
		template.LongDescription,
		template.Category,
		template.Type,
		template.Version,
		string(template.Spec),
		string(template.DefaultParameters),
		string(template.ParameterSchema),
		pq.Array(template.AtomicSteps),
		template.Icon,
		template.Color,
		string(template.VisualConfig),
		template.IsPublic,
		template.IsVerified,
		template.IsDeprecated,
		template.UsageCount,
		string(template.Metadata),
		pq.Array(template.Tags),
	)

	if err != nil {
		return fmt.Errorf("failed to create template: %w", err)
	}

	return nil
}

// GetByID retrieves a template by ID
func (r *templateRepository) GetByID(ctx context.Context, id string) (*models.WorkflowTemplate, error) {
	query := `
		SELECT id, name, display_name, description, long_description,
			   category, type, version, spec,
			   default_parameters, parameter_schema, atomic_steps,
			   icon, color, visual_config,
			   is_public, is_verified, is_deprecated, usage_count,
			   metadata, tags,
			   created_at, updated_at
		FROM workflow_templates
		WHERE id = $1
	`

	template := &models.WorkflowTemplate{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&template.ID,
		&template.Name,
		&template.DisplayName,
		&template.Description,
		&template.LongDescription,
		&template.Category,
		&template.Type,
		&template.Version,
		&template.Spec,
		&template.DefaultParameters,
		&template.ParameterSchema,
		pq.Array(&template.AtomicSteps),
		&template.Icon,
		&template.Color,
		&template.VisualConfig,
		&template.IsPublic,
		&template.IsVerified,
		&template.IsDeprecated,
		&template.UsageCount,
		&template.Metadata,
		pq.Array(&template.Tags),
		&template.CreatedAt,
		&template.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("template not found: %s", id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get template: %w", err)
	}

	return template, nil
}

// Update updates a workflow template
func (r *templateRepository) Update(ctx context.Context, template *models.WorkflowTemplate) error {
	query := `
		UPDATE workflow_templates
		SET name = $2, display_name = $3, description = $4, long_description = $5,
		    category = $6, type = $7, version = $8, spec = $9,
		    default_parameters = $10, parameter_schema = $11, atomic_steps = $12,
		    icon = $13, color = $14, visual_config = $15,
		    is_public = $16, is_verified = $17, is_deprecated = $18,
		    metadata = $19, tags = $20,
		    updated_at = NOW()
		WHERE id = $1
	`

	result, err := r.db.ExecContext(ctx, query,
		template.ID,
		template.Name,
		template.DisplayName,
		template.Description,
		template.LongDescription,
		template.Category,
		template.Type,
		template.Version,
		string(template.Spec),
		string(template.DefaultParameters),
		string(template.ParameterSchema),
		pq.Array(template.AtomicSteps),
		template.Icon,
		template.Color,
		string(template.VisualConfig),
		template.IsPublic,
		template.IsVerified,
		template.IsDeprecated,
		string(template.Metadata),
		pq.Array(template.Tags),
	)

	if err != nil {
		return fmt.Errorf("failed to update template: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("template not found: %s", template.ID)
	}

	return nil
}

// Upsert inserts or updates a template
func (r *templateRepository) Upsert(ctx context.Context, template *models.WorkflowTemplate) error {
	query := `
		INSERT INTO workflow_templates (
			id, name, display_name, description, long_description,
			category, type, version, spec,
			default_parameters, parameter_schema, atomic_steps,
			icon, color, visual_config,
			is_public, is_verified, is_deprecated, usage_count,
			metadata, tags,
			created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21,
			NOW(), NOW()
		)
		ON CONFLICT (id) DO UPDATE SET
			name = EXCLUDED.name,
			display_name = EXCLUDED.display_name,
			description = EXCLUDED.description,
			long_description = EXCLUDED.long_description,
			category = EXCLUDED.category,
			type = EXCLUDED.type,
			version = EXCLUDED.version,
			spec = EXCLUDED.spec,
			default_parameters = EXCLUDED.default_parameters,
			parameter_schema = EXCLUDED.parameter_schema,
			atomic_steps = EXCLUDED.atomic_steps,
			icon = EXCLUDED.icon,
			color = EXCLUDED.color,
			visual_config = EXCLUDED.visual_config,
			is_public = EXCLUDED.is_public,
			is_verified = EXCLUDED.is_verified,
			is_deprecated = EXCLUDED.is_deprecated,
			metadata = EXCLUDED.metadata,
			tags = EXCLUDED.tags,
			updated_at = NOW()
	`

	_, err := r.db.ExecContext(ctx, query,
		template.ID,
		template.Name,
		template.DisplayName,
		template.Description,
		template.LongDescription,
		template.Category,
		template.Type,
		template.Version,
		string(template.Spec),
		string(template.DefaultParameters),
		string(template.ParameterSchema),
		pq.Array(template.AtomicSteps),
		template.Icon,
		template.Color,
		string(template.VisualConfig),
		template.IsPublic,
		template.IsVerified,
		template.IsDeprecated,
		template.UsageCount,
		string(template.Metadata),
		pq.Array(template.Tags),
	)

	if err != nil {
		return fmt.Errorf("failed to upsert template: %w", err)
	}

	return nil
}

// Delete deletes a template
func (r *templateRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM workflow_templates WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete template: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("template not found: %s", id)
	}

	return nil
}

// List lists templates with filtering
func (r *templateRepository) List(ctx context.Context, filter *TemplateFilter) ([]*models.WorkflowTemplate, int, error) {
	where := "WHERE 1=1"
	args := []interface{}{}
	argPos := 1

	if filter.Category != "" {
		where += fmt.Sprintf(" AND category = $%d", argPos)
		args = append(args, filter.Category)
		argPos++
	}

	if filter.Type != "" {
		where += fmt.Sprintf(" AND type = $%d", argPos)
		args = append(args, filter.Type)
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

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM workflow_templates %s", where)
	var total int
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count templates: %w", err)
	}

	// Get templates
	query := fmt.Sprintf(`
		SELECT id, name, display_name, description, long_description,
			   category, type, version, spec,
			   default_parameters, parameter_schema, atomic_steps,
			   icon, color, visual_config,
			   is_public, is_verified, is_deprecated, usage_count,
			   metadata, tags,
			   created_at, updated_at
		FROM workflow_templates
		%s
		ORDER BY category, name
		LIMIT $%d OFFSET $%d
	`, where, argPos, argPos+1)

	args = append(args, filter.Limit, filter.Offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list templates: %w", err)
	}
	defer rows.Close()

	templates := []*models.WorkflowTemplate{}
	for rows.Next() {
		template := &models.WorkflowTemplate{}
		err := rows.Scan(
			&template.ID,
			&template.Name,
			&template.DisplayName,
			&template.Description,
			&template.LongDescription,
			&template.Category,
			&template.Type,
			&template.Version,
			&template.Spec,
			&template.DefaultParameters,
			&template.ParameterSchema,
			pq.Array(&template.AtomicSteps),
			&template.Icon,
			&template.Color,
			&template.VisualConfig,
			&template.IsPublic,
			&template.IsVerified,
			&template.IsDeprecated,
			&template.UsageCount,
			&template.Metadata,
			pq.Array(&template.Tags),
			&template.CreatedAt,
			&template.UpdatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan template: %w", err)
		}
		templates = append(templates, template)
	}

	return templates, total, nil
}
