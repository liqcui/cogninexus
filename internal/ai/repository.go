package ai

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Repository handles AI gateway data persistence
type Repository struct {
	db *sql.DB
}

// NewRepository creates a new AI gateway repository
func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// CreateModel creates a new model configuration
func (r *Repository) CreateModel(ctx context.Context, model *Model) error {
	query := `
		INSERT INTO ai_models (
			id, tenant_id, name, provider, model_id, description, capabilities,
			endpoint, api_key, max_tokens, temperature, is_active, config, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
	`

	model.ID = uuid.New().String()
	model.CreatedAt = time.Now()
	model.UpdatedAt = time.Now()

	capabilitiesJSON, _ := json.Marshal(model.Capabilities)

	_, err := r.db.ExecContext(ctx, query,
		model.ID,
		model.TenantID,
		model.Name,
		model.Provider,
		model.ModelID,
		model.Description,
		capabilitiesJSON,
		model.Endpoint,
		model.APIKey,
		model.MaxTokens,
		model.Temperature,
		model.IsActive,
		model.Config,
		model.CreatedAt,
		model.UpdatedAt,
	)

	return err
}

// GetModel retrieves a model by ID
func (r *Repository) GetModel(ctx context.Context, id, tenantID string) (*Model, error) {
	query := `
		SELECT id, tenant_id, name, provider, model_id, description, capabilities,
		       endpoint, api_key, max_tokens, temperature, is_active, config, created_at, updated_at
		FROM ai_models
		WHERE id = $1 AND tenant_id = $2
	`

	model := &Model{}
	var capabilitiesJSON []byte

	err := r.db.QueryRowContext(ctx, query, id, tenantID).Scan(
		&model.ID,
		&model.TenantID,
		&model.Name,
		&model.Provider,
		&model.ModelID,
		&model.Description,
		&capabilitiesJSON,
		&model.Endpoint,
		&model.APIKey,
		&model.MaxTokens,
		&model.Temperature,
		&model.IsActive,
		&model.Config,
		&model.CreatedAt,
		&model.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("model not found")
		}
		return nil, err
	}

	json.Unmarshal(capabilitiesJSON, &model.Capabilities)

	return model, nil
}

// ListModels lists models with filters
func (r *Repository) ListModels(ctx context.Context, tenantID string, req *ListModelsRequest) ([]*Model, int, error) {
	query := `
		SELECT id, tenant_id, name, provider, model_id, description, capabilities,
		       endpoint, max_tokens, temperature, is_active, created_at, updated_at
		FROM ai_models
		WHERE tenant_id = $1
	`
	args := []interface{}{tenantID}
	argCount := 1

	if req.Provider != "" {
		argCount++
		query += fmt.Sprintf(" AND provider = $%d", argCount)
		args = append(args, req.Provider)
	}

	if req.IsActive != nil {
		argCount++
		query += fmt.Sprintf(" AND is_active = $%d", argCount)
		args = append(args, *req.IsActive)
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM ai_models WHERE tenant_id = $1"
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

	models := make([]*Model, 0)
	for rows.Next() {
		model := &Model{}
		var capabilitiesJSON []byte

		err := rows.Scan(
			&model.ID,
			&model.TenantID,
			&model.Name,
			&model.Provider,
			&model.ModelID,
			&model.Description,
			&capabilitiesJSON,
			&model.Endpoint,
			&model.MaxTokens,
			&model.Temperature,
			&model.IsActive,
			&model.CreatedAt,
			&model.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}

		json.Unmarshal(capabilitiesJSON, &model.Capabilities)
		models = append(models, model)
	}

	return models, total, rows.Err()
}

// UpdateModel updates a model
func (r *Repository) UpdateModel(ctx context.Context, id, tenantID string, updates map[string]interface{}) error {
	query := `
		UPDATE ai_models
		SET name = COALESCE($1, name),
		    description = COALESCE($2, description),
		    endpoint = COALESCE($3, endpoint),
		    api_key = COALESCE($4, api_key),
		    max_tokens = COALESCE($5, max_tokens),
		    temperature = COALESCE($6, temperature),
		    is_active = COALESCE($7, is_active),
		    updated_at = $8
		WHERE id = $9 AND tenant_id = $10
	`

	_, err := r.db.ExecContext(ctx, query,
		updates["name"],
		updates["description"],
		updates["endpoint"],
		updates["api_key"],
		updates["max_tokens"],
		updates["temperature"],
		updates["is_active"],
		time.Now(),
		id,
		tenantID,
	)

	return err
}

// DeleteModel deletes a model
func (r *Repository) DeleteModel(ctx context.Context, id, tenantID string) error {
	query := "DELETE FROM ai_models WHERE id = $1 AND tenant_id = $2"
	_, err := r.db.ExecContext(ctx, query, id, tenantID)
	return err
}

// CreateRequestLog creates a request log
func (r *Repository) CreateRequestLog(ctx context.Context, log *RequestLog) error {
	query := `
		INSERT INTO ai_request_logs (
			id, tenant_id, user_id, model_id, provider, request_type,
			prompt_tokens, completion_tokens, total_tokens, cost,
			duration, status, error_message, metadata, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
	`

	log.ID = uuid.New().String()
	log.CreatedAt = time.Now()

	_, err := r.db.ExecContext(ctx, query,
		log.ID,
		log.TenantID,
		log.UserID,
		log.ModelID,
		log.Provider,
		log.RequestType,
		log.PromptTokens,
		log.CompletionTokens,
		log.TotalTokens,
		log.Cost,
		log.Duration,
		log.Status,
		log.ErrorMessage,
		log.Metadata,
		log.CreatedAt,
	)

	return err
}

// ListRequestLogs lists request logs with filters
func (r *Repository) ListRequestLogs(ctx context.Context, tenantID string, req *ListRequestLogsRequest) ([]*RequestLog, int, error) {
	query := `
		SELECT id, tenant_id, user_id, model_id, provider, request_type,
		       prompt_tokens, completion_tokens, total_tokens, cost,
		       duration, status, error_message, created_at
		FROM ai_request_logs
		WHERE tenant_id = $1
	`
	args := []interface{}{tenantID}
	argCount := 1

	if req.ModelID != "" {
		argCount++
		query += fmt.Sprintf(" AND model_id = $%d", argCount)
		args = append(args, req.ModelID)
	}

	if req.Provider != "" {
		argCount++
		query += fmt.Sprintf(" AND provider = $%d", argCount)
		args = append(args, req.Provider)
	}

	if req.RequestType != "" {
		argCount++
		query += fmt.Sprintf(" AND request_type = $%d", argCount)
		args = append(args, req.RequestType)
	}

	if req.Status != "" {
		argCount++
		query += fmt.Sprintf(" AND status = $%d", argCount)
		args = append(args, req.Status)
	}

	if !req.StartDate.IsZero() {
		argCount++
		query += fmt.Sprintf(" AND created_at >= $%d", argCount)
		args = append(args, req.StartDate)
	}

	if !req.EndDate.IsZero() {
		argCount++
		query += fmt.Sprintf(" AND created_at <= $%d", argCount)
		args = append(args, req.EndDate)
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM ai_request_logs WHERE tenant_id = $1"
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

	logs := make([]*RequestLog, 0)
	for rows.Next() {
		log := &RequestLog{}

		err := rows.Scan(
			&log.ID,
			&log.TenantID,
			&log.UserID,
			&log.ModelID,
			&log.Provider,
			&log.RequestType,
			&log.PromptTokens,
			&log.CompletionTokens,
			&log.TotalTokens,
			&log.Cost,
			&log.Duration,
			&log.Status,
			&log.ErrorMessage,
			&log.CreatedAt,
		)
		if err != nil {
			return nil, 0, err
		}

		logs = append(logs, log)
	}

	return logs, total, rows.Err()
}

// CreateTokenQuota creates a token quota
func (r *Repository) CreateTokenQuota(ctx context.Context, quota *TokenQuota) error {
	query := `
		INSERT INTO ai_token_quotas (
			id, tenant_id, model_id, monthly_limit, current_usage, reset_at, is_active, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`

	quota.ID = uuid.New().String()
	quota.CurrentUsage = 0
	quota.ResetAt = getNextMonthStart()
	quota.IsActive = true
	quota.CreatedAt = time.Now()
	quota.UpdatedAt = time.Now()

	_, err := r.db.ExecContext(ctx, query,
		quota.ID,
		quota.TenantID,
		quota.ModelID,
		quota.MonthlyLimit,
		quota.CurrentUsage,
		quota.ResetAt,
		quota.IsActive,
		quota.CreatedAt,
		quota.UpdatedAt,
	)

	return err
}

// GetTokenQuota retrieves a token quota
func (r *Repository) GetTokenQuota(ctx context.Context, tenantID, modelID string) (*TokenQuota, error) {
	query := `
		SELECT id, tenant_id, model_id, monthly_limit, current_usage, reset_at, is_active, created_at, updated_at
		FROM ai_token_quotas
		WHERE tenant_id = $1 AND model_id = $2 AND is_active = true
	`

	quota := &TokenQuota{}
	err := r.db.QueryRowContext(ctx, query, tenantID, modelID).Scan(
		&quota.ID,
		&quota.TenantID,
		&quota.ModelID,
		&quota.MonthlyLimit,
		&quota.CurrentUsage,
		&quota.ResetAt,
		&quota.IsActive,
		&quota.CreatedAt,
		&quota.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // No quota set
		}
		return nil, err
	}

	return quota, nil
}

// UpdateTokenUsage updates the current usage of a quota
func (r *Repository) UpdateTokenUsage(ctx context.Context, tenantID, modelID string, tokens int64) error {
	// Check if quota needs reset
	quota, err := r.GetTokenQuota(ctx, tenantID, modelID)
	if err != nil {
		return err
	}

	if quota == nil {
		return nil // No quota to update
	}

	// Reset if past reset date
	if time.Now().After(quota.ResetAt) {
		query := `
			UPDATE ai_token_quotas
			SET current_usage = $1, reset_at = $2, updated_at = $3
			WHERE tenant_id = $4 AND model_id = $5
		`
		_, err := r.db.ExecContext(ctx, query, tokens, getNextMonthStart(), time.Now(), tenantID, modelID)
		return err
	}

	// Increment usage
	query := `
		UPDATE ai_token_quotas
		SET current_usage = current_usage + $1, updated_at = $2
		WHERE tenant_id = $3 AND model_id = $4
	`

	_, err = r.db.ExecContext(ctx, query, tokens, time.Now(), tenantID, modelID)
	return err
}

// ListTokenQuotas lists all quotas for a tenant
func (r *Repository) ListTokenQuotas(ctx context.Context, tenantID string) ([]*TokenQuota, error) {
	query := `
		SELECT id, tenant_id, model_id, monthly_limit, current_usage, reset_at, is_active, created_at, updated_at
		FROM ai_token_quotas
		WHERE tenant_id = $1 AND is_active = true
		ORDER BY created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	quotas := make([]*TokenQuota, 0)
	for rows.Next() {
		quota := &TokenQuota{}
		err := rows.Scan(
			&quota.ID,
			&quota.TenantID,
			&quota.ModelID,
			&quota.MonthlyLimit,
			&quota.CurrentUsage,
			&quota.ResetAt,
			&quota.IsActive,
			&quota.CreatedAt,
			&quota.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		quotas = append(quotas, quota)
	}

	return quotas, rows.Err()
}

// GetUsageStatistics retrieves usage statistics for a tenant
func (r *Repository) GetUsageStatistics(ctx context.Context, tenantID string) (*UsageStatistics, error) {
	stats := &UsageStatistics{
		TenantID:      tenantID,
		ByModel:       make(map[string]int64),
		ByProvider:    make(map[string]int64),
		ByRequestType: make(map[string]int64),
	}

	// Total requests and tokens
	err := r.db.QueryRowContext(ctx, `
		SELECT
			COALESCE(COUNT(*), 0),
			COALESCE(SUM(total_tokens), 0),
			COALESCE(SUM(cost), 0)
		FROM ai_request_logs
		WHERE tenant_id = $1
	`, tenantID).Scan(&stats.TotalRequests, &stats.TotalTokens, &stats.TotalCost)
	if err != nil {
		return nil, err
	}

	// By model
	rows, err := r.db.QueryContext(ctx, `
		SELECT model_id, SUM(total_tokens)
		FROM ai_request_logs
		WHERE tenant_id = $1
		GROUP BY model_id
	`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var modelID string
		var tokens int64
		if err := rows.Scan(&modelID, &tokens); err != nil {
			return nil, err
		}
		stats.ByModel[modelID] = tokens
	}

	// Average latency and error rate
	err = r.db.QueryRowContext(ctx, `
		SELECT
			COALESCE(AVG(duration), 0),
			COALESCE(SUM(CASE WHEN status = 'error' THEN 1 ELSE 0 END) * 100.0 / COUNT(*), 0)
		FROM ai_request_logs
		WHERE tenant_id = $1
	`, tenantID).Scan(&stats.AverageLatency, &stats.ErrorRate)
	if err != nil {
		return nil, err
	}

	return stats, nil
}

// Helper function to get next month start
func getNextMonthStart() time.Time {
	now := time.Now()
	year, month, _ := now.Date()
	return time.Date(year, month+1, 1, 0, 0, 0, 0, time.UTC)
}
