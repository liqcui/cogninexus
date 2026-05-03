package workflow

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/liqcui/cogninexus/pkg/logger"
)

// ParameterDefinition defines a parameter for a workflow step
type ParameterDefinition struct {
	Name        string      `json:"name"`
	Type        string      `json:"type"` // string, int, float, bool, json
	Description string      `json:"description"`
	Default     interface{} `json:"default,omitempty"`
	Required    bool        `json:"required"`
}

// OutputDefinition defines an output for a workflow step
type OutputDefinition struct {
	Name        string `json:"name"`
	Type        string `json:"type"` // string, int, float, bool, json, artifact
	Description string `json:"description"`
	Path        string `json:"path,omitempty"` // for artifact outputs
}

// StepDefinition represents a reusable workflow step template
type StepDefinition struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Type        string                 `json:"type"` // container, script, dag, http
	Icon        string                 `json:"icon"`
	Category    string                 `json:"category"` // training, testing, analysis, preprocessing, custom
	Image       string                 `json:"image"`
	Command     []string               `json:"command"`
	Args        []string               `json:"args"`
	Parameters  []ParameterDefinition  `json:"parameters"`
	Outputs     []OutputDefinition     `json:"outputs"`
	Env         map[string]string      `json:"env,omitempty"`
	Resources   *ResourceRequirements  `json:"resources,omitempty"`
	IsCustom    bool                   `json:"is_custom"`
	TenantID    string                 `json:"tenant_id,omitempty"`
	CreatedBy   string                 `json:"created_by"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

// ResourceRequirements defines resource requirements for a step
type ResourceRequirements struct {
	CPU    string `json:"cpu,omitempty"`    // e.g., "1000m" or "1"
	Memory string `json:"memory,omitempty"` // e.g., "512Mi" or "1Gi"
	GPU    int    `json:"gpu,omitempty"`    // number of GPUs
}

// StepManager manages workflow step definitions
type StepManager struct {
	db     *sql.DB
	logger *zap.Logger
}

// NewStepManager creates a new step manager
func NewStepManager(db *sql.DB) *StepManager {
	return &StepManager{
		db:     db,
		logger: logger.Get().With(zap.String("component", "step-manager")),
	}
}

// CreateStepDefinition creates a new step definition
func (m *StepManager) CreateStepDefinition(ctx context.Context, step *StepDefinition) (*StepDefinition, error) {
	m.logger.Info("Creating step definition", zap.String("name", step.Name))

	// Generate ID
	step.ID = uuid.New().String()
	step.CreatedAt = time.Now()
	step.UpdatedAt = time.Now()

	// Serialize JSON fields
	commandJSON, err := json.Marshal(step.Command)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal command: %w", err)
	}

	argsJSON, err := json.Marshal(step.Args)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal args: %w", err)
	}

	parametersJSON, err := json.Marshal(step.Parameters)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal parameters: %w", err)
	}

	outputsJSON, err := json.Marshal(step.Outputs)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal outputs: %w", err)
	}

	envJSON, err := json.Marshal(step.Env)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal env: %w", err)
	}

	resourcesJSON, err := json.Marshal(step.Resources)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal resources: %w", err)
	}

	// Insert into database
	query := `
		INSERT INTO workflow_step_definitions (
			id, name, type, icon, category, image, command, args,
			parameters, outputs, env, resources, is_custom, tenant_id, created_by,
			created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
	`

	var tenantID, createdBy sql.NullString
	if step.TenantID != "" {
		tenantID = sql.NullString{String: step.TenantID, Valid: true}
	}
	if step.CreatedBy != "" {
		createdBy = sql.NullString{String: step.CreatedBy, Valid: true}
	}

	_, err = m.db.ExecContext(ctx, query,
		step.ID, step.Name, step.Type, step.Icon, step.Category, step.Image,
		commandJSON, argsJSON, parametersJSON, outputsJSON, envJSON, resourcesJSON,
		step.IsCustom, tenantID, createdBy, step.CreatedAt, step.UpdatedAt,
	)
	if err != nil {
		m.logger.Error("Failed to create step definition", zap.Error(err))
		return nil, fmt.Errorf("failed to create step definition: %w", err)
	}

	m.logger.Info("Step definition created", zap.String("id", step.ID))
	return step, nil
}

// GetStepDefinition retrieves a step definition by ID
func (m *StepManager) GetStepDefinition(ctx context.Context, id string) (*StepDefinition, error) {
	query := `
		SELECT id, name, type, icon, category, image, command, args,
		       parameters, outputs, env, resources, is_custom, tenant_id, created_by,
		       created_at, updated_at
		FROM workflow_step_definitions
		WHERE id = $1
	`

	var step StepDefinition
	var commandJSON, argsJSON, parametersJSON, outputsJSON, envJSON, resourcesJSON []byte
	var tenantID, createdBy sql.NullString

	err := m.db.QueryRowContext(ctx, query, id).Scan(
		&step.ID, &step.Name, &step.Type, &step.Icon, &step.Category, &step.Image,
		&commandJSON, &argsJSON, &parametersJSON, &outputsJSON, &envJSON, &resourcesJSON,
		&step.IsCustom, &tenantID, &createdBy, &step.CreatedAt, &step.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("step definition not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get step definition: %w", err)
	}

	// Deserialize JSON fields
	if err := json.Unmarshal(commandJSON, &step.Command); err != nil {
		return nil, fmt.Errorf("failed to unmarshal command: %w", err)
	}
	if err := json.Unmarshal(argsJSON, &step.Args); err != nil {
		return nil, fmt.Errorf("failed to unmarshal args: %w", err)
	}
	if err := json.Unmarshal(parametersJSON, &step.Parameters); err != nil {
		return nil, fmt.Errorf("failed to unmarshal parameters: %w", err)
	}
	if err := json.Unmarshal(outputsJSON, &step.Outputs); err != nil {
		return nil, fmt.Errorf("failed to unmarshal outputs: %w", err)
	}
	if err := json.Unmarshal(envJSON, &step.Env); err != nil {
		return nil, fmt.Errorf("failed to unmarshal env: %w", err)
	}
	if err := json.Unmarshal(resourcesJSON, &step.Resources); err != nil {
		return nil, fmt.Errorf("failed to unmarshal resources: %w", err)
	}

	if tenantID.Valid {
		step.TenantID = tenantID.String
	}
	if createdBy.Valid {
		step.CreatedBy = createdBy.String
	}

	return &step, nil
}

// ListStepDefinitions lists step definitions with optional filtering
func (m *StepManager) ListStepDefinitions(ctx context.Context, tenantID, category string) ([]StepDefinition, error) {
	var query string
	var args []interface{}

	// If no tenant ID (development mode), only show system steps (tenant_id IS NULL)
	if tenantID == "" {
		query = `
			SELECT id, name, type, icon, category, image, command, args,
			       parameters, outputs, env, resources, is_custom, tenant_id, created_by,
			       created_at, updated_at
			FROM workflow_step_definitions
			WHERE tenant_id IS NULL OR is_custom = false
		`
	} else {
		query = `
			SELECT id, name, type, icon, category, image, command, args,
			       parameters, outputs, env, resources, is_custom, tenant_id, created_by,
			       created_at, updated_at
			FROM workflow_step_definitions
			WHERE (tenant_id = $1 OR tenant_id IS NULL OR is_custom = false)
		`
		args = append(args, tenantID)
	}

	if category != "" && category != "all" {
		if len(args) > 0 {
			query += ` AND category = $2`
		} else {
			query += ` AND category = $1`
		}
		args = append(args, category)
	}

	query += ` ORDER BY is_custom, category, name`

	rows, err := m.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list step definitions: %w", err)
	}
	defer rows.Close()

	var steps []StepDefinition
	for rows.Next() {
		var step StepDefinition
		var commandJSON, argsJSON, parametersJSON, outputsJSON, envJSON, resourcesJSON []byte
		var tenantIDVal, createdBy sql.NullString

		err := rows.Scan(
			&step.ID, &step.Name, &step.Type, &step.Icon, &step.Category, &step.Image,
			&commandJSON, &argsJSON, &parametersJSON, &outputsJSON, &envJSON, &resourcesJSON,
			&step.IsCustom, &tenantIDVal, &createdBy, &step.CreatedAt, &step.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan step definition: %w", err)
		}

		// Deserialize JSON fields
		json.Unmarshal(commandJSON, &step.Command)
		json.Unmarshal(argsJSON, &step.Args)
		json.Unmarshal(parametersJSON, &step.Parameters)
		json.Unmarshal(outputsJSON, &step.Outputs)
		json.Unmarshal(envJSON, &step.Env)
		json.Unmarshal(resourcesJSON, &step.Resources)

		if tenantIDVal.Valid {
			step.TenantID = tenantIDVal.String
		}
		if createdBy.Valid {
			step.CreatedBy = createdBy.String
		}

		steps = append(steps, step)
	}

	return steps, nil
}

// UpdateStepDefinition updates an existing step definition
func (m *StepManager) UpdateStepDefinition(ctx context.Context, id string, updates *StepDefinition) (*StepDefinition, error) {
	m.logger.Info("Updating step definition", zap.String("id", id))

	// Get existing step
	existing, err := m.GetStepDefinition(ctx, id)
	if err != nil {
		return nil, err
	}

	// Update fields
	if updates.Name != "" {
		existing.Name = updates.Name
	}
	if updates.Type != "" {
		existing.Type = updates.Type
	}
	if updates.Icon != "" {
		existing.Icon = updates.Icon
	}
	if updates.Category != "" {
		existing.Category = updates.Category
	}
	if updates.Image != "" {
		existing.Image = updates.Image
	}
	if len(updates.Command) > 0 {
		existing.Command = updates.Command
	}
	if len(updates.Args) > 0 {
		existing.Args = updates.Args
	}
	if len(updates.Parameters) > 0 {
		existing.Parameters = updates.Parameters
	}
	if len(updates.Outputs) > 0 {
		existing.Outputs = updates.Outputs
	}
	if len(updates.Env) > 0 {
		existing.Env = updates.Env
	}
	if updates.Resources != nil {
		existing.Resources = updates.Resources
	}

	existing.UpdatedAt = time.Now()

	// Serialize JSON fields
	commandJSON, _ := json.Marshal(existing.Command)
	argsJSON, _ := json.Marshal(existing.Args)
	parametersJSON, _ := json.Marshal(existing.Parameters)
	outputsJSON, _ := json.Marshal(existing.Outputs)
	envJSON, _ := json.Marshal(existing.Env)
	resourcesJSON, _ := json.Marshal(existing.Resources)

	// Update in database
	query := `
		UPDATE workflow_step_definitions
		SET name = $1, type = $2, icon = $3, category = $4, image = $5,
		    command = $6, args = $7, parameters = $8, outputs = $9,
		    env = $10, resources = $11, updated_at = $12
		WHERE id = $13
	`

	_, err = m.db.ExecContext(ctx, query,
		existing.Name, existing.Type, existing.Icon, existing.Category, existing.Image,
		commandJSON, argsJSON, parametersJSON, outputsJSON, envJSON, resourcesJSON,
		existing.UpdatedAt, id,
	)
	if err != nil {
		m.logger.Error("Failed to update step definition", zap.Error(err))
		return nil, fmt.Errorf("failed to update step definition: %w", err)
	}

	m.logger.Info("Step definition updated", zap.String("id", id))
	return existing, nil
}

// DeleteStepDefinition deletes a step definition
func (m *StepManager) DeleteStepDefinition(ctx context.Context, id string) error {
	m.logger.Info("Deleting step definition", zap.String("id", id))

	query := `DELETE FROM workflow_step_definitions WHERE id = $1`
	result, err := m.db.ExecContext(ctx, query, id)
	if err != nil {
		m.logger.Error("Failed to delete step definition", zap.Error(err))
		return fmt.Errorf("failed to delete step definition: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("step definition not found")
	}

	m.logger.Info("Step definition deleted", zap.String("id", id))
	return nil
}
