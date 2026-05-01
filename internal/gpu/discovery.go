package gpu

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"go.uber.org/zap"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"

	"github.com/liqcui/cogninexus/pkg/k8s"
	"github.com/liqcui/cogninexus/pkg/logger"
)

// Discovery handles GPU node discovery from Kubernetes
type Discovery struct {
	k8sClient *k8s.Client
	repo      *Repository
	logger    *zap.Logger
	stopCh    chan struct{}
}

// NewDiscovery creates a new GPU discovery service
func NewDiscovery(k8sClient *k8s.Client, repo *Repository) *Discovery {
	return &Discovery{
		k8sClient: k8sClient,
		repo:      repo,
		logger:    logger.Get().With(zap.String("component", "gpu-discovery")),
		stopCh:    make(chan struct{}),
	}
}

// Start starts the GPU discovery process
func (d *Discovery) Start(ctx context.Context) error {
	d.logger.Info("Starting GPU discovery service")

	// Initial discovery
	if err := d.discoverGPUNodes(ctx); err != nil {
		d.logger.Error("Initial GPU discovery failed", zap.Error(err))
	}

	// Periodic discovery every 30 seconds
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if err := d.discoverGPUNodes(ctx); err != nil {
				d.logger.Error("GPU discovery failed", zap.Error(err))
			}
		case <-d.stopCh:
			d.logger.Info("Stopping GPU discovery service")
			return nil
		case <-ctx.Done():
			d.logger.Info("GPU discovery service context cancelled")
			return ctx.Err()
		}
	}
}

// Stop stops the GPU discovery process
func (d *Discovery) Stop() {
	close(d.stopCh)
}

// discoverGPUNodes discovers GPU nodes from Kubernetes
func (d *Discovery) discoverGPUNodes(ctx context.Context) error {
	// Get all GPU nodes
	gpuNodes, err := d.k8sClient.GetGPUNodes(ctx)
	if err != nil {
		return fmt.Errorf("failed to get GPU nodes: %w", err)
	}

	d.logger.Info("Discovered GPU nodes", zap.Int("count", len(gpuNodes)))

	for _, node := range gpuNodes {
		if err := d.processNode(ctx, node); err != nil {
			d.logger.Error("Failed to process node",
				zap.String("node", node.Name),
				zap.Error(err),
			)
		}
	}

	return nil
}

// processNode processes a single Kubernetes node
func (d *Discovery) processNode(ctx context.Context, node *corev1.Node) error {
	// Extract GPU information
	gpuCount := 0
	if gpuResource, ok := node.Status.Capacity["nvidia.com/gpu"]; ok {
		gpuCount = int(gpuResource.Value())
	}

	if gpuCount == 0 {
		return nil // No GPUs on this node
	}

	// Extract node information
	gpuNode := &GPUNode{
		Name:          node.Name,
		GPUCount:      gpuCount,
		GPUModel:      d.getGPUModel(node),
		DriverVersion: d.getDriverVersion(node),
		CUDAVersion:   d.getCUDAVersion(node),
		TotalMemoryGB: d.getTotalMemory(node, gpuCount),
		Status:        d.getNodeStatus(node),
		Labels:        d.extractLabels(node),
	}

	// Create or update node in database
	if err := d.repo.CreateOrUpdateNode(ctx, gpuNode); err != nil {
		return err
	}

	// Discover individual GPUs
	if err := d.discoverGPUs(ctx, gpuNode, node); err != nil {
		return err
	}

	return nil
}

// discoverGPUs discovers individual GPU devices on a node
func (d *Discovery) discoverGPUs(ctx context.Context, gpuNode *GPUNode, k8sNode *corev1.Node) error {
	// In a real implementation, we would query the GPU devices via NVIDIA tools
	// For now, we'll create placeholder GPU entries based on count

	for i := 0; i < gpuNode.GPUCount; i++ {
		gpu := &GPU{
			NodeID:   gpuNode.ID,
			GPUIndex: i,
			UUID:     fmt.Sprintf("%s-gpu-%d", gpuNode.Name, i), // Placeholder UUID
			Model:    gpuNode.GPUModel,
			MemoryGB: gpuNode.TotalMemoryGB / gpuNode.GPUCount,
			Status:   "available",
		}

		if err := d.repo.CreateOrUpdateGPU(ctx, gpu); err != nil {
			d.logger.Error("Failed to create/update GPU",
				zap.String("node", gpuNode.Name),
				zap.Int("index", i),
				zap.Error(err),
			)
		}
	}

	return nil
}

// Helper functions to extract node information

func (d *Discovery) getGPUModel(node *corev1.Node) string {
	// Try to get from labels
	if model, ok := node.Labels["nvidia.com/gpu.product"]; ok {
		return model
	}
	if model, ok := node.Labels["gpu.nvidia.com/model"]; ok {
		return model
	}
	return "Unknown"
}

func (d *Discovery) getDriverVersion(node *corev1.Node) string {
	if version, ok := node.Labels["nvidia.com/cuda.driver.version"]; ok {
		return version
	}
	return "Unknown"
}

func (d *Discovery) getCUDAVersion(node *corev1.Node) string {
	if version, ok := node.Labels["nvidia.com/cuda.runtime.version"]; ok {
		return version
	}
	return "Unknown"
}

func (d *Discovery) getTotalMemory(node *corev1.Node, gpuCount int) int {
	// Try to get memory from node labels or annotations
	if memStr, ok := node.Labels["nvidia.com/gpu.memory"]; ok {
		if mem, err := strconv.Atoi(memStr); err == nil {
			return mem / 1024 // Convert MB to GB
		}
	}

	// Try to get from capacity (total GPU memory)
	if gpuMem, ok := node.Status.Capacity["nvidia.com/gpu.memory"]; ok {
		mem := gpuMem.Value()
		return int(mem / (1024 * 1024 * 1024)) // Convert bytes to GB
	}

	// Default assumption based on common GPU models
	return 16 * gpuCount // Assume 16GB per GPU
}

func (d *Discovery) getNodeStatus(node *corev1.Node) string {
	for _, condition := range node.Status.Conditions {
		if condition.Type == corev1.NodeReady {
			if condition.Status == corev1.ConditionTrue {
				return "ready"
			}
			return "notready"
		}
	}
	return "unknown"
}

func (d *Discovery) extractLabels(node *corev1.Node) map[string]string {
	labels := make(map[string]string)

	// Copy relevant GPU-related labels
	gpuPrefixes := []string{"nvidia.com/", "gpu.", "accelerator/"}
	for key, value := range node.Labels {
		for _, prefix := range gpuPrefixes {
			if len(key) > len(prefix) && key[:len(prefix)] == prefix {
				labels[key] = value
				break
			}
		}
	}

	// Add custom labels
	if zone, ok := node.Labels["topology.kubernetes.io/zone"]; ok {
		labels["zone"] = zone
	}
	if region, ok := node.Labels["topology.kubernetes.io/region"]; ok {
		labels["region"] = region
	}

	return labels
}

// GetNodeResources returns resource information for a node
func (d *Discovery) GetNodeResources(node *corev1.Node) map[string]resource.Quantity {
	resources := make(map[string]resource.Quantity)

	for name, quantity := range node.Status.Capacity {
		resources[string(name)] = quantity
	}

	return resources
}
