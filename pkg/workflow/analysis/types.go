package analysis

// StandardsComparison 业界标准对比结果
type StandardsComparison struct {
	Standard    string                     `json:"standard"`
	Version     string                     `json:"version"`
	Category    string                     `json:"category"`
	Results     map[string]ComparisonResult `json:"results"`
	OverallRank string                     `json:"overall_rank"` // excellent, good, average, below_average
	Summary     string                     `json:"summary"`
}

// ComparisonResult 单项对比结果
type ComparisonResult struct {
	Metric      string  `json:"metric"`
	Actual      float64 `json:"actual"`
	Baseline    float64 `json:"baseline"`
	Difference  float64 `json:"difference"` // 百分比
	Status      string  `json:"status"`     // better, equal, worse
	Description string  `json:"description,omitempty"`
}

// DefaultsComparison 系统默认参数对比
type DefaultsComparison struct {
	SystemVersion string                           `json:"system_version"`
	Comparisons   map[string]DefaultComparisonItem `json:"comparisons"`
	Summary       string                           `json:"summary"`
}

// DefaultComparisonItem 默认参数对比项
type DefaultComparisonItem struct {
	ParameterName  string `json:"parameter_name"`
	UserValue      string `json:"user_value"`
	DefaultValue   string `json:"default_value"`
	Recommendation string `json:"recommendation"`
	Impact         string `json:"impact"`
	Reasoning      string `json:"reasoning,omitempty"`
}

// AIOptimizationResult AI优化建议结果
type AIOptimizationResult struct {
	Suggestions   []OptimizationSuggestion `json:"suggestions"`
	OverallScore  float64                  `json:"overall_score"` // 0-100
	Summary       string                   `json:"summary"`
	GeneratedBy   string                   `json:"generated_by"` // LLM model name
	GeneratedAt   string                   `json:"generated_at"`
}

// OptimizationSuggestion 优化建议
type OptimizationSuggestion struct {
	Category      string   `json:"category"`      // performance, efficiency, cost, reliability
	Priority      string   `json:"priority"`      // high, medium, low
	Suggestion    string   `json:"suggestion"`
	Reasoning     string   `json:"reasoning"`
	EstimatedGain string   `json:"estimated_gain"`
	Implementation string  `json:"implementation,omitempty"`
	Prerequisites  []string `json:"prerequisites,omitempty"`
	Risks          []string `json:"risks,omitempty"`
}

// IndustryStandard 业界标准定义
type IndustryStandard struct {
	ID          string                  `json:"id"`
	Name        string                  `json:"name"`
	Version     string                  `json:"version"`
	Category    string                  `json:"category"`
	Description string                  `json:"description"`
	Baselines   map[string]float64      `json:"baselines"`
	Source      string                  `json:"source"`
	URL         string                  `json:"url,omitempty"`
}
