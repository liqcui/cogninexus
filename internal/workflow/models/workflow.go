package models

import (
	"time"

	"github.com/google/uuid"
)

// Workflow represents a workflow instance with enhanced fields for refactored architecture
type Workflow struct {
	// Basic fields
	ID       uuid.UUID `json:"id" db:"id"`
	TenantID uuid.UUID `json:"tenant_id" db:"tenant_id"`
	Name     string    `json:"name" db:"name"`

	// New fields from migration 008
	DisplayName  string `json:"display_name" db:"display_name"`
	WorkflowType string `json:"workflow_type" db:"workflow_type"` // template, atomic, dag, custom
	SourceType   string `json:"source_type" db:"source_type"`     // workflow_template, atomic_step, manual
	SourceID     string `json:"source_id" db:"source_id"`

	// Argo integration
	Namespace        string `json:"namespace" db:"namespace"`
	ArgoWorkflowName string `json:"argo_workflow_name" db:"argo_workflow_name"`
	ArgoUID          string `json:"argo_uid" db:"argo_uid"`

	// Status
	Status string `json:"status" db:"status"` // pending, running, completed, failed, error
	Phase  string `json:"phase" db:"phase"`   // Argo phase: Pending, Running, Succeeded, Failed

	// Specifications
	Spec       []byte `json:"spec" db:"spec"`             // Argo Workflow spec (JSON)
	Parameters []byte `json:"parameters" db:"parameters"` // User parameters (JSON)
	LoopConfig []byte `json:"loop_config" db:"loop_config"` // Loop configuration (JSON)

	// Metadata
	Metadata []byte   `json:"metadata" db:"metadata"` // Additional metadata (JSON)
	Tags     []string `json:"tags" db:"tags"`         // Tags for filtering

	// Timestamps
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}
