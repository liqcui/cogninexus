package workflow

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// ArgoAPIClient Argo Workflows API客户端
type ArgoAPIClient struct {
	baseURL    string
	namespace  string
	httpClient *http.Client
	token      string
}

// NewArgoAPIClient 创建Argo API客户端
func NewArgoAPIClient(baseURL, namespace, token string) *ArgoAPIClient {
	return &ArgoAPIClient{
		baseURL:   baseURL,
		namespace: namespace,
		token:     token,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// WorkflowStatus 工作流状态
type WorkflowStatus struct {
	Name       string               `json:"name"`
	Namespace  string               `json:"namespace"`
	Phase      string               `json:"phase"`
	StartedAt  time.Time            `json:"startedAt"`
	FinishedAt *time.Time           `json:"finishedAt,omitempty"`
	Message    string               `json:"message,omitempty"`
	Nodes      map[string]NodeStatus `json:"nodes,omitempty"`
}

// NodeStatus 节点状态
type NodeStatus struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	DisplayName string     `json:"displayName"`
	Type        string     `json:"type"`
	Phase       string     `json:"phase"`
	StartedAt   time.Time  `json:"startedAt"`
	FinishedAt  *time.Time `json:"finishedAt,omitempty"`
	Outputs     *Outputs   `json:"outputs,omitempty"`
}

// Outputs 节点输出
type Outputs struct {
	Artifacts  []Artifact  `json:"artifacts,omitempty"`
	Parameters []Parameter `json:"parameters,omitempty"`
}

// Artifact 产物
type Artifact struct {
	Name string      `json:"name"`
	Path string      `json:"path"`
	S3   *S3Artifact `json:"s3,omitempty"`
}

// S3Artifact S3产物信息
type S3Artifact struct {
	Key string `json:"key"`
}

// Parameter 参数
type Parameter struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// GetWorkflowStatus 获取工作流状态
func (c *ArgoAPIClient) GetWorkflowStatus(ctx context.Context, workflowName string) (*WorkflowStatus, error) {
	url := fmt.Sprintf("%s/api/v1/workflows/%s/%s", c.baseURL, c.namespace, workflowName)
	
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http request: %w", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("api error: status=%d, body=%s", resp.StatusCode, string(body))
	}
	
	var result struct {
		Status WorkflowStatus `json:"status"`
		Metadata struct {
			Name      string `json:"name"`
			Namespace string `json:"namespace"`
		} `json:"metadata"`
	}
	
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	
	result.Status.Name = result.Metadata.Name
	result.Status.Namespace = result.Metadata.Namespace
	
	return &result.Status, nil
}

// GetArtifact 获取工作流产物
func (c *ArgoAPIClient) GetArtifact(ctx context.Context, workflowName, nodeName, artifactName string) ([]byte, error) {
	url := fmt.Sprintf("%s/artifacts/%s/%s/%s/%s",
		c.baseURL, c.namespace, workflowName, nodeName, artifactName)
	
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http request: %w", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("api error: status=%d, body=%s", resp.StatusCode, string(body))
	}
	
	return io.ReadAll(resp.Body)
}

// SubmitWorkflow 提交工作流
func (c *ArgoAPIClient) SubmitWorkflow(ctx context.Context, template WorkflowSubmission) (string, error) {
	url := fmt.Sprintf("%s/api/v1/workflows/%s/submit", c.baseURL, c.namespace)
	
	data, err := json.Marshal(template)
	if err != nil {
		return "", fmt.Errorf("marshal template: %w", err)
	}
	
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(data))
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}
	
	req.Header.Set("Content-Type", "application/json")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("http request: %w", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("api error: status=%d, body=%s", resp.StatusCode, string(body))
	}
	
	var result struct {
		Metadata struct {
			Name string `json:"name"`
		} `json:"metadata"`
	}
	
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decode response: %w", err)
	}
	
	return result.Metadata.Name, nil
}

// WorkflowSubmission 工作流提交请求
type WorkflowSubmission struct {
	ResourceKind  string         `json:"resourceKind"`
	ResourceName  string         `json:"resourceName"`
	SubmitOptions *SubmitOptions `json:"submitOptions,omitempty"`
}

// SubmitOptions 提交选项
type SubmitOptions struct {
	Name       string            `json:"name,omitempty"`
	Parameters []string          `json:"parameters,omitempty"`
	Labels     map[string]string `json:"labels,omitempty"`
}

// WaitForCompletion 等待工作流完成
func (c *ArgoAPIClient) WaitForCompletion(ctx context.Context, workflowName string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if time.Now().After(deadline) {
				return fmt.Errorf("timeout waiting for workflow completion")
			}
			
			status, err := c.GetWorkflowStatus(ctx, workflowName)
			if err != nil {
				return fmt.Errorf("get workflow status: %w", err)
			}
			
			switch status.Phase {
			case "Succeeded":
				return nil
			case "Failed", "Error":
				return fmt.Errorf("workflow failed: %s", status.Message)
			}
		}
	}
}

// GetNodeOutput 获取节点输出
func (c *ArgoAPIClient) GetNodeOutput(ctx context.Context, workflowName, nodeName string) (*Outputs, error) {
	status, err := c.GetWorkflowStatus(ctx, workflowName)
	if err != nil {
		return nil, err
	}
	
	for _, node := range status.Nodes {
		if node.Name == nodeName || node.DisplayName == nodeName {
			return node.Outputs, nil
		}
	}
	
	return nil, fmt.Errorf("node not found: %s", nodeName)
}

// ListWorkflows 列出工作流
func (c *ArgoAPIClient) ListWorkflows(ctx context.Context, listOptions *ListOptions) ([]*WorkflowStatus, error) {
	url := fmt.Sprintf("%s/api/v1/workflows/%s", c.baseURL, c.namespace)
	
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	
	// Add query parameters
	q := req.URL.Query()
	if listOptions != nil {
		if listOptions.LabelSelector != "" {
			q.Add("listOptions.labelSelector", listOptions.LabelSelector)
		}
		if listOptions.Limit > 0 {
			q.Add("listOptions.limit", fmt.Sprintf("%d", listOptions.Limit))
		}
	}
	req.URL.RawQuery = q.Encode()
	
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http request: %w", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("api error: status=%d, body=%s", resp.StatusCode, string(body))
	}
	
	var result struct {
		Items []struct {
			Status WorkflowStatus `json:"status"`
			Metadata struct {
				Name      string `json:"name"`
				Namespace string `json:"namespace"`
			} `json:"metadata"`
		} `json:"items"`
	}
	
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	
	workflows := make([]*WorkflowStatus, len(result.Items))
	for i, item := range result.Items {
		item.Status.Name = item.Metadata.Name
		item.Status.Namespace = item.Metadata.Namespace
		workflows[i] = &item.Status
	}
	
	return workflows, nil
}

// ListOptions 列表选项
type ListOptions struct {
	LabelSelector string
	Limit         int64
}

// DeleteWorkflow 删除工作流
func (c *ArgoAPIClient) DeleteWorkflow(ctx context.Context, workflowName string) error {
	url := fmt.Sprintf("%s/api/v1/workflows/%s/%s", c.baseURL, c.namespace, workflowName)
	
	req, err := http.NewRequestWithContext(ctx, "DELETE", url, nil)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("http request: %w", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("api error: status=%d, body=%s", resp.StatusCode, string(body))
	}
	
	return nil
}
