package builder

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/liqcui/cogninexus/internal/workflow/models"
	"github.com/liqcui/cogninexus/internal/workflow/repositories"
	"go.uber.org/zap"
)

// DAGWorkflowBuilder builds workflows from DAG definitions
type DAGWorkflowBuilder struct {
	*BaseBuilder
	atomicStepRepo repositories.AtomicStepRepository
}

// NewDAGWorkflowBuilder creates a new DAG workflow builder
func NewDAGWorkflowBuilder(base *BaseBuilder, atomicStepRepo repositories.AtomicStepRepository) *DAGWorkflowBuilder {
	return &DAGWorkflowBuilder{
		BaseBuilder:    base,
		atomicStepRepo: atomicStepRepo,
	}
}

// BuildFromDAGRequest represents a request to build workflow from DAG
type BuildFromDAGRequest struct {
	Steps []DAGStepDefinition
	*BuildRequest
}

// DAGStepDefinition represents a step in the DAG
type DAGStepDefinition struct {
	Name         string
	AtomicStepID string
	Dependencies []string
	Parameters   map[string]interface{}
}

// Build creates a workflow from DAG definition
func (b *DAGWorkflowBuilder) Build(ctx context.Context, req *BuildFromDAGRequest) (*BuildResult, error) {
	b.logger.Info("Building workflow from DAG",
		zap.String("workflow_name", req.WorkflowName),
		zap.Int("step_count", len(req.Steps)),
	)

	// 1. Validate DAG structure
	if err := b.validateDAG(req.Steps); err != nil {
		return nil, fmt.Errorf("invalid DAG structure: %w", err)
	}

	// 2. Create workflow model
	workflow := &models.Workflow{
		ID:               uuid.New(),
		TenantID:         req.TenantID,
		Name:             req.WorkflowName,
		DisplayName:      req.WorkflowName,
		WorkflowType:     "dag",
		SourceType:       "manual",
		SourceID:         "dag-builder",
		Namespace:        req.Namespace,
		ArgoWorkflowName: b.GenerateWorkflowName(req.WorkflowName),
		Status:           "pending",
		Phase:            "Pending",
		Tags:             []string{"dag", "custom"},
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

	// 5. Build workflow steps from DAG definition
	steps, err := b.buildStepsFromDAG(ctx, workflow.ID, req.Steps)
	if err != nil {
		return nil, fmt.Errorf("failed to build steps: %w", err)
	}

	// 6. Build Argo spec
	argoSpec, err := b.BuildArgoSpec(workflow, steps)
	if err != nil {
		return nil, fmt.Errorf("failed to build Argo spec: %w", err)
	}

	// 7. Store Argo spec
	specJSON, err := json.Marshal(argoSpec)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal Argo spec: %w", err)
	}
	workflow.Spec = specJSON

	// 8. Save to database (with transaction)
	if err := b.CreateWorkflowWithSteps(ctx, workflow, steps); err != nil {
		return nil, fmt.Errorf("failed to save workflow: %w", err)
	}

	b.logger.Info("Workflow built successfully from DAG",
		zap.String("workflow_id", workflow.ID.String()),
		zap.Int("step_count", len(steps)),
	)

	return &BuildResult{
		Workflow: workflow,
		Steps:    steps,
	}, nil
}

// validateDAG validates the DAG structure
func (b *DAGWorkflowBuilder) validateDAG(steps []DAGStepDefinition) error {
	// Check for empty steps
	if len(steps) == 0 {
		return fmt.Errorf("DAG must have at least one step")
	}

	// Build step name map
	stepNames := make(map[string]bool)
	for _, step := range steps {
		if step.Name == "" {
			return fmt.Errorf("step name cannot be empty")
		}
		if step.AtomicStepID == "" {
			return fmt.Errorf("step %s: atomic_step_id cannot be empty", step.Name)
		}
		if stepNames[step.Name] {
			return fmt.Errorf("duplicate step name: %s", step.Name)
		}
		stepNames[step.Name] = true
	}

	// Validate dependencies exist
	for _, step := range steps {
		for _, dep := range step.Dependencies {
			if !stepNames[dep] {
				return fmt.Errorf("step %s: dependency %s does not exist", step.Name, dep)
			}
			if dep == step.Name {
				return fmt.Errorf("step %s: cannot depend on itself", step.Name)
			}
		}
	}

	// Check for cycles using DFS
	if err := b.detectCycles(steps); err != nil {
		return err
	}

	return nil
}

// detectCycles detects cycles in the DAG using DFS
func (b *DAGWorkflowBuilder) detectCycles(steps []DAGStepDefinition) error {
	// Build adjacency list
	graph := make(map[string][]string)
	for _, step := range steps {
		graph[step.Name] = step.Dependencies
	}

	// Track visited and recursion stack
	visited := make(map[string]bool)
	recStack := make(map[string]bool)

	// DFS from each node
	for _, step := range steps {
		if !visited[step.Name] {
			if b.hasCycleDFS(step.Name, graph, visited, recStack) {
				return fmt.Errorf("cycle detected in DAG involving step: %s", step.Name)
			}
		}
	}

	return nil
}

// hasCycleDFS performs DFS to detect cycles
func (b *DAGWorkflowBuilder) hasCycleDFS(node string, graph map[string][]string, visited, recStack map[string]bool) bool {
	visited[node] = true
	recStack[node] = true

	// Check all dependencies
	for _, dep := range graph[node] {
		if !visited[dep] {
			if b.hasCycleDFS(dep, graph, visited, recStack) {
				return true
			}
		} else if recStack[dep] {
			return true
		}
	}

	recStack[node] = false
	return false
}

// buildStepsFromDAG converts DAG step definitions to workflow steps
func (b *DAGWorkflowBuilder) buildStepsFromDAG(ctx context.Context, workflowID uuid.UUID, dagSteps []DAGStepDefinition) ([]*models.WorkflowStep, error) {
	steps := make([]*models.WorkflowStep, 0, len(dagSteps))

	// Topological sort to determine step order
	sortedSteps, err := b.topologicalSort(dagSteps)
	if err != nil {
		return nil, fmt.Errorf("failed to sort steps: %w", err)
	}

	for i, dagStep := range sortedSteps {
		// Get atomic step details
		atomicStep, err := b.atomicStepRepo.GetByID(ctx, dagStep.AtomicStepID)
		if err != nil {
			return nil, fmt.Errorf("atomic step %s not found: %w", dagStep.AtomicStepID, err)
		}

		// Merge parameters
		stepParams := make(map[string]interface{})
		if dagStep.Parameters != nil {
			for k, v := range dagStep.Parameters {
				stepParams[k] = v
			}
		}

		// Marshal parameters
		var inputsJSON []byte
		if len(stepParams) > 0 {
			inputsJSON, err = json.Marshal(stepParams)
			if err != nil {
				return nil, fmt.Errorf("failed to marshal step parameters: %w", err)
			}
		} else {
			inputsJSON = []byte("{}")
		}

		// Create workflow step
		step := &models.WorkflowStep{
			ID:           uuid.New(),
			WorkflowID:   workflowID,
			StepName:     dagStep.Name,
			DisplayName:  dagStep.Name,
			StepOrder:    i + 1,
			StepType:     "atomic",
			AtomicStepID: dagStep.AtomicStepID,
			ContainerSpec: atomicStep.ContainerCommand, // Reuse atomic step container spec
			Inputs:        inputsJSON,
			Outputs:       atomicStep.Outputs,
			Resources:     atomicStep.Resources,
			Dependencies:  dagStep.Dependencies,
			Status:        "pending",
			Phase:         "Pending",
		}

		steps = append(steps, step)
	}

	return steps, nil
}

// topologicalSort performs topological sort on DAG steps
func (b *DAGWorkflowBuilder) topologicalSort(steps []DAGStepDefinition) ([]DAGStepDefinition, error) {
	// Build adjacency list and in-degree map
	graph := make(map[string][]string)
	inDegree := make(map[string]int)
	stepMap := make(map[string]DAGStepDefinition)

	for _, step := range steps {
		stepMap[step.Name] = step
		inDegree[step.Name] = 0
		graph[step.Name] = []string{}
	}

	// Build reverse graph (for topological sort we need dependents, not dependencies)
	for _, step := range steps {
		for _, dep := range step.Dependencies {
			graph[dep] = append(graph[dep], step.Name)
			inDegree[step.Name]++
		}
	}

	// Kahn's algorithm for topological sort
	queue := []string{}
	for name, degree := range inDegree {
		if degree == 0 {
			queue = append(queue, name)
		}
	}

	sorted := []DAGStepDefinition{}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		sorted = append(sorted, stepMap[current])

		// Reduce in-degree of dependent nodes
		for _, dependent := range graph[current] {
			inDegree[dependent]--
			if inDegree[dependent] == 0 {
				queue = append(queue, dependent)
			}
		}
	}

	if len(sorted) != len(steps) {
		return nil, fmt.Errorf("topological sort failed: possible cycle in DAG")
	}

	return sorted, nil
}
