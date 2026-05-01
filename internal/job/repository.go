package job

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"go.uber.org/zap"

	"github.com/liqcui/cogninexus/pkg/database"
	"github.com/liqcui/cogninexus/pkg/errors"
	"github.com/liqcui/cogninexus/pkg/logger"
)

// Repository handles database operations for jobs
type Repository struct {
	db     *database.PostgresClient
	logger *zap.Logger
}

// NewRepository creates a new job repository
func NewRepository(db *database.PostgresClient) *Repository {
	return &Repository{
		db:     db,
		logger: logger.Get().With(zap.String("component", "job-repository")),
	}
}

// CreateJob creates a new job
func (r *Repository) CreateJob(ctx context.Context, job *Job) error {
	commandJSON, _ := json.Marshal(job.Command)
	specJSON, _ := json.Marshal(job.Spec)

	query := `
		INSERT INTO jobs (name, tenant_id, user_id, type, image, command, gpu_count,
		                  cpu_cores, memory_gb, priority, status, namespace, spec)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		RETURNING id, created_at, updated_at
	`

	err := r.db.DB.QueryRowContext(
		ctx, query,
		job.Name, job.TenantID, job.UserID, job.Type, job.Image, commandJSON,
		job.GPUCount, job.CPUCores, job.MemoryGB, job.Priority, job.Status,
		job.Namespace, specJSON,
	).Scan(&job.ID, &job.CreatedAt, &job.UpdatedAt)

	if err != nil {
		r.logger.Error("Failed to create job", zap.Error(err), zap.String("name", job.Name))
		return errors.Wrap(errors.ErrCodeInternal, "failed to create job", err)
	}

	r.logger.Info("Job created",
		zap.String("job_id", job.ID),
		zap.String("name", job.Name),
		zap.String("type", string(job.Type)),
	)
	return nil
}

// GetJobByID retrieves a job by ID
func (r *Repository) GetJobByID(ctx context.Context, jobID string) (*Job, error) {
	query := `
		SELECT id, name, tenant_id, user_id, type, image, command, gpu_count,
		       cpu_cores, memory_gb, priority, status, pod_name, namespace,
		       spec, result, scheduled_at, started_at, completed_at,
		       created_at, updated_at
		FROM jobs
		WHERE id = $1
	`

	job := &Job{}
	var commandJSON, specJSON, resultJSON []byte
	var podName, scheduledAt, startedAt, completedAt sql.NullString

	err := r.db.DB.QueryRowContext(ctx, query, jobID).Scan(
		&job.ID, &job.Name, &job.TenantID, &job.UserID, &job.Type, &job.Image,
		&commandJSON, &job.GPUCount, &job.CPUCores, &job.MemoryGB, &job.Priority,
		&job.Status, &podName, &job.Namespace, &specJSON, &resultJSON,
		&scheduledAt, &startedAt, &completedAt, &job.CreatedAt, &job.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, errors.NotFound("job")
	}
	if err != nil {
		return nil, errors.Wrap(errors.ErrCodeInternal, "failed to get job", err)
	}

	if podName.Valid {
		job.PodName = podName.String
	}
	if commandJSON != nil {
		json.Unmarshal(commandJSON, &job.Command)
	}
	if specJSON != nil {
		json.Unmarshal(specJSON, &job.Spec)
	}
	if resultJSON != nil {
		json.Unmarshal(resultJSON, &job.Result)
	}

	// Parse timestamps
	if scheduledAt.Valid {
		if t, err := time.Parse(time.RFC3339, scheduledAt.String); err == nil {
			job.ScheduledAt = &t
		}
	}
	if startedAt.Valid {
		if t, err := time.Parse(time.RFC3339, startedAt.String); err == nil {
			job.StartedAt = &t
		}
	}
	if completedAt.Valid {
		if t, err := time.Parse(time.RFC3339, completedAt.String); err == nil {
			job.CompletedAt = &t
		}
	}

	return job, nil
}

// ListJobs lists jobs with filters
func (r *Repository) ListJobs(ctx context.Context, tenantID, userID string, jobType JobType, status JobStatus, namespace string, limit, offset int) ([]*Job, int, error) {
	whereClauses := []string{}
	args := []interface{}{}
	argCount := 0

	if tenantID != "" {
		argCount++
		whereClauses = append(whereClauses, fmt.Sprintf("tenant_id = $%d", argCount))
		args = append(args, tenantID)
	}
	if userID != "" {
		argCount++
		whereClauses = append(whereClauses, fmt.Sprintf("user_id = $%d", argCount))
		args = append(args, userID)
	}
	if jobType != "" {
		argCount++
		whereClauses = append(whereClauses, fmt.Sprintf("type = $%d", argCount))
		args = append(args, jobType)
	}
	if status != "" {
		argCount++
		whereClauses = append(whereClauses, fmt.Sprintf("status = $%d", argCount))
		args = append(args, status)
	}
	if namespace != "" {
		argCount++
		whereClauses = append(whereClauses, fmt.Sprintf("namespace = $%d", argCount))
		args = append(args, namespace)
	}

	whereClause := ""
	if len(whereClauses) > 0 {
		whereClause = "WHERE " + whereClauses[0]
		for i := 1; i < len(whereClauses); i++ {
			whereClause += " AND " + whereClauses[i]
		}
	}

	// Count query
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM jobs %s", whereClause)
	var totalCount int
	err := r.db.DB.QueryRowContext(ctx, countQuery, args...).Scan(&totalCount)
	if err != nil {
		return nil, 0, errors.Wrap(errors.ErrCodeInternal, "failed to count jobs", err)
	}

	// Data query
	argCount++
	args = append(args, limit)
	argCount++
	args = append(args, offset)

	query := fmt.Sprintf(`
		SELECT id, name, tenant_id, user_id, type, image, command, gpu_count,
		       cpu_cores, memory_gb, priority, status, pod_name, namespace,
		       scheduled_at, started_at, completed_at, created_at, updated_at
		FROM jobs
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argCount-1, argCount)

	rows, err := r.db.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, errors.Wrap(errors.ErrCodeInternal, "failed to list jobs", err)
	}
	defer rows.Close()

	jobs := []*Job{}
	for rows.Next() {
		job := &Job{}
		var commandJSON []byte
		var podName sql.NullString
		var scheduledAt, startedAt, completedAt sql.NullTime

		err := rows.Scan(
			&job.ID, &job.Name, &job.TenantID, &job.UserID, &job.Type, &job.Image,
			&commandJSON, &job.GPUCount, &job.CPUCores, &job.MemoryGB, &job.Priority,
			&job.Status, &podName, &job.Namespace, &scheduledAt, &startedAt,
			&completedAt, &job.CreatedAt, &job.UpdatedAt,
		)
		if err != nil {
			r.logger.Error("Failed to scan job", zap.Error(err))
			continue
		}

		if podName.Valid {
			job.PodName = podName.String
		}
		if commandJSON != nil {
			json.Unmarshal(commandJSON, &job.Command)
		}
		if scheduledAt.Valid {
			job.ScheduledAt = &scheduledAt.Time
		}
		if startedAt.Valid {
			job.StartedAt = &startedAt.Time
		}
		if completedAt.Valid {
			job.CompletedAt = &completedAt.Time
		}

		jobs = append(jobs, job)
	}

	return jobs, totalCount, nil
}

// UpdateJobStatus updates the status of a job
func (r *Repository) UpdateJobStatus(ctx context.Context, jobID string, status JobStatus, errorMsg string) error {
	query := `
		UPDATE jobs
		SET status = $1,
		    scheduled_at = CASE WHEN $1 = 'scheduled' AND scheduled_at IS NULL THEN NOW() ELSE scheduled_at END,
		    started_at = CASE WHEN $1 = 'running' AND started_at IS NULL THEN NOW() ELSE started_at END,
		    completed_at = CASE WHEN $1 IN ('succeeded', 'failed', 'cancelled') AND completed_at IS NULL THEN NOW() ELSE completed_at END,
		    updated_at = NOW()
		WHERE id = $2
	`

	_, err := r.db.DB.ExecContext(ctx, query, status, jobID)
	if err != nil {
		r.logger.Error("Failed to update job status",
			zap.String("job_id", jobID),
			zap.String("status", string(status)),
			zap.Error(err),
		)
		return errors.Wrap(errors.ErrCodeInternal, "failed to update job status", err)
	}

	r.logger.Info("Job status updated",
		zap.String("job_id", jobID),
		zap.String("status", string(status)),
	)
	return nil
}

// UpdateJobPod updates the pod name for a job
func (r *Repository) UpdateJobPod(ctx context.Context, jobID, podName string) error {
	query := `
		UPDATE jobs
		SET pod_name = $1, updated_at = NOW()
		WHERE id = $2
	`

	_, err := r.db.DB.ExecContext(ctx, query, podName, jobID)
	if err != nil {
		return errors.Wrap(errors.ErrCodeInternal, "failed to update job pod", err)
	}

	return nil
}

// DeleteJob deletes a job
func (r *Repository) DeleteJob(ctx context.Context, jobID string) error {
	query := `DELETE FROM jobs WHERE id = $1`

	result, err := r.db.DB.ExecContext(ctx, query, jobID)
	if err != nil {
		return errors.Wrap(errors.ErrCodeInternal, "failed to delete job", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return errors.NotFound("job")
	}

	r.logger.Info("Job deleted", zap.String("job_id", jobID))
	return nil
}

// GetJobStatistics retrieves job statistics
func (r *Repository) GetJobStatistics(ctx context.Context, tenantID string) (*JobStatistics, error) {
	stats := &JobStatistics{
		JobsByType:   make(map[JobType]int),
		JobsByStatus: make(map[JobStatus]int),
	}

	whereClause := ""
	args := []interface{}{}
	if tenantID != "" {
		whereClause = "WHERE tenant_id = $1"
		args = append(args, tenantID)
	}

	// Total jobs
	query := fmt.Sprintf("SELECT COUNT(*) FROM jobs %s", whereClause)
	err := r.db.DB.QueryRowContext(ctx, query, args...).Scan(&stats.TotalJobs)
	if err != nil {
		return nil, errors.Wrap(errors.ErrCodeInternal, "failed to count jobs", err)
	}

	// Jobs by status
	query = fmt.Sprintf("SELECT status, COUNT(*) FROM jobs %s GROUP BY status", whereClause)
	rows, err := r.db.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var status JobStatus
		var count int
		if err := rows.Scan(&status, &count); err == nil {
			stats.JobsByStatus[status] = count
			switch status {
			case JobStatusRunning:
				stats.RunningJobs = count
			case JobStatusPending:
				stats.PendingJobs = count
			case JobStatusSucceeded:
				stats.SucceededJobs = count
			case JobStatusFailed:
				stats.FailedJobs = count
			}
		}
	}

	// Jobs by type
	query = fmt.Sprintf("SELECT type, COUNT(*) FROM jobs %s GROUP BY type", whereClause)
	rows, err = r.db.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var jobType JobType
		var count int
		if err := rows.Scan(&jobType, &count); err == nil {
			stats.JobsByType[jobType] = count
		}
	}

	// Average duration for completed jobs
	query = fmt.Sprintf(`
		SELECT AVG(EXTRACT(EPOCH FROM (completed_at - started_at)))
		FROM jobs
		%s AND status IN ('succeeded', 'failed') AND started_at IS NOT NULL AND completed_at IS NOT NULL
	`, whereClause)
	var avgDuration sql.NullFloat64
	err = r.db.DB.QueryRowContext(ctx, query, args...).Scan(&avgDuration)
	if err == nil && avgDuration.Valid {
		stats.AvgDuration = avgDuration.Float64
	}

	return stats, nil
}
