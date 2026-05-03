package workflow

import (
	"time"
)

// WorkflowStatus represents the status of a workflow
type WorkflowStatus string

const (
	WorkflowStatusPending   WorkflowStatus = "pending"
	WorkflowStatusRunning   WorkflowStatus = "running"
	WorkflowStatusSucceeded WorkflowStatus = "succeeded"
	WorkflowStatusFailed    WorkflowStatus = "failed"
	WorkflowStatusError     WorkflowStatus = "error"
)

// Workflow represents a workflow in the system
type Workflow struct {
	ID                string                 `json:"id"`
	Name              string                 `json:"name"`
	TenantID          string                 `json:"tenant_id"`
	UserID            string                 `json:"user_id"`
	TemplateID        string                 `json:"template_id,omitempty"`
	ArgoWorkflowName  string                 `json:"argo_workflow_name,omitempty"`
	ArgoNamespace     string                 `json:"argo_namespace"`
	Status            WorkflowStatus         `json:"status"`
	Spec              map[string]interface{} `json:"spec"`
	Parameters        map[string]string      `json:"parameters,omitempty"`
	StartedAt         *time.Time             `json:"started_at,omitempty"`
	FinishedAt        *time.Time             `json:"finished_at,omitempty"`
	Message           string                 `json:"message,omitempty"`
	Progress          string                 `json:"progress,omitempty"`
	ResourcesDuration map[string]string      `json:"resources_duration,omitempty"`
	CreatedAt         time.Time              `json:"created_at"`
	UpdatedAt         time.Time              `json:"updated_at"`
}

// WorkflowTemplate represents a reusable workflow template
type WorkflowTemplate struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	TenantID    string                 `json:"tenant_id,omitempty"`
	Description string                 `json:"description"`
	Spec        map[string]interface{} `json:"spec"`
	IsPublic    bool                   `json:"is_public"`
	CreatedBy   string                 `json:"created_by"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

// CreateWorkflowRequest represents a request to create a workflow
type CreateWorkflowRequest struct {
	Name       string                 `json:"name" binding:"required"`
	TemplateID string                 `json:"template_id,omitempty"`
	Spec       map[string]interface{} `json:"spec,omitempty"`
	Parameters map[string]string      `json:"parameters,omitempty"`
	Namespace  string                 `json:"namespace,omitempty"`
}

// ListWorkflowsRequest represents filters for listing workflows
type ListWorkflowsRequest struct {
	Status    string `form:"status"`
	Limit     int    `form:"limit"`
	Offset    int    `form:"offset"`
	SortBy    string `form:"sort_by"`
	SortOrder string `form:"sort_order"`
}

// CreateTemplateRequest represents a request to create a workflow template
type CreateTemplateRequest struct {
	Name        string                 `json:"name" binding:"required"`
	Description string                 `json:"description"`
	Spec        map[string]interface{} `json:"spec" binding:"required"`
	IsPublic    bool                   `json:"is_public"`
}

// ListTemplatesRequest represents filters for listing templates
type ListTemplatesRequest struct {
	Limit     int    `form:"limit"`
	Offset    int    `form:"offset"`
	IsPublic  *bool  `form:"is_public"`
	SortBy    string `form:"sort_by"`
	SortOrder string `form:"sort_order"`
}

// WorkflowNode represents a node in the workflow DAG
type WorkflowNode struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	DisplayName string            `json:"display_name"`
	Type        string            `json:"type"`
	Phase       string            `json:"phase"`
	Message     string            `json:"message,omitempty"`
	StartedAt   *time.Time        `json:"started_at,omitempty"`
	FinishedAt  *time.Time        `json:"finished_at,omitempty"`
	Inputs      map[string]string `json:"inputs,omitempty"`
	Outputs     map[string]string `json:"outputs,omitempty"`
}

// WorkflowDAG represents the workflow execution DAG
type WorkflowDAG struct {
	WorkflowID   string         `json:"workflow_id"`
	WorkflowName string         `json:"workflow_name"`
	Status       string         `json:"status"`
	StartedAt    *time.Time     `json:"started_at,omitempty"`
	FinishedAt   *time.Time     `json:"finished_at,omitempty"`
	Nodes        []WorkflowNode `json:"nodes"`
	Edges        []struct {
		Source string `json:"source"`
		Target string `json:"target"`
	} `json:"edges"`
}

// WorkflowLogs represents logs from a workflow step
type WorkflowLogs struct {
	NodeID string `json:"node_id"`
	Logs   string `json:"logs"`
}

// WorkflowStatistics represents workflow statistics
type WorkflowStatistics struct {
	TotalWorkflows     int64                     `json:"total_workflows"`
	RunningWorkflows   int64                     `json:"running_workflows"`
	SucceededWorkflows int64                     `json:"succeeded_workflows"`
	FailedWorkflows    int64                     `json:"failed_workflows"`
	StatusBreakdown    map[WorkflowStatus]int64  `json:"status_breakdown"`
	AverageDuration    float64                   `json:"average_duration_seconds"`
	TemplateUsage      map[string]int64          `json:"template_usage"`
}
