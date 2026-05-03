package aigateway

import (
	"context"
	"time"

	"github.com/liqcui/cogninexus/pkg/database"
	"github.com/liqcui/cogninexus/pkg/errors"
)

// Service AI网关服务
type Service struct {
	db *database.DB
}

// NewService 创建AI网关服务
func NewService(db *database.DB) *Service {
	return &Service{
		db: db,
	}
}

// GetStats 获取AI洞察统计
func (s *Service) GetStats(ctx context.Context) (*AIInsightsStats, error) {
	// 获取总调用次数
	var totalCalls int
	callQuery := `SELECT COALESCE(SUM(call_count), 0) FROM ai_model_stats`
	if err := s.db.Get(&totalCalls, callQuery); err != nil {
		return nil, errors.NewDatabaseError("failed to get total calls", err)
	}

	// 获取平均延迟
	var avgLatency float64
	latencyQuery := `
		SELECT COALESCE(AVG(avg_latency), 0)
		FROM ai_model_stats
		WHERE status = 'active'
	`
	if err := s.db.Get(&avgLatency, latencyQuery); err != nil {
		return nil, errors.NewDatabaseError("failed to get average latency", err)
	}

	// 获取错误率（基于错误分析表）
	var errorCount int
	errorQuery := `SELECT COALESCE(SUM(error_count), 0) FROM ai_error_analysis`
	if err := s.db.Get(&errorCount, errorQuery); err != nil {
		return nil, errors.NewDatabaseError("failed to get error count", err)
	}

	errorRate := 0.0
	if totalCalls > 0 {
		errorRate = (float64(errorCount) / float64(totalCalls)) * 100
	}

	return &AIInsightsStats{
		TotalCalls:  totalCalls,
		AvgLatency:  int(avgLatency),
		ErrorRate:   errorRate,
		CostSavings: 0, // TODO: 计算成本节省
	}, nil
}

// GetModelStats 获取模型统计列表
func (s *Service) GetModelStats(ctx context.Context) ([]*AIModelStat, error) {
	query := `
		SELECT id, model_name, provider, call_count, avg_latency,
		       availability, status, last_updated
		FROM ai_model_stats
		ORDER BY call_count DESC
	`

	var stats []*AIModelStat
	if err := s.db.Select(&stats, query); err != nil {
		return nil, errors.NewDatabaseError("failed to get model stats", err)
	}

	return stats, nil
}

// GetPopularPrompts 获取热门提示词
func (s *Service) GetPopularPrompts(ctx context.Context, limit int) ([]*PopularPrompt, error) {
	query := `
		SELECT id, prompt_template, category, usage_count,
		       avg_tokens, success_rate, last_used
		FROM popular_prompts
		ORDER BY usage_count DESC
		LIMIT $1
	`

	var prompts []*PopularPrompt
	if err := s.db.Select(&prompts, query, limit); err != nil {
		return nil, errors.NewDatabaseError("failed to get popular prompts", err)
	}

	return prompts, nil
}

// GetErrors 获取错误分析
func (s *Service) GetErrors(ctx context.Context) ([]*AIError, error) {
	query := `
		SELECT id, error_type, error_count, solution, last_occurred
		FROM ai_error_analysis
		ORDER BY error_count DESC
	`

	var aiErrors []*AIError
	if err := s.db.Select(&aiErrors, query); err != nil {
		return nil, errors.NewDatabaseError("failed to get AI errors", err)
	}

	return aiErrors, nil
}

// GetModelUsageTrend 获取模型使用趋势
func (s *Service) GetModelUsageTrend(ctx context.Context, days int) ([]ModelUsageTrend, error) {
	// TODO: 实现实际的趋势查询
	// 这需要一个时间序列表来存储每日的模型调用数据
	// 这里返回模拟数据
	return []ModelUsageTrend{}, nil
}

// UpdateModelStats 更新模型统计
func (s *Service) UpdateModelStats(ctx context.Context, req *UpdateModelStatsRequest) error {
	query := `
		INSERT INTO ai_model_stats (model_name, provider, call_count, avg_latency, availability, last_updated)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (model_name, provider)
		DO UPDATE SET
			call_count = ai_model_stats.call_count + EXCLUDED.call_count,
			avg_latency = EXCLUDED.avg_latency,
			availability = EXCLUDED.availability,
			last_updated = EXCLUDED.last_updated
	`

	_, err := s.db.Exec(query, req.ModelName, req.Provider, req.CallCount,
		req.AvgLatency, req.Availability, time.Now())
	if err != nil {
		return errors.NewDatabaseError("failed to update model stats", err)
	}

	return nil
}

// RecordPromptUsage 记录提示词使用
func (s *Service) RecordPromptUsage(ctx context.Context, req *RecordPromptUsageRequest) error {
	// 检查提示词是否已存在
	var existingID int
	checkQuery := `SELECT id FROM popular_prompts WHERE prompt_template = $1`
	err := s.db.Get(&existingID, checkQuery, req.PromptTemplate)

	if err != nil {
		// 不存在，插入新记录
		insertQuery := `
			INSERT INTO popular_prompts (prompt_template, category, usage_count, avg_tokens, success_rate, last_used)
			VALUES ($1, $2, 1, $3, $4, $5)
		`
		successRate := 100.0
		if !req.Success {
			successRate = 0.0
		}
		_, err = s.db.Exec(insertQuery, req.PromptTemplate, req.Category, req.TokenCount, successRate, time.Now())
		if err != nil {
			return errors.NewDatabaseError("failed to insert prompt usage", err)
		}
	} else {
		// 存在，更新统计
		updateQuery := `
			UPDATE popular_prompts
			SET usage_count = usage_count + 1,
			    avg_tokens = (avg_tokens * usage_count + $1) / (usage_count + 1),
			    success_rate = (success_rate * usage_count + $2) / (usage_count + 1),
			    last_used = $3
			WHERE id = $4
		`
		successValue := 100.0
		if !req.Success {
			successValue = 0.0
		}
		_, err = s.db.Exec(updateQuery, req.TokenCount, successValue, time.Now(), existingID)
		if err != nil {
			return errors.NewDatabaseError("failed to update prompt usage", err)
		}
	}

	return nil
}

// RecordError 记录错误
func (s *Service) RecordError(ctx context.Context, req *RecordErrorRequest) error {
	query := `
		INSERT INTO ai_error_analysis (error_type, error_count, solution, last_occurred)
		VALUES ($1, 1, $2, $3)
		ON CONFLICT (error_type)
		DO UPDATE SET
			error_count = ai_error_analysis.error_count + 1,
			solution = EXCLUDED.solution,
			last_occurred = EXCLUDED.last_occurred
	`

	_, err := s.db.Exec(query, req.ErrorType, req.Solution, time.Now())
	if err != nil {
		return errors.NewDatabaseError("failed to record error", err)
	}

	return nil
}

// GetCostAnalysis 获取成本分析
func (s *Service) GetCostAnalysis(ctx context.Context) (*CostAnalysis, error) {
	// 定义每个模型的成本（每1000 tokens的美元成本）
	modelPricing := map[string]float64{
		"GPT-4":        0.03,  // $0.03/1K tokens
		"Claude-3":     0.024, // $0.024/1K tokens
		"Llama-3-70B":  0.006, // $0.006/1K tokens
		"DeepSeek-V2":  0.008, // $0.008/1K tokens
		"Qwen-Max":     0.007, // $0.007/1K tokens
		"Gemini":       0.001, // $0.001/1K tokens
	}

	// 获取模型统计
	var modelStats []struct {
		ModelName string `db:"model_name"`
		CallCount int    `db:"call_count"`
	}

	query := `
		SELECT model_name, call_count
		FROM ai_model_stats
		WHERE status = 'active'
	`

	if err := s.db.Select(&modelStats, query); err != nil {
		return nil, errors.NewDatabaseError("failed to get model stats for cost analysis", err)
	}

	// 获取总token消耗（从热门提示词统计）
	var totalTokens int64
	tokenQuery := `SELECT COALESCE(SUM(avg_tokens * usage_count), 0) FROM popular_prompts`
	if err := s.db.Get(&totalTokens, tokenQuery); err != nil {
		return nil, errors.NewDatabaseError("failed to get token consumption", err)
	}

	// 计算每个模型的成本
	var modelCosts []ModelCost
	var totalCost float64
	var totalCalls int

	for _, stat := range modelStats {
		// 使用平均每次调用1000 tokens作为估算
		estimatedTokens := stat.CallCount * 1000

		// 获取该模型的单价
		price := modelPricing[stat.ModelName]
		if price == 0 {
			price = 0.01 // 默认价格
		}

		// 计算成本 (tokens / 1000 * price)
		cost := float64(estimatedTokens) / 1000.0 * price

		modelCosts = append(modelCosts, ModelCost{
			Model: stat.ModelName,
			Cost:  cost,
		})

		totalCost += cost
		totalCalls += stat.CallCount
	}

	// 计算平均每次调用成本
	avgCostPerCall := 0.0
	if totalCalls > 0 {
		avgCostPerCall = totalCost / float64(totalCalls)
	}

	// 如果没有真实的token数据，基于调用次数估算
	if totalTokens == 0 && totalCalls > 0 {
		totalTokens = int64(totalCalls * 1000) // 平均每次调用1000 tokens
	}

	return &CostAnalysis{
		TotalCost:        totalCost,
		AvgCostPerCall:   avgCostPerCall,
		TokenConsumption: totalTokens,
		ModelCosts:       modelCosts,
	}, nil
}
