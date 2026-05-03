package workflow

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

// TemplateRepository handles database operations for workflow templates
type TemplateRepository struct {
	db *sql.DB
}

// NewTemplateRepository creates a new template repository
func NewTemplateRepository(db *sql.DB) *TemplateRepository {
	return &TemplateRepository{db: db}
}

// Template represents a workflow template in the database
type Template struct {
	ID                       string          `json:"id"`
	Name                     string          `json:"name"`
	TenantID                 *string         `json:"tenant_id,omitempty"`
	Description              string          `json:"description"`
	Spec                     json.RawMessage `json:"spec"`
	IsPublic                 bool            `json:"is_public"`
	CreatedBy                string          `json:"created_by"`
	Category                 string          `json:"category"`
	Type                     string          `json:"type"`
	Version                  string          `json:"version"`
	Author                   string          `json:"author"`
	Tags                     []string        `json:"tags"`
	Icon                     string          `json:"icon"`
	Color                    string          `json:"color"`
	GPURequired              bool            `json:"gpu_required"`
	PrivilegedRequired       bool            `json:"privileged_required"`
	EstimatedDurationMinutes int             `json:"estimated_duration_minutes"`
	IsBuiltin                bool            `json:"is_builtin"`
	DisplayOrder             int             `json:"display_order"`
	WizardConfig             json.RawMessage `json:"wizard_config,omitempty"`
	UIConfig                 json.RawMessage `json:"ui_config,omitempty"`
	Parameters               json.RawMessage `json:"parameters,omitempty"`
	CreatedAt                time.Time       `json:"created_at"`
	UpdatedAt                time.Time       `json:"updated_at"`
}

// CreateTemplate creates a new workflow template
func (r *TemplateRepository) CreateTemplate(ctx context.Context, template *Template) error {
	query := `
		INSERT INTO public.workflow_templates (
			id, name, tenant_id, description, spec, is_public, created_by,
			category, type, version, author, tags, icon, color,
			gpu_required, privileged_required, estimated_duration_minutes,
			is_builtin, display_order, wizard_config, ui_config, parameters
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14,
			$15, $16, $17, $18, $19, $20, $21, $22
		)
		RETURNING created_at, updated_at
	`

	// Generate ID if not provided
	if template.ID == "" {
		template.ID = uuid.New().String()
	}

	err := r.db.QueryRowContext(
		ctx, query,
		template.ID, template.Name, template.TenantID, template.Description,
		template.Spec, template.IsPublic, template.CreatedBy,
		template.Category, template.Type, template.Version, template.Author,
		pq.Array(template.Tags), template.Icon, template.Color,
		template.GPURequired, template.PrivilegedRequired, template.EstimatedDurationMinutes,
		template.IsBuiltin, template.DisplayOrder, template.WizardConfig,
		template.UIConfig, template.Parameters,
	).Scan(&template.CreatedAt, &template.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create template: %w", err)
	}

	return nil
}

// GetTemplateByID retrieves a template by ID
func (r *TemplateRepository) GetTemplateByID(ctx context.Context, id string) (*Template, error) {
	query := `
		SELECT id, name, tenant_id, description, spec, is_public, created_by,
		       category, type, version, author, tags, icon, color,
		       gpu_required, privileged_required, estimated_duration_minutes,
		       is_builtin, display_order, wizard_config, ui_config, parameters,
		       created_at, updated_at
		FROM public.workflow_templates
		WHERE id = $1
	`

	template := &Template{}
	var tags pq.StringArray
	var wizardConfig, uiConfig, parameters sql.NullString

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&template.ID, &template.Name, &template.TenantID, &template.Description,
		&template.Spec, &template.IsPublic, &template.CreatedBy,
		&template.Category, &template.Type, &template.Version, &template.Author,
		&tags, &template.Icon, &template.Color,
		&template.GPURequired, &template.PrivilegedRequired, &template.EstimatedDurationMinutes,
		&template.IsBuiltin, &template.DisplayOrder, &wizardConfig,
		&uiConfig, &parameters,
		&template.CreatedAt, &template.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("template not found: %s", id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get template: %w", err)
	}

	template.Tags = tags

	// Handle nullable JSON fields
	if wizardConfig.Valid {
		template.WizardConfig = json.RawMessage(wizardConfig.String)
	}
	if uiConfig.Valid {
		template.UIConfig = json.RawMessage(uiConfig.String)
	}
	if parameters.Valid {
		template.Parameters = json.RawMessage(parameters.String)
	}

	return template, nil
}

// GetTemplateByName retrieves a template by name
func (r *TemplateRepository) GetTemplateByName(ctx context.Context, name string, tenantID *string) (*Template, error) {
	query := `
		SELECT id, name, tenant_id, description, spec, is_public, created_by,
		       category, type, version, author, tags, icon, color,
		       gpu_required, privileged_required, estimated_duration_minutes,
		       is_builtin, display_order, wizard_config, ui_config, parameters,
		       created_at, updated_at
		FROM public.workflow_templates
		WHERE name = $1 AND (is_public = true OR is_builtin = true OR tenant_id = $2)
		ORDER BY is_builtin DESC, created_at DESC
		LIMIT 1
	`

	template := &Template{}
	var tags pq.StringArray
	var wizardConfig, uiConfig, parameters sql.NullString

	err := r.db.QueryRowContext(ctx, query, name, tenantID).Scan(
		&template.ID, &template.Name, &template.TenantID, &template.Description,
		&template.Spec, &template.IsPublic, &template.CreatedBy,
		&template.Category, &template.Type, &template.Version, &template.Author,
		&tags, &template.Icon, &template.Color,
		&template.GPURequired, &template.PrivilegedRequired, &template.EstimatedDurationMinutes,
		&template.IsBuiltin, &template.DisplayOrder, &wizardConfig,
		&uiConfig, &parameters,
		&template.CreatedAt, &template.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("template not found: %s", name)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get template: %w", err)
	}

	template.Tags = tags

	// Handle nullable JSON fields
	if wizardConfig.Valid {
		template.WizardConfig = json.RawMessage(wizardConfig.String)
	}
	if uiConfig.Valid {
		template.UIConfig = json.RawMessage(uiConfig.String)
	}
	if parameters.Valid {
		template.Parameters = json.RawMessage(parameters.String)
	}

	return template, nil
}

// ListTemplates lists all accessible templates for a tenant
func (r *TemplateRepository) ListTemplates(ctx context.Context, tenantID *string, category string) ([]*Template, error) {
	query := `
		SELECT id, name, tenant_id, description, spec, is_public, created_by,
		       category, type, version, author, tags, icon, color,
		       gpu_required, privileged_required, estimated_duration_minutes,
		       is_builtin, display_order, wizard_config, ui_config, parameters,
		       created_at, updated_at
		FROM public.workflow_templates
		WHERE (is_public = true OR is_builtin = true OR tenant_id = $1)
		  AND ($2 = '' OR category = $2)
		ORDER BY is_builtin DESC, display_order ASC, created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, tenantID, category)
	if err != nil {
		return nil, fmt.Errorf("failed to list templates: %w", err)
	}
	defer rows.Close()

	templates := make([]*Template, 0)

	for rows.Next() {
		template := &Template{}
		var tags pq.StringArray
		var wizardConfig, uiConfig, parameters sql.NullString

		err := rows.Scan(
			&template.ID, &template.Name, &template.TenantID, &template.Description,
			&template.Spec, &template.IsPublic, &template.CreatedBy,
			&template.Category, &template.Type, &template.Version, &template.Author,
			&tags, &template.Icon, &template.Color,
			&template.GPURequired, &template.PrivilegedRequired, &template.EstimatedDurationMinutes,
			&template.IsBuiltin, &template.DisplayOrder, &wizardConfig,
			&uiConfig, &parameters,
			&template.CreatedAt, &template.UpdatedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("failed to scan template: %w", err)
		}

		template.Tags = tags

		// Handle nullable JSON fields
		if wizardConfig.Valid {
			template.WizardConfig = json.RawMessage(wizardConfig.String)
		}
		if uiConfig.Valid {
			template.UIConfig = json.RawMessage(uiConfig.String)
		}
		if parameters.Valid {
			template.Parameters = json.RawMessage(parameters.String)
		}

		templates = append(templates, template)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating templates: %w", err)
	}

	return templates, nil
}

// SearchTemplates searches templates by query string
func (r *TemplateRepository) SearchTemplates(ctx context.Context, tenantID *string, query string) ([]*Template, error) {
	sqlQuery := `
		SELECT id, name, tenant_id, description, spec, is_public, created_by,
		       category, type, version, author, tags, icon, color,
		       gpu_required, privileged_required, estimated_duration_minutes,
		       is_builtin, display_order, wizard_config, ui_config, parameters,
		       created_at, updated_at
		FROM public.workflow_templates
		WHERE (is_public = true OR is_builtin = true OR tenant_id = $1)
		  AND (
		    LOWER(name) LIKE LOWER($2) OR
		    LOWER(description) LIKE LOWER($2) OR
		    EXISTS (SELECT 1 FROM unnest(tags) tag WHERE LOWER(tag) LIKE LOWER($2))
		  )
		ORDER BY is_builtin DESC, display_order ASC, created_at DESC
	`

	searchPattern := "%" + query + "%"
	rows, err := r.db.QueryContext(ctx, sqlQuery, tenantID, searchPattern)
	if err != nil {
		return nil, fmt.Errorf("failed to search templates: %w", err)
	}
	defer rows.Close()

	templates := make([]*Template, 0)

	for rows.Next() {
		template := &Template{}
		var tags pq.StringArray
		var wizardConfig, uiConfig, parameters sql.NullString

		err := rows.Scan(
			&template.ID, &template.Name, &template.TenantID, &template.Description,
			&template.Spec, &template.IsPublic, &template.CreatedBy,
			&template.Category, &template.Type, &template.Version, &template.Author,
			&tags, &template.Icon, &template.Color,
			&template.GPURequired, &template.PrivilegedRequired, &template.EstimatedDurationMinutes,
			&template.IsBuiltin, &template.DisplayOrder, &wizardConfig,
			&uiConfig, &parameters,
			&template.CreatedAt, &template.UpdatedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("failed to scan template: %w", err)
		}

		template.Tags = tags

		// Handle nullable JSON fields
		if wizardConfig.Valid {
			template.WizardConfig = json.RawMessage(wizardConfig.String)
		}
		if uiConfig.Valid {
			template.UIConfig = json.RawMessage(uiConfig.String)
		}
		if parameters.Valid {
			template.Parameters = json.RawMessage(parameters.String)
		}

		templates = append(templates, template)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating templates: %w", err)
	}

	return templates, nil
}

// UpdateTemplate updates an existing template
func (r *TemplateRepository) UpdateTemplate(ctx context.Context, template *Template) error {
	query := `
		UPDATE public.workflow_templates
		SET name = $2, description = $3, spec = $4, is_public = $5,
		    category = $6, type = $7, version = $8, author = $9,
		    tags = $10, icon = $11, color = $12,
		    gpu_required = $13, privileged_required = $14,
		    estimated_duration_minutes = $15, display_order = $16,
		    wizard_config = $17, ui_config = $18, parameters = $19,
		    updated_at = NOW()
		WHERE id = $1
		RETURNING updated_at
	`

	err := r.db.QueryRowContext(
		ctx, query,
		template.ID, template.Name, template.Description, template.Spec,
		template.IsPublic, template.Category, template.Type, template.Version,
		template.Author, pq.Array(template.Tags), template.Icon, template.Color,
		template.GPURequired, template.PrivilegedRequired,
		template.EstimatedDurationMinutes, template.DisplayOrder,
		template.WizardConfig, template.UIConfig, template.Parameters,
	).Scan(&template.UpdatedAt)

	if err == sql.ErrNoRows {
		return fmt.Errorf("template not found: %s", template.ID)
	}
	if err != nil {
		return fmt.Errorf("failed to update template: %w", err)
	}

	return nil
}

// DeleteTemplate deletes a template
func (r *TemplateRepository) DeleteTemplate(ctx context.Context, id string) error {
	query := `DELETE FROM public.workflow_templates WHERE id = $1 AND is_builtin = false`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete template: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("template not found or is built-in: %s", id)
	}

	return nil
}

// GetCategories returns all unique template categories
func (r *TemplateRepository) GetCategories(ctx context.Context, tenantID *string) ([]string, error) {
	query := `
		SELECT DISTINCT category
		FROM public.workflow_templates
		WHERE (is_public = true OR is_builtin = true OR tenant_id = $1)
		ORDER BY category
	`

	rows, err := r.db.QueryContext(ctx, query, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get categories: %w", err)
	}
	defer rows.Close()

	categories := make([]string, 0)

	for rows.Next() {
		var category string
		if err := rows.Scan(&category); err != nil {
			return nil, fmt.Errorf("failed to scan category: %w", err)
		}
		categories = append(categories, category)
	}

	return categories, nil
}
