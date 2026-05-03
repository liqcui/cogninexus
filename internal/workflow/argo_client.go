package workflow

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"

	"go.uber.org/zap"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"

	"github.com/liqcui/cogninexus/pkg/logger"
)

// ArgoClient wraps Kubernetes dynamic client for Argo Workflows operations
type ArgoClient struct {
	dynamicClient dynamic.Interface
	clientset     kubernetes.Interface
	namespace     string
	logger        *zap.Logger
}

// NewArgoClient creates a new Argo Workflows client
func NewArgoClient(dynamicClient dynamic.Interface, clientset kubernetes.Interface, namespace string) *ArgoClient {
	return &ArgoClient{
		dynamicClient: dynamicClient,
		clientset:     clientset,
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

	// RFC 1123 compliant name regex
	rfc1123Regex = regexp.MustCompile(`[^a-z0-9\-\.]+`)
)

// sanitizeWorkflowName converts a workflow name to RFC 1123 compliant format
// RFC 1123: lowercase alphanumeric characters, '-' or '.', must start and end with alphanumeric
func sanitizeWorkflowName(name string) string {
	// Convert to lowercase
	name = strings.ToLower(name)

	// Replace invalid characters with hyphens
	name = rfc1123Regex.ReplaceAllString(name, "-")

	// Remove leading/trailing hyphens and dots
	name = strings.Trim(name, "-.")

	// Ensure name doesn't have consecutive hyphens
	for strings.Contains(name, "--") {
		name = strings.ReplaceAll(name, "--", "-")
	}

	// Limit length to 253 characters (Kubernetes limit)
	if len(name) > 253 {
		name = name[:253]
		// Ensure it doesn't end with hyphen or dot after truncation
		name = strings.TrimRight(name, "-.")
	}

	// If name is empty or starts with invalid char, use default
	if name == "" || !isAlphanumeric(name[0]) {
		name = "workflow-" + name
	}

	return name
}

// isAlphanumeric checks if a byte is alphanumeric
func isAlphanumeric(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= '0' && b <= '9')
}

// CreateWorkflow creates a new Argo Workflow
func (c *ArgoClient) CreateWorkflow(ctx context.Context, spec map[string]interface{}, name string) (string, error) {
	// Sanitize workflow name to be RFC 1123 compliant
	sanitizedName := sanitizeWorkflowName(name)

	c.logger.Info("Creating Argo Workflow",
		zap.String("original_name", name),
		zap.String("sanitized_name", sanitizedName),
		zap.String("namespace", c.namespace),
	)

	// Build Argo Workflow object
	workflow := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "argoproj.io/v1alpha1",
			"kind":       "Workflow",
			"metadata": map[string]interface{}{
				"generateName": sanitizedName + "-",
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

	// STRATEGY: Build DAG structure from spec first (shows all planned nodes)
	// Then update node status from status.nodes (shows execution state)

	// Extract DAG tasks from spec
	specObj, found, err := unstructured.NestedMap(workflow.Object, "spec")
	if err != nil || !found {
		return dag, nil
	}

	templates, found, _ := unstructured.NestedSlice(specObj, "templates")
	if !found {
		return dag, nil
	}

	// Find the main DAG template
	var dagTasks []interface{}
	for _, tmpl := range templates {
		tmplMap, ok := tmpl.(map[string]interface{})
		if !ok {
			continue
		}

		templateName, _, _ := unstructured.NestedString(tmplMap, "name")
		if templateName == "main" {
			dagTasks, found, _ = unstructured.NestedSlice(tmplMap, "dag", "tasks")
			break
		}
	}

	if !found || len(dagTasks) == 0 {
		return dag, nil
	}

	// Create nodes from DAG tasks in spec
	taskNameToDisplayName := func(taskName string) string {
		switch taskName {
		case "execute-test":
			return "执行测试"
		case "analyze-results":
			return "AI结果分析"
		case "compare-standards":
			return "行业标准对比"
		case "ai-optimize":
			return "AI优化建议"
		case "generate-report":
			return "生成报告"
		default:
			return taskName
		}
	}

	nodeMap := make(map[string]*WorkflowNode)

	for _, task := range dagTasks {
		taskMap, ok := task.(map[string]interface{})
		if !ok {
			continue
		}

		taskName, _, _ := unstructured.NestedString(taskMap, "name")
		if taskName == "" {
			continue
		}

		// Create node with default Pending status
		node := WorkflowNode{
			ID:          taskName, // Use task name as ID initially
			Name:        taskName,
			DisplayName: taskNameToDisplayName(taskName),
			Type:        "Pod",
			Phase:       "Pending",
		}

		nodeMap[taskName] = &node

		// Parse dependencies to create edges
		deps, found, _ := unstructured.NestedStringSlice(taskMap, "dependencies")
		if found && len(deps) > 0 {
			for _, dep := range deps {
				dag.Edges = append(dag.Edges, struct {
					Source string `json:"source"`
					Target string `json:"target"`
				}{
					Source: dep,
					Target: taskName,
				})
			}
		}
	}

	// Now update node status from status.nodes if available
	statusObj, found, err := unstructured.NestedMap(workflow.Object, "status")
	if err == nil && found {
		nodesObj, found, _ := unstructured.NestedMap(statusObj, "nodes")
		if found {
			for nodeID, nodeData := range nodesObj {
				nodeDataMap, ok := nodeData.(map[string]interface{})
				if !ok {
					continue
				}

				// Skip non-Pod nodes (DAG, Steps, etc.)
				nodeType, found, _ := unstructured.NestedString(nodeDataMap, "type")
				if !found || nodeType != "Pod" {
					continue
				}

				// Extract task name from node name (format: workflowname.taskname)
				nodeName, found, _ := unstructured.NestedString(nodeDataMap, "name")
				if !found {
					continue
				}

				parts := strings.Split(nodeName, ".")
				if len(parts) <= 1 {
					continue
				}

				taskName := parts[len(parts)-1]
				node, exists := nodeMap[taskName]
				if !exists {
					continue
				}

				// Update node with actual execution status
				node.ID = nodeID // Update to actual Argo node ID

				if phase, found, _ := unstructured.NestedString(nodeDataMap, "phase"); found {
					node.Phase = phase
				}
				if message, found, _ := unstructured.NestedString(nodeDataMap, "message"); found {
					node.Message = message
				}

				if startedAtStr, found, _ := unstructured.NestedString(nodeDataMap, "startedAt"); found {
					if t, err := time.Parse(time.RFC3339, startedAtStr); err == nil {
						node.StartedAt = &t
					}
				}

				if finishedAtStr, found, _ := unstructured.NestedString(nodeDataMap, "finishedAt"); found {
					if t, err := time.Parse(time.RFC3339, finishedAtStr); err == nil {
						node.FinishedAt = &t
					}
				}
			}
		}
	}

	// Convert node map to slice
	for _, node := range nodeMap {
		dag.Nodes = append(dag.Nodes, *node)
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

// GetWorkflowLogs retrieves logs from a workflow node's pod
func (c *ArgoClient) GetWorkflowLogs(ctx context.Context, workflowName, nodeName string) (string, error) {
	c.logger.Info("Getting workflow logs",
		zap.String("workflow", workflowName),
		zap.String("node", nodeName),
	)

	// Get the workflow to find the pod associated with this node
	workflow, err := c.GetWorkflow(ctx, workflowName)
	if err != nil {
		return "", fmt.Errorf("failed to get workflow: %w", err)
	}

	// Extract pod name from workflow status for this node
	statusObj, found, err := unstructured.NestedMap(workflow.Object, "status")
	if err != nil || !found {
		return "", fmt.Errorf("workflow status not found")
	}

	nodesObj, found, err := unstructured.NestedMap(statusObj, "nodes")
	if err != nil || !found {
		return "", fmt.Errorf("workflow nodes not found")
	}

	nodeData, found := nodesObj[nodeName]
	if !found {
		return "", fmt.Errorf("node %s not found in workflow", nodeName)
	}

	nodeMap, ok := nodeData.(map[string]interface{})
	if !ok {
		return "", fmt.Errorf("invalid node data format")
	}

	podName, found, err := unstructured.NestedString(nodeMap, "id")
	if err != nil || !found {
		return "", fmt.Errorf("pod name not found for node %s", nodeName)
	}

	return c.GetPodLogs(ctx, c.namespace, podName, "main")
}

// GetPodLogs retrieves logs from a specific pod and container
func (c *ArgoClient) GetPodLogs(ctx context.Context, namespace, podName, containerName string) (string, error) {
	c.logger.Info("Getting pod logs",
		zap.String("namespace", namespace),
		zap.String("pod", podName),
		zap.String("container", containerName),
	)

	// Set up log options
	tailLines := int64(1000)
	logOptions := &corev1.PodLogOptions{
		Container: containerName,
		Follow:    false,
		TailLines: &tailLines,
	}

	// Get log stream
	req := c.clientset.CoreV1().Pods(namespace).GetLogs(podName, logOptions)
	logStream, err := req.Stream(ctx)
	if err != nil {
		c.logger.Error("Failed to get log stream",
			zap.String("pod", podName),
			zap.Error(err),
		)
		return "", fmt.Errorf("failed to get logs: %w", err)
	}
	defer logStream.Close()

	// Read logs into buffer
	buf := new(bytes.Buffer)
	_, err = io.Copy(buf, logStream)
	if err != nil {
		c.logger.Error("Failed to read log stream",
			zap.String("pod", podName),
			zap.Error(err),
		)
		return "", fmt.Errorf("failed to read logs: %w", err)
	}

	c.logger.Info("Successfully retrieved pod logs",
		zap.String("pod", podName),
		zap.Int("log_size", buf.Len()),
	)

	return buf.String(), nil
}

// StreamWorkflowLogs streams logs from a workflow node's pod
// Returns a channel that emits log lines and an error channel
func (c *ArgoClient) StreamWorkflowLogs(ctx context.Context, workflowName, nodeName string) (<-chan string, <-chan error) {
	logChan := make(chan string, 100)
	errChan := make(chan error, 1)

	go func() {
		defer close(logChan)
		defer close(errChan)

		// Get the workflow to find the pod
		workflow, err := c.GetWorkflow(ctx, workflowName)
		if err != nil {
			errChan <- fmt.Errorf("failed to get workflow: %w", err)
			return
		}

		// Extract pod name
		statusObj, found, err := unstructured.NestedMap(workflow.Object, "status")
		if err != nil || !found {
			errChan <- fmt.Errorf("workflow status not found")
			return
		}

		nodesObj, found, err := unstructured.NestedMap(statusObj, "nodes")
		if err != nil || !found {
			errChan <- fmt.Errorf("workflow nodes not found")
			return
		}

		nodeData, found := nodesObj[nodeName]
		if !found {
			errChan <- fmt.Errorf("node %s not found", nodeName)
			return
		}

		nodeMap, ok := nodeData.(map[string]interface{})
		if !ok {
			errChan <- fmt.Errorf("invalid node data format")
			return
		}

		podName, found, err := unstructured.NestedString(nodeMap, "id")
		if err != nil || !found {
			errChan <- fmt.Errorf("pod name not found for node")
			return
		}

		// Stream pod logs
		c.streamPodLogs(ctx, c.namespace, podName, "main", logChan, errChan)
	}()

	return logChan, errChan
}

// streamPodLogs is a helper that streams pod logs to a channel
func (c *ArgoClient) streamPodLogs(ctx context.Context, namespace, podName, containerName string, logChan chan<- string, errChan chan<- error) {
	logOptions := &corev1.PodLogOptions{
		Container: containerName,
		Follow:    true,
		TailLines: func() *int64 { v := int64(100); return &v }(),
	}

	req := c.clientset.CoreV1().Pods(namespace).GetLogs(podName, logOptions)
	logStream, err := req.Stream(ctx)
	if err != nil {
		errChan <- fmt.Errorf("failed to stream logs: %w", err)
		return
	}
	defer logStream.Close()

	// Read logs line by line
	buf := make([]byte, 4096)
	for {
		select {
		case <-ctx.Done():
			return
		default:
			n, err := logStream.Read(buf)
			if n > 0 {
				logChan <- string(buf[:n])
			}
			if err != nil {
				if err != io.EOF {
					errChan <- fmt.Errorf("error reading logs: %w", err)
				}
				return
			}
		}
	}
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
