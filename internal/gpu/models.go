package gpu

import "time"

// GPUNode represents a physical node with GPUs
type GPUNode struct {
	ID            string                 `json:"id"`
	Name          string                 `json:"name"`
	GPUCount      int                    `json:"gpu_count"`
	GPUModel      string                 `json:"gpu_model"`
	DriverVersion string                 `json:"driver_version"`
	CUDAVersion   string                 `json:"cuda_version"`
	TotalMemoryGB int                    `json:"total_memory_gb"`
	Status        string                 `json:"status"` // ready, notready, unknown
	Labels        map[string]string      `json:"labels,omitempty"`
	Topology      *GPUTopology           `json:"topology,omitempty"`
	Metadata      map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt     time.Time              `json:"created_at"`
	UpdatedAt     time.Time              `json:"updated_at"`
	LastSeenAt    time.Time              `json:"last_seen_at"`
}

// GPU represents a single GPU device
type GPU struct {
	ID              string                 `json:"id"`
	NodeID          string                 `json:"node_id"`
	GPUIndex        int                    `json:"gpu_index"`
	UUID            string                 `json:"uuid"`
	Model           string                 `json:"model"`
	MemoryGB        int                    `json:"memory_gb"`
	Status          string                 `json:"status"` // available, allocated, maintenance, error
	AllocatedToPod  string                 `json:"allocated_to_pod,omitempty"`
	AllocatedToUser string                 `json:"allocated_to_user,omitempty"`
	TenantID        string                 `json:"tenant_id,omitempty"`
	MIGEnabled      bool                   `json:"mig_enabled"`
	MIGDevices      []MIGDevice            `json:"mig_devices,omitempty"`
	Metadata        map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt       time.Time              `json:"created_at"`
	UpdatedAt       time.Time              `json:"updated_at"`
}

// MIGDevice represents a Multi-Instance GPU device
type MIGDevice struct {
	ID           string `json:"id"`
	ProfileName  string `json:"profile_name"`
	MemoryGB     int    `json:"memory_gb"`
	ComputeSlice int    `json:"compute_slice"`
	Status       string `json:"status"`
}

// GPUTopology represents the GPU interconnection topology
type GPUTopology struct {
	NVLinkEnabled bool              `json:"nvlink_enabled"`
	PCIeGen       int               `json:"pcie_gen"`
	NUMANode      int               `json:"numa_node"`
	Connections   []GPUConnection   `json:"connections,omitempty"`
}

// GPUConnection represents connection between GPUs
type GPUConnection struct {
	SourceGPU int    `json:"source_gpu"`
	TargetGPU int    `json:"target_gpu"`
	LinkType  string `json:"link_type"` // nvlink, pcie
	Bandwidth int    `json:"bandwidth"` // GB/s
}

// GPUPool represents a pool of GPU resources for a tenant
type GPUPool struct {
	ID            string                 `json:"id"`
	Name          string                 `json:"name"`
	TenantID      string                 `json:"tenant_id"`
	GPUIDs        []string               `json:"gpu_ids"`
	TotalGPUs     int                    `json:"total_gpus"`
	AllocatedGPUs int                    `json:"allocated_gpus"`
	AvailableGPUs int                    `json:"available_gpus"`
	Priority      int                    `json:"priority"`
	Labels        map[string]string      `json:"labels,omitempty"`
	Metadata      map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt     time.Time              `json:"created_at"`
	UpdatedAt     time.Time              `json:"updated_at"`
}

// GPUAllocation represents an allocation of GPUs to a workload
type GPUAllocation struct {
	ID         string    `json:"id"`
	TenantID   string    `json:"tenant_id"`
	UserID     string    `json:"user_id"`
	PodName    string    `json:"pod_name"`
	Namespace  string    `json:"namespace"`
	GPUIDs     []string  `json:"gpu_ids"`
	GPUCount   int       `json:"gpu_count"`
	Status     string    `json:"status"` // pending, allocated, released, failed
	AllocatedAt time.Time `json:"allocated_at,omitempty"`
	ReleasedAt  *time.Time `json:"released_at,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}

// GPUMetrics represents real-time GPU metrics
type GPUMetrics struct {
	GPUID              string    `json:"gpu_id"`
	Utilization        float64   `json:"utilization"`        // 0-100%
	MemoryUtilization  float64   `json:"memory_utilization"` // 0-100%
	MemoryUsedMB       int       `json:"memory_used_mb"`
	MemoryTotalMB      int       `json:"memory_total_mb"`
	Temperature        int       `json:"temperature"`        // Celsius
	PowerUsageWatts    int       `json:"power_usage_watts"`
	PowerLimitWatts    int       `json:"power_limit_watts"`
	FanSpeedPercent    int       `json:"fan_speed_percent"`
	PCIeTxThroughputMB int       `json:"pcie_tx_throughput_mb"`
	PCIeRxThroughputMB int       `json:"pcie_rx_throughput_mb"`
	Timestamp          time.Time `json:"timestamp"`
}

// Request/Response DTOs

// ListGPUNodesRequest represents a request to list GPU nodes
type ListGPUNodesRequest struct {
	Status string            `form:"status"`
	Labels map[string]string `form:"labels"`
	Limit  int               `form:"limit"`
	Offset int               `form:"offset"`
}

// ListGPUNodesResponse represents a response with GPU nodes
type ListGPUNodesResponse struct {
	Nodes      []*GPUNode `json:"nodes"`
	TotalCount int        `json:"total_count"`
	Limit      int        `json:"limit"`
	Offset     int        `json:"offset"`
}

// ListGPUsRequest represents a request to list GPUs
type ListGPUsRequest struct {
	NodeID   string `form:"node_id"`
	Status   string `form:"status"`
	TenantID string `form:"tenant_id"`
	Limit    int    `form:"limit"`
	Offset   int    `form:"offset"`
}

// ListGPUsResponse represents a response with GPUs
type ListGPUsResponse struct {
	GPUs       []*GPU `json:"gpus"`
	TotalCount int    `json:"total_count"`
	Limit      int    `json:"limit"`
	Offset     int    `json:"offset"`
}

// CreatePoolRequest represents a request to create a GPU pool
type CreatePoolRequest struct {
	Name     string            `json:"name" binding:"required,min=2,max=255"`
	TenantID string            `json:"tenant_id" binding:"required"`
	GPUIDs   []string          `json:"gpu_ids" binding:"required,min=1"`
	Priority int               `json:"priority"`
	Labels   map[string]string `json:"labels,omitempty"`
}

// CreatePoolResponse represents a response with created pool
type CreatePoolResponse struct {
	Pool *GPUPool `json:"pool"`
}

// AllocateGPURequest represents a request to allocate GPUs
type AllocateGPURequest struct {
	TenantID  string            `json:"tenant_id" binding:"required"`
	UserID    string            `json:"user_id" binding:"required"`
	PodName   string            `json:"pod_name" binding:"required"`
	Namespace string            `json:"namespace" binding:"required"`
	GPUCount  int               `json:"gpu_count" binding:"required,min=1"`
	MemoryGB  int               `json:"memory_gb,omitempty"`
	Labels    map[string]string `json:"labels,omitempty"`
	MIGProfile string           `json:"mig_profile,omitempty"` // e.g., "1g.5gb", "2g.10gb"
}

// AllocateGPUResponse represents a response with allocated GPUs
type AllocateGPUResponse struct {
	Allocation *GPUAllocation `json:"allocation"`
	GPUs       []*GPU         `json:"gpus"`
}

// ReleaseGPURequest represents a request to release GPUs
type ReleaseGPURequest struct {
	AllocationID string `json:"allocation_id" binding:"required"`
}

// ReleaseGPUResponse represents a response after releasing GPUs
type ReleaseGPUResponse struct {
	Message      string   `json:"message"`
	ReleasedGPUs []string `json:"released_gpus"`
}

// GPUNodeInfo represents detailed GPU node information
type GPUNodeInfo struct {
	Node    *GPUNode      `json:"node"`
	GPUs    []*GPU        `json:"gpus"`
	Metrics []*GPUMetrics `json:"metrics,omitempty"`
}

// GPUUtilizationSummary represents GPU utilization summary
type GPUUtilizationSummary struct {
	TotalGPUs     int     `json:"total_gpus"`
	AllocatedGPUs int     `json:"allocated_gpus"`
	AvailableGPUs int     `json:"available_gpus"`
	UtilizationPercent float64 `json:"utilization_percent"`
	TotalMemoryGB int     `json:"total_memory_gb"`
	UsedMemoryGB  int     `json:"used_memory_gb"`
}
