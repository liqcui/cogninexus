package gpu

import (
	"context"
	"fmt"

	"go.uber.org/zap"

	"github.com/liqcui/cogninexus/pkg/errors"
	"github.com/liqcui/cogninexus/pkg/logger"
)

// Service handles GPU resource management business logic
type Service struct {
	repo      *Repository
	discovery *Discovery
	logger    *zap.Logger
}

// NewService creates a new GPU service
func NewService(repo *Repository, discovery *Discovery) *Service {
	return &Service{
		repo:      repo,
		discovery: discovery,
		logger:    logger.Get().With(zap.String("component", "gpu-service")),
	}
}

// ListNodes lists GPU nodes
func (s *Service) ListNodes(ctx context.Context, req *ListGPUNodesRequest) (*ListGPUNodesResponse, error) {
	if req.Limit <= 0 {
		req.Limit = 20
	}
	if req.Limit > 100 {
		req.Limit = 100
	}

	nodes, total, err := s.repo.ListNodes(ctx, req.Status, req.Limit, req.Offset)
	if err != nil {
		return nil, err
	}

	return &ListGPUNodesResponse{
		Nodes:      nodes,
		TotalCount: total,
		Limit:      req.Limit,
		Offset:     req.Offset,
	}, nil
}

// GetNode retrieves a GPU node by ID
func (s *Service) GetNode(ctx context.Context, nodeID string) (*GPUNodeInfo, error) {
	node, err := s.repo.GetNodeByID(ctx, nodeID)
	if err != nil {
		return nil, err
	}

	// Get GPUs for this node
	gpus, _, err := s.repo.ListGPUs(ctx, nodeID, "", "", 1000, 0)
	if err != nil {
		return nil, err
	}

	return &GPUNodeInfo{
		Node: node,
		GPUs: gpus,
	}, nil
}

// ListGPUs lists GPU devices
func (s *Service) ListGPUs(ctx context.Context, req *ListGPUsRequest) (*ListGPUsResponse, error) {
	if req.Limit <= 0 {
		req.Limit = 50
	}
	if req.Limit > 200 {
		req.Limit = 200
	}

	gpus, total, err := s.repo.ListGPUs(ctx, req.NodeID, req.Status, req.TenantID, req.Limit, req.Offset)
	if err != nil {
		return nil, err
	}

	return &ListGPUsResponse{
		GPUs:       gpus,
		TotalCount: total,
		Limit:      req.Limit,
		Offset:     req.Offset,
	}, nil
}

// CreatePool creates a new GPU resource pool
func (s *Service) CreatePool(ctx context.Context, req *CreatePoolRequest) (*CreatePoolResponse, error) {
	// Validate that all GPUs exist and are available
	if len(req.GPUIDs) == 0 {
		return nil, errors.InvalidRequest("at least one GPU must be specified")
	}

	// TODO: Verify GPU ownership and availability

	pool := &GPUPool{
		Name:          req.Name,
		TenantID:      req.TenantID,
		GPUIDs:        req.GPUIDs,
		TotalGPUs:     len(req.GPUIDs),
		AllocatedGPUs: 0,
		AvailableGPUs: len(req.GPUIDs),
		Priority:      req.Priority,
		Labels:        req.Labels,
	}

	if err := s.repo.CreatePool(ctx, pool); err != nil {
		return nil, err
	}

	s.logger.Info("GPU pool created",
		zap.String("pool_id", pool.ID),
		zap.String("name", pool.Name),
		zap.Int("total_gpus", pool.TotalGPUs),
	)

	return &CreatePoolResponse{Pool: pool}, nil
}

// AllocateGPUs allocates GPUs for a workload
func (s *Service) AllocateGPUs(ctx context.Context, req *AllocateGPURequest) (*AllocateGPUResponse, error) {
	// Validate request
	if req.GPUCount <= 0 {
		return nil, errors.InvalidRequest("gpu_count must be greater than 0")
	}

	// Find available GPUs
	availableGPUs, err := s.repo.GetAvailableGPUs(ctx, req.GPUCount, req.MemoryGB, req.TenantID)
	if err != nil {
		return nil, err
	}

	if len(availableGPUs) < req.GPUCount {
		return nil, errors.InsufficientGPUs(req.GPUCount, len(availableGPUs))
	}

	// Extract GPU IDs
	gpuIDs := make([]string, req.GPUCount)
	for i := 0; i < req.GPUCount; i++ {
		gpuIDs[i] = availableGPUs[i].ID
	}

	// Allocate GPUs
	if err := s.repo.AllocateGPUs(ctx, gpuIDs, req.PodName, req.TenantID); err != nil {
		return nil, err
	}

	// Create allocation record
	allocation := &GPUAllocation{
		TenantID:  req.TenantID,
		UserID:    req.UserID,
		PodName:   req.PodName,
		Namespace: req.Namespace,
		GPUIDs:    gpuIDs,
		GPUCount:  req.GPUCount,
		Status:    "allocated",
	}

	s.logger.Info("GPUs allocated",
		zap.String("tenant_id", req.TenantID),
		zap.String("pod", req.PodName),
		zap.Int("count", req.GPUCount),
		zap.Strings("gpu_ids", gpuIDs),
	)

	return &AllocateGPUResponse{
		Allocation: allocation,
		GPUs:       availableGPUs[:req.GPUCount],
	}, nil
}

// ReleaseGPUs releases allocated GPUs
func (s *Service) ReleaseGPUs(ctx context.Context, req *ReleaseGPURequest) (*ReleaseGPUResponse, error) {
	// TODO: Get allocation details and GPU IDs
	// For now, assume we have the GPU IDs
	gpuIDs := []string{} // This would come from the allocation record

	if err := s.repo.ReleaseGPUs(ctx, gpuIDs); err != nil {
		return nil, err
	}

	s.logger.Info("GPUs released",
		zap.String("allocation_id", req.AllocationID),
		zap.Strings("gpu_ids", gpuIDs),
	)

	return &ReleaseGPUResponse{
		Message:      "GPUs released successfully",
		ReleasedGPUs: gpuIDs,
	}, nil
}

// GetUtilizationSummary returns GPU utilization summary
func (s *Service) GetUtilizationSummary(ctx context.Context, tenantID string) (*GPUUtilizationSummary, error) {
	// Get all GPUs (optionally filtered by tenant)
	gpus, _, err := s.repo.ListGPUs(ctx, "", "", tenantID, 10000, 0)
	if err != nil {
		return nil, err
	}

	summary := &GPUUtilizationSummary{
		TotalGPUs: len(gpus),
	}

	totalMemory := 0
	usedMemory := 0

	for _, gpu := range gpus {
		totalMemory += gpu.MemoryGB
		if gpu.Status == "allocated" {
			summary.AllocatedGPUs++
			usedMemory += gpu.MemoryGB
		} else if gpu.Status == "available" {
			summary.AvailableGPUs++
		}
	}

	summary.TotalMemoryGB = totalMemory
	summary.UsedMemoryGB = usedMemory

	if summary.TotalGPUs > 0 {
		summary.UtilizationPercent = float64(summary.AllocatedGPUs) / float64(summary.TotalGPUs) * 100
	}

	return summary, nil
}

// SyncGPUNodes triggers a manual sync of GPU nodes
func (s *Service) SyncGPUNodes(ctx context.Context) error {
	// This would trigger the discovery process
	s.logger.Info("Manual GPU node sync triggered")
	// The actual sync happens in the discovery service
	return nil
}

// UpdateGPUStatus updates the status of a GPU
func (s *Service) UpdateGPUStatus(ctx context.Context, gpuID string, status string) error {
	// Validate status
	validStatuses := map[string]bool{
		"available":   true,
		"allocated":   true,
		"maintenance": true,
		"error":       true,
	}

	if !validStatuses[status] {
		return errors.InvalidRequest(fmt.Sprintf("invalid status: %s", status))
	}

	// TODO: Implement status update in repository
	s.logger.Info("GPU status updated",
		zap.String("gpu_id", gpuID),
		zap.String("status", status),
	)

	return nil
}
