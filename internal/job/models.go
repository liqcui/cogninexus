package job

import "time"

// JobType represents the type of job
type JobType string

const (
	JobTypeTraining  JobType = "training"
	JobTypeInference JobType = "inference"
	JobTypeNotebook  JobType = "notebook"
	JobTypeBatch     JobType = "batch"
)

// JobStatus represents the status of a job
type JobStatus string

const (
	JobStatusPending   JobStatus = "pending"
	JobStatusScheduled JobStatus = "scheduled"
	JobStatusRunning   JobStatus = "running"
	JobStatusSucceeded JobStatus = "succeeded"
	JobStatusFailed    JobStatus = "failed"
	JobStatusCancelled JobStatus = "cancelled"
)

// Job represents a compute job
type Job struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	TenantID    string                 `json:"tenant_id"`
	UserID      string                 `json:"user_id"`
	Type        JobType                `json:"type"`
	Image       string                 `json:"image"`
	Command     []string               `json:"command,omitempty"`
	Args        []string               `json:"args,omitempty"`
	GPUCount    int                    `json:"gpu_count"`
	GPUMemoryGB int                    `json:"gpu_memory_gb,omitempty"`
	CPUCores    int                    `json:"cpu_cores"`
	MemoryGB    int                    `json:"memory_gb"`
	Priority    int                    `json:"priority"`
	Status      JobStatus              `json:"status"`
	PodName     string                 `json:"pod_name,omitempty"`
	Namespace   string                 `json:"namespace"`
	Env         map[string]string      `json:"env,omitempty"`
	Volumes     []VolumeMount          `json:"volumes,omitempty"`
	Spec        map[string]interface{} `json:"spec,omitempty"`
	Result      map[string]interface{} `json:"result,omitempty"`
	ErrorMsg    string                 `json:"error_msg,omitempty"`
	ScheduledAt *time.Time             `json:"scheduled_at,omitempty"`
	StartedAt   *time.Time             `json:"started_at,omitempty"`
	CompletedAt *time.Time             `json:"completed_at,omitempty"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

// VolumeMount represents a volume mount configuration
type VolumeMount struct {
	Name      string `json:"name"`
	MountPath string `json:"mount_path"`
	ReadOnly  bool   `json:"read_only"`
	PVCName   string `json:"pvc_name,omitempty"`
	HostPath  string `json:"host_path,omitempty"`
	ConfigMap string `json:"config_map,omitempty"`
}

// JobLog represents job execution logs
type JobLog struct {
	JobID     string    `json:"job_id"`
	Timestamp time.Time `json:"timestamp"`
	Message   string    `json:"message"`
	Level     string    `json:"level"` // info, warn, error
}

// JobMetrics represents job resource usage metrics
type JobMetrics struct {
	JobID             string    `json:"job_id"`
	CPUUsagePercent   float64   `json:"cpu_usage_percent"`
	MemoryUsageMB     int       `json:"memory_usage_mb"`
	GPUUtilization    []float64 `json:"gpu_utilization"`
	GPUMemoryUsageMB  []int     `json:"gpu_memory_usage_mb"`
	NetworkRxBytes    int64     `json:"network_rx_bytes"`
	NetworkTxBytes    int64     `json:"network_tx_bytes"`
	DiskReadBytes     int64     `json:"disk_read_bytes"`
	DiskWriteBytes    int64     `json:"disk_write_bytes"`
	Timestamp         time.Time `json:"timestamp"`
}

// Request/Response DTOs

// CreateJobRequest represents a job creation request
type CreateJobRequest struct {
	Name        string            `json:"name" binding:"required,min=2,max=255"`
	Type        JobType           `json:"type" binding:"required"`
	Image       string            `json:"image" binding:"required"`
	Command     []string          `json:"command,omitempty"`
	Args        []string          `json:"args,omitempty"`
	GPUCount    int               `json:"gpu_count" binding:"min=0"`
	GPUMemoryGB int               `json:"gpu_memory_gb,omitempty"`
	CPUCores    int               `json:"cpu_cores" binding:"required,min=1"`
	MemoryGB    int               `json:"memory_gb" binding:"required,min=1"`
	Priority    int               `json:"priority"`
	Env         map[string]string `json:"env,omitempty"`
	Volumes     []VolumeMount     `json:"volumes,omitempty"`
	Namespace   string            `json:"namespace,omitempty"`
}

// CreateJobResponse represents a job creation response
type CreateJobResponse struct {
	Job *Job `json:"job"`
}

// UpdateJobRequest represents a job update request
type UpdateJobRequest struct {
	Priority int       `json:"priority,omitempty"`
	Status   JobStatus `json:"status,omitempty"`
}

// UpdateJobResponse represents a job update response
type UpdateJobResponse struct {
	Job *Job `json:"job"`
}

// ListJobsRequest represents a list jobs request
type ListJobsRequest struct {
	TenantID  string    `form:"tenant_id"`
	UserID    string    `form:"user_id"`
	Type      JobType   `form:"type"`
	Status    JobStatus `form:"status"`
	Namespace string    `form:"namespace"`
	Limit     int       `form:"limit"`
	Offset    int       `form:"offset"`
}

// ListJobsResponse represents a list jobs response
type ListJobsResponse struct {
	Jobs       []*Job `json:"jobs"`
	TotalCount int    `json:"total_count"`
	Limit      int    `json:"limit"`
	Offset     int    `json:"offset"`
}

// GetJobLogsRequest represents a get job logs request
type GetJobLogsRequest struct {
	JobID      string `form:"job_id" binding:"required"`
	TailLines  int    `form:"tail_lines"`
	Follow     bool   `form:"follow"`
	Timestamps bool   `form:"timestamps"`
}

// GetJobLogsResponse represents a get job logs response
type GetJobLogsResponse struct {
	Logs string `json:"logs"`
}

// GetJobMetricsRequest represents a get job metrics request
type GetJobMetricsRequest struct {
	JobID     string    `form:"job_id" binding:"required"`
	StartTime time.Time `form:"start_time"`
	EndTime   time.Time `form:"end_time"`
}

// GetJobMetricsResponse represents a get job metrics response
type GetJobMetricsResponse struct {
	Metrics []*JobMetrics `json:"metrics"`
}

// CancelJobRequest represents a cancel job request
type CancelJobRequest struct {
	JobID string `json:"job_id" binding:"required"`
}

// CancelJobResponse represents a cancel job response
type CancelJobResponse struct {
	Message string `json:"message"`
	Job     *Job   `json:"job"`
}

// NotebookConfig represents Jupyter notebook configuration
type NotebookConfig struct {
	Token        string            `json:"token,omitempty"`
	Port         int               `json:"port"`
	BaseURL      string            `json:"base_url,omitempty"`
	AllowRoot    bool              `json:"allow_root"`
	NotebookDir  string            `json:"notebook_dir"`
	ExtraPackages []string         `json:"extra_packages,omitempty"`
	CustomEnv    map[string]string `json:"custom_env,omitempty"`
}

// TrainingConfig represents training job specific configuration
type TrainingConfig struct {
	Framework     string            `json:"framework"` // pytorch, tensorflow, etc.
	ModelPath     string            `json:"model_path"`
	DataPath      string            `json:"data_path"`
	OutputPath    string            `json:"output_path"`
	Epochs        int               `json:"epochs"`
	BatchSize     int               `json:"batch_size"`
	LearningRate  float64           `json:"learning_rate"`
	Distributed   bool              `json:"distributed"`
	NumWorkers    int               `json:"num_workers"`
	CustomParams  map[string]interface{} `json:"custom_params,omitempty"`
}

// InferenceConfig represents inference job specific configuration
type InferenceConfig struct {
	ModelPath     string            `json:"model_path"`
	InputPath     string            `json:"input_path"`
	OutputPath    string            `json:"output_path"`
	BatchSize     int               `json:"batch_size"`
	Precision     string            `json:"precision"` // fp32, fp16, int8
	MaxBatchDelay int               `json:"max_batch_delay"` // milliseconds
	CustomParams  map[string]interface{} `json:"custom_params,omitempty"`
}

// JobStatistics represents job execution statistics
type JobStatistics struct {
	TotalJobs      int            `json:"total_jobs"`
	RunningJobs    int            `json:"running_jobs"`
	PendingJobs    int            `json:"pending_jobs"`
	SucceededJobs  int            `json:"succeeded_jobs"`
	FailedJobs     int            `json:"failed_jobs"`
	AvgDuration    float64        `json:"avg_duration"` // seconds
	JobsByType     map[JobType]int    `json:"jobs_by_type"`
	JobsByStatus   map[JobStatus]int  `json:"jobs_by_status"`
}
