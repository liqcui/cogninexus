package models

import (
	"time"
)

// WorkflowTemplate represents a workflow template
type WorkflowTemplate struct {
	// Basic fields
	ID          string `json:"id" db:"id"`
	Name        string `json:"name" db:"name"`
	DisplayName string `json:"display_name" db:"display_name"`
	Description string `json:"description" db:"description"`
	LongDescription string `json:"long_description" db:"long_description"`

	// Classification
	Category string `json:"category" db:"category"` // benchmark, business-test, stability-test
	Type     string `json:"type" db:"type"`         // predefined, custom
	Version  string `json:"version" db:"version"`

	// Template specification
	Spec              []byte `json:"spec" db:"spec"`                             // Argo Workflow spec (YAML/JSON)
	DefaultParameters []byte `json:"default_parameters" db:"default_parameters"` // Default parameter values
	ParameterSchema   []byte `json:"parameter_schema" db:"parameter_schema"`     // JSON Schema for validation

	// Atomic steps reference
	AtomicSteps []string `json:"atomic_steps" db:"atomic_steps"` // Array of atomic step IDs used

	// Visualization
	Icon         string `json:"icon" db:"icon"`
	Color        string `json:"color" db:"color"`
	VisualConfig []byte `json:"visual_config" db:"visual_config"` // Visual configuration

	// Status
	IsPublic     bool `json:"is_public" db:"is_public"`
	IsVerified   bool `json:"is_verified" db:"is_verified"`
	IsDeprecated bool `json:"is_deprecated" db:"is_deprecated"`
	UsageCount   int  `json:"usage_count" db:"usage_count"`

	// Metadata
	Metadata []byte   `json:"metadata" db:"metadata"`
	Tags     []string `json:"tags" db:"tags"`

	// Timestamps
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}
