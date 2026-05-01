package scheduler

import (
	"context"
	"fmt"

	"go.uber.org/zap"

	"github.com/liqcui/cogninexus/pkg/httpclient"
	"github.com/liqcui/cogninexus/pkg/logger"
)

// GPUResourceAdapter adapts GPU resource service client to scheduler interface
type GPUResourceAdapter struct {
	client *httpclient.Client
	logger *zap.Logger
}

// NewGPUResourceAdapter creates a new GPU resource adapter
func NewGPUResourceAdapter(baseURL, token string) *GPUResourceAdapter {
	return &GPUResourceAdapter{
		client: httpclient.NewClient(httpclient.Config{
			BaseURL: baseURL,
			Token:   token,
		}),
		logger: logger.Get().With(zap.String("component", "gpu-resource-adapter")),
	}
}

// GPUDeviceResponse represents the response from GPU devices endpoint
type GPUDeviceResponse struct {
	GPUs []struct {
		ID       string `json:"id"`
		NodeID   string `json:"node_id"`
		NodeName string `json:"node_name"`
		Index    int    `json:"gpu_index"`
		Model    string `json:"model"`
		MemoryGB int    `json:"memory_gb"`
		Status   string `json:"status"`
	} `json:"gpus"`
}

// AllocateGPURequest represents the request to allocate GPUs
type AllocateGPURequest struct {
	PodName   string `json:"pod_name"`
	Namespace string `json:"namespace"`
	GPUCount  int    `json:"gpu_count"`
	MemoryGB  int    `json:"memory_gb,omitempty"`
}

// AllocateGPUResponse represents the response from GPU allocation
type AllocateGPUResponse struct {
	Allocation struct {
		ID     string   `json:"id"`
		GPUIDs []string `json:"gpu_ids"`
	} `json:"allocation"`
}

// ReleaseGPURequest represents the request to release GPUs
type ReleaseGPURequest struct {
	AllocationID string `json:"allocation_id"`
}

// ListAvailableGPUs fetches available GPUs from GPU resource service
func (a *GPUResourceAdapter) ListAvailableGPUs(ctx context.Context, tenantID string) ([]GPUInfo, error) {
	a.logger.Debug("Fetching available GPUs from GPU resource service",
		zap.String("tenant_id", tenantID),
	)

	var response GPUDeviceResponse
	err := a.client.GetJSON(ctx, "/api/v1/gpu/devices?status=available", &response)
	if err != nil {
		a.logger.Error("Failed to fetch available GPUs",
			zap.Error(err),
		)
		return nil, fmt.Errorf("failed to fetch available GPUs: %w", err)
	}

	// Convert to GPUInfo format
	gpus := make([]GPUInfo, len(response.GPUs))
	for i, gpu := range response.GPUs {
		gpus[i] = GPUInfo{
			ID:       gpu.ID,
			NodeID:   gpu.NodeID,
			NodeName: gpu.NodeName,
			Index:    gpu.Index,
			Model:    gpu.Model,
			MemoryGB: gpu.MemoryGB,
			Status:   gpu.Status,
		}
	}

	a.logger.Info("Fetched available GPUs",
		zap.Int("count", len(gpus)),
	)

	return gpus, nil
}

// AllocateGPUs allocates GPUs via GPU resource service
func (a *GPUResourceAdapter) AllocateGPUs(ctx context.Context, jobID string, gpuIDs []string) error {
	a.logger.Info("Allocating GPUs via GPU resource service",
		zap.String("job_id", jobID),
		zap.Strings("gpu_ids", gpuIDs),
	)

	// For now, we'll use the allocate endpoint
	// In a real implementation, we would need to pass the specific GPU IDs
	request := AllocateGPURequest{
		PodName:   fmt.Sprintf("job-%s", jobID[:8]),
		Namespace: "default",
		GPUCount:  len(gpuIDs),
	}

	var response AllocateGPUResponse
	err := a.client.PostJSON(ctx, "/api/v1/gpu/allocate", request, &response)
	if err != nil {
		a.logger.Error("Failed to allocate GPUs",
			zap.String("job_id", jobID),
			zap.Error(err),
		)
		return fmt.Errorf("failed to allocate GPUs: %w", err)
	}

	a.logger.Info("Successfully allocated GPUs",
		zap.String("job_id", jobID),
		zap.String("allocation_id", response.Allocation.ID),
		zap.Strings("allocated_gpu_ids", response.Allocation.GPUIDs),
	)

	return nil
}

// ReleaseGPUs releases GPUs via GPU resource service
func (a *GPUResourceAdapter) ReleaseGPUs(ctx context.Context, jobID string) error {
	a.logger.Info("Releasing GPUs via GPU resource service",
		zap.String("job_id", jobID),
	)

	// Note: The actual implementation would need to track allocation IDs
	// For now, this is a placeholder
	request := ReleaseGPURequest{
		AllocationID: jobID, // In real impl, map jobID to allocationID
	}

	err := a.client.PostJSON(ctx, "/api/v1/gpu/release", request, nil)
	if err != nil {
		a.logger.Error("Failed to release GPUs",
			zap.String("job_id", jobID),
			zap.Error(err),
		)
		return fmt.Errorf("failed to release GPUs: %w", err)
	}

	a.logger.Info("Successfully released GPUs",
		zap.String("job_id", jobID),
	)

	return nil
}

// JobListResponse represents the response from list jobs endpoint
type JobListResponse struct {
	Jobs []struct {
		ID         string   `json:"id"`
		Name       string   `json:"name"`
		TenantID   string   `json:"tenant_id"`
		UserID     string   `json:"user_id"`
		Type       string   `json:"type"`
		Image      string   `json:"image"`
		GPUCount   int      `json:"gpu_count"`
		CPUCores   int      `json:"cpu_cores"`
		MemoryGB   int      `json:"memory_gb"`
		Priority   int      `json:"priority"`
		Status     string   `json:"status"`
		Namespace  string   `json:"namespace"`
		CreatedAt  string   `json:"created_at"`
	} `json:"jobs"`
	Total int `json:"total"`
}

// UpdateJobStatusRequest represents the request to update job status
type UpdateJobStatusRequest struct {
	Status string `json:"status"`
}

// JobManagerAdapter adapts job manager service client to scheduler interface
type JobManagerAdapter struct {
	client *httpclient.Client
	logger *zap.Logger
}

// NewJobManagerAdapter creates a new job manager adapter
func NewJobManagerAdapter(baseURL, token string) *JobManagerAdapter {
	return &JobManagerAdapter{
		client: httpclient.NewClient(httpclient.Config{
			BaseURL: baseURL,
			Token:   token,
		}),
		logger: logger.Get().With(zap.String("component", "job-manager-adapter")),
	}
}

// GetPendingJobs fetches pending jobs from job manager service
func (a *JobManagerAdapter) GetPendingJobs(ctx context.Context) ([]JobInfo, error) {
	a.logger.Debug("Fetching pending jobs from job manager service")

	var response JobListResponse
	err := a.client.GetJSON(ctx, "/api/v1/jobs?status=pending", &response)
	if err != nil {
		a.logger.Error("Failed to fetch pending jobs",
			zap.Error(err),
		)
		return nil, fmt.Errorf("failed to fetch pending jobs: %w", err)
	}

	// Convert to JobInfo format
	jobs := make([]JobInfo, len(response.Jobs))
	for i, job := range response.Jobs {
		jobs[i] = JobInfo{
			ID:        job.ID,
			Name:      job.Name,
			TenantID:  job.TenantID,
			UserID:    job.UserID,
			Type:      job.Type,
			GPUCount:  job.GPUCount,
			CPUCores:  job.CPUCores,
			MemoryGB:  job.MemoryGB,
			Priority:  job.Priority,
			Namespace: job.Namespace,
		}
	}

	a.logger.Info("Fetched pending jobs",
		zap.Int("count", len(jobs)),
	)

	return jobs, nil
}

// UpdateJobStatus updates job status via job manager service
func (a *JobManagerAdapter) UpdateJobStatus(ctx context.Context, jobID string, status string) error {
	a.logger.Info("Updating job status via job manager service",
		zap.String("job_id", jobID),
		zap.String("status", status),
	)

	request := UpdateJobStatusRequest{
		Status: status,
	}

	err := a.client.PatchJSON(ctx, fmt.Sprintf("/api/v1/jobs/%s/status", jobID), request, nil)
	if err != nil {
		a.logger.Error("Failed to update job status",
			zap.String("job_id", jobID),
			zap.String("status", status),
			zap.Error(err),
		)
		return fmt.Errorf("failed to update job status: %w", err)
	}

	a.logger.Info("Successfully updated job status",
		zap.String("job_id", jobID),
		zap.String("status", status),
	)

	return nil
}

// UpdateJobGPUAllocation updates job GPU allocation via job manager service
func (a *JobManagerAdapter) UpdateJobGPUAllocation(ctx context.Context, jobID string, gpuIDs []string) error {
	a.logger.Info("Updating job GPU allocation via job manager service",
		zap.String("job_id", jobID),
		zap.Strings("gpu_ids", gpuIDs),
	)

	// For now, we'll store GPU IDs in the job's metadata
	// In a real implementation, you might add a dedicated endpoint for this
	request := map[string]interface{}{
		"gpu_ids": gpuIDs,
	}

	// Note: This endpoint doesn't exist yet in job-manager-service
	// You would need to add it, or use a PATCH to update job metadata
	err := a.client.PatchJSON(ctx, fmt.Sprintf("/api/v1/jobs/%s", jobID), request, nil)
	if err != nil {
		a.logger.Error("Failed to update job GPU allocation",
			zap.String("job_id", jobID),
			zap.Strings("gpu_ids", gpuIDs),
			zap.Error(err),
		)
		return fmt.Errorf("failed to update job GPU allocation: %w", err)
	}

	a.logger.Info("Successfully updated job GPU allocation",
		zap.String("job_id", jobID),
		zap.Strings("gpu_ids", gpuIDs),
	)

	return nil
}

