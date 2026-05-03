package billing

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/liqcui/cogninexus/pkg/database"
	"github.com/liqcui/cogninexus/pkg/errors"
)

// DashboardService 计费仪表盘服务
type DashboardService struct {
	db *database.DB
}

// NewDashboardService 创建仪表盘服务
func NewDashboardService(db *database.DB) *DashboardService {
	return &DashboardService{
		db: db,
	}
}

// GetStats 获取计费统计
func (s *DashboardService) GetStats(ctx context.Context, tenantID string) (*DashboardStats, error) {
	currentMonth := time.Now().Format("2006-01")
	lastMonth := time.Now().AddDate(0, -1, 0).Format("2006-01")

	// 获取当月总成本
	var monthlyTotal float64
	monthQuery := `
		SELECT COALESCE(SUM(cost), 0)
		FROM billing_resources
		WHERE tenant_id = $1 AND billing_period = $2
	`
	if err := s.db.Get(&monthlyTotal, monthQuery, tenantID, currentMonth); err != nil {
		return nil, errors.NewDatabaseError("failed to get monthly total", err)
	}

	// 获取每日平均
	var dailyAverage float64
	avgQuery := `
		SELECT COALESCE(AVG(daily_cost), 0)
		FROM (
			SELECT DATE(created_at) as date, SUM(cost) as daily_cost
			FROM billing_resources
			WHERE tenant_id = $1 AND billing_period = $2
			GROUP BY DATE(created_at)
		) daily
	`
	if err := s.db.Get(&dailyAverage, avgQuery, tenantID, currentMonth); err != nil {
		return nil, errors.NewDatabaseError("failed to get daily average", err)
	}

	// 获取活跃资源数
	var activeResources int
	resourceQuery := `
		SELECT COUNT(DISTINCT resource_name)
		FROM billing_resources
		WHERE tenant_id = $1 AND billing_period = $2
	`
	if err := s.db.Get(&activeResources, resourceQuery, tenantID, currentMonth); err != nil {
		return nil, errors.NewDatabaseError("failed to get active resources", err)
	}

	// 计算趋势
	var lastMonthTotal float64
	if err := s.db.Get(&lastMonthTotal, monthQuery, tenantID, lastMonth); err != nil {
		lastMonthTotal = 0
	}

	trend := "stable"
	if monthlyTotal > lastMonthTotal*1.1 {
		trend = "up"
	} else if monthlyTotal < lastMonthTotal*0.9 {
		trend = "down"
	}

	return &DashboardStats{
		MonthlyTotal:    monthlyTotal,
		DailyAverage:    dailyAverage,
		ActiveResources: activeResources,
		CostTrend:       trend,
	}, nil
}

// GetTrend 获取计费趋势
func (s *DashboardService) GetTrend(ctx context.Context, tenantID string, months int) ([]TrendPoint, error) {
	query := `
		SELECT billing_period as month, SUM(cost) as cost
		FROM billing_resources
		WHERE tenant_id = $1
		GROUP BY billing_period
		ORDER BY billing_period DESC
		LIMIT $2
	`

	var points []TrendPoint
	if err := s.db.Select(&points, query, tenantID, months); err != nil {
		return nil, errors.NewDatabaseError("failed to get billing trend", err)
	}

	// 反转顺序，使其按时间升序
	for i, j := 0, len(points)-1; i < j; i, j = i+1, j-1 {
		points[i], points[j] = points[j], points[i]
	}

	return points, nil
}

// GetResources 获取资源列表
func (s *DashboardService) GetResources(ctx context.Context, tenantID string, limit, offset int) ([]*DashboardResource, int, error) {
	// 获取总数
	var total int
	countQuery := `
		SELECT COUNT(*)
		FROM billing_resources
		WHERE tenant_id = $1
	`
	if err := s.db.Get(&total, countQuery, tenantID); err != nil {
		return nil, 0, errors.NewDatabaseError("failed to count resources", err)
	}

	// 获取分页数据
	query := `
		SELECT id, tenant_id, resource_type, resource_name, usage_amount,
		       cost, billing_period, created_at
		FROM billing_resources
		WHERE tenant_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	var resources []*DashboardResource
	if err := s.db.Select(&resources, query, tenantID, limit, offset); err != nil {
		return nil, 0, errors.NewDatabaseError("failed to get resources", err)
	}

	return resources, total, nil
}

// GetOptimizationSuggestions 获取优化建议
func (s *DashboardService) GetOptimizationSuggestions(ctx context.Context, tenantID string) ([]*OptimizationSuggestion, error) {
	query := `
		SELECT id, tenant_id, suggestion_type, title, description, impact,
		       potential_saving, status, created_at, applied_at
		FROM optimization_suggestions
		WHERE tenant_id = $1 AND status = 'active'
		ORDER BY potential_saving DESC
	`

	var suggestions []*OptimizationSuggestion
	if err := s.db.Select(&suggestions, query, tenantID); err != nil {
		return nil, errors.NewDatabaseError("failed to get optimization suggestions", err)
	}

	return suggestions, nil
}

// ApplyOptimization 应用优化建议
func (s *DashboardService) ApplyOptimization(ctx context.Context, tenantID string, req *ApplyOptimizationRequest) error {
	status := "applied"
	if req.Action == "dismiss" {
		status = "dismissed"
	}

	query := `
		UPDATE optimization_suggestions
		SET status = $1, applied_at = $2
		WHERE id = $3 AND tenant_id = $4 AND status = 'active'
	`

	result, err := s.db.Exec(query, status, time.Now(), req.SuggestionID, tenantID)
	if err != nil {
		return errors.NewDatabaseError("failed to apply optimization", err)
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return errors.NewNotFoundError("optimization suggestion not found or already applied")
	}

	return nil
}

// ExportBillingData 导出计费数据
func (s *DashboardService) ExportBillingData(ctx context.Context, tenantID string, req *ExportRequest) ([]byte, string, string, error) {
	// 获取数据
	query := `
		SELECT id, resource_type, resource_name, usage_amount, cost, billing_period, created_at
		FROM billing_resources
		WHERE tenant_id = $1 AND billing_period >= $2 AND billing_period <= $3
		ORDER BY billing_period, created_at
	`

	var resources []*DashboardResource
	if err := s.db.Select(&resources, query, tenantID, req.StartPeriod, req.EndPeriod); err != nil {
		return nil, "", "", errors.NewDatabaseError("failed to get billing data", err)
	}

	switch req.Format {
	case "csv":
		return s.exportToCSV(resources)
	case "json":
		return s.exportToJSON(resources)
	default:
		return nil, "", "", errors.NewValidationError("invalid export format")
	}
}

func (s *DashboardService) exportToCSV(resources []*DashboardResource) ([]byte, string, string, error) {
	var buf strings.Builder
	writer := csv.NewWriter(&buf)

	// 写入表头
	headers := []string{"ID", "Resource Type", "Resource Name", "Usage Amount", "Cost", "Billing Period", "Created At"}
	if err := writer.Write(headers); err != nil {
		return nil, "", "", errors.NewInternalError("failed to write CSV header", err)
	}

	// 写入数据
	for _, r := range resources {
		row := []string{
			fmt.Sprintf("%d", r.ID),
			r.ResourceType,
			r.ResourceName,
			r.UsageAmount,
			fmt.Sprintf("%.2f", r.Cost),
			r.BillingPeriod,
			r.CreatedAt.Format(time.RFC3339),
		}
		if err := writer.Write(row); err != nil {
			return nil, "", "", errors.NewInternalError("failed to write CSV row", err)
		}
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, "", "", errors.NewInternalError("failed to flush CSV writer", err)
	}

	filename := fmt.Sprintf("billing_data_%s.csv", time.Now().Format("20060102_150405"))
	return []byte(buf.String()), "text/csv", filename, nil
}

func (s *DashboardService) exportToJSON(resources []*DashboardResource) ([]byte, string, string, error) {
	data, err := json.MarshalIndent(resources, "", "  ")
	if err != nil {
		return nil, "", "", errors.NewInternalError("failed to marshal JSON", err)
	}

	filename := fmt.Sprintf("billing_data_%s.json", time.Now().Format("20060102_150405"))
	return data, "application/json", filename, nil
}
