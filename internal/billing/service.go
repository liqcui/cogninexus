package billing

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"go.uber.org/zap"

	"github.com/liqcui/cogninexus/pkg/logger"
)

// Service handles billing business logic
type Service struct {
	repo   *Repository
	logger *zap.Logger
}

// NewService creates a new billing service
func NewService(db *sql.DB) *Service {
	return &Service{
		repo:   NewRepository(db),
		logger: logger.Get().With(zap.String("component", "billing-service")),
	}
}

// RecordUsage records resource usage
func (s *Service) RecordUsage(ctx context.Context, tenantID, userID string, req *CreateUsageRecordRequest) (*UsageRecord, error) {
	s.logger.Info("Recording resource usage",
		zap.String("tenant_id", tenantID),
		zap.String("resource_type", string(req.ResourceType)),
		zap.String("resource_id", req.ResourceID),
	)

	// Get active pricing rule for the resource type
	pricingRule, err := s.repo.GetActivePricingRule(ctx, tenantID, req.ResourceType)
	if err != nil {
		s.logger.Warn("No pricing rule found, using default price",
			zap.String("resource_type", string(req.ResourceType)),
		)
		// Use default pricing if no rule found
		pricingRule = s.getDefaultPricing(req.ResourceType)
	}

	record := &UsageRecord{
		TenantID:     tenantID,
		UserID:       userID,
		ResourceType: req.ResourceType,
		ResourceID:   req.ResourceID,
		ResourceName: req.ResourceName,
		Quantity:     req.Quantity,
		Unit:         req.Unit,
		UnitPrice:    pricingRule.UnitPrice,
		StartTime:    req.StartTime,
		EndTime:      req.EndTime,
		Metadata:     req.Metadata,
	}

	if err := s.repo.CreateUsageRecord(ctx, record); err != nil {
		return nil, fmt.Errorf("failed to create usage record: %w", err)
	}

	return record, nil
}

// getDefaultPricing returns default pricing for a resource type
func (s *Service) getDefaultPricing(resourceType ResourceType) *PricingRule {
	// Default pricing rules
	prices := map[ResourceType]float64{
		ResourceTypeGPU:       1.0,  // $1/hour
		ResourceTypeGPUMemory: 0.01, // $0.01/GB-hour
		ResourceTypeStorage:   0.1,  // $0.1/GB-month
		ResourceTypeCPU:       0.05, // $0.05/core-hour
		ResourceTypeMemory:    0.01, // $0.01/GB-hour
		ResourceTypeNetwork:   0.05, // $0.05/GB
	}

	return &PricingRule{
		ResourceType: resourceType,
		UnitPrice:    prices[resourceType],
		Currency:     "USD",
	}
}

// ListUsageRecords lists usage records
func (s *Service) ListUsageRecords(ctx context.Context, tenantID string, req *ListUsageRecordsRequest) ([]*UsageRecord, int, error) {
	return s.repo.ListUsageRecords(ctx, tenantID, req)
}

// GenerateBill generates a monthly bill
func (s *Service) GenerateBill(ctx context.Context, tenantID string, billingMonth string) (*Bill, error) {
	s.logger.Info("Generating bill",
		zap.String("tenant_id", tenantID),
		zap.String("billing_month", billingMonth),
	)

	// Parse billing month
	startDate, err := time.Parse("2006-01", billingMonth)
	if err != nil {
		return nil, fmt.Errorf("invalid billing month format: %w", err)
	}

	// Calculate end date
	endDate := startDate.AddDate(0, 1, 0).Add(-time.Second)

	// Get usage records for the billing period
	records, _, err := s.repo.ListUsageRecords(ctx, tenantID, &ListUsageRecordsRequest{
		StartDate: startDate,
		EndDate:   endDate,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get usage records: %w", err)
	}

	// Calculate costs by resource type
	var totalCost, gpuCost, storageCost, networkCost, otherCost float64
	costBreakdown := make(map[string]float64)

	for _, record := range records {
		totalCost += record.TotalCost

		switch record.ResourceType {
		case ResourceTypeGPU, ResourceTypeGPUMemory:
			gpuCost += record.TotalCost
		case ResourceTypeStorage:
			storageCost += record.TotalCost
		case ResourceTypeNetwork:
			networkCost += record.TotalCost
		default:
			otherCost += record.TotalCost
		}

		// Track cost by resource
		costBreakdown[record.ResourceID] += record.TotalCost
	}

	// Create bill
	bill := &Bill{
		TenantID:         tenantID,
		BillingMonth:     billingMonth,
		StartDate:        startDate,
		EndDate:          endDate,
		TotalCost:        totalCost,
		GPUCost:          gpuCost,
		StorageCost:      storageCost,
		NetworkCost:      networkCost,
		OtherCost:        otherCost,
		DueDate:          endDate.AddDate(0, 0, 30), // Due 30 days after billing period
		CostBreakdown:    costBreakdown,
		UsageRecordCount: len(records),
	}

	if err := s.repo.CreateBill(ctx, bill); err != nil {
		return nil, fmt.Errorf("failed to create bill: %w", err)
	}

	s.logger.Info("Bill generated successfully",
		zap.String("bill_id", bill.ID),
		zap.Float64("total_cost", totalCost),
	)

	return bill, nil
}

// GetBill retrieves a bill
func (s *Service) GetBill(ctx context.Context, id, tenantID string) (*Bill, error) {
	return s.repo.GetBill(ctx, id, tenantID)
}

// ListBills lists bills
func (s *Service) ListBills(ctx context.Context, tenantID string, req *ListBillsRequest) ([]*Bill, int, error) {
	return s.repo.ListBills(ctx, tenantID, req)
}

// MarkBillAsPaid marks a bill as paid
func (s *Service) MarkBillAsPaid(ctx context.Context, id, tenantID string) error {
	// Verify ownership
	bill, err := s.repo.GetBill(ctx, id, tenantID)
	if err != nil {
		return err
	}

	if bill.TenantID != tenantID {
		return fmt.Errorf("unauthorized")
	}

	now := time.Now()
	return s.repo.UpdateBillStatus(ctx, id, BillStatusPaid, &now)
}

// GetCostReport generates a cost report
func (s *Service) GetCostReport(ctx context.Context, tenantID string, req *GetCostReportRequest) (*CostReport, error) {
	s.logger.Info("Generating cost report",
		zap.String("tenant_id", tenantID),
		zap.Time("start_date", req.StartDate),
		zap.Time("end_date", req.EndDate),
	)

	// Get usage records for the period
	records, _, err := s.repo.ListUsageRecords(ctx, tenantID, &ListUsageRecordsRequest{
		StartDate: req.StartDate,
		EndDate:   req.EndDate,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get usage records: %w", err)
	}

	report := &CostReport{
		TenantID:       tenantID,
		StartDate:      req.StartDate,
		EndDate:        req.EndDate,
		ByResourceType: make(map[ResourceType]float64),
		ByUser:         make(map[string]float64),
		ByProject:      make(map[string]float64),
		DailyCost:      make([]DailyCost, 0),
		TopResources:   make([]ResourceCost, 0),
	}

	// Aggregate costs
	resourceCosts := make(map[string]*ResourceCost)
	dailyCosts := make(map[string]float64)

	for _, record := range records {
		report.TotalCost += record.TotalCost

		// By resource type
		report.ByResourceType[record.ResourceType] += record.TotalCost

		// By user
		report.ByUser[record.UserID] += record.TotalCost

		// By resource
		if rc, exists := resourceCosts[record.ResourceID]; exists {
			rc.Cost += record.TotalCost
			rc.Usage += record.Quantity
		} else {
			resourceCosts[record.ResourceID] = &ResourceCost{
				ResourceID:   record.ResourceID,
				ResourceName: record.ResourceName,
				ResourceType: string(record.ResourceType),
				Cost:         record.TotalCost,
				Usage:        record.Quantity,
			}
		}

		// Daily costs
		day := record.StartTime.Format("2006-01-02")
		dailyCosts[day] += record.TotalCost
	}

	// Convert to arrays
	for _, rc := range resourceCosts {
		report.TopResources = append(report.TopResources, *rc)
	}

	// Sort top resources by cost (simple implementation)
	// In production, you'd want proper sorting

	// Convert daily costs to array
	for day, cost := range dailyCosts {
		date, _ := time.Parse("2006-01-02", day)
		report.DailyCost = append(report.DailyCost, DailyCost{
			Date: date,
			Cost: cost,
		})
	}

	return report, nil
}

// CreatePricingRule creates a new pricing rule
func (s *Service) CreatePricingRule(ctx context.Context, tenantID, userID string, req *CreatePricingRuleRequest) (*PricingRule, error) {
	s.logger.Info("Creating pricing rule",
		zap.String("tenant_id", tenantID),
		zap.String("name", req.Name),
	)

	rule := &PricingRule{
		TenantID:     tenantID,
		ResourceType: req.ResourceType,
		Name:         req.Name,
		Description:  req.Description,
		UnitPrice:    req.UnitPrice,
		Unit:         req.Unit,
		Currency:     req.Currency,
		Conditions:   req.Conditions,
		ValidFrom:    req.ValidFrom,
		ValidUntil:   req.ValidUntil,
	}

	if rule.Currency == "" {
		rule.Currency = "USD"
	}

	if err := s.repo.CreatePricingRule(ctx, rule); err != nil {
		return nil, fmt.Errorf("failed to create pricing rule: %w", err)
	}

	return rule, nil
}

// CreateBudget creates a new budget
func (s *Service) CreateBudget(ctx context.Context, tenantID, userID string, req *CreateBudgetRequest) (*Budget, error) {
	s.logger.Info("Creating budget",
		zap.String("tenant_id", tenantID),
		zap.String("name", req.Name),
		zap.Float64("amount", req.Amount),
	)

	budget := &Budget{
		TenantID:  tenantID,
		Name:      req.Name,
		Amount:    req.Amount,
		Period:    req.Period,
		StartDate: req.StartDate,
		EndDate:   req.EndDate,
		AlertAt:   req.AlertAt,
		CreatedBy: userID,
	}

	if budget.AlertAt == 0 {
		budget.AlertAt = 80.0 // Default to 80%
	}

	if err := s.repo.CreateBudget(ctx, budget); err != nil {
		return nil, fmt.Errorf("failed to create budget: %w", err)
	}

	return budget, nil
}

// ListBudgets lists budgets
func (s *Service) ListBudgets(ctx context.Context, tenantID string) ([]*Budget, error) {
	return s.repo.ListBudgets(ctx, tenantID)
}

// GetBillingStatistics retrieves billing statistics
func (s *Service) GetBillingStatistics(ctx context.Context, tenantID string) (*BillingStatistics, error) {
	return s.repo.GetBillingStatistics(ctx, tenantID)
}

// AutoGenerateBills automatically generates bills for all tenants for the specified month
func (s *Service) AutoGenerateBills(ctx context.Context, billingMonth string) error {
	s.logger.Info("Auto-generating bills for all tenants",
		zap.String("billing_month", billingMonth),
	)

	// TODO: Implement auto-generation for all tenants
	// This would query all tenants and generate bills for each

	return nil
}
