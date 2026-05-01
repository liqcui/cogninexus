package job

import (
	"context"
	"fmt"

	"go.uber.org/zap"

	"github.com/liqcui/cogninexus/pkg/errors"
	"github.com/liqcui/cogninexus/pkg/logger"
)

// Service handles job business logic
type Service struct {
	repo       *Repository
	podManager *PodManager
	logger     *zap.Logger
}

// NewService creates a new job service
func NewService(repo *Repository, podManager *PodManager) *Service {
	return &Service{
		repo:       repo,
		podManager: podManager,
		logger:     logger.Get().With(zap.String("component", "job-service")),
	}
}

// CreateJob creates a new job and starts it
func (s *Service) CreateJob(ctx context.Context, req *CreateJobRequest, tenantID, userID string) (*Job, error) {
	// Set default namespace if not provided
	if req.Namespace == "" {
		req.Namespace = "default"
	}

	// Set default priority if not provided
	if req.Priority == 0 {
		req.Priority = 50 // Medium priority
	}

	// Create job record
	job := &Job{
		Name:      req.Name,
		TenantID:  tenantID,
		UserID:    userID,
		Type:      req.Type,
		Image:     req.Image,
		Command:   req.Command,
		Args:      req.Args,
		GPUCount:  req.GPUCount,
		CPUCores:  req.CPUCores,
		MemoryGB:  req.MemoryGB,
		Priority:  req.Priority,
		Status:    JobStatusPending,
		Namespace: req.Namespace,
		Env:       req.Env,
		Volumes:   req.Volumes,
	}

	// Create job in database
	if err := s.repo.CreateJob(ctx, job); err != nil {
		s.logger.Error("Failed to create job", zap.Error(err))
		return nil, err
	}

	s.logger.Info("Job created",
		zap.String("job_id", job.ID),
		zap.String("name", job.Name),
		zap.String("type", string(job.Type)),
	)

	// Start the job asynchronously
	go s.startJob(context.Background(), job)

	return job, nil
}

// startJob starts a job by creating a Kubernetes Pod
func (s *Service) startJob(ctx context.Context, job *Job) {
	s.logger.Info("Starting job", zap.String("job_id", job.ID))

	var pod interface{}
	var err error

	// Create pod based on job type
	switch job.Type {
	case JobTypeNotebook:
		// For notebook, use special config
		config := &NotebookConfig{
			Port:      8888,
			AllowRoot: true,
		}
		pod, err = s.podManager.CreateNotebookPod(ctx, job, config)
	default:
		pod, err = s.podManager.CreatePodForJob(ctx, job)
	}

	if err != nil {
		s.logger.Error("Failed to create pod for job",
			zap.String("job_id", job.ID),
			zap.Error(err),
		)
		// Update job status to failed
		s.repo.UpdateJobStatus(ctx, job.ID, JobStatusFailed, err.Error())
		return
	}

	// Get pod name
	var podName string
	if p, ok := pod.(interface{ GetName() string }); ok {
		podName = p.GetName()
	}

	// Update job with pod name
	if podName != "" {
		s.repo.UpdateJobPod(ctx, job.ID, podName)
	}

	// Update job status to scheduled
	s.repo.UpdateJobStatus(ctx, job.ID, JobStatusScheduled, "")

	s.logger.Info("Job started",
		zap.String("job_id", job.ID),
		zap.String("pod_name", podName),
	)

	// Start watching pod status
	go s.watchJobStatus(context.Background(), job.ID, job.Namespace)
}

// watchJobStatus watches the pod status and updates job status accordingly
func (s *Service) watchJobStatus(ctx context.Context, jobID, namespace string) {
	statusChan := make(chan JobStatus, 10)

	// Start watching pod status
	go s.podManager.WatchPodStatus(ctx, namespace, jobID, statusChan)

	// Update job status based on pod status changes
	for status := range statusChan {
		err := s.repo.UpdateJobStatus(ctx, jobID, status, "")
		if err != nil {
			s.logger.Error("Failed to update job status",
				zap.String("job_id", jobID),
				zap.String("status", string(status)),
				zap.Error(err),
			)
		}

		// Stop watching if job is in terminal state
		if status == JobStatusSucceeded || status == JobStatusFailed || status == JobStatusCancelled {
			close(statusChan)
			return
		}
	}
}

// GetJob retrieves a job by ID
func (s *Service) GetJob(ctx context.Context, jobID string) (*Job, error) {
	job, err := s.repo.GetJobByID(ctx, jobID)
	if err != nil {
		return nil, err
	}

	return job, nil
}

// ListJobs lists jobs with filters
func (s *Service) ListJobs(ctx context.Context, req *ListJobsRequest) ([]*Job, int, error) {
	// Set default pagination
	if req.Limit <= 0 {
		req.Limit = 20
	}
	if req.Limit > 100 {
		req.Limit = 100
	}

	jobs, total, err := s.repo.ListJobs(
		ctx,
		req.TenantID,
		req.UserID,
		req.Type,
		req.Status,
		req.Namespace,
		req.Limit,
		req.Offset,
	)

	if err != nil {
		return nil, 0, err
	}

	return jobs, total, nil
}

// CancelJob cancels a running job
func (s *Service) CancelJob(ctx context.Context, jobID string) error {
	// Get job
	job, err := s.repo.GetJobByID(ctx, jobID)
	if err != nil {
		return err
	}

	// Check if job can be cancelled
	if job.Status == JobStatusSucceeded || job.Status == JobStatusFailed || job.Status == JobStatusCancelled {
		return errors.InvalidRequest("job already in terminal state")
	}

	// Delete pod if it exists
	if job.PodName != "" {
		if err := s.podManager.DeletePod(ctx, job.Namespace, job.PodName); err != nil {
			s.logger.Error("Failed to delete pod",
				zap.String("job_id", jobID),
				zap.String("pod_name", job.PodName),
				zap.Error(err),
			)
			// Continue to update status even if pod deletion fails
		}
	}

	// Update job status
	if err := s.repo.UpdateJobStatus(ctx, jobID, JobStatusCancelled, "cancelled by user"); err != nil {
		return err
	}

	s.logger.Info("Job cancelled", zap.String("job_id", jobID))
	return nil
}

// DeleteJob deletes a job
func (s *Service) DeleteJob(ctx context.Context, jobID string) error {
	// Get job
	job, err := s.repo.GetJobByID(ctx, jobID)
	if err != nil {
		return err
	}

	// Delete pod if it exists and job is not in terminal state
	if job.PodName != "" && job.Status != JobStatusSucceeded && job.Status != JobStatusFailed && job.Status != JobStatusCancelled {
		if err := s.podManager.DeletePod(ctx, job.Namespace, job.PodName); err != nil {
			s.logger.Warn("Failed to delete pod during job deletion",
				zap.String("job_id", jobID),
				zap.String("pod_name", job.PodName),
				zap.Error(err),
			)
		}
	}

	// Delete job from database
	if err := s.repo.DeleteJob(ctx, jobID); err != nil {
		return err
	}

	s.logger.Info("Job deleted", zap.String("job_id", jobID))
	return nil
}

// GetJobLogs retrieves logs from a job's pod
func (s *Service) GetJobLogs(ctx context.Context, jobID string, tailLines int) (string, error) {
	// Get job
	job, err := s.repo.GetJobByID(ctx, jobID)
	if err != nil {
		return "", err
	}

	// Check if pod exists
	if job.PodName == "" {
		return "", errors.NotFound("pod for job")
	}

	// Get logs from pod
	logs, err := s.podManager.GetPodLogs(ctx, job.Namespace, job.PodName, tailLines)
	if err != nil {
		return "", err
	}

	return logs, nil
}

// GetJobStatistics retrieves job statistics
func (s *Service) GetJobStatistics(ctx context.Context, tenantID string) (*JobStatistics, error) {
	stats, err := s.repo.GetJobStatistics(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	return stats, nil
}

// UpdateJobStatus updates a job's status (admin only)
func (s *Service) UpdateJobStatus(ctx context.Context, jobID string, status JobStatus) error {
	// Validate status
	validStatuses := map[JobStatus]bool{
		JobStatusPending:   true,
		JobStatusScheduled: true,
		JobStatusRunning:   true,
		JobStatusSucceeded: true,
		JobStatusFailed:    true,
		JobStatusCancelled: true,
	}

	if !validStatuses[status] {
		return errors.InvalidRequest(fmt.Sprintf("invalid status: %s", status))
	}

	// Update status
	if err := s.repo.UpdateJobStatus(ctx, jobID, status, ""); err != nil {
		return err
	}

	s.logger.Info("Job status updated",
		zap.String("job_id", jobID),
		zap.String("status", string(status)),
	)

	return nil
}
