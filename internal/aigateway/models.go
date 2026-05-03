package aigateway

import (
	"time"
)

// AIInsightsStats AI洞察统计信息
type AIInsightsStats struct {
	TotalCalls      int     `json:"total_calls"`
	AvgLatency      int     `json:"avg_latency"` // milliseconds
	ErrorRate       float64 `json:"error_rate"`  // percentage
	CostSavings     float64 `json:"cost_savings"`
}

// AIModelStat AI模型统计
type AIModelStat struct {
	ID           int       `json:"id" db:"id"`
	ModelName    string    `json:"model_name" db:"model_name"`
	Provider     string    `json:"provider" db:"provider"`
	CallCount    int       `json:"call_count" db:"call_count"`
	AvgLatency   int       `json:"avg_latency" db:"avg_latency"` // milliseconds
	Availability float64   `json:"availability" db:"availability"`
	Status       string    `json:"status" db:"status"`
	LastUpdated  time.Time `json:"last_updated" db:"last_updated"`
}

// PopularPrompt 热门提示词
type PopularPrompt struct {
	ID             int       `json:"id" db:"id"`
	PromptTemplate string    `json:"prompt_template" db:"prompt_template"`
	Category       string    `json:"category" db:"category"`
	UsageCount     int       `json:"usage_count" db:"usage_count"`
	AvgTokens      int       `json:"avg_tokens" db:"avg_tokens"`
	SuccessRate    float64   `json:"success_rate" db:"success_rate"`
	LastUsed       time.Time `json:"last_used" db:"last_used"`
}

// AIError AI错误分析
type AIError struct {
	ID           int       `json:"id" db:"id"`
	ErrorType    string    `json:"error_type" db:"error_type"`
	ErrorCount   int       `json:"error_count" db:"error_count"`
	Solution     string    `json:"solution" db:"solution"`
	LastOccurred time.Time `json:"last_occurred" db:"last_occurred"`
}

// ModelUsageTrend 模型使用趋势
type ModelUsageTrend struct {
	Date      string `json:"date"`
	CallCount int    `json:"call_count"`
	ModelName string `json:"model_name"`
}

// UpdateModelStatsRequest 更新模型统计请求
type UpdateModelStatsRequest struct {
	ModelName    string  `json:"model_name" binding:"required"`
	Provider     string  `json:"provider" binding:"required"`
	CallCount    int     `json:"call_count"`
	AvgLatency   int     `json:"avg_latency"`
	Availability float64 `json:"availability"`
}

// RecordPromptUsageRequest 记录提示词使用请求
type RecordPromptUsageRequest struct {
	PromptTemplate string `json:"prompt_template" binding:"required"`
	Category       string `json:"category" binding:"required"`
	TokenCount     int    `json:"token_count"`
	Success        bool   `json:"success"`
}

// RecordErrorRequest 记录错误请求
type RecordErrorRequest struct {
	ErrorType string `json:"error_type" binding:"required"`
	Solution  string `json:"solution"`
}

// CostAnalysis 成本分析
type CostAnalysis struct {
	TotalCost      float64       `json:"total_cost"`
	AvgCostPerCall float64       `json:"avg_cost_per_call"`
	TokenConsumption int64       `json:"token_consumption"`
	ModelCosts     []ModelCost   `json:"model_costs"`
}

// ModelCost 模型成本明细
type ModelCost struct {
	Model string  `json:"model"`
	Cost  float64 `json:"cost"`
}
