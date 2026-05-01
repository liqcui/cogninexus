package workflow

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"go.uber.org/zap"

	"github.com/liqcui/cogninexus/pkg/logger"
)

// Service handles workflow business logic
type Service struct {
	repo       *Repository
	argoClient *ArgoClient
	logger     *zap.Logger
}

// NewService creates a new workflow service
func NewService(db *sql.DB, argoClient *ArgoClient) *Service {
	return &Service{
		repo:       NewRepository(db),
		argoClient: argoClient,
		logger:     logger.Get().With(zap.String("component", "workflow-service")),
	}
}

// CreateWorkflow creates a new workflow
func (s *Service) CreateWorkflow(ctx context.Context, tenantID, userID string, req *CreateWorkflowRequest) (*Workflow, error) {
	s.logger.Info("Creating workflow",
		zap.String("name", req.Name),
		zap.String("tenant_id", tenantID),
	)

	workflow := &Workflow{
		Name:          req.Name,
		TenantID:      tenantID,
		UserID:        userID,
		TemplateID:    req.TemplateID,
		ArgoNamespace: req.Namespace,
		Parameters:    req.Parameters,
	}

	// If using template, fetch template spec
	var spec map[string]interface{}
	if req.TemplateID != "" {
		template, err := s.repo.GetTemplate(ctx, req.TemplateID)
		if err != nil {
			return nil, fmt.Errorf("failed to get template: %w", err)
		}
		spec = template.Spec
	} else if req.Spec != nil {
		spec = req.Spec
	} else {
		return nil, fmt.Errorf("either template_id or spec must be provided")
	}

	workflow.Spec = spec

	// Set default namespace if not provided
	if workflow.ArgoNamespace == "" {
		workflow.ArgoNamespace = "argo"
	}

	// Save workflow to database first
	if err := s.repo.CreateWorkflow(ctx, workflow); err != nil {
		return nil, fmt.Errorf("failed to create workflow record: %w", err)
	}

	// Submit workflow to Argo asynchronously
	go func() {
		submitCtx := context.Background()

		var argoName string
		var err error

		if req.TemplateID != "" {
			// Submit from template
			argoName, err = s.argoClient.SubmitWorkflowFromTemplate(
				submitCtx,
				fmt.Sprintf("template-%s", req.TemplateID),
				req.Parameters,
				workflow.Name,
			)
		} else {
			// Submit custom workflow
			argoName, err = s.argoClient.CreateWorkflow(submitCtx, spec, workflow.Name)
		}

		if err != nil {
			s.logger.Error("Failed to submit workflow to Argo",
				zap.String("workflow_id", workflow.ID),
				zap.Error(err),
			)
			// Update status to error
			_ = s.repo.UpdateWorkflowStatus(submitCtx, workflow.ID, WorkflowStatusError, err.Error())
			return
		}

		// Update workflow with Argo workflow name
		workflow.ArgoWorkflowName = argoName
		s.logger.Info("Successfully submitted workflow to Argo",
			zap.String("workflow_id", workflow.ID),
			zap.String("argo_name", argoName),
		)

		// Update status to running
		_ = s.repo.UpdateWorkflowStatus(submitCtx, workflow.ID, WorkflowStatusRunning, "Workflow submitted to Argo")
	}()

	return workflow, nil
}

// GetWorkflow retrieves a workflow by ID
func (s *Service) GetWorkflow(ctx context.Context, id, tenantID string) (*Workflow, error) {
	workflow, err := s.repo.GetWorkflow(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}

	// Sync status from Argo if workflow has been submitted
	if workflow.ArgoWorkflowName != "" {
		status, message, startedAt, finishedAt, err := s.argoClient.GetWorkflowStatus(ctx, workflow.ArgoWorkflowName)
		if err != nil {
			s.logger.Warn("Failed to get workflow status from Argo",
				zap.String("workflow_id", id),
				zap.Error(err),
			)
		} else {
			// Update workflow status
			workflow.Status = status
			workflow.Message = message
			workflow.StartedAt = startedAt
			workflow.FinishedAt = finishedAt

			// Persist status update
			_ = s.repo.UpdateWorkflowStatus(ctx, id, status, message)
			if startedAt != nil || finishedAt != nil {
				_ = s.repo.UpdateWorkflowProgress(ctx, id, "", startedAt, finishedAt)
			}
		}
	}

	return workflow, nil
}

// ListWorkflows lists workflows with filters
func (s *Service) ListWorkflows(ctx context.Context, tenantID string, req *ListWorkflowsRequest) ([]*Workflow, int, error) {
	return s.repo.ListWorkflows(ctx, tenantID, req)
}

// DeleteWorkflow deletes a workflow
func (s *Service) DeleteWorkflow(ctx context.Context, id, tenantID string) error {
	// Get workflow first
	workflow, err := s.repo.GetWorkflow(ctx, id, tenantID)
	if err != nil {
		return err
	}

	// Delete from Argo if it exists
	if workflow.ArgoWorkflowName != "" {
		if err := s.argoClient.DeleteWorkflow(ctx, workflow.ArgoWorkflowName); err != nil {
			s.logger.Warn("Failed to delete workflow from Argo (continuing with database deletion)",
				zap.String("workflow_id", id),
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

	if workflow.ArgoWorkflowName == "" {
		return fmt.Errorf("workflow has not been submitted to Argo yet")
	}

	// Stop in Argo
	if err := s.argoClient.StopWorkflow(ctx, workflow.ArgoWorkflowName); err != nil {
		return err
	}

	// Update status
	return s.repo.UpdateWorkflowStatus(ctx, id, WorkflowStatusFailed, "Workflow stopped by user")
}

// RetryWorkflow retries a failed workflow
func (s *Service) RetryWorkflow(ctx context.Context, id, tenantID string) error {
	workflow, err := s.repo.GetWorkflow(ctx, id, tenantID)
	if err != nil {
		return err
	}

	if workflow.ArgoWorkflowName == "" {
		return fmt.Errorf("workflow has not been submitted to Argo yet")
	}

	// Retry in Argo
	return s.argoClient.RetryWorkflow(ctx, workflow.ArgoWorkflowName)
}

// GetWorkflowDAG retrieves the workflow execution DAG
func (s *Service) GetWorkflowDAG(ctx context.Context, id, tenantID string) (*WorkflowDAG, error) {
	workflow, err := s.repo.GetWorkflow(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}

	if workflow.ArgoWorkflowName == "" {
		return &WorkflowDAG{
			Nodes: []WorkflowNode{},
			Edges: []struct {
				Source string `json:"source"`
				Target string `json:"target"`
			}{},
		}, nil
	}

	return s.argoClient.GetWorkflowDAG(ctx, workflow.ArgoWorkflowName)
}

// GetWorkflowLogs retrieves logs from a workflow step
func (s *Service) GetWorkflowLogs(ctx context.Context, id, tenantID, nodeID string) (*WorkflowLogs, error) {
	workflow, err := s.repo.GetWorkflow(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}

	if workflow.ArgoWorkflowName == "" {
		return nil, fmt.Errorf("workflow has not been submitted to Argo yet")
	}

	logs, err := s.argoClient.GetWorkflowLogs(ctx, workflow.ArgoWorkflowName, nodeID)
	if err != nil {
		return nil, err
	}

	return &WorkflowLogs{
		NodeID: nodeID,
		Logs:   logs,
	}, nil
}

// CreateTemplate creates a new workflow template
func (s *Service) CreateTemplate(ctx context.Context, tenantID, userID string, req *CreateTemplateRequest) (*WorkflowTemplate, error) {
	s.logger.Info("Creating workflow template",
		zap.String("name", req.Name),
		zap.String("tenant_id", tenantID),
	)

	template := &WorkflowTemplate{
		Name:        req.Name,
		TenantID:    tenantID,
		Description: req.Description,
		Spec:        req.Spec,
		IsPublic:    req.IsPublic,
		CreatedBy:   userID,
	}

	// Save to database
	if err := s.repo.CreateTemplate(ctx, template); err != nil {
		return nil, fmt.Errorf("failed to create template: %w", err)
	}

	// Create WorkflowTemplate in Argo asynchronously
	go func() {
		argoCtx := context.Background()
		templateName := fmt.Sprintf("template-%s", template.ID)
		if err := s.argoClient.CreateWorkflowTemplate(argoCtx, templateName, req.Spec); err != nil {
			s.logger.Error("Failed to create workflow template in Argo",
				zap.String("template_id", template.ID),
				zap.Error(err),
			)
		}
	}()

	return template, nil
}

// GetTemplate retrieves a template by ID
func (s *Service) GetTemplate(ctx context.Context, id string) (*WorkflowTemplate, error) {
	return s.repo.GetTemplate(ctx, id)
}

// ListTemplates lists workflow templates
func (s *Service) ListTemplates(ctx context.Context, tenantID string, req *ListTemplatesRequest) ([]*WorkflowTemplate, int, error) {
	return s.repo.ListTemplates(ctx, tenantID, req)
}

// DeleteTemplate deletes a workflow template
func (s *Service) DeleteTemplate(ctx context.Context, id, tenantID string) error {
	// Delete from Argo
	templateName := fmt.Sprintf("template-%s", id)
	if err := s.argoClient.DeleteWorkflowTemplate(ctx, templateName); err != nil {
		s.logger.Warn("Failed to delete workflow template from Argo (continuing with database deletion)",
			zap.String("template_id", id),
			zap.Error(err),
		)
	}

	// Delete from database
	return s.repo.DeleteTemplate(ctx, id, tenantID)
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

	if workflow.ArgoWorkflowName == "" {
		return fmt.Errorf("workflow has not been submitted to Argo yet")
	}

	// Get status from Argo
	status, message, startedAt, finishedAt, err := s.argoClient.GetWorkflowStatus(ctx, workflow.ArgoWorkflowName)
	if err != nil {
		return err
	}

	// Update database
	if err := s.repo.UpdateWorkflowStatus(ctx, id, status, message); err != nil {
		return err
	}

	if startedAt != nil || finishedAt != nil {
		return s.repo.UpdateWorkflowProgress(ctx, id, "", startedAt, finishedAt)
	}

	return nil
}

// StartStatusSyncLoop starts a background loop to sync workflow statuses
func (s *Service) StartStatusSyncLoop(ctx context.Context, interval time.Duration) {
	s.logger.Info("Starting workflow status sync loop",
		zap.Duration("interval", interval),
	)

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			s.logger.Info("Stopping workflow status sync loop")
			return
		case <-ticker.C:
			s.syncRunningWorkflows(ctx)
		}
	}
}

// syncRunningWorkflows syncs status for all running workflows
func (s *Service) syncRunningWorkflows(ctx context.Context) {
	// This would typically query all running workflows across tenants
	// For simplicity, we'll implement a basic version
	s.logger.Debug("Syncing running workflow statuses")

	// TODO: Implement bulk status sync for running workflows
	// This would query workflows with status=running and sync each one
}
