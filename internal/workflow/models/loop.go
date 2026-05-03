package models

import (
	"time"

	"github.com/google/uuid"
)

// WorkflowLoop represents a workflow loop definition
type WorkflowLoop struct {
	// Basic fields
	ID          uuid.UUID `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Description string    `json:"description" db:"description"`
	TenantID    uuid.UUID `json:"tenant_id" db:"tenant_id"`
	CreatedBy   uuid.UUID `json:"created_by" db:"created_by"`

	// Loop configuration
	LoopType      string   `json:"loop_type" db:"loop_type"`           // 'benchmark_optimization', 'training_tuning'
	StageSequence []string `json:"stage_sequence" db:"stage_sequence"` // ['test_execution', 'result_analysis', ...]

	// Termination conditions
	MaxIterations          int     `json:"max_iterations" db:"max_iterations"`
	ConvergenceThreshold   float64 `json:"convergence_threshold" db:"convergence_threshold"`
	TimeoutMinutes         int     `json:"timeout_minutes" db:"timeout_minutes"`
	TerminationConditions  []byte  `json:"termination_conditions" db:"termination_conditions"` // JSONB

	// Parameter configuration
	InitialParameters    []byte `json:"initial_parameters" db:"initial_parameters"`       // JSONB
	ParameterConstraints []byte `json:"parameter_constraints" db:"parameter_constraints"` // JSONB
	OptimizationObjective []byte `json:"optimization_objective" db:"optimization_objective"` // JSONB

	// Template references
	TestTemplateID     string `json:"test_template_id" db:"test_template_id"`
	AnalysisTemplateID string `json:"analysis_template_id" db:"analysis_template_id"`

	// Status
	IsActive bool `json:"is_active" db:"is_active"`

	// Metadata
	Metadata []byte   `json:"metadata" db:"metadata"` // JSONB
	Tags     []string `json:"tags" db:"tags"`

	// Timestamps
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// LoopExecution represents a runtime instance of a loop execution
type LoopExecution struct {
	// Basic fields
	ID       uuid.UUID `json:"id" db:"id"`
	LoopID   uuid.UUID `json:"loop_id" db:"loop_id"`
	TenantID uuid.UUID `json:"tenant_id" db:"tenant_id"`

	// Execution info
	ExecutionName string    `json:"execution_name" db:"execution_name"`
	TriggeredBy   uuid.UUID `json:"triggered_by" db:"triggered_by"`
	TriggerType   string    `json:"trigger_type" db:"trigger_type"` // 'manual', 'scheduled', 'webhook'

	// Status
	Status            string  `json:"status" db:"status"` // 'pending', 'running', 'completed', 'failed', 'cancelled'
	CurrentIteration  int     `json:"current_iteration" db:"current_iteration"`
	TotalIterations   int     `json:"total_iterations" db:"total_iterations"`
	CurrentStage      string  `json:"current_stage" db:"current_stage"`
	ProgressPercentage float64 `json:"progress_percentage" db:"progress_percentage"`

	// Results
	BestIteration  int    `json:"best_iteration" db:"best_iteration"`
	BestParameters []byte `json:"best_parameters" db:"best_parameters"` // JSONB
	BestMetrics    []byte `json:"best_metrics" db:"best_metrics"`       // JSONB

	// Termination
	TerminationReason string `json:"termination_reason" db:"termination_reason"`

	// Time tracking
	StartedAt            *time.Time `json:"started_at" db:"started_at"`
	CompletedAt          *time.Time `json:"completed_at" db:"completed_at"`
	TotalDurationSeconds int        `json:"total_duration_seconds" db:"total_duration_seconds"`

	// Metadata
	Metadata []byte `json:"metadata" db:"metadata"` // JSONB

	// Timestamps
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// LoopIteration represents a single iteration within a loop execution
type LoopIteration struct {
	// Basic fields
	ID              uuid.UUID `json:"id" db:"id"`
	LoopExecutionID uuid.UUID `json:"loop_execution_id" db:"loop_execution_id"`
	IterationNumber int       `json:"iteration_number" db:"iteration_number"`

	// Input parameters
	InputParameters []byte `json:"input_parameters" db:"input_parameters"` // JSONB

	// Stage tracking
	StagesCompleted []string `json:"stages_completed" db:"stages_completed"`
	CurrentStage    string   `json:"current_stage" db:"current_stage"`

	// Workflow associations
	TestWorkflowID     *uuid.UUID `json:"test_workflow_id" db:"test_workflow_id"`
	AnalysisWorkflowID *uuid.UUID `json:"analysis_workflow_id" db:"analysis_workflow_id"`

	// Results
	TestResults        []byte `json:"test_results" db:"test_results"`               // JSONB
	AnalysisResults    []byte `json:"analysis_results" db:"analysis_results"`       // JSONB
	BaselineComparison []byte `json:"baseline_comparison" db:"baseline_comparison"` // JSONB
	AISuggestions      []byte `json:"ai_suggestions" db:"ai_suggestions"`           // JSONB

	// Metrics
	Metrics          []byte  `json:"metrics" db:"metrics"`                   // JSONB
	ImprovementRate  float64 `json:"improvement_rate" db:"improvement_rate"` // 相比上次迭代的提升率

	// Next iteration
	NextParameters []byte `json:"next_parameters" db:"next_parameters"` // JSONB

	// Status
	Status string `json:"status" db:"status"` // 'pending', 'running', 'completed', 'failed', 'skipped'

	// Time tracking
	StartedAt       *time.Time `json:"started_at" db:"started_at"`
	CompletedAt     *time.Time `json:"completed_at" db:"completed_at"`
	DurationSeconds int        `json:"duration_seconds" db:"duration_seconds"`

	// Metadata
	Metadata []byte `json:"metadata" db:"metadata"` // JSONB

	// Timestamps
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// LoopStageExecution represents execution of a single stage within an iteration
type LoopStageExecution struct {
	// Basic fields
	ID              uuid.UUID `json:"id" db:"id"`
	LoopIterationID uuid.UUID `json:"loop_iteration_id" db:"loop_iteration_id"`

	// Stage info
	StageType  string `json:"stage_type" db:"stage_type"`
	StageName  string `json:"stage_name" db:"stage_name"`
	StageOrder int    `json:"stage_order" db:"stage_order"`

	// Workflow association
	WorkflowID *uuid.UUID `json:"workflow_id" db:"workflow_id"`

	// Input/Output
	Inputs  []byte `json:"inputs" db:"inputs"`   // JSONB
	Outputs []byte `json:"outputs" db:"outputs"` // JSONB

	// Status
	Status       string `json:"status" db:"status"` // 'pending', 'running', 'completed', 'failed', 'skipped'
	ErrorMessage string `json:"error_message" db:"error_message"`

	// Time tracking
	StartedAt       *time.Time `json:"started_at" db:"started_at"`
	CompletedAt     *time.Time `json:"completed_at" db:"completed_at"`
	DurationSeconds int        `json:"duration_seconds" db:"duration_seconds"`

	// Metadata
	Metadata []byte `json:"metadata" db:"metadata"` // JSONB

	// Timestamp
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// LoopBaseline represents a baseline configuration for comparison
type LoopBaseline struct {
	// Basic fields
	ID       uuid.UUID `json:"id" db:"id"`
	LoopID   uuid.UUID `json:"loop_id" db:"loop_id"`
	TenantID uuid.UUID `json:"tenant_id" db:"tenant_id"`

	// Baseline info
	BaselineName string `json:"baseline_name" db:"baseline_name"`
	BaselineType string `json:"baseline_type" db:"baseline_type"` // 'system_default', 'user_defined', 'best_known'

	// Data
	Parameters []byte `json:"parameters" db:"parameters"` // JSONB
	Metrics    []byte `json:"metrics" db:"metrics"`       // JSONB

	// Source
	SourceIterationID *uuid.UUID `json:"source_iteration_id" db:"source_iteration_id"`
	SourceDescription string     `json:"source_description" db:"source_description"`

	// Status
	IsActive bool `json:"is_active" db:"is_active"`

	// Metadata
	Metadata []byte `json:"metadata" db:"metadata"` // JSONB

	// Timestamps
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}
