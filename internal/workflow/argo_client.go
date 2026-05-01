package workflow

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"go.uber.org/zap"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic"

	"github.com/liqcui/cogninexus/pkg/logger"
)

// ArgoClient wraps Kubernetes dynamic client for Argo Workflows operations
type ArgoClient struct {
	dynamicClient dynamic.Interface
	namespace     string
	logger        *zap.Logger
}

// NewArgoClient creates a new Argo Workflows client
func NewArgoClient(dynamicClient dynamic.Interface, namespace string) *ArgoClient {
	return &ArgoClient{
		dynamicClient: dynamicClient,
		namespace:     namespace,
		logger:        logger.Get().With(zap.String("component", "argo-client")),
	}
}

var (
	// WorkflowGVR is the GroupVersionResource for Workflows
	WorkflowGVR = schema.GroupVersionResource{
		Group:    "argoproj.io",
		Version:  "v1alpha1",
		Resource: "workflows",
	}

	// WorkflowTemplateGVR is the GroupVersionResource for WorkflowTemplates
	WorkflowTemplateGVR = schema.GroupVersionResource{
		Group:    "argoproj.io",
		Version:  "v1alpha1",
		Resource: "workflowtemplates",
	}
)

// CreateWorkflow creates a new Argo Workflow
func (c *ArgoClient) CreateWorkflow(ctx context.Context, spec map[string]interface{}, name string) (string, error) {
	c.logger.Info("Creating Argo Workflow",
		zap.String("name", name),
		zap.String("namespace", c.namespace),
	)

	// Build Argo Workflow object
	workflow := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "argoproj.io/v1alpha1",
			"kind":       "Workflow",
			"metadata": map[string]interface{}{
				"generateName": name + "-",
				"namespace":    c.namespace,
			},
			"spec": spec,
		},
	}

	// Create workflow
	result, err := c.dynamicClient.Resource(WorkflowGVR).Namespace(c.namespace).Create(
		ctx,
		workflow,
		metav1.CreateOptions{},
	)
	if err != nil {
		c.logger.Error("Failed to create Argo Workflow",
			zap.String("name", name),
			zap.Error(err),
		)
		return "", fmt.Errorf("failed to create workflow: %w", err)
	}

	workflowName := result.GetName()
	c.logger.Info("Successfully created Argo Workflow",
		zap.String("workflow_name", workflowName),
	)

	return workflowName, nil
}

// GetWorkflow retrieves an Argo Workflow by name
func (c *ArgoClient) GetWorkflow(ctx context.Context, name string) (*unstructured.Unstructured, error) {
	workflow, err := c.dynamicClient.Resource(WorkflowGVR).Namespace(c.namespace).Get(
		ctx,
		name,
		metav1.GetOptions{},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get workflow: %w", err)
	}

	return workflow, nil
}

// GetWorkflowStatus retrieves the status of an Argo Workflow
func (c *ArgoClient) GetWorkflowStatus(ctx context.Context, name string) (WorkflowStatus, string, *time.Time, *time.Time, error) {
	workflow, err := c.GetWorkflow(ctx, name)
	if err != nil {
		return WorkflowStatusError, err.Error(), nil, nil, err
	}

	// Extract status from workflow
	statusObj, found, err := unstructured.NestedMap(workflow.Object, "status")
	if err != nil || !found {
		return WorkflowStatusPending, "", nil, nil, nil
	}

	// Get phase
	phase, found, err := unstructured.NestedString(statusObj, "phase")
	if err != nil || !found {
		return WorkflowStatusPending, "", nil, nil, nil
	}

	// Map Argo phase to our status
	status := mapArgoPhaseToStatus(phase)

	// Get message
	message, _, _ := unstructured.NestedString(statusObj, "message")

	// Get timestamps
	var startedAt, finishedAt *time.Time

	if startedAtStr, found, _ := unstructured.NestedString(statusObj, "startedAt"); found {
		if t, err := time.Parse(time.RFC3339, startedAtStr); err == nil {
			startedAt = &t
		}
	}

	if finishedAtStr, found, _ := unstructured.NestedString(statusObj, "finishedAt"); found {
		if t, err := time.Parse(time.RFC3339, finishedAtStr); err == nil {
			finishedAt = &t
		}
	}

	return status, message, startedAt, finishedAt, nil
}

// GetWorkflowDAG retrieves the workflow execution DAG
func (c *ArgoClient) GetWorkflowDAG(ctx context.Context, name string) (*WorkflowDAG, error) {
	workflow, err := c.GetWorkflow(ctx, name)
	if err != nil {
		return nil, err
	}

	dag := &WorkflowDAG{
		Nodes: []WorkflowNode{},
		Edges: []struct {
			Source string `json:"source"`
			Target string `json:"target"`
		}{},
	}

	// Extract nodes from status
	statusObj, found, err := unstructured.NestedMap(workflow.Object, "status")
	if err != nil || !found {
		return dag, nil
	}

	nodesObj, found, err := unstructured.NestedMap(statusObj, "nodes")
	if err != nil || !found {
		return dag, nil
	}

	// Convert nodes
	for nodeID, nodeData := range nodesObj {
		nodeMap, ok := nodeData.(map[string]interface{})
		if !ok {
			continue
		}

		node := WorkflowNode{
			ID: nodeID,
		}

		if name, found, _ := unstructured.NestedString(nodeMap, "name"); found {
			node.Name = name
		}
		if displayName, found, _ := unstructured.NestedString(nodeMap, "displayName"); found {
			node.DisplayName = displayName
		}
		if nodeType, found, _ := unstructured.NestedString(nodeMap, "type"); found {
			node.Type = nodeType
		}
		if phase, found, _ := unstructured.NestedString(nodeMap, "phase"); found {
			node.Phase = phase
		}
		if message, found, _ := unstructured.NestedString(nodeMap, "message"); found {
			node.Message = message
		}

		if startedAtStr, found, _ := unstructured.NestedString(nodeMap, "startedAt"); found {
			if t, err := time.Parse(time.RFC3339, startedAtStr); err == nil {
				node.StartedAt = &t
			}
		}

		if finishedAtStr, found, _ := unstructured.NestedString(nodeMap, "finishedAt"); found {
			if t, err := time.Parse(time.RFC3339, finishedAtStr); err == nil {
				node.FinishedAt = &t
			}
		}

		// Extract children for edges
		if children, found, _ := unstructured.NestedStringSlice(nodeMap, "children"); found {
			for _, childID := range children {
				dag.Edges = append(dag.Edges, struct {
					Source string `json:"source"`
					Target string `json:"target"`
				}{
					Source: nodeID,
					Target: childID,
				})
			}
		}

		dag.Nodes = append(dag.Nodes, node)
	}

	return dag, nil
}

// DeleteWorkflow deletes an Argo Workflow
func (c *ArgoClient) DeleteWorkflow(ctx context.Context, name string) error {
	c.logger.Info("Deleting Argo Workflow",
		zap.String("name", name),
	)

	err := c.dynamicClient.Resource(WorkflowGVR).Namespace(c.namespace).Delete(
		ctx,
		name,
		metav1.DeleteOptions{},
	)
	if err != nil {
		c.logger.Error("Failed to delete Argo Workflow",
			zap.String("name", name),
			zap.Error(err),
		)
		return fmt.Errorf("failed to delete workflow: %w", err)
	}

	c.logger.Info("Successfully deleted Argo Workflow",
		zap.String("name", name),
	)

	return nil
}

// StopWorkflow stops a running Argo Workflow
func (c *ArgoClient) StopWorkflow(ctx context.Context, name string) error {
	c.logger.Info("Stopping Argo Workflow",
		zap.String("name", name),
	)

	// Get current workflow
	workflow, err := c.GetWorkflow(ctx, name)
	if err != nil {
		return err
	}

	// Set shutdown strategy
	if err := unstructured.SetNestedField(workflow.Object, "Stop", "spec", "shutdown"); err != nil {
		return fmt.Errorf("failed to set shutdown field: %w", err)
	}

	// Update workflow
	_, err = c.dynamicClient.Resource(WorkflowGVR).Namespace(c.namespace).Update(
		ctx,
		workflow,
		metav1.UpdateOptions{},
	)
	if err != nil {
		c.logger.Error("Failed to stop Argo Workflow",
			zap.String("name", name),
			zap.Error(err),
		)
		return fmt.Errorf("failed to stop workflow: %w", err)
	}

	c.logger.Info("Successfully stopped Argo Workflow",
		zap.String("name", name),
	)

	return nil
}

// RetryWorkflow retries a failed Argo Workflow
func (c *ArgoClient) RetryWorkflow(ctx context.Context, name string) error {
	c.logger.Info("Retrying Argo Workflow",
		zap.String("name", name),
	)

	// Create a new workflow from the failed one
	workflow, err := c.GetWorkflow(ctx, name)
	if err != nil {
		return err
	}

	// Extract spec
	spec, found, err := unstructured.NestedMap(workflow.Object, "spec")
	if err != nil || !found {
		return fmt.Errorf("failed to extract workflow spec")
	}

	// Create new workflow with same spec
	newName := name + "-retry"
	_, err = c.CreateWorkflow(ctx, spec, newName)
	if err != nil {
		return err
	}

	return nil
}

// CreateWorkflowTemplate creates a new Argo WorkflowTemplate
func (c *ArgoClient) CreateWorkflowTemplate(ctx context.Context, name string, spec map[string]interface{}) error {
	c.logger.Info("Creating Argo WorkflowTemplate",
		zap.String("name", name),
	)

	template := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "argoproj.io/v1alpha1",
			"kind":       "WorkflowTemplate",
			"metadata": map[string]interface{}{
				"name":      name,
				"namespace": c.namespace,
			},
			"spec": spec,
		},
	}

	_, err := c.dynamicClient.Resource(WorkflowTemplateGVR).Namespace(c.namespace).Create(
		ctx,
		template,
		metav1.CreateOptions{},
	)
	if err != nil {
		c.logger.Error("Failed to create Argo WorkflowTemplate",
			zap.String("name", name),
			zap.Error(err),
		)
		return fmt.Errorf("failed to create workflow template: %w", err)
	}

	c.logger.Info("Successfully created Argo WorkflowTemplate",
		zap.String("name", name),
	)

	return nil
}

// DeleteWorkflowTemplate deletes an Argo WorkflowTemplate
func (c *ArgoClient) DeleteWorkflowTemplate(ctx context.Context, name string) error {
	err := c.dynamicClient.Resource(WorkflowTemplateGVR).Namespace(c.namespace).Delete(
		ctx,
		name,
		metav1.DeleteOptions{},
	)
	if err != nil {
		return fmt.Errorf("failed to delete workflow template: %w", err)
	}

	return nil
}

// SubmitWorkflowFromTemplate creates a workflow from a template
func (c *ArgoClient) SubmitWorkflowFromTemplate(ctx context.Context, templateName string, parameters map[string]string, workflowName string) (string, error) {
	c.logger.Info("Submitting workflow from template",
		zap.String("template", templateName),
		zap.String("workflow_name", workflowName),
	)

	// Build parameters array
	var params []map[string]interface{}
	for key, value := range parameters {
		params = append(params, map[string]interface{}{
			"name":  key,
			"value": value,
		})
	}

	// Build workflow spec referencing template
	spec := map[string]interface{}{
		"workflowTemplateRef": map[string]interface{}{
			"name": templateName,
		},
	}

	if len(params) > 0 {
		spec["arguments"] = map[string]interface{}{
			"parameters": params,
		}
	}

	return c.CreateWorkflow(ctx, spec, workflowName)
}

// GetWorkflowLogs retrieves logs from a workflow node
func (c *ArgoClient) GetWorkflowLogs(ctx context.Context, workflowName, nodeName string) (string, error) {
	// Note: Getting logs requires accessing the Pod logs
	// This is a simplified version - in production, you'd use the Kubernetes Pod logs API
	c.logger.Info("Getting workflow logs",
		zap.String("workflow", workflowName),
		zap.String("node", nodeName),
	)

	// TODO: Implement actual log retrieval from Pods
	// For now, return a placeholder
	return fmt.Sprintf("Logs for workflow %s, node %s (log retrieval to be implemented)", workflowName, nodeName), nil
}

// mapArgoPhaseToStatus maps Argo Workflow phase to our WorkflowStatus
func mapArgoPhaseToStatus(phase string) WorkflowStatus {
	switch phase {
	case "Pending":
		return WorkflowStatusPending
	case "Running":
		return WorkflowStatusRunning
	case "Succeeded":
		return WorkflowStatusSucceeded
	case "Failed":
		return WorkflowStatusFailed
	case "Error":
		return WorkflowStatusError
	default:
		return WorkflowStatusPending
	}
}

// BuildSimpleWorkflowSpec builds a simple workflow spec for testing
func BuildSimpleWorkflowSpec(name string, image string, command []string) map[string]interface{} {
	return map[string]interface{}{
		"entrypoint": "main",
		"templates": []map[string]interface{}{
			{
				"name": "main",
				"container": map[string]interface{}{
					"image":   image,
					"command": command,
				},
			},
		},
	}
}

// BuildDAGWorkflowSpec builds a DAG workflow spec
func BuildDAGWorkflowSpec(tasks []map[string]interface{}) map[string]interface{} {
	return map[string]interface{}{
		"entrypoint": "main",
		"templates": []map[string]interface{}{
			{
				"name": "main",
				"dag": map[string]interface{}{
					"tasks": tasks,
				},
			},
		},
	}
}

// ParseWorkflowSpec parses a workflow spec from JSON
func ParseWorkflowSpec(specJSON string) (map[string]interface{}, error) {
	var spec map[string]interface{}
	if err := json.Unmarshal([]byte(specJSON), &spec); err != nil {
		return nil, fmt.Errorf("failed to parse workflow spec: %w", err)
	}
	return spec, nil
}
