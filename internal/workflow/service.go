package workflow

import (
	"context"
	"database/sql"
	"fmt"

	"go.uber.org/zap"
)

// DEPRECATED: This service is deprecated in favor of the v2 API modules.
// Use the following replacements:
// - CreateWorkflow -> internal/workflow/modules/builder (BaseBuilder, TemplateBuilder, AtomicBuilder, DAGBuilder)
// - ListWorkflows -> internal/workflow/repositories (WorkflowRepository)
// - Templates -> internal/workflow/modules/template (TemplateService)
// - Loop operations -> internal/workflow/modules/loop (LoopOrchestrator)
// This file will be removed in a future release.

// Service provides workflow business logic
// DEPRECATED: Use internal/workflow/modules/builder and internal/workflow/repositories instead
type Service struct {
	db         *sql.DB
	repo       *Repository
	argoClient *ArgoClient
	logger     *zap.Logger
}

// NewService creates a new workflow service
func NewService(db *sql.DB, argoClient *ArgoClient) *Service {
	logger, _ := zap.NewProduction()
	return &Service{
		db:         db,
		repo:       NewRepository(db),
		argoClient: argoClient,
		logger:     logger,
	}
}

// CreateWorkflow creates a new workflow
// DEPRECATED: Use internal/workflow/modules/builder::BuildFromTemplate or BuildFromAtomic instead
func (s *Service) CreateWorkflow(ctx context.Context, tenantID, userID string, req *CreateWorkflowRequest) (*Workflow, error) {
	// Create workflow record in database
	workflow := &Workflow{
		Name:          req.Name,
		TenantID:      tenantID,
		UserID:        userID,
		TemplateID:    req.TemplateID,
		ArgoNamespace: req.Namespace,
		Status:        WorkflowStatusPending,
		Spec:          req.Spec,
		Parameters:    req.Parameters,
	}

	if workflow.ArgoNamespace == "" {
		workflow.ArgoNamespace = "default"
	}

	if err := s.repo.CreateWorkflow(ctx, workflow); err != nil {
		return nil, fmt.Errorf("failed to create workflow in database: %w", err)
	}

	// Submit to Argo Workflows (if Argo client is available)
	if s.argoClient != nil && workflow.Spec != nil {
		argoWorkflowName, err := s.argoClient.CreateWorkflow(ctx, workflow.Spec, workflow.Name)
		if err != nil {
			s.logger.Error("Failed to submit workflow to Argo",
				zap.String("workflow_id", workflow.ID),
				zap.Error(err),
			)
			// Update status to error but don't fail the creation
			workflow.Status = WorkflowStatusError
			workflow.Message = fmt.Sprintf("Failed to submit to Argo: %v", err)
			s.repo.UpdateWorkflowStatus(ctx, workflow.ID, WorkflowStatusError, workflow.Message)
		} else {
			workflow.ArgoWorkflowName = argoWorkflowName
			workflow.Status = WorkflowStatusRunning
			// Update both argo_workflow_name and status
			s.repo.UpdateWorkflowArgoName(ctx, workflow.ID, argoWorkflowName)
			s.repo.UpdateWorkflowStatus(ctx, workflow.ID, WorkflowStatusRunning, "Submitted to Argo")
		}
	}

	return workflow, nil
}

// ListWorkflows lists workflows for a tenant
// DEPRECATED: Use internal/workflow/repositories::WorkflowRepository::ListWorkflows instead
func (s *Service) ListWorkflows(ctx context.Context, tenantID string, req *ListWorkflowsRequest) ([]*Workflow, int, error) {
	return s.repo.ListWorkflows(ctx, tenantID, req)
}

// GetWorkflow retrieves a workflow by ID
func (s *Service) GetWorkflow(ctx context.Context, id, tenantID string) (*Workflow, error) {
	return s.repo.GetWorkflow(ctx, id, tenantID)
}

// DeleteWorkflow deletes a workflow
func (s *Service) DeleteWorkflow(ctx context.Context, id, tenantID string) error {
	// Get workflow first
	workflow, err := s.repo.GetWorkflow(ctx, id, tenantID)
	if err != nil {
		return err
	}

	// Delete from Argo if it exists
	if s.argoClient != nil && workflow.ArgoWorkflowName != "" {
		if err := s.argoClient.DeleteWorkflow(ctx, workflow.ArgoWorkflowName); err != nil {
			s.logger.Warn("Failed to delete workflow from Argo",
				zap.String("workflow_id", id),
				zap.String("argo_workflow_name", workflow.ArgoWorkflowName),
				zap.Error(err),
			)
		}
	}

	// Delete from database
	return s.repo.DeleteWorkflow(ctx, id, tenantID)
}

// StopWorkflow stops a running workflow
func (s *Service) StopWorkflow(ctx context.Context, id, tenantID string) error {
	workflow, err := s.repo.GetWorkflow(ctx, id, tenantID)
	if err != nil {
		return err
	}

	if s.argoClient != nil && workflow.ArgoWorkflowName != "" {
		if err := s.argoClient.StopWorkflow(ctx, workflow.ArgoWorkflowName); err != nil {
			return fmt.Errorf("failed to stop Argo workflow: %w", err)
		}
	}

	return s.repo.UpdateWorkflowStatus(ctx, id, WorkflowStatusFailed, "Stopped by user")
}

// RetryWorkflow retries a failed workflow
func (s *Service) RetryWorkflow(ctx context.Context, id, tenantID string) error {
	workflow, err := s.repo.GetWorkflow(ctx, id, tenantID)
	if err != nil {
		return err
	}

	if s.argoClient != nil && workflow.Spec != nil {
		newArgoWorkflowName, err := s.argoClient.CreateWorkflow(ctx, workflow.Spec, fmt.Sprintf("%s-retry", workflow.Name))
		if err != nil {
			return fmt.Errorf("failed to retry workflow: %w", err)
		}
		workflow.ArgoWorkflowName = newArgoWorkflowName
	}

	return s.repo.UpdateWorkflowStatus(ctx, id, WorkflowStatusRunning, "Retrying workflow")
}

// GetWorkflowDAG retrieves the workflow DAG
func (s *Service) GetWorkflowDAG(ctx context.Context, id, tenantID string) (*WorkflowDAG, error) {
	workflow, err := s.repo.GetWorkflow(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}

	var dag *WorkflowDAG

	// If workflow has been submitted to Argo and has execution data, get real-time DAG
	if s.argoClient != nil && workflow.ArgoWorkflowName != "" {
		argoDAG, err := s.argoClient.GetWorkflowDAG(ctx, workflow.ArgoWorkflowName)
		if err == nil && len(argoDAG.Nodes) > 0 {
			dag = argoDAG
		}
	}

	// Otherwise, generate DAG from workflow spec
	if dag == nil && workflow.Spec != nil {
		dag, err = s.generateDAGFromSpec(workflow)
		if err != nil {
			return nil, err
		}
	}

	// If still no DAG, return empty structure
	if dag == nil {
		dag = &WorkflowDAG{
			Nodes: []WorkflowNode{},
			Edges: []struct {
				Source string `json:"source"`
				Target string `json:"target"`
			}{},
		}
	}

	// Fill in workflow metadata
	dag.WorkflowID = workflow.ID
	dag.WorkflowName = workflow.Name
	dag.Status = string(workflow.Status)
	dag.StartedAt = workflow.StartedAt
	dag.FinishedAt = workflow.FinishedAt

	return dag, nil
}

// generateDAGFromSpec generates a DAG from workflow spec
func (s *Service) generateDAGFromSpec(workflow *Workflow) (*WorkflowDAG, error) {
	dag := &WorkflowDAG{
		Nodes: []WorkflowNode{},
		Edges: []struct {
			Source string `json:"source"`
			Target string `json:"target"`
		}{},
	}

	// Extract templates from spec
	templates, ok := workflow.Spec["templates"].([]interface{})
	if !ok || len(templates) == 0 {
		return dag, nil
	}

	// Find the main/entrypoint template with DAG definition
	var mainTemplate map[string]interface{}
	for _, tmpl := range templates {
		templateMap, ok := tmpl.(map[string]interface{})
		if !ok {
			continue
		}

		name, _ := templateMap["name"].(string)
		if name == "main" {
			mainTemplate = templateMap
			break
		}
	}

	// If we found a main template with DAG, parse tasks and dependencies
	if mainTemplate != nil {
		dagDef, ok := mainTemplate["dag"].(map[string]interface{})
		if ok {
			tasks, ok := dagDef["tasks"].([]interface{})
			if ok {
				// Create nodes from DAG tasks
				for _, task := range tasks {
					taskMap, ok := task.(map[string]interface{})
					if !ok {
						continue
					}

					taskName, _ := taskMap["name"].(string)
					// template is used to reference the template definition
					_, _ = taskMap["template"].(string)

					if taskName == "" {
						continue
					}

					// Create display name from task name
					displayName := taskName
					switch taskName {
					case "execute-test":
						displayName = "执行测试"
					case "analyze-results":
						displayName = "AI结果分析"
					case "compare-standards":
						displayName = "行业标准对比"
					case "ai-optimize":
						displayName = "AI优化建议"
					case "generate-report":
						displayName = "生成报告"
					}

					node := WorkflowNode{
						ID:          taskName,
						Name:        taskName,
						DisplayName: displayName,
						Type:        "Pod",
						Phase:       "Pending",
					}

					// Set status based on workflow status
					if workflow.Status == WorkflowStatusRunning {
						node.Phase = "Running"
					} else if workflow.Status == WorkflowStatusSucceeded {
						node.Phase = "Succeeded"
					} else if workflow.Status == WorkflowStatusFailed {
						node.Phase = "Failed"
					}

					dag.Nodes = append(dag.Nodes, node)

					// Parse dependencies to create edges
					if deps, ok := taskMap["dependencies"].([]interface{}); ok {
						for _, dep := range deps {
							depName, ok := dep.(string)
							if ok {
								dag.Edges = append(dag.Edges, struct {
									Source string `json:"source"`
									Target string `json:"target"`
								}{
									Source: depName,
									Target: taskName,
								})
							}
						}
					}
				}

				return dag, nil
			}
		}
	}

	// Fallback: Create nodes from all templates (old behavior for non-DAG workflows)
	for _, tmpl := range templates {
		templateMap, ok := tmpl.(map[string]interface{})
		if !ok {
			continue
		}

		name, _ := templateMap["name"].(string)
		if name == "" || name == "main" {
			continue
		}

		node := WorkflowNode{
			ID:          name,
			Name:        name,
			DisplayName: name,
			Type:        "Pod",
			Phase:       "Pending",
		}

		// Set status based on workflow status
		if workflow.Status == WorkflowStatusRunning {
			node.Phase = "Running"
		} else if workflow.Status == WorkflowStatusSucceeded {
			node.Phase = "Succeeded"
		} else if workflow.Status == WorkflowStatusFailed {
			node.Phase = "Failed"
		}

		dag.Nodes = append(dag.Nodes, node)
	}

	return dag, nil
}

// GetWorkflowLogs retrieves logs for a workflow node
func (s *Service) GetWorkflowLogs(ctx context.Context, id, tenantID, nodeID string) (*WorkflowLogs, error) {
	workflow, err := s.repo.GetWorkflow(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}

	if s.argoClient == nil || workflow.ArgoWorkflowName == "" {
		return &WorkflowLogs{NodeID: nodeID, Logs: "No logs available"}, nil
	}

	logs, err := s.argoClient.GetWorkflowLogs(ctx, workflow.ArgoWorkflowName, nodeID)
	if err != nil {
		return nil, err
	}

	return &WorkflowLogs{NodeID: nodeID, Logs: logs}, nil
}

// GetStatistics retrieves workflow statistics
func (s *Service) GetStatistics(ctx context.Context, tenantID string) (*WorkflowStatistics, error) {
	return s.repo.GetWorkflowStatistics(ctx, tenantID)
}

// SyncWorkflowStatus syncs workflow status from Argo
func (s *Service) SyncWorkflowStatus(ctx context.Context, id, tenantID string) error {
	workflow, err := s.repo.GetWorkflow(ctx, id, tenantID)
	if err != nil {
		return err
	}

	if s.argoClient == nil || workflow.ArgoWorkflowName == "" {
		return fmt.Errorf("workflow not submitted to Argo")
	}

	phase, message, _, _, err := s.argoClient.GetWorkflowStatus(ctx, workflow.ArgoWorkflowName)
	if err != nil {
		return fmt.Errorf("failed to get Argo workflow status: %w", err)
	}

	// Map Argo phase to our status
	var status WorkflowStatus
	switch phase {
	case "Running":
		status = WorkflowStatusRunning
	case "Succeeded":
		status = WorkflowStatusSucceeded
	case "Failed", "Error":
		status = WorkflowStatusFailed
	default:
		status = WorkflowStatusPending
	}

	return s.repo.UpdateWorkflowStatus(ctx, id, status, message)
}

// StartStatusSyncLoop starts a background loop to sync workflow statuses
func (s *Service) StartStatusSyncLoop(ctx context.Context, interval interface{}) {
	// This is a placeholder - actual implementation would periodically sync all running workflows
	s.logger.Info("Status sync loop started (placeholder)")
}

// CreateTemplate creates a new workflow template
func (s *Service) CreateTemplate(ctx context.Context, tenantID, userID string, req *CreateTemplateRequest) (*WorkflowTemplate, error) {
	template := &WorkflowTemplate{
		Name:        req.Name,
		TenantID:    tenantID,
		Description: req.Description,
		Spec:        req.Spec,
		IsPublic:    req.IsPublic,
		CreatedBy:   userID,
	}

	if err := s.repo.CreateTemplate(ctx, template); err != nil {
		return nil, err
	}

	return template, nil
}

// ListTemplates lists workflow templates
func (s *Service) ListTemplates(ctx context.Context, tenantID string, req *ListTemplatesRequest) ([]*WorkflowTemplate, int, error) {
	return s.repo.ListTemplates(ctx, tenantID, req)
}

// GetTemplate retrieves a template by ID
func (s *Service) GetTemplate(ctx context.Context, id string) (*WorkflowTemplate, error) {
	return s.repo.GetTemplate(ctx, id)
}

// DeleteTemplate deletes a template
func (s *Service) DeleteTemplate(ctx context.Context, id, tenantID string) error {
	return s.repo.DeleteTemplate(ctx, id, tenantID)
}

// DAGNode represents a node in the DAG structure from frontend
type DAGNode struct {
	ID           string                 `json:"id"`
	StepDefID    string                 `json:"step_def_id"` // Reference to step definition
	Name         string                 `json:"name"`
	DisplayName  string                 `json:"display_name"`
	Parameters   map[string]interface{} `json:"parameters"`
	Dependencies []string               `json:"dependencies"` // IDs of nodes this depends on
}

// DAGEdge represents an edge between nodes
type DAGEdge struct {
	Source string `json:"source"`
	Target string `json:"target"`
}

// CreateWorkflowFromDAGRequest represents a request to create workflow from DAG
type CreateWorkflowFromDAGRequest struct {
	Name       string                 `json:"name"`
	TenantID   string                 `json:"tenant_id"`
	UserID     string                 `json:"user_id"`
	Nodes      []DAGNode              `json:"nodes"`
	Edges      []DAGEdge              `json:"edges"`
	Parameters map[string]interface{} `json:"parameters"`
}

// CreateWorkflowFromDAG creates a workflow from a DAG structure
func (s *Service) CreateWorkflowFromDAG(ctx context.Context, req *CreateWorkflowFromDAGRequest) (*Workflow, error) {
	s.logger.Info("Creating workflow from DAG",
		zap.String("name", req.Name),
		zap.Int("nodes", len(req.Nodes)),
		zap.Int("edges", len(req.Edges)),
	)

	// Validate DAG is acyclic
	if err := s.validateDAGAcyclic(req.Nodes, req.Edges); err != nil {
		return nil, fmt.Errorf("DAG validation failed: %w", err)
	}

	// Build Argo Workflow spec from DAG
	argoSpec, err := s.buildArgoSpecFromDAG(ctx, req.Nodes, req.Edges)
	if err != nil {
		return nil, fmt.Errorf("failed to build Argo spec: %w", err)
	}

	// Convert parameters from interface{} to string
	params := make(map[string]string)
	for key, value := range req.Parameters {
		params[key] = fmt.Sprintf("%v", value)
	}

	// Create workflow using standard flow
	createReq := &CreateWorkflowRequest{
		Name:       req.Name,
		Spec:       argoSpec,
		Parameters: params,
	}

	return s.CreateWorkflow(ctx, req.TenantID, req.UserID, createReq)
}

// validateDAGAcyclic checks if the DAG has no cycles using DFS
func (s *Service) validateDAGAcyclic(nodes []DAGNode, edges []DAGEdge) error {
	// Build adjacency list
	adjList := make(map[string][]string)
	for _, edge := range edges {
		adjList[edge.Source] = append(adjList[edge.Source], edge.Target)
	}

	// Track visited and recursion stack
	visited := make(map[string]bool)
	recStack := make(map[string]bool)

	var dfs func(nodeID string) bool
	dfs = func(nodeID string) bool {
		visited[nodeID] = true
		recStack[nodeID] = true

		for _, neighbor := range adjList[nodeID] {
			if !visited[neighbor] {
				if dfs(neighbor) {
					return true
				}
			} else if recStack[neighbor] {
				return true // Cycle detected
			}
		}

		recStack[nodeID] = false
		return false
	}

	// Check all nodes
	for _, node := range nodes {
		if !visited[node.ID] {
			if dfs(node.ID) {
				return fmt.Errorf("cycle detected in DAG")
			}
		}
	}

	return nil
}

// buildArgoSpecFromDAG builds Argo Workflow spec from DAG structure
func (s *Service) buildArgoSpecFromDAG(ctx context.Context, nodes []DAGNode, edges []DAGEdge) (map[string]interface{}, error) {
	// Get step manager to lookup step definitions
	stepManager := NewStepManager(s.db)

	// Build dependency map
	depMap := make(map[string][]string)
	for _, edge := range edges {
		depMap[edge.Target] = append(depMap[edge.Target], edge.Source)
	}

	// Build Argo DAG tasks
	var tasks []map[string]interface{}
	for _, node := range nodes {
		// Validate step definition exists
		if _, err := stepManager.GetStepDefinition(ctx, node.StepDefID); err != nil {
			return nil, fmt.Errorf("step definition %s not found: %w", node.StepDefID, err)
		}

		// Build task
		task := map[string]interface{}{
			"name": node.Name,
			"template": node.Name + "-template",
		}

		// Add dependencies
		if deps, ok := depMap[node.ID]; ok && len(deps) > 0 {
			task["dependencies"] = deps
		}

		// Add parameters if any
		if len(node.Parameters) > 0 {
			var args []map[string]interface{}
			for key, value := range node.Parameters {
				args = append(args, map[string]interface{}{
					"name":  key,
					"value": fmt.Sprintf("%v", value),
				})
			}
			task["arguments"] = map[string]interface{}{
				"parameters": args,
			}
		}

		tasks = append(tasks, task)
	}

	// Build template definitions
	var templates []map[string]interface{}

	// Main DAG template
	templates = append(templates, map[string]interface{}{
		"name": "main",
		"dag": map[string]interface{}{
			"tasks": tasks,
		},
	})

	// Individual step templates
	for _, node := range nodes {
		stepDef, _ := stepManager.GetStepDefinition(ctx, node.StepDefID)

		template := map[string]interface{}{
			"name": node.Name + "-template",
		}

		// Build container spec
		container := map[string]interface{}{
			"image":   stepDef.Image,
			"command": stepDef.Command,
		}

		if len(stepDef.Args) > 0 {
			container["args"] = stepDef.Args
		}

		// Add resource requirements
		if stepDef.Resources != nil {
			resources := map[string]interface{}{}

			limits := map[string]string{}
			requests := map[string]string{}

			if stepDef.Resources.CPU != "" {
				limits["cpu"] = stepDef.Resources.CPU
				requests["cpu"] = stepDef.Resources.CPU
			}
			if stepDef.Resources.Memory != "" {
				limits["memory"] = stepDef.Resources.Memory
				requests["memory"] = stepDef.Resources.Memory
			}
			if stepDef.Resources.GPU > 0 {
				limits["nvidia.com/gpu"] = fmt.Sprintf("%d", stepDef.Resources.GPU)
				requests["nvidia.com/gpu"] = fmt.Sprintf("%d", stepDef.Resources.GPU)
			}

			if len(limits) > 0 {
				resources["limits"] = limits
			}
			if len(requests) > 0 {
				resources["requests"] = requests
			}

			if len(resources) > 0 {
				container["resources"] = resources
			}
		}

		// Add environment variables
		if len(stepDef.Env) > 0 {
			var env []map[string]string
			for key, value := range stepDef.Env {
				env = append(env, map[string]string{
					"name":  key,
					"value": value,
				})
			}
			container["env"] = env
		}

		template["container"] = container

		// Add parameters definition
		if len(stepDef.Parameters) > 0 {
			var inputs []map[string]interface{}
			for _, param := range stepDef.Parameters {
				paramDef := map[string]interface{}{
					"name": param.Name,
				}
				if param.Default != nil {
					paramDef["value"] = fmt.Sprintf("%v", param.Default)
				}
				inputs = append(inputs, paramDef)
			}
			template["inputs"] = map[string]interface{}{
				"parameters": inputs,
			}
		}

		templates = append(templates, template)
	}

	// Build final Argo Workflow spec
	spec := map[string]interface{}{
		"entrypoint": "main",
		"templates":  templates,
	}

	return spec, nil
}
