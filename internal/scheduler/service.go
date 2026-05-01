package scheduler

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/liqcui/cogninexus/pkg/errors"
	"github.com/liqcui/cogninexus/pkg/logger"
)

// GPUResourceService interface for GPU resource operations
type GPUResourceService interface {
	ListAvailableGPUs(ctx context.Context, tenantID string) ([]GPUInfo, error)
	AllocateGPUs(ctx context.Context, jobID string, gpuIDs []string) error
	ReleaseGPUs(ctx context.Context, jobID string) error
}

// JobService interface for job operations
type JobService interface {
	GetPendingJobs(ctx context.Context) ([]JobInfo, error)
	UpdateJobStatus(ctx context.Context, jobID string, status string) error
	UpdateJobGPUAllocation(ctx context.Context, jobID string, gpuIDs []string) error
}

// GPUInfo represents GPU information
type GPUInfo struct {
	ID       string
	NodeID   string
	NodeName string
	Index    int
	Model    string
	MemoryGB int
	Status   string
}

// JobInfo represents job information
type JobInfo struct {
	ID          string
	TenantID    string
	UserID      string
	Name        string
	Type        string
	GPUCount    int
	GPUMemoryGB int
	CPUCores    int
	MemoryGB    int
	Priority    int
	Namespace   string
	Status      string
	CreatedAt   time.Time
}

// Service manages scheduling operations
type Service struct {
	queue          *JobQueue
	config         SchedulerConfig
	gpuService     GPUResourceService
	jobService     JobService
	algorithm      SchedulingAlgorithm
	running        bool
	mu             sync.RWMutex
	stopCh         chan struct{}
	logger         *zap.Logger
	startTime      time.Time
	totalCycles    int64
	totalScheduled int64
	totalFailed    int64
	lastResult     *SchedulingResult
}

// NewService creates a new scheduler service
func NewService(gpuService GPUResourceService, jobService JobService) *Service {
	config := DefaultSchedulerConfig()

	return &Service{
		queue:      NewJobQueue(config.Policy),
		config:     config,
		gpuService: gpuService,
		jobService: jobService,
		algorithm:  NewBestFitAlgorithm(),
		stopCh:     make(chan struct{}),
		logger:     logger.Get().With(zap.String("component", "scheduler-service")),
		startTime:  time.Now(),
	}
}

// Start starts the scheduler
func (s *Service) Start(ctx context.Context) error {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return errors.New(errors.ErrCodeInvalidRequest, "scheduler already running")
	}
	s.running = true
	s.mu.Unlock()

	s.logger.Info("Starting scheduler",
		zap.String("policy", string(s.config.Policy)),
		zap.String("strategy", string(s.config.Strategy)),
		zap.Duration("interval", s.config.SchedulingInterval),
	)

	// Load pending jobs into queue
	if err := s.loadPendingJobs(ctx); err != nil {
		s.logger.Error("Failed to load pending jobs", zap.Error(err))
	}

	// Start scheduling loop
	go s.schedulingLoop(ctx)

	return nil
}

// Stop stops the scheduler
func (s *Service) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.running {
		return
	}

	s.logger.Info("Stopping scheduler")
	close(s.stopCh)
	s.running = false
}

// schedulingLoop runs the main scheduling loop
func (s *Service) schedulingLoop(ctx context.Context) {
	ticker := time.NewTicker(s.config.SchedulingInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			s.runSchedulingCycle(ctx)
		case <-s.stopCh:
			s.logger.Info("Scheduling loop stopped")
			return
		case <-ctx.Done():
			s.logger.Info("Context cancelled, stopping scheduling loop")
			return
		}
	}
}

// runSchedulingCycle executes one scheduling cycle
func (s *Service) runSchedulingCycle(ctx context.Context) {
	cycleID := uuid.New().String()
	startTime := time.Now()

	s.logger.Debug("Starting scheduling cycle", zap.String("cycle_id", cycleID))

	result := SchedulingResult{
		CycleID:        cycleID,
		StartTime:      startTime,
		Decisions:      make([]SchedulingDecision, 0),
		FailureReasons: make(map[string]int),
	}

	// Get queue size
	queueSize := s.queue.Size()
	result.JobsConsidered = queueSize

	if queueSize == 0 {
		s.logger.Debug("No jobs in queue")
		return
	}

	// Get available GPUs
	availableGPUs, err := s.gpuService.ListAvailableGPUs(ctx, "")
	if err != nil {
		s.logger.Error("Failed to get available GPUs", zap.Error(err))
		return
	}

	// Convert to node candidates
	nodeCandidates := s.buildNodeCandidates(availableGPUs)

	// Try to schedule jobs
	for {
		job := s.queue.Peek()
		if job == nil {
			break
		}

		// Try to schedule this job
		decision := s.scheduleJob(ctx, job, nodeCandidates)
		result.Decisions = append(result.Decisions, decision)

		if decision.Scheduled {
			// Remove from queue
			s.queue.Dequeue()
			result.JobsScheduled++
			s.totalScheduled++

			// Update node candidates (remove allocated GPUs)
			nodeCandidates = s.updateNodeCandidates(nodeCandidates, decision.AllocatedGPUs)
		} else {
			// Can't schedule this job, try next one
			s.queue.Dequeue()
			// Re-enqueue at lower priority or handle differently
			result.JobsFailed++
			s.totalFailed++
			result.FailureReasons[decision.Reason]++

			// For now, just log and continue
			s.logger.Warn("Failed to schedule job",
				zap.String("job_id", job.JobID),
				zap.String("reason", decision.Reason),
			)
		}

		// Check if we have more GPUs available
		if len(nodeCandidates) == 0 {
			s.logger.Info("No more GPUs available")
			break
		}
	}

	result.EndTime = time.Now()
	result.Duration = result.EndTime.Sub(result.StartTime)

	s.mu.Lock()
	s.lastResult = &result
	s.totalCycles++
	s.mu.Unlock()

	s.logger.Info("Scheduling cycle completed",
		zap.String("cycle_id", cycleID),
		zap.Duration("duration", result.Duration),
		zap.Int("jobs_scheduled", result.JobsScheduled),
		zap.Int("jobs_failed", result.JobsFailed),
	)
}

// scheduleJob attempts to schedule a single job
func (s *Service) scheduleJob(ctx context.Context, job *JobQueueItem, nodes []NodeCandidate) SchedulingDecision {
	decision := SchedulingDecision{
		JobID:       job.JobID,
		Scheduled:   false,
		ScheduledAt: time.Now(),
	}

	// Use the configured algorithm
	allocations, err := s.algorithm.Schedule(job, nodes, s.config.ScoringWeights)
	if err != nil {
		decision.Reason = fmt.Sprintf("scheduling error: %v", err)
		return decision
	}

	if allocations == nil || len(allocations) == 0 {
		decision.Reason = fmt.Sprintf("insufficient resources: need %d GPUs", job.GPUCount)
		return decision
	}

	// Allocate GPUs
	gpuIDs := make([]string, len(allocations))
	for i, alloc := range allocations {
		gpuIDs[i] = alloc.GPUID
	}

	if err := s.gpuService.AllocateGPUs(ctx, job.JobID, gpuIDs); err != nil {
		decision.Reason = fmt.Sprintf("GPU allocation failed: %v", err)
		return decision
	}

	// Update job with GPU allocation
	if err := s.jobService.UpdateJobGPUAllocation(ctx, job.JobID, gpuIDs); err != nil {
		// Try to release GPUs on failure
		s.gpuService.ReleaseGPUs(ctx, job.JobID)
		decision.Reason = fmt.Sprintf("job update failed: %v", err)
		return decision
	}

	// Update job status to scheduled
	if err := s.jobService.UpdateJobStatus(ctx, job.JobID, "scheduled"); err != nil {
		s.logger.Warn("Failed to update job status", zap.Error(err))
	}

	decision.Scheduled = true
	decision.AllocatedGPUs = allocations
	decision.NodePlacements = s.buildNodePlacements(allocations)

	return decision
}

// buildNodeCandidates converts GPU list to node candidates
func (s *Service) buildNodeCandidates(gpus []GPUInfo) []NodeCandidate {
	nodeMap := make(map[string]*NodeCandidate)

	for _, gpu := range gpus {
		if gpu.Status != "available" {
			continue
		}

		node, exists := nodeMap[gpu.NodeID]
		if !exists {
			node = &NodeCandidate{
				NodeID:        gpu.NodeID,
				NodeName:      gpu.NodeName,
				AvailableGPUs: make([]GPUCandidate, 0),
			}
			nodeMap[gpu.NodeID] = node
		}

		node.AvailableGPUs = append(node.AvailableGPUs, GPUCandidate{
			GPUID:     gpu.ID,
			NodeID:    gpu.NodeID,
			NodeName:  gpu.NodeName,
			GPUIndex:  gpu.Index,
			GPUModel:  gpu.Model,
			MemoryGB:  gpu.MemoryGB,
			Available: true,
		})
		node.AvailableCount++
		node.TotalGPUs++
	}

	// Convert map to slice
	candidates := make([]NodeCandidate, 0, len(nodeMap))
	for _, node := range nodeMap {
		candidates = append(candidates, *node)
	}

	return candidates
}

// updateNodeCandidates removes allocated GPUs from candidates
func (s *Service) updateNodeCandidates(candidates []NodeCandidate, allocations []GPUAllocation) []NodeCandidate {
	allocatedIDs := make(map[string]bool)
	for _, alloc := range allocations {
		allocatedIDs[alloc.GPUID] = true
	}

	updated := make([]NodeCandidate, 0)
	for _, candidate := range candidates {
		newGPUs := make([]GPUCandidate, 0)
		for _, gpu := range candidate.AvailableGPUs {
			if !allocatedIDs[gpu.GPUID] {
				newGPUs = append(newGPUs, gpu)
			}
		}

		if len(newGPUs) > 0 {
			candidate.AvailableGPUs = newGPUs
			candidate.AvailableCount = len(newGPUs)
			updated = append(updated, candidate)
		}
	}

	return updated
}

// buildNodePlacements creates node placement info from allocations
func (s *Service) buildNodePlacements(allocations []GPUAllocation) []NodePlacement {
	nodeMap := make(map[string]*NodePlacement)

	for _, alloc := range allocations {
		placement, exists := nodeMap[alloc.NodeID]
		if !exists {
			placement = &NodePlacement{
				NodeID:   alloc.NodeID,
				NodeName: alloc.NodeName,
				GPUIDs:   make([]string, 0),
			}
			nodeMap[alloc.NodeID] = placement
		}

		placement.GPUIDs = append(placement.GPUIDs, alloc.GPUID)
		placement.GPUCount++
	}

	placements := make([]NodePlacement, 0, len(nodeMap))
	for _, p := range nodeMap {
		placements = append(placements, *p)
	}

	return placements
}

// loadPendingJobs loads pending jobs into the queue
func (s *Service) loadPendingJobs(ctx context.Context) error {
	jobs, err := s.jobService.GetPendingJobs(ctx)
	if err != nil {
		return err
	}

	for _, job := range jobs {
		queueItem := &JobQueueItem{
			JobID:       job.ID,
			TenantID:    job.TenantID,
			UserID:      job.UserID,
			JobName:     job.Name,
			JobType:     job.Type,
			GPUCount:    job.GPUCount,
			GPUMemoryGB: job.GPUMemoryGB,
			CPUCores:    job.CPUCores,
			MemoryGB:    job.MemoryGB,
			Priority:    job.Priority,
			QueuedAt:    job.CreatedAt,
			Namespace:   job.Namespace,
		}

		s.queue.Enqueue(queueItem)
	}

	s.logger.Info("Loaded pending jobs",
		zap.Int("count", len(jobs)),
	)

	return nil
}

// EnqueueJob adds a job to the scheduling queue
func (s *Service) EnqueueJob(job *JobQueueItem) error {
	return s.queue.Enqueue(job)
}

// DequeueJob removes a job from the queue
func (s *Service) DequeueJob(jobID string) bool {
	return s.queue.Remove(jobID)
}

// GetQueue returns jobs in the queue
func (s *Service) GetQueue(limit, offset int) ([]JobQueueItem, QueueStatistics) {
	jobs := s.queue.List(limit, offset)
	stats := s.queue.GetStatistics()
	return jobs, stats
}

// GetStatistics returns scheduler statistics
func (s *Service) GetStatistics() GetSchedulerStatsResponse {
	s.mu.RLock()
	defer s.mu.RUnlock()

	_, stats := s.GetQueue(0, 0)

	return GetSchedulerStatsResponse{
		Config:             s.config,
		QueueStatistics:    stats,
		LastSchedulingRun:  s.lastResult,
		TotalCycles:        s.totalCycles,
		TotalJobsScheduled: s.totalScheduled,
		TotalJobsFailed:    s.totalFailed,
		UptimeSeconds:      time.Since(s.startTime).Seconds(),
	}
}

// UpdateConfig updates scheduler configuration
func (s *Service) UpdateConfig(req *UpdateSchedulerConfigRequest) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if req.Policy != nil {
		s.config.Policy = *req.Policy
	}

	if req.Strategy != nil {
		s.config.Strategy = *req.Strategy
		// Update algorithm based on strategy
		switch *req.Strategy {
		case StrategyBestFit:
			s.algorithm = NewBestFitAlgorithm()
		case StrategyFirstFit:
			s.algorithm = NewFirstFitAlgorithm()
		case StrategyConsolidate:
			s.algorithm = NewConsolidateAlgorithm()
		case StrategySpread:
			s.algorithm = NewSpreadAlgorithm()
		}
	}

	if req.ScoringWeights != nil {
		s.config.ScoringWeights = *req.ScoringWeights
	}

	if req.EnablePreemption != nil {
		s.config.EnablePreemption = *req.EnablePreemption
	}

	if req.EnableGangScheduling != nil {
		s.config.EnableGangScheduling = *req.EnableGangScheduling
	}

	s.logger.Info("Scheduler configuration updated",
		zap.String("policy", string(s.config.Policy)),
		zap.String("strategy", string(s.config.Strategy)),
	)

	return nil
}

// TriggerScheduling manually triggers a scheduling cycle
func (s *Service) TriggerScheduling(ctx context.Context) *SchedulingResult {
	s.runSchedulingCycle(ctx)

	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.lastResult
}
