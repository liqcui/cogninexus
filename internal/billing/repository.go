package billing

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Repository handles billing data persistence
type Repository struct {
	db *sql.DB
}

// NewRepository creates a new billing repository
func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// CreateUsageRecord creates a new usage record
func (r *Repository) CreateUsageRecord(ctx context.Context, record *UsageRecord) error {
	query := `
		INSERT INTO usage_records (
			id, tenant_id, user_id, resource_type, resource_id, resource_name,
			quantity, unit, unit_price, total_cost, start_time, end_time, metadata, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
	`

	record.ID = uuid.New().String()
	record.TotalCost = record.Quantity * record.UnitPrice
	record.CreatedAt = time.Now()

	_, err := r.db.ExecContext(ctx, query,
		record.ID,
		record.TenantID,
		record.UserID,
		record.ResourceType,
		record.ResourceID,
		record.ResourceName,
		record.Quantity,
		record.Unit,
		record.UnitPrice,
		record.TotalCost,
		record.StartTime,
		record.EndTime,
		record.Metadata,
		record.CreatedAt,
	)

	return err
}

// ListUsageRecords lists usage records with filters
func (r *Repository) ListUsageRecords(ctx context.Context, tenantID string, req *ListUsageRecordsRequest) ([]*UsageRecord, int, error) {
	query := `
		SELECT id, tenant_id, user_id, resource_type, resource_id, resource_name,
			   quantity, unit, unit_price, total_cost, start_time, end_time, metadata, created_at
		FROM usage_records
		WHERE tenant_id = $1
	`
	args := []interface{}{tenantID}
	argCount := 1

	if req.ResourceType != "" {
		argCount++
		query += fmt.Sprintf(" AND resource_type = $%d", argCount)
		args = append(args, req.ResourceType)
	}

	if req.ResourceID != "" {
		argCount++
		query += fmt.Sprintf(" AND resource_id = $%d", argCount)
		args = append(args, req.ResourceID)
	}

	if req.UserID != "" {
		argCount++
		query += fmt.Sprintf(" AND user_id = $%d", argCount)
		args = append(args, req.UserID)
	}

	if !req.StartDate.IsZero() {
		argCount++
		query += fmt.Sprintf(" AND start_time >= $%d", argCount)
		args = append(args, req.StartDate)
	}

	if !req.EndDate.IsZero() {
		argCount++
		query += fmt.Sprintf(" AND end_time <= $%d", argCount)
		args = append(args, req.EndDate)
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM usage_records WHERE tenant_id = $1"
	var total int
	err := r.db.QueryRowContext(ctx, countQuery, tenantID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Apply sorting
	sortBy := "created_at"
	if req.SortBy != "" {
		sortBy = req.SortBy
	}
	sortOrder := "DESC"
	if req.SortOrder == "asc" {
		sortOrder = "ASC"
	}
	query += fmt.Sprintf(" ORDER BY %s %s", sortBy, sortOrder)

	// Apply pagination
	if req.Limit > 0 {
		argCount++
		query += fmt.Sprintf(" LIMIT $%d", argCount)
		args = append(args, req.Limit)
	} else {
		query += " LIMIT 100"
	}

	if req.Offset > 0 {
		argCount++
		query += fmt.Sprintf(" OFFSET $%d", argCount)
		args = append(args, req.Offset)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	records := make([]*UsageRecord, 0)
	for rows.Next() {
		record := &UsageRecord{}

		err := rows.Scan(
			&record.ID,
			&record.TenantID,
			&record.UserID,
			&record.ResourceType,
			&record.ResourceID,
			&record.ResourceName,
			&record.Quantity,
			&record.Unit,
			&record.UnitPrice,
			&record.TotalCost,
			&record.StartTime,
			&record.EndTime,
			&record.Metadata,
			&record.CreatedAt,
		)
		if err != nil {
			return nil, 0, err
		}

		records = append(records, record)
	}

	return records, total, rows.Err()
}

// CreateBill creates a new bill
func (r *Repository) CreateBill(ctx context.Context, bill *Bill) error {
	query := `
		INSERT INTO bills (
			id, tenant_id, billing_month, start_date, end_date, total_cost,
			gpu_cost, storage_cost, network_cost, other_cost, status, due_date, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
	`

	bill.ID = uuid.New().String()
	bill.Status = BillStatusPending
	bill.CreatedAt = time.Now()
	bill.UpdatedAt = time.Now()

	_, err := r.db.ExecContext(ctx, query,
		bill.ID,
		bill.TenantID,
		bill.BillingMonth,
		bill.StartDate,
		bill.EndDate,
		bill.TotalCost,
		bill.GPUCost,
		bill.StorageCost,
		bill.NetworkCost,
		bill.OtherCost,
		bill.Status,
		bill.DueDate,
		bill.CreatedAt,
		bill.UpdatedAt,
	)

	return err
}

// GetBill retrieves a bill by ID
func (r *Repository) GetBill(ctx context.Context, id, tenantID string) (*Bill, error) {
	query := `
		SELECT id, tenant_id, billing_month, start_date, end_date, total_cost,
			   gpu_cost, storage_cost, network_cost, other_cost, status, due_date,
			   paid_at, created_at, updated_at
		FROM bills
		WHERE id = $1 AND tenant_id = $2
	`

	bill := &Bill{}
	var paidAt sql.NullTime

	err := r.db.QueryRowContext(ctx, query, id, tenantID).Scan(
		&bill.ID,
		&bill.TenantID,
		&bill.BillingMonth,
		&bill.StartDate,
		&bill.EndDate,
		&bill.TotalCost,
		&bill.GPUCost,
		&bill.StorageCost,
		&bill.NetworkCost,
		&bill.OtherCost,
		&bill.Status,
		&bill.DueDate,
		&paidAt,
		&bill.CreatedAt,
		&bill.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("bill not found")
		}
		return nil, err
	}

	if paidAt.Valid {
		bill.PaidAt = &paidAt.Time
	}

	return bill, nil
}

// ListBills lists bills with filters
func (r *Repository) ListBills(ctx context.Context, tenantID string, req *ListBillsRequest) ([]*Bill, int, error) {
	query := `
		SELECT id, tenant_id, billing_month, start_date, end_date, total_cost,
			   gpu_cost, storage_cost, network_cost, other_cost, status, due_date,
			   paid_at, created_at, updated_at
		FROM bills
		WHERE tenant_id = $1
	`
	args := []interface{}{tenantID}
	argCount := 1

	if req.Status != "" {
		argCount++
		query += fmt.Sprintf(" AND status = $%d", argCount)
		args = append(args, req.Status)
	}

	if req.Year > 0 && req.Month > 0 {
		billingMonth := fmt.Sprintf("%04d-%02d", req.Year, req.Month)
		argCount++
		query += fmt.Sprintf(" AND billing_month = $%d", argCount)
		args = append(args, billingMonth)
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM bills WHERE tenant_id = $1"
	var total int
	err := r.db.QueryRowContext(ctx, countQuery, tenantID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Apply sorting
	sortBy := "billing_month"
	if req.SortBy != "" {
		sortBy = req.SortBy
	}
	sortOrder := "DESC"
	if req.SortOrder == "asc" {
		sortOrder = "ASC"
	}
	query += fmt.Sprintf(" ORDER BY %s %s", sortBy, sortOrder)

	// Apply pagination
	if req.Limit > 0 {
		argCount++
		query += fmt.Sprintf(" LIMIT $%d", argCount)
		args = append(args, req.Limit)
	} else {
		query += " LIMIT 50"
	}

	if req.Offset > 0 {
		argCount++
		query += fmt.Sprintf(" OFFSET $%d", argCount)
		args = append(args, req.Offset)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	bills := make([]*Bill, 0)
	for rows.Next() {
		bill := &Bill{}
		var paidAt sql.NullTime

		err := rows.Scan(
			&bill.ID,
			&bill.TenantID,
			&bill.BillingMonth,
			&bill.StartDate,
			&bill.EndDate,
			&bill.TotalCost,
			&bill.GPUCost,
			&bill.StorageCost,
			&bill.NetworkCost,
			&bill.OtherCost,
			&bill.Status,
			&bill.DueDate,
			&paidAt,
			&bill.CreatedAt,
			&bill.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}

		if paidAt.Valid {
			bill.PaidAt = &paidAt.Time
		}

		bills = append(bills, bill)
	}

	return bills, total, rows.Err()
}

// UpdateBillStatus updates a bill's status
func (r *Repository) UpdateBillStatus(ctx context.Context, id string, status BillStatus, paidAt *time.Time) error {
	query := `
		UPDATE bills
		SET status = $1, paid_at = $2, updated_at = $3
		WHERE id = $4
	`

	_, err := r.db.ExecContext(ctx, query, status, paidAt, time.Now(), id)
	return err
}

// CreatePricingRule creates a new pricing rule
func (r *Repository) CreatePricingRule(ctx context.Context, rule *PricingRule) error {
	query := `
		INSERT INTO pricing_rules (
			id, tenant_id, resource_type, name, description, unit_price, unit,
			currency, conditions, priority, valid_from, valid_until, is_active, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
	`

	rule.ID = uuid.New().String()
	rule.IsActive = true
	rule.CreatedAt = time.Now()
	rule.UpdatedAt = time.Now()

	_, err := r.db.ExecContext(ctx, query,
		rule.ID,
		rule.TenantID,
		rule.ResourceType,
		rule.Name,
		rule.Description,
		rule.UnitPrice,
		rule.Unit,
		rule.Currency,
		rule.Conditions,
		rule.Priority,
		rule.ValidFrom,
		rule.ValidUntil,
		rule.IsActive,
		rule.CreatedAt,
		rule.UpdatedAt,
	)

	return err
}

// GetActivePricingRule gets the active pricing rule for a resource type
func (r *Repository) GetActivePricingRule(ctx context.Context, tenantID string, resourceType ResourceType) (*PricingRule, error) {
	query := `
		SELECT id, tenant_id, resource_type, name, description, unit_price, unit,
			   currency, conditions, priority, valid_from, valid_until, is_active, created_at, updated_at
		FROM pricing_rules
		WHERE (tenant_id = $1 OR tenant_id IS NULL)
		  AND resource_type = $2
		  AND is_active = true
		  AND valid_from <= NOW()
		  AND (valid_until IS NULL OR valid_until > NOW())
		ORDER BY priority DESC, tenant_id NULLS LAST
		LIMIT 1
	`

	rule := &PricingRule{}
	var tenantIDNull sql.NullString
	var validUntil sql.NullTime

	err := r.db.QueryRowContext(ctx, query, tenantID, resourceType).Scan(
		&rule.ID,
		&tenantIDNull,
		&rule.ResourceType,
		&rule.Name,
		&rule.Description,
		&rule.UnitPrice,
		&rule.Unit,
		&rule.Currency,
		&rule.Conditions,
		&rule.Priority,
		&rule.ValidFrom,
		&validUntil,
		&rule.IsActive,
		&rule.CreatedAt,
		&rule.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("no active pricing rule found for resource type: %s", resourceType)
		}
		return nil, err
	}

	if tenantIDNull.Valid {
		rule.TenantID = tenantIDNull.String
	}

	if validUntil.Valid {
		rule.ValidUntil = &validUntil.Time
	}

	return rule, nil
}

// GetBillingStatistics retrieves billing statistics for a tenant
func (r *Repository) GetBillingStatistics(ctx context.Context, tenantID string) (*BillingStatistics, error) {
	stats := &BillingStatistics{
		TenantID:   tenantID,
		CostTrend:  make([]MonthlyCost, 0),
	}

	// Current month cost
	err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(total_cost), 0)
		FROM usage_records
		WHERE tenant_id = $1 AND start_time >= $2
	`, tenantID, time.Now().AddDate(0, 0, -time.Now().Day()+1)).Scan(&stats.CurrentMonthCost)
	if err != nil {
		return nil, err
	}

	// Last month cost
	lastMonthStart := time.Now().AddDate(0, -1, -time.Now().Day()+1)
	lastMonthEnd := time.Now().AddDate(0, 0, -time.Now().Day())
	err = r.db.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(total_cost), 0)
		FROM usage_records
		WHERE tenant_id = $1 AND start_time >= $2 AND start_time < $3
	`, tenantID, lastMonthStart, lastMonthEnd).Scan(&stats.LastMonthCost)
	if err != nil {
		return nil, err
	}

	// Year to date cost
	yearStart := time.Date(time.Now().Year(), 1, 1, 0, 0, 0, 0, time.UTC)
	err = r.db.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(total_cost), 0)
		FROM usage_records
		WHERE tenant_id = $1 AND start_time >= $2
	`, tenantID, yearStart).Scan(&stats.YearToDateCost)
	if err != nil {
		return nil, err
	}

	// Total unpaid bills
	err = r.db.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(total_cost), 0), COUNT(*)
		FROM bills
		WHERE tenant_id = $1 AND status IN ('pending', 'due', 'overdue')
	`, tenantID).Scan(&stats.TotalUnpaid, &stats.UnpaidBillCount)
	if err != nil {
		return nil, err
	}

	// Cost trend (last 12 months)
	rows, err := r.db.QueryContext(ctx, `
		SELECT billing_month, COALESCE(SUM(total_cost), 0) as cost
		FROM bills
		WHERE tenant_id = $1
		  AND billing_month >= TO_CHAR(NOW() - INTERVAL '12 months', 'YYYY-MM')
		GROUP BY billing_month
		ORDER BY billing_month
	`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	totalMonths := 0
	totalCost := 0.0
	for rows.Next() {
		var mc MonthlyCost
		if err := rows.Scan(&mc.Month, &mc.Cost); err != nil {
			return nil, err
		}
		stats.CostTrend = append(stats.CostTrend, mc)
		totalMonths++
		totalCost += mc.Cost
	}

	if totalMonths > 0 {
		stats.AverageMonthlyCost = totalCost / float64(totalMonths)
	}

	return stats, nil
}

// CreateBudget creates a new budget
func (r *Repository) CreateBudget(ctx context.Context, budget *Budget) error {
	query := `
		INSERT INTO budgets (
			id, tenant_id, name, amount, period, start_date, end_date,
			alert_at, current_spent, is_active, created_by, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
	`

	budget.ID = uuid.New().String()
	budget.CurrentSpent = 0
	budget.IsActive = true
	budget.CreatedAt = time.Now()
	budget.UpdatedAt = time.Now()

	_, err := r.db.ExecContext(ctx, query,
		budget.ID,
		budget.TenantID,
		budget.Name,
		budget.Amount,
		budget.Period,
		budget.StartDate,
		budget.EndDate,
		budget.AlertAt,
		budget.CurrentSpent,
		budget.IsActive,
		budget.CreatedBy,
		budget.CreatedAt,
		budget.UpdatedAt,
	)

	return err
}

// ListBudgets lists budgets for a tenant
func (r *Repository) ListBudgets(ctx context.Context, tenantID string) ([]*Budget, error) {
	query := `
		SELECT id, tenant_id, name, amount, period, start_date, end_date,
			   alert_at, current_spent, is_active, created_by, created_at, updated_at
		FROM budgets
		WHERE tenant_id = $1 AND is_active = true
		ORDER BY created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	budgets := make([]*Budget, 0)
	for rows.Next() {
		budget := &Budget{}
		var endDate sql.NullTime

		err := rows.Scan(
			&budget.ID,
			&budget.TenantID,
			&budget.Name,
			&budget.Amount,
			&budget.Period,
			&budget.StartDate,
			&endDate,
			&budget.AlertAt,
			&budget.CurrentSpent,
			&budget.IsActive,
			&budget.CreatedBy,
			&budget.CreatedAt,
			&budget.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		if endDate.Valid {
			budget.EndDate = &endDate.Time
		}

		budgets = append(budgets, budget)
	}

	return budgets, rows.Err()
}
