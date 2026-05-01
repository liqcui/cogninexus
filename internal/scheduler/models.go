package scheduler

import "time"

// SchedulingPolicy represents a scheduling policy
type SchedulingPolicy string

const (
	PolicyFIFO          SchedulingPolicy = "fifo"           // First In First Out
	PolicyPriority      SchedulingPolicy = "priority"       // Priority-based
	PolicyFairShare     SchedulingPolicy = "fair_share"     // Fair share among tenants
	PolicyGangScheduling SchedulingPolicy = "gang"          // Gang scheduling for distributed jobs
)

// SchedulingStrategy represents a strategy for GPU allocation
type SchedulingStrategy string

const (
	StrategyBestFit     SchedulingStrategy = "best_fit"      // Best fit algorithm
	StrategyWorstFit    SchedulingStrategy = "worst_fit"     // Worst fit algorithm
	StrategyFirstFit    SchedulingStrategy = "first_fit"     // First fit algorithm
	StrategyConsolidate SchedulingStrategy = "consolidate"   // Consolidate on fewer nodes
	StrategySpread      SchedulingStrategy = "spread"        // Spread across nodes
)

// JobQueueItem represents a job in the scheduling queue
type JobQueueItem struct {
	JobID       string    `json:"job_id"`
	TenantID    string    `json:"tenant_id"`
	UserID      string    `json:"user_id"`
	JobName     string    `json:"job_name"`
	JobType     string    `json:"job_type"`
	GPUCount    int       `json:"gpu_count"`
	GPUMemoryGB int       `json:"gpu_memory_gb,omitempty"`
	CPUCores    int       `json:"cpu_cores"`
	MemoryGB    int       `json:"memory_gb"`
	Priority    int       `json:"priority"`
	QueuedAt    time.Time `json:"queued_at"`
	Namespace   string    `json:"namespace"`

	// Scheduling preferences
	GPUModel       string            `json:"gpu_model,omitempty"`
	NodeAffinity   map[string]string `json:"node_affinity,omitempty"`
	GangSize       int               `json:"gang_size,omitempty"` // For gang scheduling
	Preemptible    bool              `json:"preemptible"`
}

// SchedulingDecision represents a scheduling decision
type SchedulingDecision struct {
	JobID           string              `json:"job_id"`
	Scheduled       bool                `json:"scheduled"`
	AllocatedGPUs   []GPUAllocation     `json:"allocated_gpus,omitempty"`
	Reason          string              `json:"reason,omitempty"`
	NodePlacements  []NodePlacement     `json:"node_placements,omitempty"`
	ScheduledAt     time.Time           `json:"scheduled_at"`
	PreemptedJobs   []string            `json:"preempted_jobs,omitempty"`
}

// GPUAllocation represents a GPU allocation decision
type GPUAllocation struct {
	GPUID      string  `json:"gpu_id"`
	NodeID     string  `json:"node_id"`
	NodeName   string  `json:"node_name"`
	GPUIndex   int     `json:"gpu_index"`
	GPUModel   string  `json:"gpu_model"`
	MemoryGB   int     `json:"memory_gb"`
	Score      float64 `json:"score,omitempty"`
}

// NodePlacement represents job placement on a node
type NodePlacement struct {
	NodeID      string   `json:"node_id"`
	NodeName    string   `json:"node_name"`
	GPUIDs      []string `json:"gpu_ids"`
	GPUCount    int      `json:"gpu_count"`
}

// SchedulingConstraints represents constraints for scheduling
type SchedulingConstraints struct {
	MinGPUMemoryGB    int               `json:"min_gpu_memory_gb,omitempty"`
	RequiredGPUModel  string            `json:"required_gpu_model,omitempty"`
	NodeLabels        map[string]string `json:"node_labels,omitempty"`
	AntiAffinity      []string          `json:"anti_affinity,omitempty"` // Don't schedule with these jobs
	Affinity          []string          `json:"affinity,omitempty"`      // Prefer to schedule with these jobs
	MaxNodesSpread    int               `json:"max_nodes_spread,omitempty"` // Max nodes to spread GPUs across
	SameNodeRequired  bool              `json:"same_node_required"`      // All GPUs must be on same node
}

// ScoringFactors represents factors for scoring nodes/GPUs
type ScoringFactors struct {
	GPUAvailability    float64 `json:"gpu_availability"`     // 0-1
	MemoryFit          float64 `json:"memory_fit"`           // 0-1
	TopologyScore      float64 `json:"topology_score"`       // 0-1
	LoadBalance        float64 `json:"load_balance"`         // 0-1
	LocalityScore      float64 `json:"locality_score"`       // 0-1
	FragmentationScore float64 `json:"fragmentation_score"`  // 0-1
	TotalScore         float64 `json:"total_score"`          // Weighted sum
}

// ScoringWeights represents weights for scoring factors
type ScoringWeights struct {
	GPUAvailability    float64 `json:"gpu_availability"`
	MemoryFit          float64 `json:"memory_fit"`
	TopologyScore      float64 `json:"topology_score"`
	LoadBalance        float64 `json:"load_balance"`
	LocalityScore      float64 `json:"locality_score"`
	FragmentationScore float64 `json:"fragmentation_score"`
}

// DefaultScoringWeights returns default scoring weights
func DefaultScoringWeights() ScoringWeights {
	return ScoringWeights{
		GPUAvailability:    0.3,
		MemoryFit:          0.2,
		TopologyScore:      0.2,
		LoadBalance:        0.15,
		LocalityScore:      0.1,
		FragmentationScore: 0.05,
	}
}

// QueueStatistics represents queue statistics
type QueueStatistics struct {
	TotalJobs         int            `json:"total_jobs"`
	PendingJobs       int            `json:"pending_jobs"`
	ScheduledJobs     int            `json:"scheduled_jobs"`
	FailedJobs        int            `json:"failed_jobs"`
	AverageWaitTime   float64        `json:"average_wait_time_seconds"`
	JobsByPriority    map[int]int    `json:"jobs_by_priority"`
	JobsByTenant      map[string]int `json:"jobs_by_tenant"`
	OldestJobWaitTime float64        `json:"oldest_job_wait_time_seconds"`
}

// SchedulerConfig represents scheduler configuration
type SchedulerConfig struct {
	Policy             SchedulingPolicy   `json:"policy"`
	Strategy           SchedulingStrategy `json:"strategy"`
	ScoringWeights     ScoringWeights     `json:"scoring_weights"`
	MaxQueueSize       int                `json:"max_queue_size"`
	SchedulingInterval time.Duration      `json:"scheduling_interval"`
	EnablePreemption   bool               `json:"enable_preemption"`
	EnableGangScheduling bool             `json:"enable_gang_scheduling"`
	MaxRetries         int                `json:"max_retries"`
}

// DefaultSchedulerConfig returns default scheduler configuration
func DefaultSchedulerConfig() SchedulerConfig {
	return SchedulerConfig{
		Policy:             PolicyPriority,
		Strategy:           StrategyBestFit,
		ScoringWeights:     DefaultScoringWeights(),
		MaxQueueSize:       10000,
		SchedulingInterval: 5 * time.Second,
		EnablePreemption:   false,
		EnableGangScheduling: false,
		MaxRetries:         3,
	}
}

// SchedulingResult represents the result of a scheduling cycle
type SchedulingResult struct {
	CycleID         string               `json:"cycle_id"`
	StartTime       time.Time            `json:"start_time"`
	EndTime         time.Time            `json:"end_time"`
	Duration        time.Duration        `json:"duration"`
	JobsConsidered  int                  `json:"jobs_considered"`
	JobsScheduled   int                  `json:"jobs_scheduled"`
	JobsFailed      int                  `json:"jobs_failed"`
	Decisions       []SchedulingDecision `json:"decisions"`
	FailureReasons  map[string]int       `json:"failure_reasons"`
}

// PreemptionCandidate represents a job that can be preempted
type PreemptionCandidate struct {
	JobID        string   `json:"job_id"`
	Priority     int      `json:"priority"`
	GPUIDs       []string `json:"gpu_ids"`
	RunningTime  time.Duration `json:"running_time"`
	Preemptible  bool     `json:"preemptible"`
}

// Request/Response DTOs

// ScheduleJobRequest represents a request to schedule a job
type ScheduleJobRequest struct {
	JobID       string                 `json:"job_id" binding:"required"`
	Constraints *SchedulingConstraints `json:"constraints,omitempty"`
}

// ScheduleJobResponse represents a response to schedule job request
type ScheduleJobResponse struct {
	Decision SchedulingDecision `json:"decision"`
}

// GetQueueRequest represents a request to get queue status
type GetQueueRequest struct {
	TenantID string `form:"tenant_id"`
	UserID   string `form:"user_id"`
	Limit    int    `form:"limit"`
	Offset   int    `form:"offset"`
}

// GetQueueResponse represents a response to get queue request
type GetQueueResponse struct {
	Jobs       []JobQueueItem   `json:"jobs"`
	Statistics QueueStatistics  `json:"statistics"`
	TotalCount int              `json:"total_count"`
	Limit      int              `json:"limit"`
	Offset     int              `json:"offset"`
}

// TriggerSchedulingRequest represents a request to trigger scheduling
type TriggerSchedulingRequest struct {
	Force bool `json:"force,omitempty"` // Force scheduling even if interval hasn't elapsed
}

// TriggerSchedulingResponse represents a response to trigger scheduling
type TriggerSchedulingResponse struct {
	Result SchedulingResult `json:"result"`
}

// UpdateSchedulerConfigRequest represents a request to update scheduler config
type UpdateSchedulerConfigRequest struct {
	Policy               *SchedulingPolicy   `json:"policy,omitempty"`
	Strategy             *SchedulingStrategy `json:"strategy,omitempty"`
	ScoringWeights       *ScoringWeights     `json:"scoring_weights,omitempty"`
	EnablePreemption     *bool               `json:"enable_preemption,omitempty"`
	EnableGangScheduling *bool               `json:"enable_gang_scheduling,omitempty"`
}

// UpdateSchedulerConfigResponse represents a response to update config
type UpdateSchedulerConfigResponse struct {
	Config SchedulerConfig `json:"config"`
}

// GetSchedulerStatsResponse represents scheduler statistics
type GetSchedulerStatsResponse struct {
	Config            SchedulerConfig `json:"config"`
	QueueStatistics   QueueStatistics `json:"queue_statistics"`
	LastSchedulingRun *SchedulingResult `json:"last_scheduling_run,omitempty"`
	TotalCycles       int64           `json:"total_cycles"`
	TotalJobsScheduled int64          `json:"total_jobs_scheduled"`
	TotalJobsFailed   int64           `json:"total_jobs_failed"`
	UptimeSeconds     float64         `json:"uptime_seconds"`
}
