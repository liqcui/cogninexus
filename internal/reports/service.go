package reports

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"github.com/liqcui/cogninexus/pkg/database"
	"github.com/liqcui/cogninexus/pkg/errors"
)

// Service 报告服务
type Service struct {
	db *database.DB
}

// NewService 创建报告服务
func NewService(db *database.DB) *Service {
	return &Service{
		db: db,
	}
}

// GetStats 获取统计信息
func (s *Service) GetStats(ctx context.Context, tenantID string) (*ReportStats, error) {
	// TODO: 实现基于tenant_id的过滤
	// 当前数据库schema没有tenant_id字段，需要在migration中添加

	stats := &ReportStats{}

	// 总报告数（使用scheduled_reports表）
	totalQuery := `SELECT COUNT(*) FROM scheduled_reports`
	if err := s.db.Get(&stats.TotalReports, totalQuery); err != nil {
		return nil, errors.NewDatabaseError("failed to get total reports", err)
	}

	// 活跃的定时报告数
	activeQuery := `SELECT COUNT(*) FROM scheduled_reports WHERE status = 'active'`
	if err := s.db.Get(&stats.ScheduledReports, activeQuery); err != nil {
		return nil, errors.NewDatabaseError("failed to get scheduled reports", err)
	}

	// TODO: 需要一个report_history表来跟踪报告生成历史
	stats.CompletedReports = 0
	stats.FailedReports = 0

	return stats, nil
}

// ListTemplates 获取模板列表
func (s *Service) ListTemplates(ctx context.Context, req *ListTemplatesRequest) ([]*ReportTemplate, int, error) {
	// TODO: 实现模板管理
	// 当前数据库schema没有report_templates表，需要添加

	return []*ReportTemplate{}, 0, nil
}

// GetTemplate 获取模板详情
func (s *Service) GetTemplate(ctx context.Context, id string) (*ReportTemplate, error) {
	// TODO: 实现
	return nil, errors.NewNotFoundError("template not found")
}

// CreateTemplate 创建模板
func (s *Service) CreateTemplate(ctx context.Context, userID string, req *CreateTemplateRequest) (*ReportTemplate, error) {
	// TODO: 实现
	return nil, errors.NewInternalError("not implemented", nil)
}

// UpdateTemplate 更新模板
func (s *Service) UpdateTemplate(ctx context.Context, id string, req *UpdateTemplateRequest) (*ReportTemplate, error) {
	// TODO: 实现
	return nil, errors.NewInternalError("not implemented", nil)
}

// DeleteTemplate 删除模板
func (s *Service) DeleteTemplate(ctx context.Context, id string) error {
	// TODO: 实现
	return errors.NewInternalError("not implemented", nil)
}

// ListReports 获取报告列表
func (s *Service) ListReports(ctx context.Context, req *ListReportsRequest) ([]*Report, int, error) {
	// TODO: 实现报告历史管理
	return []*Report{}, 0, nil
}

// GetReport 获取报告详情
func (s *Service) GetReport(ctx context.Context, id string) (*Report, error) {
	// TODO: 实现
	return nil, errors.NewNotFoundError("report not found")
}

// GenerateReport 生成报告
func (s *Service) GenerateReport(ctx context.Context, userID string, req *GenerateReportRequest) (string, error) {
	// 创建报告记录
	reportID := uuid.New().String()

	// TODO: 异步生成报告
	// 1. 创建报告记录（status=generating）
	// 2. 启动后台任务生成报告
	// 3. 完成后更新状态和文件URL

	return reportID, nil
}

// DeleteReport 删除报告
func (s *Service) DeleteReport(ctx context.Context, id string) error {
	// TODO: 实现
	return errors.NewInternalError("not implemented", nil)
}

// ListScheduledReports 获取定时报告列表
func (s *Service) ListScheduledReports(ctx context.Context, limit, offset int) ([]*ScheduledReport, int, error) {
	// 获取总数
	var total int
	countQuery := `SELECT COUNT(*) FROM scheduled_reports`
	if err := s.db.Get(&total, countQuery); err != nil {
		return nil, 0, errors.NewDatabaseError("failed to count scheduled reports", err)
	}

	// 获取分页数据
	query := `
		SELECT id, name, template_id, workflow_id, frequency, next_run,
		       recipients, status, created_at, updated_at, last_run
		FROM scheduled_reports
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	var reports []*ScheduledReport
	if err := s.db.Select(&reports, query, limit, offset); err != nil {
		return nil, 0, errors.NewDatabaseError("failed to get scheduled reports", err)
	}

	return reports, total, nil
}

// GetScheduledReport 获取定时报告详情
func (s *Service) GetScheduledReport(ctx context.Context, id string) (*ScheduledReport, error) {
	query := `
		SELECT id, name, template_id, workflow_id, frequency, next_run,
		       recipients, status, created_at, updated_at, last_run
		FROM scheduled_reports
		WHERE id = $1
	`

	var report ScheduledReport
	if err := s.db.Get(&report, query, id); err != nil {
		return nil, errors.NewDatabaseError("failed to get scheduled report", err)
	}

	return &report, nil
}

// CreateScheduledReport 创建定时报告
func (s *Service) CreateScheduledReport(ctx context.Context, req *CreateScheduledReportRequest) (*ScheduledReport, error) {
	report := &ScheduledReport{
		ID:         uuid.New().String(),
		Name:       req.Name,
		TemplateID: req.TemplateID,
		WorkflowID: req.WorkflowID,
		Frequency:  req.Frequency,
		NextRun:    time.Now().Add(24 * time.Hour), // TODO: 根据frequency计算
		Recipients: req.Recipients,
		Status:     "active",
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	query := `
		INSERT INTO scheduled_reports (id, name, template_id, workflow_id, frequency,
		                               next_run, recipients, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`

	_, err := s.db.Exec(query, report.ID, report.Name, report.TemplateID, report.WorkflowID,
		report.Frequency, report.NextRun, report.Recipients, report.Status,
		report.CreatedAt, report.UpdatedAt)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to create scheduled report", err)
	}

	return report, nil
}

// UpdateScheduledReport 更新定时报告
func (s *Service) UpdateScheduledReport(ctx context.Context, id string, req *UpdateScheduledReportRequest) (*ScheduledReport, error) {
	updates := []string{}
	args := []interface{}{}
	argID := 1

	if req.Name != nil {
		updates = append(updates, fmt.Sprintf("name = $%d", argID))
		args = append(args, *req.Name)
		argID++
	}
	if req.TemplateID != nil {
		updates = append(updates, fmt.Sprintf("template_id = $%d", argID))
		args = append(args, *req.TemplateID)
		argID++
	}
	if req.WorkflowID != nil {
		updates = append(updates, fmt.Sprintf("workflow_id = $%d", argID))
		args = append(args, *req.WorkflowID)
		argID++
	}
	if req.Frequency != nil {
		updates = append(updates, fmt.Sprintf("frequency = $%d", argID))
		args = append(args, *req.Frequency)
		argID++
	}
	if req.Recipients != nil {
		updates = append(updates, fmt.Sprintf("recipients = $%d", argID))
		args = append(args, *req.Recipients)
		argID++
	}
	if req.Status != nil {
		updates = append(updates, fmt.Sprintf("status = $%d", argID))
		args = append(args, *req.Status)
		argID++
	}

	if len(updates) == 0 {
		return nil, errors.NewValidationError("no fields to update")
	}

	updates = append(updates, fmt.Sprintf("updated_at = $%d", argID))
	args = append(args, time.Now())
	argID++

	args = append(args, id)

	query := fmt.Sprintf(`
		UPDATE scheduled_reports
		SET %s
		WHERE id = $%d
	`, strings.Join(updates, ", "), argID)

	result, err := s.db.Exec(query, args...)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to update scheduled report", err)
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return nil, errors.NewNotFoundError("scheduled report not found")
	}

	return s.GetScheduledReport(ctx, id)
}

// DeleteScheduledReport 删除定时报告
func (s *Service) DeleteScheduledReport(ctx context.Context, id string) error {
	query := `DELETE FROM scheduled_reports WHERE id = $1`

	result, err := s.db.Exec(query, id)
	if err != nil {
		return errors.NewDatabaseError("failed to delete scheduled report", err)
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return errors.NewNotFoundError("scheduled report not found")
	}

	return nil
}

// GetScheduledReports 获取所有活跃的定时报告（供scheduler使用）
func (s *Service) GetScheduledReports(ctx context.Context) ([]*ScheduledReport, error) {
	query := `
		SELECT id, name, template_id, workflow_id, frequency, next_run,
		       recipients, status, created_at, updated_at, last_run
		FROM scheduled_reports
		WHERE status = 'active'
		ORDER BY next_run
	`

	var reports []*ScheduledReport
	if err := s.db.Select(&reports, query); err != nil {
		return nil, errors.NewDatabaseError("failed to get scheduled reports", err)
	}

	return reports, nil
}

// UpdateScheduledReportStatus 更新定时报告状态（供scheduler使用）
func (s *Service) UpdateScheduledReportStatus(ctx context.Context, reportID string, lastRun, nextRun time.Time) error {
	query := `
		UPDATE scheduled_reports
		SET last_run = $1, next_run = $2, updated_at = $3
		WHERE id = $4
	`

	_, err := s.db.Exec(query, lastRun, nextRun, time.Now(), reportID)
	if err != nil {
		return errors.NewDatabaseError("failed to update scheduled report status", err)
	}

	return nil
}

// CompareReports 对比多个报告
func (s *Service) CompareReports(ctx context.Context, tenantID string, reportIDs []string) (*ReportComparison, error) {
	if len(reportIDs) < 2 {
		return nil, errors.NewValidationError("at least 2 reports required for comparison")
	}

	if len(reportIDs) > 5 {
		return nil, errors.NewValidationError("maximum 5 reports allowed for comparison")
	}

	// 获取所有报告的基本信息
	query := `
		SELECT id, name, format, status, file_size, generated_by, created_at
		FROM reports
		WHERE id = ANY($1) AND tenant_id = $2
		ORDER BY created_at DESC
	`

	var reports []ReportSummary
	if err := s.db.Select(&reports, query, pq.Array(reportIDs), tenantID); err != nil {
		return nil, errors.NewDatabaseError("failed to fetch reports for comparison", err)
	}

	// 验证所有报告都存在
	if len(reports) != len(reportIDs) {
		return nil, errors.NewNotFoundError("one or more reports not found")
	}

	// 构建指标对比
	metrics := []MetricComparison{
		{
			MetricName: "file_size",
			Values:     make(map[string]interface{}),
		},
		{
			MetricName: "format",
			Values:     make(map[string]interface{}),
		},
		{
			MetricName: "status",
			Values:     make(map[string]interface{}),
		},
		{
			MetricName: "generation_time",
			Values:     make(map[string]interface{}),
		},
	}

	var differences []string

	// 填充指标值
	for _, report := range reports {
		metrics[0].Values[report.ID] = report.FileSize
		metrics[1].Values[report.ID] = report.Format
		metrics[2].Values[report.ID] = report.Status
		metrics[3].Values[report.ID] = report.CreatedAt.Format(time.RFC3339)
	}

	// 分析差异
	// 检查文件大小差异
	var sizes []int64
	for _, report := range reports {
		sizes = append(sizes, report.FileSize)
	}
	if hasSignificantVariance(sizes) {
		differences = append(differences, "Significant file size variance detected")
	}

	// 检查格式一致性
	formats := make(map[string]bool)
	for _, report := range reports {
		formats[report.Format] = true
	}
	if len(formats) > 1 {
		differences = append(differences, "Reports have different formats")
	}

	// 检查状态
	statuses := make(map[string]bool)
	for _, report := range reports {
		statuses[report.Status] = true
	}
	if statuses["failed"] {
		differences = append(differences, "One or more reports failed to generate")
	}

	return &ReportComparison{
		Reports:     reports,
		Metrics:     metrics,
		Differences: differences,
	}, nil
}

// hasSignificantVariance 检查数值是否有显著差异
func hasSignificantVariance(values []int64) bool {
	if len(values) < 2 {
		return false
	}

	var sum, min, max int64
	min = values[0]
	max = values[0]

	for _, v := range values {
		sum += v
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
	}

	avg := sum / int64(len(values))
	if avg == 0 {
		return false
	}

	// 如果最大值和最小值的差异超过平均值的50%，认为有显著差异
	variance := float64(max-min) / float64(avg)
	return variance > 0.5
}
