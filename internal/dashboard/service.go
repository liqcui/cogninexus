package dashboard

import (
	"context"
	"database/sql"
	"fmt"
)

// Service Dashboard服务实现
type Service struct {
	db *sql.DB
}

// NewService 创建新的Dashboard服务
func NewService(db *sql.DB) *Service {
	return &Service{
		db: db,
	}
}

// GetTotalGPUs 获取GPU总数
func (s *Service) GetTotalGPUs(ctx context.Context) (int, error) {
	var count int
	query := `
		SELECT COALESCE(SUM(gpu_count), 0)
		FROM gpu_nodes
		WHERE status != 'deleted'
	`

	err := s.db.QueryRowContext(ctx, query).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to get total GPUs: %w", err)
	}

	return count, nil
}

// GetAvailableGPUs 获取可用GPU数
func (s *Service) GetAvailableGPUs(ctx context.Context) (int, error) {
	var count int
	query := `
		SELECT COUNT(*)
		FROM gpus
		WHERE status = 'available'
	`

	err := s.db.QueryRowContext(ctx, query).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to get available GPUs: %w", err)
	}

	return count, nil
}

// GetRunningJobsCount 获取运行中的任务数
func (s *Service) GetRunningJobsCount(ctx context.Context) (int, error) {
	var count int
	query := `
		SELECT COUNT(*)
		FROM jobs
		WHERE status IN ('running', 'pending', 'queued')
	`

	err := s.db.QueryRowContext(ctx, query).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to get running jobs count: %w", err)
	}

	return count, nil
}

// GetActiveWorkflowsCount 获取活跃工作流数
func (s *Service) GetActiveWorkflowsCount(ctx context.Context) (int, error) {
	var count int
	query := `
		SELECT COUNT(*)
		FROM workflows
		WHERE status IN ('running', 'pending')
	`

	err := s.db.QueryRowContext(ctx, query).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to get active workflows count: %w", err)
	}

	return count, nil
}
