package scheduler

import (
	"math"
	"sort"

	"go.uber.org/zap"

	"github.com/liqcui/cogninexus/pkg/logger"
)

// GPUCandidate represents a GPU that can be allocated
type GPUCandidate struct {
	GPUID      string
	NodeID     string
	NodeName   string
	GPUIndex   int
	GPUModel   string
	MemoryGB   int
	Available  bool
	Scores     ScoringFactors
}

// NodeCandidate represents a node that can host a job
type NodeCandidate struct {
	NodeID          string
	NodeName        string
	AvailableGPUs   []GPUCandidate
	TotalGPUs       int
	AvailableCount  int
	Scores          ScoringFactors
}

// SchedulingAlgorithm interface for different scheduling algorithms
type SchedulingAlgorithm interface {
	Schedule(job *JobQueueItem, nodes []NodeCandidate, weights ScoringWeights) ([]GPUAllocation, error)
}

// BestFitAlgorithm implements best-fit scheduling
type BestFitAlgorithm struct {
	logger *zap.Logger
}

// NewBestFitAlgorithm creates a new best-fit algorithm
func NewBestFitAlgorithm() *BestFitAlgorithm {
	return &BestFitAlgorithm{
		logger: logger.Get().With(zap.String("algorithm", "best-fit")),
	}
}

// Schedule implements best-fit scheduling
func (a *BestFitAlgorithm) Schedule(job *JobQueueItem, nodes []NodeCandidate, weights ScoringWeights) ([]GPUAllocation, error) {
	a.logger.Debug("Running best-fit scheduling",
		zap.String("job_id", job.JobID),
		zap.Int("required_gpus", job.GPUCount),
	)

	// Collect all available GPUs
	var allGPUs []GPUCandidate
	for _, node := range nodes {
		allGPUs = append(allGPUs, node.AvailableGPUs...)
	}

	// Filter by job requirements
	filteredGPUs := a.filterGPUs(allGPUs, job)

	if len(filteredGPUs) < job.GPUCount {
		a.logger.Warn("Insufficient GPUs available",
			zap.Int("required", job.GPUCount),
			zap.Int("available", len(filteredGPUs)),
		)
		return nil, nil
	}

	// Score each GPU
	for i := range filteredGPUs {
		filteredGPUs[i].Scores = a.scoreGPU(&filteredGPUs[i], job, weights)
	}

	// Sort by score (highest first)
	sort.Slice(filteredGPUs, func(i, j int) bool {
		return filteredGPUs[i].Scores.TotalScore > filteredGPUs[j].Scores.TotalScore
	})

	// Select top N GPUs
	selectedGPUs := filteredGPUs[:job.GPUCount]

	// Convert to GPU allocations
	allocations := make([]GPUAllocation, len(selectedGPUs))
	for i, gpu := range selectedGPUs {
		allocations[i] = GPUAllocation{
			GPUID:    gpu.GPUID,
			NodeID:   gpu.NodeID,
			NodeName: gpu.NodeName,
			GPUIndex: gpu.GPUIndex,
			GPUModel: gpu.GPUModel,
			MemoryGB: gpu.MemoryGB,
			Score:    gpu.Scores.TotalScore,
		}
	}

	a.logger.Info("Best-fit scheduling completed",
		zap.String("job_id", job.JobID),
		zap.Int("allocated_gpus", len(allocations)),
	)

	return allocations, nil
}

// filterGPUs filters GPUs based on job requirements
func (a *BestFitAlgorithm) filterGPUs(gpus []GPUCandidate, job *JobQueueItem) []GPUCandidate {
	filtered := make([]GPUCandidate, 0)

	for _, gpu := range gpus {
		// Check if GPU is available
		if !gpu.Available {
			continue
		}

		// Check GPU memory requirement
		if job.GPUMemoryGB > 0 && gpu.MemoryGB < job.GPUMemoryGB {
			continue
		}

		// Check GPU model requirement
		if job.GPUModel != "" && gpu.GPUModel != job.GPUModel {
			continue
		}

		filtered = append(filtered, gpu)
	}

	return filtered
}

// scoreGPU calculates a score for a GPU
func (a *BestFitAlgorithm) scoreGPU(gpu *GPUCandidate, job *JobQueueItem, weights ScoringWeights) ScoringFactors {
	scores := ScoringFactors{
		GPUAvailability: 1.0, // Already filtered for availability
	}

	// Memory fit score (prefer GPUs that closely match memory requirement)
	if job.GPUMemoryGB > 0 {
		memoryRatio := float64(job.GPUMemoryGB) / float64(gpu.MemoryGB)
		scores.MemoryFit = memoryRatio // Higher is better (less waste)
		if scores.MemoryFit > 1.0 {
			scores.MemoryFit = 0.0 // Doesn't fit
		}
	} else {
		scores.MemoryFit = 0.8 // Default score if no memory requirement
	}

	// Topology score (placeholder - would need actual topology data)
	scores.TopologyScore = 0.5

	// Load balance score (placeholder - would need current load data)
	scores.LoadBalance = 0.5

	// Locality score (placeholder - would need data locality info)
	scores.LocalityScore = 0.5

	// Fragmentation score (prefer using GPUs that reduce fragmentation)
	scores.FragmentationScore = 0.5

	// Calculate total weighted score
	scores.TotalScore = weights.GPUAvailability*scores.GPUAvailability +
		weights.MemoryFit*scores.MemoryFit +
		weights.TopologyScore*scores.TopologyScore +
		weights.LoadBalance*scores.LoadBalance +
		weights.LocalityScore*scores.LocalityScore +
		weights.FragmentationScore*scores.FragmentationScore

	return scores
}

// FirstFitAlgorithm implements first-fit scheduling
type FirstFitAlgorithm struct {
	logger *zap.Logger
}

// NewFirstFitAlgorithm creates a new first-fit algorithm
func NewFirstFitAlgorithm() *FirstFitAlgorithm {
	return &FirstFitAlgorithm{
		logger: logger.Get().With(zap.String("algorithm", "first-fit")),
	}
}

// Schedule implements first-fit scheduling
func (a *FirstFitAlgorithm) Schedule(job *JobQueueItem, nodes []NodeCandidate, weights ScoringWeights) ([]GPUAllocation, error) {
	a.logger.Debug("Running first-fit scheduling",
		zap.String("job_id", job.JobID),
		zap.Int("required_gpus", job.GPUCount),
	)

	allocations := make([]GPUAllocation, 0, job.GPUCount)

	// Try to allocate from each node in order
	for _, node := range nodes {
		if len(allocations) >= job.GPUCount {
			break
		}

		for _, gpu := range node.AvailableGPUs {
			if len(allocations) >= job.GPUCount {
				break
			}

			// Check requirements
			if job.GPUMemoryGB > 0 && gpu.MemoryGB < job.GPUMemoryGB {
				continue
			}
			if job.GPUModel != "" && gpu.GPUModel != job.GPUModel {
				continue
			}

			allocations = append(allocations, GPUAllocation{
				GPUID:    gpu.GPUID,
				NodeID:   gpu.NodeID,
				NodeName: gpu.NodeName,
				GPUIndex: gpu.GPUIndex,
				GPUModel: gpu.GPUModel,
				MemoryGB: gpu.MemoryGB,
			})
		}
	}

	if len(allocations) < job.GPUCount {
		a.logger.Warn("Insufficient GPUs for first-fit",
			zap.Int("required", job.GPUCount),
			zap.Int("allocated", len(allocations)),
		)
		return nil, nil
	}

	a.logger.Info("First-fit scheduling completed",
		zap.String("job_id", job.JobID),
		zap.Int("allocated_gpus", len(allocations)),
	)

	return allocations, nil
}

// ConsolidateAlgorithm implements consolidation scheduling
type ConsolidateAlgorithm struct {
	logger *zap.Logger
}

// NewConsolidateAlgorithm creates a new consolidate algorithm
func NewConsolidateAlgorithm() *ConsolidateAlgorithm {
	return &ConsolidateAlgorithm{
		logger: logger.Get().With(zap.String("algorithm", "consolidate")),
	}
}

// Schedule implements consolidate scheduling (pack on fewest nodes)
func (a *ConsolidateAlgorithm) Schedule(job *JobQueueItem, nodes []NodeCandidate, weights ScoringWeights) ([]GPUAllocation, error) {
	a.logger.Debug("Running consolidate scheduling",
		zap.String("job_id", job.JobID),
		zap.Int("required_gpus", job.GPUCount),
	)

	// Sort nodes by available GPU count (descending)
	sort.Slice(nodes, func(i, j int) bool {
		return nodes[i].AvailableCount > nodes[j].AvailableCount
	})

	allocations := make([]GPUAllocation, 0, job.GPUCount)

	// Try to pack on fewest nodes
	for _, node := range nodes {
		if len(allocations) >= job.GPUCount {
			break
		}

		for _, gpu := range node.AvailableGPUs {
			if len(allocations) >= job.GPUCount {
				break
			}

			// Check requirements
			if job.GPUMemoryGB > 0 && gpu.MemoryGB < job.GPUMemoryGB {
				continue
			}
			if job.GPUModel != "" && gpu.GPUModel != job.GPUModel {
				continue
			}

			allocations = append(allocations, GPUAllocation{
				GPUID:    gpu.GPUID,
				NodeID:   gpu.NodeID,
				NodeName: gpu.NodeName,
				GPUIndex: gpu.GPUIndex,
				GPUModel: gpu.GPUModel,
				MemoryGB: gpu.MemoryGB,
			})
		}
	}

	if len(allocations) < job.GPUCount {
		a.logger.Warn("Insufficient GPUs for consolidate",
			zap.Int("required", job.GPUCount),
			zap.Int("allocated", len(allocations)),
		)
		return nil, nil
	}

	a.logger.Info("Consolidate scheduling completed",
		zap.String("job_id", job.JobID),
		zap.Int("allocated_gpus", len(allocations)),
		zap.Int("nodes_used", a.countNodesUsed(allocations)),
	)

	return allocations, nil
}

// countNodesUsed counts unique nodes in allocations
func (a *ConsolidateAlgorithm) countNodesUsed(allocations []GPUAllocation) int {
	nodes := make(map[string]bool)
	for _, alloc := range allocations {
		nodes[alloc.NodeID] = true
	}
	return len(nodes)
}

// SpreadAlgorithm implements spread scheduling
type SpreadAlgorithm struct {
	logger *zap.Logger
}

// NewSpreadAlgorithm creates a new spread algorithm
func NewSpreadAlgorithm() *SpreadAlgorithm {
	return &SpreadAlgorithm{
		logger: logger.Get().With(zap.String("algorithm", "spread")),
	}
}

// Schedule implements spread scheduling (spread across nodes)
func (a *SpreadAlgorithm) Schedule(job *JobQueueItem, nodes []NodeCandidate, weights ScoringWeights) ([]GPUAllocation, error) {
	a.logger.Debug("Running spread scheduling",
		zap.String("job_id", job.JobID),
		zap.Int("required_gpus", job.GPUCount),
	)

	// Sort nodes by available GPU count (ascending for spreading)
	sort.Slice(nodes, func(i, j int) bool {
		return nodes[i].AvailableCount < nodes[j].AvailableCount
	})

	allocations := make([]GPUAllocation, 0, job.GPUCount)
	nodeIndex := 0

	// Round-robin across nodes
	for len(allocations) < job.GPUCount {
		if nodeIndex >= len(nodes) {
			// Start over from first node
			nodeIndex = 0
		}

		node := nodes[nodeIndex]
		allocated := false

		for _, gpu := range node.AvailableGPUs {
			// Check if this GPU is already allocated
			alreadyAllocated := false
			for _, alloc := range allocations {
				if alloc.GPUID == gpu.GPUID {
					alreadyAllocated = true
					break
				}
			}

			if alreadyAllocated {
				continue
			}

			// Check requirements
			if job.GPUMemoryGB > 0 && gpu.MemoryGB < job.GPUMemoryGB {
				continue
			}
			if job.GPUModel != "" && gpu.GPUModel != job.GPUModel {
				continue
			}

			allocations = append(allocations, GPUAllocation{
				GPUID:    gpu.GPUID,
				NodeID:   gpu.NodeID,
				NodeName: gpu.NodeName,
				GPUIndex: gpu.GPUIndex,
				GPUModel: gpu.GPUModel,
				MemoryGB: gpu.MemoryGB,
			})

			allocated = true
			break
		}

		if !allocated {
			// This node has no more suitable GPUs, remove it
			nodes = append(nodes[:nodeIndex], nodes[nodeIndex+1:]...)
			if len(nodes) == 0 {
				break
			}
		} else {
			nodeIndex++
		}

		// Prevent infinite loop
		if nodeIndex > len(nodes)*2 {
			break
		}
	}

	if len(allocations) < job.GPUCount {
		a.logger.Warn("Insufficient GPUs for spread",
			zap.Int("required", job.GPUCount),
			zap.Int("allocated", len(allocations)),
		)
		return nil, nil
	}

	a.logger.Info("Spread scheduling completed",
		zap.String("job_id", job.JobID),
		zap.Int("allocated_gpus", len(allocations)),
		zap.Int("nodes_used", a.countNodesUsed(allocations)),
	)

	return allocations, nil
}

// countNodesUsed counts unique nodes in allocations
func (a *SpreadAlgorithm) countNodesUsed(allocations []GPUAllocation) int {
	nodes := make(map[string]bool)
	for _, alloc := range allocations {
		nodes[alloc.NodeID] = true
	}
	return len(nodes)
}

// calculateDistance calculates distance between GPUs (for topology-aware scheduling)
func calculateDistance(gpu1, gpu2 *GPUCandidate) float64 {
	// Same node, different GPUs
	if gpu1.NodeID == gpu2.NodeID {
		// Prefer GPUs with consecutive indices (likely better interconnect)
		indexDiff := math.Abs(float64(gpu1.GPUIndex - gpu2.GPUIndex))
		return indexDiff
	}

	// Different nodes - higher distance
	return 100.0
}
