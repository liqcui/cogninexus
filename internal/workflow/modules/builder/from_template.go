package builder

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/liqcui/cogninexus/internal/workflow/models"
	"go.uber.org/zap"
)

// TemplateWorkflowBuilder builds workflows from templates
type TemplateWorkflowBuilder struct {
	*BaseBuilder
}

// NewTemplateWorkflowBuilder creates a new template workflow builder
func NewTemplateWorkflowBuilder(base *BaseBuilder) *TemplateWorkflowBuilder {
	return &TemplateWorkflowBuilder{
		BaseBuilder: base,
	}
}

// BuildFromTemplateRequest represents a request to build workflow from template
type BuildFromTemplateRequest struct {
	TemplateID string
	*BuildRequest
}

// Build creates a workflow from a template
func (b *TemplateWorkflowBuilder) Build(ctx context.Context, req *BuildFromTemplateRequest) (*BuildResult, error) {
	b.logger.Info("Building workflow from template",
		zap.String("template_id", req.TemplateID),
		zap.String("workflow_name", req.WorkflowName),
	)

	// 1. Resolve template to steps
	steps, err := b.resolver.ResolveTemplate(req.TemplateID, req.Parameters)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve template: %w", err)
	}

	// 2. Create workflow model
	workflow := &models.Workflow{
		ID:               uuid.New(),
		TenantID:         req.TenantID,
		Name:             req.WorkflowName,
		DisplayName:      req.WorkflowName,
		WorkflowType:     "template",
		SourceType:       "workflow_template",
		SourceID:         req.TemplateID,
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
