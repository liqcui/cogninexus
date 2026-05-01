package audit

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"go.uber.org/zap"

	"github.com/liqcui/cogninexus/pkg/logger"
)

// Service handles audit business logic
type Service struct {
	repo   *Repository
	logger *zap.Logger
}

// NewService creates a new audit service
func NewService(db *sql.DB) *Service {
	return &Service{
		repo:   NewRepository(db),
		logger: logger.Get().With(zap.String("component", "audit-service")),
	}
}

// LogAudit creates an audit log entry
func (s *Service) LogAudit(ctx context.Context, log *AuditLog) error {
	return s.repo.CreateAuditLog(ctx, log)
}

// ListAuditLogs lists audit logs
func (s *Service) ListAuditLogs(ctx context.Context, tenantID string, req *ListAuditLogsRequest) ([]*AuditLog, int, error) {
	return s.repo.ListAuditLogs(ctx, tenantID, req)
}

// CreateComplianceRule creates a compliance rule
func (s *Service) CreateComplianceRule(ctx context.Context, tenantID, userID string, req *CreateComplianceRuleRequest) (*ComplianceRule, error) {
	s.logger.Info("Creating compliance rule",
		zap.String("tenant_id", tenantID),
		zap.String("name", req.Name),
	)

	conditionsJSON, _ := json.Marshal(req.Conditions)

	rule := &ComplianceRule{
		TenantID:    tenantID,
		Name:        req.Name,
		Description: req.Description,
		Category:    req.Category,
		Severity:    req.Severity,
		RuleType:    req.RuleType,
		Conditions:  string(conditionsJSON),
		CreatedBy:   userID,
	}

	if err := s.repo.CreateComplianceRule(ctx, rule); err != nil {
		return nil, fmt.Errorf("failed to create compliance rule: %w", err)
	}

	return rule, nil
}

// ListComplianceRules lists compliance rules
func (s *Service) ListComplianceRules(ctx context.Context, tenantID string, req *ListComplianceRulesRequest) ([]*ComplianceRule, int, error) {
	return s.repo.ListComplianceRules(ctx, tenantID, req)
}

// CreateViolation creates a compliance violation
func (s *Service) CreateViolation(ctx context.Context, violation *ComplianceViolation) error {
	s.logger.Warn("Compliance violation detected",
		zap.String("tenant_id", violation.TenantID),
		zap.String("rule_name", violation.RuleName),
		zap.String("severity", violation.Severity),
	)

	return s.repo.CreateViolation(ctx, violation)
}

// ListViolations lists compliance violations
func (s *Service) ListViolations(ctx context.Context, tenantID string, req *ListViolationsRequest) ([]*ComplianceViolation, int, error) {
	return s.repo.ListViolations(ctx, tenantID, req)
}

// GetStatistics retrieves audit statistics
func (s *Service) GetStatistics(ctx context.Context, tenantID string) (*AuditStatistics, error) {
	return s.repo.GetStatistics(ctx, tenantID)
}

// GenerateComplianceReport generates a compliance report
func (s *Service) GenerateComplianceReport(ctx context.Context, tenantID string, req *GenerateReportRequest) (*ComplianceReport, error) {
	s.logger.Info("Generating compliance report",
		zap.String("tenant_id", tenantID),
		zap.Time("start_date", req.StartDate),
		zap.Time("end_date", req.EndDate),
	)

	report := &ComplianceReport{
		TenantID:       tenantID,
		StartDate:      req.StartDate,
		EndDate:        req.EndDate,
		ByCategory:     make(map[string]int),
		BySeverity:     make(map[string]int),
		ViolationTrend: make([]ViolationTrendPoint, 0),
		TopViolations:  make([]ComplianceViolation, 0),
	}

	// Get rules
	rulesReq := &ListComplianceRulesRequest{Limit: 1000}
	rules, _, err := s.repo.ListComplianceRules(ctx, tenantID, rulesReq)
	if err != nil {
		return nil, err
	}

	report.TotalRules = len(rules)
	for _, rule := range rules {
		if rule.IsActive {
			report.ActiveRules++
		}
	}

	// Get violations
	violationsReq := &ListViolationsRequest{
		StartDate: req.StartDate,
		EndDate:   req.EndDate,
		Limit:     1000,
	}
	violations, _, err := s.repo.ListViolations(ctx, tenantID, violationsReq)
	if err != nil {
		return nil, err
	}

	report.TotalViolations = len(violations)

	// Calculate compliance score (100 - violation percentage)
	if report.TotalRules > 0 {
		violationRate := float64(report.TotalViolations) / float64(report.TotalRules)
		report.ComplianceScore = (1 - violationRate) * 100
		if report.ComplianceScore < 0 {
			report.ComplianceScore = 0
		}
	} else {
		report.ComplianceScore = 100
	}

	return report, nil
}
