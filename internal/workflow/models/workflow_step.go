package models

import (
	"time"

	"github.com/google/uuid"
)

// WorkflowStep represents a step in a workflow execution
type WorkflowStep struct {
	// Basic fields
	ID         uuid.UUID `json:"id" db:"id"`
	WorkflowID uuid.UUID `json:"workflow_id" db:"workflow_id"`

	// Step identification
	StepName    string `json:"step_name" db:"step_name"`
	DisplayName string `json:"display_name" db:"display_name"`
	StepOrder   int    `json:"step_order" db:"step_order"`

	// Step type and source
	StepType     string `json:"step_type" db:"step_type"`         // atomic, template, container, dag, script
	AtomicStepID string `json:"atomic_step_id" db:"atomic_step_id"` // Reference to atomic_steps table

	// Argo node association
	ArgoNodeID       string `json:"argo_node_id" db:"argo_node_id"`
	ArgoTemplateName string `json:"argo_template_name" db:"argo_template_name"`

	// Step definition
	ContainerSpec interface{} `json:"container_spec" db:"container_spec"` // Container specification (JSON)
	Inputs        interface{} `json:"inputs" db:"inputs"`                 // Input parameters (JSON)
	Outputs       interface{} `json:"outputs" db:"outputs"`               // Output parameters (JSON)
	Resources     interface{} `json:"resources" db:"resources"`           // Resource requirements (JSON)

	// Dependencies
	Dependencies []string `json:"dependencies" db:"dependencies"` // Array of step names that must complete first

	// Status
	Status string `json:"status" db:"status"` // pending, running, completed, failed, skipped
	Phase  string `json:"phase" db:"phase"`   // Argo phase

	// Timestamps
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	StartedAt   *time.Time `json:"started_at" db:"started_at"`
	CompletedAt *time.Time `json:"completed_at" db:"completed_at"`

	// Results
	Result       interface{} `json:"result" db:"result"`             // Step result (JSON)
	ErrorMessage string      `json:"error_message" db:"error_message"` // Error message if failed

	// Metadata
	Metadata interface{} `json:"metadata" db:"metadata"` // Additional metadata (JSON)
}
