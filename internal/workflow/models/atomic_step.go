package models

import (
	"time"

	"github.com/google/uuid"
)

// AtomicStep represents an atomic step definition in the database
type AtomicStep struct {
	// Basic fields
	ID          string `json:"id" db:"id"` // Using string ID for compatibility with code registry
	Name        string `json:"name" db:"name"`
	DisplayName string `json:"display_name" db:"display_name"`
	Description string `json:"description" db:"description"`

	// Classification
	Category string `json:"category" db:"category"` // benchmark, training, evaluation, analysis, data, stability
	Version  string `json:"version" db:"version"`

	// Ownership (NULL for global steps)
	TenantID  *uuid.UUID `json:"tenant_id,omitempty" db:"tenant_id"`
	CreatedBy *uuid.UUID `json:"created_by,omitempty" db:"created_by"`

	// Container definition
	ContainerImage   string `json:"container_image" db:"container_image"`
	ContainerCommand []byte `json:"container_command" db:"container_command"` // JSON array
	ContainerArgs    []byte `json:"container_args" db:"container_args"`       // JSON array
	ContainerEnv     []byte `json:"container_env" db:"container_env"`         // JSON array

	// Input/Output
	Inputs  []byte `json:"inputs" db:"inputs"`   // JSON
	Outputs []byte `json:"outputs" db:"outputs"` // JSON

	// Resources
	Resources []byte `json:"resources" db:"resources"` // JSON

	// Visualization
	Icon  string `json:"icon" db:"icon"`
	Color string `json:"color" db:"color"`

	// Status
	IsPublic   bool `json:"is_public" db:"is_public"`
	IsVerified bool `json:"is_verified" db:"is_verified"`

	// Requirements
	GPURequired        bool `json:"gpu_required" db:"gpu_required"`
	PrivilegedRequired bool `json:"privileged_required" db:"privileged_required"`

	// Statistics
	UsageCount int `json:"usage_count" db:"usage_count"`

	// Timestamps
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`

	// Metadata
	Metadata []byte   `json:"metadata" db:"metadata"` // JSON
	Tags     []string `json:"tags" db:"tags"`
}
