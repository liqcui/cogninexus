package builder

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/liqcui/cogninexus/internal/workflow/models"
	"go.uber.org/zap"
)

// AtomicWorkflowBuilder builds workflows from atomic steps
type AtomicWorkflowBuilder struct {
	*BaseBuilder
}

// NewAtomicWorkflowBuilder creates a new atomic workflow builder
func NewAtomicWorkflowBuilder(base *BaseBuilder) *AtomicWorkflowBuilder {
	return &AtomicWorkflowBuilder{
		BaseBuilder: base,
	}
}

// BuildFromAtomicRequest represents a request to build workflow from atomic step
type BuildFromAtomicRequest struct {
	AtomicStepID string
	*BuildRequest
}

// Build creates a workflow from an atomic step
func (b *AtomicWorkflowBuilder) Build(ctx context.Context, req *BuildFromAtomicRequest) (*BuildResult, error) {
	b.logger.Info("Building workflow from atomic step",
		zap.String("atomic_step_id", req.AtomicStepID),
		zap.String("workflow_name", req.WorkflowName),
	)

	// 1. Resolve atomic step to workflow step
	steps, err := b.resolver.ResolveTemplate(req.AtomicStepID, req.Parameters)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve atomic step: %w", err)
	}

	// 2. Create workflow model
	workflow := &models.Workflow{
		ID:               uuid.New(),
		TenantID:         req.TenantID,
		Name:             req.WorkflowName,
		DisplayName:      req.WorkflowName,
		WorkflowType:     "atomic",
		SourceType:       "atomic_step",
		SourceID:         req.AtomicStepID,
		Namespace:        req.Namespace,
		ArgoWorkflowName: b.GenerateWorkflowName(req.WorkflowName),
		Status:           "pending",
		Phase:            "Pending",
	}

	// 3. Store parameters
	if req.Parameters != nil {
		paramsJSON, err := json.Marshal(req.Parameters)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal parameters: %w", err)
		}
		workflow.Parameters = paramsJSON
	}

	// 4. Store loop config if provided
	if req.LoopConfig != nil {
		loopConfigJSON, err := json.Marshal(req.LoopConfig)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal loop config: %w", err)
		}
		workflow.LoopConfig = loopConfigJSON
	}

	// 5. Build Argo spec
	argoSpec, err := b.BuildArgoSpec(workflow, steps)
	if err != nil {
		return nil, fmt.Errorf("failed to build Argo spec: %w", err)
	}

	// 6. Store Argo spec
	specJSON, err := json.Marshal(argoSpec)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal Argo spec: %w", err)
	}
	workflow.Spec = specJSON

	// 7. Save to database (with transaction)
	if err := b.CreateWorkflowWithSteps(ctx, workflow, steps); err != nil {
		return nil, fmt.Errorf("failed to save workflow: %w", err)
	}

	return &BuildResult{
		Workflow: workflow,
		Steps:    steps,
	}, nil
}
