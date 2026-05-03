package analysis

import (
	"encoding/json"
	"fmt"
)

// IndustryStandard 行业标准定义
type IndustryStandard struct {
	Name             string                    `json:"name"`
	Version          string                    `json:"version"`
	Category         string                    `json:"category"`
	Description      string                    `json:"description"`
	Source           string                    `json:"source"`
	UpdatedAt        string                    `json:"updated_at"`
	Benchmarks       map[string]BenchmarkValue `json:"benchmarks"`
	Recommendations  []string                  `json:"recommendations"`
}

// BenchmarkValue 基准值
type BenchmarkValue struct {
	MetricName       string  `json:"metric_name"`
	MinValue         float64 `json:"min_value,omitempty"`
	TypicalValue     float64 `json:"typical_value"`
	MaxValue         float64 `json:"max_value,omitempty"`
	Unit             string  `json:"unit"`
	HigherIsBetter   bool    `json:"higher_is_better"`
	Description      string  `json:"description"`
	Grade            map[string]float64 `json:"grade,omitempty"` // A, B, C, D, F 等级对应的值
}

// StandardsComparison 标准对比结果
type StandardsComparison struct {
	TestMetrics      map[string]float64        `json:"test_metrics"`
	Standards        []IndustryStandard        `json:"standards"`
	ComparisonResults map[string]*ComparisonResult `json:"comparison_results"`
	OverallGrade     string                    `json:"overall_grade"`
	Summary          string                    `json:"summary"`
	Recommendations  []Recommendation          `json:"recommendations"`
}

// ComparisonResult 对比结果
type ComparisonResult struct {
	MetricName       string  `json:"metric_name"`
	TestValue        float64 `json:"test_value"`
	StandardValue    float64 `json:"standard_value"`
	Difference       float64 `json:"difference"`        // 差异（百分比）
	DifferenceAbs    float64 `json:"difference_abs"`    // 绝对差异
	Status           string  `json:"status"`            // EXCELLENT, GOOD, AVERAGE, BELOW_AVERAGE, POOR
	Grade            string  `json:"grade"`             // A, B, C, D, F
	MeetsStandard    bool    `json:"meets_standard"`
	Analysis         string  `json:"analysis"`
}

// Recommendation 优化建议
type Recommendation struct {
	Priority         string   `json:"priority"`          // HIGH, MEDIUM, LOW
	Category         string   `json:"category"`          // HARDWARE, SOFTWARE, CONFIG, ARCHITECTURE
	Title            string   `json:"title"`
	Description      string   `json:"description"`
	ImpactLevel      string   `json:"impact_level"`      // CRITICAL, MAJOR, MINOR
	EstimatedGain    string   `json:"estimated_gain"`
	ImplementationEffort string `json:"implementation_effort"` // EASY, MEDIUM, HARD
	Steps            []string `json:"steps,omitempty"`
	References       []string `json:"references,omitempty"`
}

// AIOptimizationSuggestion AI优化建议
type AIOptimizationSuggestion struct {
	// 分析结果
	Analysis         *PerformanceAnalysis      `json:"analysis"`

	// 优化建议
	Suggestions      []OptimizationSuggestion  `json:"suggestions"`

	// 预期改进
	ExpectedImprovements map[string]float64     `json:"expected_improvements"`

	// 风险评估
	Risks            []RiskAssessment          `json:"risks"`

	// 实施计划
	ImplementationPlan *ImplementationPlan     `json:"implementation_plan"`
}

// PerformanceAnalysis 性能分析
type PerformanceAnalysis struct {
	// 瓶颈识别
	Bottlenecks      []Bottleneck              `json:"bottlenecks"`

	// 资源利用分析
	ResourceUtilization *ResourceUtilizationAnalysis `json:"resource_utilization"`

	// 效率评估
	EfficiencyScore  float64                   `json:"efficiency_score"`

	// 异常检测
	Anomalies        []Anomaly                 `json:"anomalies"`
}

// Bottleneck 性能瓶颈
type Bottleneck struct {
	Component        string  `json:"component"`         // CPU, GPU, Memory, Network, Disk
	Severity         string  `json:"severity"`          // CRITICAL, HIGH, MEDIUM, LOW
	UtilizationPercent float64 `json:"utilization_percent"`
	Description      string  `json:"description"`
	ImpactOnPerformance float64 `json:"impact_on_performance"` // 0-100
	SuggestedActions []string `json:"suggested_actions"`
}

// ResourceUtilizationAnalysis 资源利用分析
type ResourceUtilizationAnalysis struct {
	CPU              *UtilizationDetail        `json:"cpu"`
	GPU              *UtilizationDetail        `json:"gpu,omitempty"`
	Memory           *UtilizationDetail        `json:"memory"`
	Network          *UtilizationDetail        `json:"network"`
	Storage          *UtilizationDetail        `json:"storage"`
	OverallScore     float64                   `json:"overall_score"`
}

// UtilizationDetail 利用率详情
type UtilizationDetail struct {
	Average          float64  `json:"average"`
	Peak             float64  `json:"peak"`
	Valley           float64  `json:"valley"`
	Status           string   `json:"status"`  // OPTIMAL, UNDERUTILIZED, OVERUTILIZED
	Efficiency       float64  `json:"efficiency"`
	Recommendation   string   `json:"recommendation"`
}

// Anomaly 异常检测
type Anomaly struct {
	Type             string  `json:"type"`              // SPIKE, DROP, OSCILLATION, TREND
	Component        string  `json:"component"`
	Severity         string  `json:"severity"`
	DetectedAt       string  `json:"detected_at"`
	Description      string  `json:"description"`
	PossibleCauses   []string `json:"possible_causes"`
	SuggestedActions []string `json:"suggested_actions"`
}

// OptimizationSuggestion 优化建议
type OptimizationSuggestion struct {
	ID               string   `json:"id"`
	Category         string   `json:"category"`          // HYPERPARAMETER, ARCHITECTURE, DATA, INFRASTRUCTURE
	Priority         string   `json:"priority"`
	Title            string   `json:"title"`
	Description      string   `json:"description"`
	CurrentConfig    map[string]interface{} `json:"current_config"`
	SuggestedConfig  map[string]interface{} `json:"suggested_config"`
	ExpectedImprovement string `json:"expected_improvement"`
	Confidence       float64  `json:"confidence"`        // 0-1
	ImplementationComplexity string `json:"implementation_complexity"`
	AIReasoning      string   `json:"ai_reasoning"`
}

// RiskAssessment 风险评估
type RiskAssessment struct {
	Risk             string   `json:"risk"`
	Probability      string   `json:"probability"`       // HIGH, MEDIUM, LOW
	Impact           string   `json:"impact"`            // CRITICAL, MAJOR, MINOR
	Mitigation       string   `json:"mitigation"`
	MonitoringMetrics []string `json:"monitoring_metrics"`
}

// ImplementationPlan 实施计划
type ImplementationPlan struct {
	Phases           []ImplementationPhase     `json:"phases"`
	TotalEstimatedTime string                  `json:"total_estimated_time"`
	Prerequisites    []string                  `json:"prerequisites"`
	RollbackStrategy string                    `json:"rollback_strategy"`
}

// ImplementationPhase 实施阶段
type ImplementationPhase struct {
	PhaseNumber      int      `json:"phase_number"`
	Name             string   `json:"name"`
	Description      string   `json:"description"`
	EstimatedTime    string   `json:"estimated_time"`
	Tasks            []string `json:"tasks"`
	SuccessCriteria  []string `json:"success_criteria"`
	Dependencies     []int    `json:"dependencies,omitempty"`
}

// 预定义的行业标准
var IndustryStandards = map[string]IndustryStandard{
	"mlperf_training": {
		Name:        "MLPerf Training",
		Version:     "v3.0",
		Category:    "ml-training",
		Description: "MLPerf训练基准测试标准",
		Source:      "MLCommons",
		UpdatedAt:   "2023-11",
		Benchmarks: map[string]BenchmarkValue{
			"resnet50_throughput": {
				MetricName:     "ResNet-50训练吞吐量",
				TypicalValue:   5000,
				Unit:           "images/sec",
				HigherIsBetter: true,
				Description:    "ResNet-50模型在ImageNet上的训练吞吐量",
				Grade: map[string]float64{
					"A": 7000,
					"B": 5000,
					"C": 3000,
					"D": 1000,
				},
			},
			"bert_training_time": {
				MetricName:     "BERT训练时间",
				TypicalValue:   60,
				Unit:           "minutes",
				HigherIsBetter: false,
				Description:    "BERT-large在SQuAD上的训练时间",
				Grade: map[string]float64{
					"A": 40,
					"B": 60,
					"C": 90,
					"D": 120,
				},
			},
		},
	},
	"mlperf_inference": {
		Name:        "MLPerf Inference",
		Version:     "v3.1",
		Category:    "inference",
		Description: "MLPerf推理基准测试标准",
		Source:      "MLCommons",
		UpdatedAt:   "2023-09",
		Benchmarks: map[string]BenchmarkValue{
			"resnet50_throughput": {
				MetricName:     "ResNet-50推理吞吐量",
				TypicalValue:   10000,
				Unit:           "images/sec",
				HigherIsBetter: true,
				Description:    "ResNet-50模型推理吞吐量",
				Grade: map[string]float64{
					"A": 15000,
					"B": 10000,
					"C": 5000,
					"D": 2000,
				},
			},
			"bert_latency_p99": {
				MetricName:     "BERT推理延迟(P99)",
				TypicalValue:   10,
				Unit:           "ms",
				HigherIsBetter: false,
				Description:    "BERT模型P99延迟",
				Grade: map[string]float64{
					"A": 5,
					"B": 10,
					"C": 20,
					"D": 50,
				},
			},
		},
	},
	"spec_cpu": {
		Name:        "SPEC CPU 2017",
		Version:     "v1.1",
		Category:    "cpu-benchmark",
		Description: "SPEC CPU基准测试标准",
		Source:      "SPEC",
		UpdatedAt:   "2020-06",
		Benchmarks: map[string]BenchmarkValue{
			"int_rate": {
				MetricName:     "整数运算速率",
				TypicalValue:   200,
				Unit:           "score",
				HigherIsBetter: true,
				Description:    "SPECrate 2017 Integer",
				Grade: map[string]float64{
					"A": 300,
					"B": 200,
					"C": 150,
					"D": 100,
				},
			},
			"fp_rate": {
				MetricName:     "浮点运算速率",
				TypicalValue:   150,
				Unit:           "score",
				HigherIsBetter: true,
				Description:    "SPECrate 2017 Floating Point",
				Grade: map[string]float64{
					"A": 250,
					"B": 150,
					"C": 100,
					"D": 50,
				},
			},
		},
	},
	"top500_hpl": {
		Name:        "TOP500 HPL",
		Version:     "2023-11",
		Category:    "hpc",
		Description: "TOP500超级计算机HPL基准",
		Source:      "TOP500.org",
		UpdatedAt:   "2023-11",
		Benchmarks: map[string]BenchmarkValue{
			"hpl_gflops": {
				MetricName:     "HPL性能",
				TypicalValue:   100,
				Unit:           "GFLOPS",
				HigherIsBetter: true,
				Description:    "LINPACK性能",
				Grade: map[string]float64{
					"A": 200,
					"B": 100,
					"C": 50,
					"D": 20,
				},
			},
		},
	},
	"nvlink_bandwidth": {
		Name:        "NVIDIA NVLink",
		Version:     "v4.0",
		Category:    "gpu-interconnect",
		Description: "NVIDIA NVLink互连标准",
		Source:      "NVIDIA",
		UpdatedAt:   "2023-03",
		Benchmarks: map[string]BenchmarkValue{
			"bandwidth_gbs": {
				MetricName:     "NVLink带宽",
				TypicalValue:   600,
				Unit:           "GB/s",
				HigherIsBetter: true,
				Description:    "NVLink v4.0双向带宽",
				Grade: map[string]float64{
					"A": 800,
					"B": 600,
					"C": 400,
					"D": 200,
				},
			},
		},
	},
}

// CompareWithStandards 与行业标准对比
func CompareWithStandards(testMetrics map[string]float64, category string) *StandardsComparison {
	comparison := &StandardsComparison{
		TestMetrics:       testMetrics,
		Standards:         make([]IndustryStandard, 0),
		ComparisonResults: make(map[string]*ComparisonResult),
	}

	// 选择相关标准
	for _, standard := range IndustryStandards {
		if category == "" || standard.Category == category {
			comparison.Standards = append(comparison.Standards, standard)
		}
	}

	// 执行对比
	totalScore := 0.0
	metricCount := 0

	for metricName, testValue := range testMetrics {
		for _, standard := range comparison.Standards {
			if benchmark, exists := standard.Benchmarks[metricName]; exists {
				result := compareMetric(metricName, testValue, benchmark)
				comparison.ComparisonResults[metricName] = result

				// 计算综合得分
				gradeScore := getGradeScore(result.Grade)
				totalScore += gradeScore
				metricCount++
			}
		}
	}

	// 计算总体等级
	if metricCount > 0 {
		avgScore := totalScore / float64(metricCount)
		comparison.OverallGrade = scoreToGrade(avgScore)
	}

	// 生成建议
	comparison.Recommendations = generateRecommendations(comparison)

	// 生成总结
	comparison.Summary = generateSummary(comparison)

	return comparison
}

// compareMetric 对比单个指标
func compareMetric(metricName string, testValue float64, benchmark BenchmarkValue) *ComparisonResult {
	result := &ComparisonResult{
		MetricName:    metricName,
		TestValue:     testValue,
		StandardValue: benchmark.TypicalValue,
	}

	// 计算差异
	if benchmark.HigherIsBetter {
		result.Difference = ((testValue - benchmark.TypicalValue) / benchmark.TypicalValue) * 100
	} else {
		result.Difference = ((benchmark.TypicalValue - testValue) / benchmark.TypicalValue) * 100
	}
	result.DifferenceAbs = testValue - benchmark.TypicalValue

	// 确定等级
	result.Grade = determineGrade(testValue, benchmark)
	result.MeetsStandard = result.Grade != "F"

	// 确定状态
	switch result.Grade {
	case "A":
		result.Status = "EXCELLENT"
	case "B":
		result.Status = "GOOD"
	case "C":
		result.Status = "AVERAGE"
	case "D":
		result.Status = "BELOW_AVERAGE"
	default:
		result.Status = "POOR"
	}

	// 生成分析
	result.Analysis = fmt.Sprintf("%s: 测试值%.2f%s, 行业标准%.2f%s, 差异%.1f%%",
		benchmark.MetricName, testValue, benchmark.Unit,
		benchmark.TypicalValue, benchmark.Unit, result.Difference)

	return result
}

// determineGrade 确定等级
func determineGrade(value float64, benchmark BenchmarkValue) string {
	if benchmark.Grade == nil {
		return "C"
	}

	if benchmark.HigherIsBetter {
		if value >= benchmark.Grade["A"] {
			return "A"
		} else if value >= benchmark.Grade["B"] {
			return "B"
		} else if value >= benchmark.Grade["C"] {
			return "C"
		} else if value >= benchmark.Grade["D"] {
			return "D"
		}
		return "F"
	} else {
		// Lower is better
		if value <= benchmark.Grade["A"] {
			return "A"
		} else if value <= benchmark.Grade["B"] {
			return "B"
		} else if value <= benchmark.Grade["C"] {
			return "C"
		} else if value <= benchmark.Grade["D"] {
			return "D"
		}
		return "F"
	}
}

// getGradeScore 获取等级分数
func getGradeScore(grade string) float64 {
	switch grade {
	case "A":
		return 95
	case "B":
		return 85
	case "C":
		return 75
	case "D":
		return 65
	default:
		return 50
	}
}

// scoreToGrade 分数转等级
func scoreToGrade(score float64) string {
	if score >= 90 {
		return "A"
	} else if score >= 80 {
		return "B"
	} else if score >= 70 {
		return "C"
	} else if score >= 60 {
		return "D"
	}
	return "F"
}

// generateRecommendations 生成优化建议
func generateRecommendations(comparison *StandardsComparison) []Recommendation {
	recommendations := make([]Recommendation, 0)

	for metricName, result := range comparison.ComparisonResults {
		if result.Grade == "D" || result.Grade == "F" {
			rec := Recommendation{
				Priority:    "HIGH",
				Category:    "HARDWARE",
				Title:       fmt.Sprintf("优化%s性能", metricName),
				Description: fmt.Sprintf("当前%s性能显著低于行业标准，建议进行优化", metricName),
				ImpactLevel: "MAJOR",
				EstimatedGain: "30-50%",
				ImplementationEffort: "MEDIUM",
			}
			recommendations = append(recommendations, rec)
		} else if result.Grade == "C" {
			rec := Recommendation{
				Priority:    "MEDIUM",
				Category:    "CONFIG",
				Title:       fmt.Sprintf("调优%s配置", metricName),
				Description: fmt.Sprintf("%s性能可以进一步优化", metricName),
				ImpactLevel: "MINOR",
				EstimatedGain: "10-20%",
				ImplementationEffort: "EASY",
			}
			recommendations = append(recommendations, rec)
		}
	}

	return recommendations
}

// generateSummary 生成总结
func generateSummary(comparison *StandardsComparison) string {
	excellentCount := 0
	goodCount := 0
	needsImprovement := 0

	for _, result := range comparison.ComparisonResults {
		switch result.Status {
		case "EXCELLENT":
			excellentCount++
		case "GOOD", "AVERAGE":
			goodCount++
		default:
			needsImprovement++
		}
	}

	total := len(comparison.ComparisonResults)

	return fmt.Sprintf("测试了%d项指标，其中%d项优秀，%d项良好，%d项需要改进。总体等级：%s",
		total, excellentCount, goodCount, needsImprovement, comparison.OverallGrade)
}

// ExportJSON 导出为JSON
func (c *StandardsComparison) ExportJSON() ([]byte, error) {
	return json.MarshalIndent(c, "", "  ")
}

// ExportJSON 导出AI优化建议为JSON
func (s *AIOptimizationSuggestion) ExportJSON() ([]byte, error) {
	return json.MarshalIndent(s, "", "  ")
}
