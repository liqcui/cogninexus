package builder

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/liqcui/cogninexus/internal/workflow/models"
	"github.com/liqcui/cogninexus/internal/workflow/repositories"
	"github.com/liqcui/cogninexus/pkg/utils/argo"
	"github.com/liqcui/cogninexus/pkg/utils/template"
	"go.uber.org/zap"
)

// BuildRequest represents a request to build a workflow
type BuildRequest struct {
	WorkflowName string
	TenantID     uuid.UUID
	Namespace    string
	Parameters   map[string]interface{}
	LoopConfig   map[string]interface{}
}

// BuildResult represents the result of building a workflow
type BuildResult struct {
	Workflow *models.Workflow
	Steps    []*models.WorkflowStep
}

// BaseBuilder provides common functionality for workflow builders
type BaseBuilder struct {
	db           *sql.DB
	workflowRepo repositories.WorkflowRepository
	stepRepo     repositories.StepRepository
	resolver     *template.TemplateResolver
	logger       *zap.Logger
}

// NewBaseBuilder creates a new base builder
func NewBaseBuilder(
	db *sql.DB,
	workflowRepo repositories.WorkflowRepository,
	stepRepo repositories.StepRepository,
	logger *zap.Logger,
) *BaseBuilder {
	return &BaseBuilder{
		db:           db,
		workflowRepo: workflowRepo,
		stepRepo:     stepRepo,
		resolver:     template.NewTemplateResolver(),
		logger:       logger,
	}
}

// CreateWorkflowWithSteps creates a workflow and its steps in a transaction
func (b *BaseBuilder) CreateWorkflowWithSteps(ctx context.Context, workflow *models.Workflow, steps []*models.WorkflowStep) error {
	// Begin transaction
	tx, err := b.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Create workflow
	if err := b.workflowRepo.CreateWithTx(tx, workflow); err != nil {
		return fmt.Errorf("failed to create workflow: %w", err)
	}

	// Set workflow ID for all steps
	for _, step := range steps {
		step.WorkflowID = workflow.ID
	}

	// Create steps
	if err := b.stepRepo.BatchCreateWithTx(tx, steps); err != nil {
		return fmt.Errorf("failed to create steps: %w", err)
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	b.logger.Info("Workflow created successfully",
		zap.String("workflow_id", workflow.ID.String()),
		zap.String("workflow_name", workflow.Name),
		zap.Int("step_count", len(steps)),
	)

	return nil
}

// BuildArgoSpec builds Argo workflow spec from workflow and steps
func (b *BaseBuilder) BuildArgoSpec(workflow *models.Workflow, steps []*models.WorkflowStep) (map[string]interface{}, error) {
	spec, err := argo.WorkflowToArgo(workflow, steps)
	if err != nil {
		return nil, fmt.Errorf("failed to build Argo spec: %w", err)
	}

	return spec, nil
}

// GenerateWorkflowName generates a unique Argo workflow name
func (b *BaseBuilder) GenerateWorkflowName(baseName string) string {
	// Argo workflow names must be DNS-1123 compliant
	// Format: base-name-<random-suffix>
	suffix := uuid.New().String()[:8]
	return fmt.Sprintf("%s-%s", baseName, suffix)
}
