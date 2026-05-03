package scheduler

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/robfig/cron/v3"
)

// ReportScheduler 定时报告调度器
type ReportScheduler struct {
	cron           *cron.Cron
	reportService  ReportService
	emailService   EmailService
	scheduledJobs  map[string]cron.EntryID // reportID -> cronEntryID
}

// ReportService 报告服务接口
type ReportService interface {
	GenerateReport(ctx context.Context, templateID, workflowID string, formats []string) (string, error)
	GetScheduledReports(ctx context.Context) ([]*ScheduledReport, error)
	UpdateScheduledReportStatus(ctx context.Context, reportID string, lastRun, nextRun time.Time) error
}

// EmailService 邮件服务接口
type EmailService interface {
	SendReportEmail(ctx context.Context, recipients []string, reportID, reportName string, attachments []byte) error
}

// ScheduledReport 定时报告
type ScheduledReport struct {
	ID         string
	Name       string
	TemplateID string
	WorkflowID string
	Frequency  string   // cron expression
	Recipients []string
	Status     string
	NextRun    time.Time
}

// NewReportScheduler 创建报告调度器
func NewReportScheduler(reportService ReportService, emailService EmailService) *ReportScheduler {
	return &ReportScheduler{
		cron:          cron.New(cron.WithSeconds()), // 支持秒级精度
		reportService: reportService,
		emailService:  emailService,
		scheduledJobs: make(map[string]cron.EntryID),
	}
}

// Start 启动调度器
func (s *ReportScheduler) Start(ctx context.Context) error {
	// 加载所有活跃的定时报告
	reports, err := s.reportService.GetScheduledReports(ctx)
	if err != nil {
		return fmt.Errorf("failed to load scheduled reports: %w", err)
	}

	// 为每个报告添加定时任务
	for _, report := range reports {
		if report.Status == "active" {
			if err := s.AddScheduledReport(ctx, report); err != nil {
				log.Printf("Failed to schedule report %s: %v", report.ID, err)
				continue
			}
		}
	}

	// 启动cron调度器
	s.cron.Start()
	log.Printf("Report scheduler started with %d active jobs", len(s.scheduledJobs))

	return nil
}

// Stop 停止调度器
func (s *ReportScheduler) Stop() {
	ctx := s.cron.Stop()
	<-ctx.Done()
	log.Println("Report scheduler stopped")
}

// AddScheduledReport 添加定时报告
func (s *ReportScheduler) AddScheduledReport(ctx context.Context, report *ScheduledReport) error {
	// 解析cron表达式
	schedule, err := s.parseCronExpression(report.Frequency)
	if err != nil {
		return fmt.Errorf("invalid cron expression: %w", err)
	}

	// 创建任务函数
	job := func() {
		s.executeReport(context.Background(), report)
	}

	// 添加到cron调度器
	entryID, err := s.cron.AddFunc(schedule, job)
	if err != nil {
		return fmt.Errorf("failed to add cron job: %w", err)
	}

	// 保存任务ID
	s.scheduledJobs[report.ID] = entryID

	log.Printf("Scheduled report %s (%s) with cron expression: %s", report.ID, report.Name, schedule)

	return nil
}

// RemoveScheduledReport 移除定时报告
func (s *ReportScheduler) RemoveScheduledReport(reportID string) {
	if entryID, ok := s.scheduledJobs[reportID]; ok {
		s.cron.Remove(entryID)
		delete(s.scheduledJobs, reportID)
		log.Printf("Removed scheduled report %s", reportID)
	}
}

// UpdateScheduledReport 更新定时报告
func (s *ReportScheduler) UpdateScheduledReport(ctx context.Context, report *ScheduledReport) error {
	// 先移除旧任务
	s.RemoveScheduledReport(report.ID)

	// 如果状态为active，添加新任务
	if report.Status == "active" {
		return s.AddScheduledReport(ctx, report)
	}

	return nil
}

// executeReport 执行报告生成
func (s *ReportScheduler) executeReport(ctx context.Context, report *ScheduledReport) {
	log.Printf("Executing scheduled report: %s (%s)", report.ID, report.Name)

	startTime := time.Now()

	// 生成报告
	reportID, err := s.reportService.GenerateReport(
		ctx,
		report.TemplateID,
		report.WorkflowID,
		[]string{"PDF", "HTML"}, // 默认生成PDF和HTML格式
	)
	if err != nil {
		log.Printf("Failed to generate report %s: %v", report.ID, err)
		return
	}

	// 发送邮件通知
	if len(report.Recipients) > 0 {
		// TODO: 获取报告文件内容
		err = s.emailService.SendReportEmail(
			ctx,
			report.Recipients,
			reportID,
			report.Name,
			nil, // attachments
		)
		if err != nil {
			log.Printf("Failed to send report email for %s: %v", report.ID, err)
		}
	}

	// 更新下次运行时间
	nextRun := s.calculateNextRun(report.Frequency, time.Now())
	err = s.reportService.UpdateScheduledReportStatus(
		ctx,
		report.ID,
		startTime,
		nextRun,
	)
	if err != nil {
		log.Printf("Failed to update scheduled report status for %s: %v", report.ID, err)
	}

	duration := time.Since(startTime)
	log.Printf("Report %s executed successfully in %v", report.ID, duration)
}

// parseCronExpression 解析cron表达式或人类可读的频率描述
func (s *ReportScheduler) parseCronExpression(frequency string) (string, error) {
	// 如果已经是cron表达式，直接返回
	if isCronExpression(frequency) {
		return frequency, nil
	}

	// 转换人类可读的频率为cron表达式
	switch frequency {
	case "每天 09:00", "daily 09:00":
		return "0 0 9 * * *", nil
	case "每周一 09:00", "weekly monday 09:00":
		return "0 0 9 * * 1", nil
	case "每月1日 10:00", "monthly 1st 10:00":
		return "0 0 10 1 * *", nil
	default:
		return "", fmt.Errorf("unsupported frequency format: %s", frequency)
	}
}

// isCronExpression 判断是否为cron表达式
func isCronExpression(s string) bool {
	// 简单检查：cron表达式通常有5-6个字段，用空格分隔
	fields := len(splitCronFields(s))
	return fields >= 5 && fields <= 7
}

// splitCronFields 分割cron表达式字段
func splitCronFields(s string) []string {
	var fields []string
	field := ""
	for _, r := range s {
		if r == ' ' || r == '\t' {
			if field != "" {
				fields = append(fields, field)
				field = ""
			}
		} else {
			field += string(r)
		}
	}
	if field != "" {
		fields = append(fields, field)
	}
	return fields
}

// calculateNextRun 计算下次运行时间
func (s *ReportScheduler) calculateNextRun(frequency string, from time.Time) time.Time {
	schedule, err := s.parseCronExpression(frequency)
	if err != nil {
		return from.Add(24 * time.Hour) // 默认24小时后
	}

	parser := cron.NewParser(cron.Second | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Descriptor)
	sched, err := parser.Parse(schedule)
	if err != nil {
		return from.Add(24 * time.Hour)
	}

	return sched.Next(from)
}

// GetActiveJobsCount 获取活跃任务数量
func (s *ReportScheduler) GetActiveJobsCount() int {
	return len(s.scheduledJobs)
}

// GetJobStatus 获取任务状态
func (s *ReportScheduler) GetJobStatus(reportID string) (bool, time.Time) {
	entryID, exists := s.scheduledJobs[reportID]
	if !exists {
		return false, time.Time{}
	}

	entry := s.cron.Entry(entryID)
	return true, entry.Next
}
