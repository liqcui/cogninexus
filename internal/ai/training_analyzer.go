package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/liqcui/cogninexus/internal/workflow"
	"github.com/liqcui/cogninexus/pkg/logger"
	"go.uber.org/zap"
)

// AnalysisResult AI分析结果
type AnalysisResult struct {
	WorkflowID        string                 `json:"workflow_id"`
	AnalyzedAt        time.Time              `json:"analyzed_at"`
	AnalysisType      string                 `json:"analysis_type"` // training, benchmark

	// 性能评估
	PerformanceScore  float64                `json:"performance_score"` // 0-100
	PerformanceLevel  string                 `json:"performance_level"` // excellent, good, average, poor

	// 问题诊断
	Issues            []Issue                `json:"issues"`
	IssueCount        int                    `json:"issue_count"`

	// 优化建议
	Recommendations   []Recommendation       `json:"recommendations"`

	// 详细分析
	DetailedAnalysis  string                 `json:"detailed_analysis"`

	// 预测
	Predictions       *Predictions           `json:"predictions,omitempty"`
}

// Issue 发现的问题
type Issue struct {
	Severity    string `json:"severity"`    // critical, warning, info
	Category    string `json:"category"`    // gpu_utilization, memory, speed, convergence
	Description string `json:"description"`
	Evidence    string `json:"evidence"`
	Impact      string `json:"impact"`
}

// Recommendation 优化建议
type Recommendation struct {
	Priority    string `json:"priority"`    // high, medium, low
	Category    string `json:"category"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Expected    string `json:"expected"`    // 预期效果
	CodeExample string `json:"code_example,omitempty"`
}

// Predictions 预测
type Predictions struct {
	EstimatedImprovementPercent float64 `json:"estimated_improvement_percent"`
	OptimalGPUCount             int     `json:"optimal_gpu_count"`
	OptimalBatchSize            int     `json:"optimal_batch_size"`
	EstimatedBestAccuracy       float64 `json:"estimated_best_accuracy"`
}

// TrainingAnalyzer 训练分析器接口
type TrainingAnalyzer interface {
	// AnalyzeTraining 分析训练结果
	AnalyzeTraining(ctx context.Context, result *workflow.TrainingResult) (*AnalysisResult, error)

	// AnalyzeBenchmark 分析性能测试结果
	AnalyzeBenchmark(ctx context.Context, result *workflow.BenchmarkResult) (*AnalysisResult, error)
}

// trainingAnalyzer 训练分析器实现
type trainingAnalyzer struct {
	logger    *zap.Logger
	llmClient *LLMClient // 使用现有的LLM客户端
	model     *Model     // LLM模型配置
}

// NewTrainingAnalyzer 创建训练分析器
func NewTrainingAnalyzer(llmClient *LLMClient, model *Model) TrainingAnalyzer {
	return &trainingAnalyzer{
		logger:    logger.Get(),
		llmClient: llmClient,
		model:     model,
	}
}

// AnalyzeTraining 分析训练结果
func (ta *trainingAnalyzer) AnalyzeTraining(ctx context.Context, result *workflow.TrainingResult) (*AnalysisResult, error) {
	ta.logger.Info("开始分析训练结果",
		zap.String("workflow_id", result.WorkflowID),
		zap.String("job_type", result.JobType),
	)

	analysis := &AnalysisResult{
		WorkflowID:   result.WorkflowID,
		AnalyzedAt:   time.Now(),
		AnalysisType: "training",
		Issues:       []Issue{},
		Recommendations: []Recommendation{},
	}

	// 1. 基于规则的分析
	ta.ruleBasedAnalysis(result, analysis)

	// 2. LLM深度分析
	if ta.llmClient != nil && ta.model != nil {
		if err := ta.llmDeepAnalysis(ctx, result, analysis); err != nil {
			ta.logger.Warn("LLM分析失败，使用基于规则的分析",
				zap.Error(err),
			)
		}
	}

	// 3. 计算综合评分
	analysis.PerformanceScore = ta.calculatePerformanceScore(result, analysis)
	analysis.PerformanceLevel = ta.getPerformanceLevel(analysis.PerformanceScore)
	analysis.IssueCount = len(analysis.Issues)

	ta.logger.Info("训练结果分析完成",
		zap.String("workflow_id", result.WorkflowID),
		zap.Float64("performance_score", analysis.PerformanceScore),
		zap.Int("issue_count", analysis.IssueCount),
	)

	return analysis, nil
}

// ruleBasedAnalysis 基于规则的分析
func (ta *trainingAnalyzer) ruleBasedAnalysis(result *workflow.TrainingResult, analysis *AnalysisResult) {
	// 1. GPU利用率分析
	if result.ResourceUsage.AverageGPUUtilization < 60.0 {
		analysis.Issues = append(analysis.Issues, Issue{
			Severity:    "warning",
			Category:    "gpu_utilization",
			Description: fmt.Sprintf("GPU平均利用率偏低 (%.1f%%)", result.ResourceUsage.AverageGPUUtilization),
			Evidence:    fmt.Sprintf("平均利用率: %.1f%%, 峰值利用率: %.1f%%", result.ResourceUsage.AverageGPUUtilization, result.ResourceUsage.PeakGPUUtilization),
			Impact:      "训练速度未达到最优，可能存在数据加载瓶颈或batch size过小",
		})

		analysis.Recommendations = append(analysis.Recommendations, Recommendation{
			Priority:    "high",
			Category:    "performance",
			Title:       "提升GPU利用率",
			Description: "增加batch size或优化数据加载流程",
			Expected:    "GPU利用率提升至80%以上，训练速度提升30-50%",
			CodeExample: "# 增加batch size\nbatch_size = 512  # 原来256\n\n# 或增加数据加载workers\nDataLoader(dataset, num_workers=8, prefetch_factor=2)",
		})
	}

	// 2. 显存利用率分析
	memoryUtilization := result.ResourceUsage.AverageGPUMemoryUsed / result.ResourceUsage.GPUMemoryTotal * 100
	if memoryUtilization < 50.0 {
		analysis.Issues = append(analysis.Issues, Issue{
			Severity:    "info",
			Category:    "memory",
			Description: fmt.Sprintf("显存利用率较低 (%.1f%%)", memoryUtilization),
			Evidence:    fmt.Sprintf("平均使用: %.1fGB / %.1fGB", result.ResourceUsage.AverageGPUMemoryUsed, result.ResourceUsage.GPUMemoryTotal),
			Impact:      "可以增加batch size以提升训练速度",
		})

		analysis.Recommendations = append(analysis.Recommendations, Recommendation{
			Priority:    "medium",
			Category:    "performance",
			Title:       "增加batch size",
			Description: fmt.Sprintf("当前显存使用仅%.1f%%，可以增加batch size至%d或更大", memoryUtilization, result.Parameters.BatchSize*2),
			Expected:    "训练速度提升20-40%",
		})
	} else if memoryUtilization > 95.0 {
		analysis.Issues = append(analysis.Issues, Issue{
			Severity:    "warning",
			Category:    "memory",
			Description: fmt.Sprintf("显存使用接近上限 (%.1f%%)", memoryUtilization),
			Evidence:    fmt.Sprintf("峰值使用: %.1fGB / %.1fGB", result.ResourceUsage.PeakGPUMemoryUsed, result.ResourceUsage.GPUMemoryTotal),
			Impact:      "可能导致OOM崩溃",
		})

		analysis.Recommendations = append(analysis.Recommendations, Recommendation{
			Priority:    "high",
			Category:    "stability",
			Title:       "降低显存使用",
			Description: "减少batch size或启用梯度累积",
			Expected:    "避免OOM错误，提升训练稳定性",
			CodeExample: "# 方案1: 减少batch size\nbatch_size = " + fmt.Sprintf("%d", result.Parameters.BatchSize/2) + "\n\n# 方案2: 梯度累积\ngradient_accumulation_steps = 2",
		})
	}

	// 3. 训练收敛性分析
	if len(result.Metrics.LossHistory) > 10 {
		lastLosses := result.Metrics.LossHistory[len(result.Metrics.LossHistory)-5:]
		avgRecentLoss := average(lastLosses)

		// 检查是否震荡
		if isOscillating(lastLosses) {
			analysis.Issues = append(analysis.Issues, Issue{
				Severity:    "warning",
				Category:    "convergence",
				Description: "训练损失出现震荡",
				Evidence:    fmt.Sprintf("最近5个epoch的loss: %.4f", avgRecentLoss),
				Impact:      "可能无法收敛到最优解",
			})

			analysis.Recommendations = append(analysis.Recommendations, Recommendation{
				Priority:    "high",
				Category:    "convergence",
				Title:       "降低学习率",
				Description: fmt.Sprintf("当前学习率%.4f可能过高，建议降低至%.4f", result.Parameters.LearningRate, result.Parameters.LearningRate/2),
				Expected:    "训练更稳定，损失平滑下降",
				CodeExample: fmt.Sprintf("learning_rate = %.4f  # 原来%.4f", result.Parameters.LearningRate/2, result.Parameters.LearningRate),
			})
		}

		// 检查是否停滞
		if isStagnant(lastLosses) {
			analysis.Issues = append(analysis.Issues, Issue{
				Severity:    "warning",
				Category:    "convergence",
				Description: "训练损失停滞不降",
				Evidence:    fmt.Sprintf("最近5个epoch loss变化 < 0.001"),
				Impact:      "可能已陷入局部最优",
			})

			analysis.Recommendations = append(analysis.Recommendations, Recommendation{
				Priority:    "medium",
				Category:    "convergence",
				Title:       "调整学习率策略",
				Description: "使用学习率warmup或周期性调整",
				Expected:    "突破局部最优，继续下降",
				CodeExample: "from torch.optim.lr_scheduler import CosineAnnealingWarmRestarts\nscheduler = CosineAnnealingWarmRestarts(optimizer, T_0=10, T_mult=2)",
			})
		}
	}

	// 4. 训练速度分析
	if result.Metrics.AverageEpochTime > 0 {
		// 估算理想速度（假设GPU满负荷）
		idealTime := result.Metrics.AverageEpochTime * (result.ResourceUsage.AverageGPUUtilization / 100.0)
		if result.Metrics.AverageEpochTime > idealTime*1.5 {
			analysis.Issues = append(analysis.Issues, Issue{
				Severity:    "info",
				Category:    "speed",
				Description: fmt.Sprintf("训练速度低于预期 (%.1f秒/epoch)", result.Metrics.AverageEpochTime),
				Evidence:    fmt.Sprintf("当前: %.1fs/epoch, 理论最优: %.1fs/epoch", result.Metrics.AverageEpochTime, idealTime),
				Impact:      "训练时间延长",
			})
		}
	}

	// 5. 多GPU扩展性分析
	if result.Parameters.GPUCount > 1 {
		// 线性扩展比 = 实际加速比 / GPU数量
		// 这里简化处理，实际需要单GPU baseline对比
		expectedSpeedup := float64(result.Parameters.GPUCount)
		linearScalingEfficiency := 0.85 // 假设85%为良好水平

		analysis.Recommendations = append(analysis.Recommendations, Recommendation{
			Priority:    "info",
			Category:    "scalability",
			Title:       "多GPU扩展性",
			Description: fmt.Sprintf("当前使用%d个GPU，理论加速比%.1fx", result.Parameters.GPUCount, expectedSpeedup*linearScalingEfficiency),
			Expected:    "如果扩展性低于70%，考虑优化通信或使用更快的互联",
		})
	}
}

// llmDeepAnalysis LLM深度分析
func (ta *trainingAnalyzer) llmDeepAnalysis(ctx context.Context, result *workflow.TrainingResult, analysis *AnalysisResult) error {
	// 构造提示词
	prompt := ta.buildAnalysisPrompt(result)

	// 调用LLM
	req := &ChatRequest{
		Messages: []ChatMessage{
			{
				Role:    "user",
				Content: prompt,
			},
		},
	}

	resp, err := ta.llmClient.ChatCompletion(ctx, ta.model, req)
	if err != nil {
		return fmt.Errorf("LLM调用失败: %w", err)
	}

	if len(resp.Choices) == 0 {
		return fmt.Errorf("LLM未返回响应")
	}

	// 解析LLM响应
	content := resp.Choices[0].Message.Content
	analysis.DetailedAnalysis = content

	// 尝试从LLM响应中提取额外的建议
	ta.extractRecommendationsFromLLM(content, analysis)

	return nil
}

// buildAnalysisPrompt 构造分析提示词
func (ta *trainingAnalyzer) buildAnalysisPrompt(result *workflow.TrainingResult) string {
	// 序列化训练结果为JSON
	resultJSON, _ := json.MarshalIndent(result, "", "  ")

	prompt := fmt.Sprintf(`你是一个AI训练专家，请分析以下训练结果并提供专业的优化建议。

训练结果数据:
%s

请从以下维度进行深度分析:

1. **性能评估**: 评估训练速度、GPU利用率、显存使用是否合理
2. **收敛性分析**: 分析损失曲线是否正常收敛，是否存在过拟合/欠拟合
3. **资源效率**: 评估资源配置是否合理，是否存在浪费或瓶颈
4. **优化建议**: 给出具体的、可执行的优化建议，包括:
   - 超参数调整建议（学习率、batch size等）
   - 架构优化建议
   - 资源配置建议
   - 数据处理优化建议

请以结构化、专业的方式给出分析报告。`, string(resultJSON))

	return prompt
}

// extractRecommendationsFromLLM 从LLM响应中提取建议
func (ta *trainingAnalyzer) extractRecommendationsFromLLM(response string, analysis *AnalysisResult) {
	// 简单的关键词提取（实际可以用更复杂的NLP）
	lines := strings.Split(response, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)

		// 识别建议行（以数字、-、*等开头）
		if strings.HasPrefix(line, "-") || strings.HasPrefix(line, "*") || strings.HasPrefix(line, "•") {
			// 提取建议内容
			suggestion := strings.TrimLeft(line, "-*•")
			suggestion = strings.TrimSpace(suggestion)

			if len(suggestion) > 10 {
				// 根据关键词判断优先级
				priority := "medium"
				if strings.Contains(strings.ToLower(suggestion), "critical") || strings.Contains(strings.ToLower(suggestion), "重要") {
					priority = "high"
				} else if strings.Contains(strings.ToLower(suggestion), "optional") || strings.Contains(strings.ToLower(suggestion), "可选") {
					priority = "low"
				}

				// 添加建议（避免重复）
				isDuplicate := false
				for _, rec := range analysis.Recommendations {
					if strings.Contains(rec.Description, suggestion) {
						isDuplicate = true
						break
					}
				}

				if !isDuplicate {
					analysis.Recommendations = append(analysis.Recommendations, Recommendation{
						Priority:    priority,
						Category:    "llm_insight",
						Title:       "AI分析建议",
						Description: suggestion,
					})
				}
			}
		}
	}
}

// calculatePerformanceScore 计算综合性能评分
func (ta *trainingAnalyzer) calculatePerformanceScore(result *workflow.TrainingResult, analysis *AnalysisResult) float64 {
	score := 100.0

	// GPU利用率评分（权重25%）
	gpuScore := result.ResourceUsage.AverageGPUUtilization
	if gpuScore < 60 {
		score -= (60 - gpuScore) * 0.25
	}

	// 收敛性评分（权重30%）
	convergenceScore := 100.0
	if len(result.Metrics.LossHistory) > 5 {
		lastLosses := result.Metrics.LossHistory[len(result.Metrics.LossHistory)-5:]
		if isOscillating(lastLosses) {
			convergenceScore -= 30
		}
		if isStagnant(lastLosses) {
			convergenceScore -= 20
		}
	}
	score -= (100 - convergenceScore) * 0.3

	// 资源效率评分（权重25%）
	memoryUtilization := result.ResourceUsage.AverageGPUMemoryUsed / result.ResourceUsage.GPUMemoryTotal * 100
	memoryScore := 100.0
	if memoryUtilization < 50 || memoryUtilization > 95 {
		memoryScore = 70.0
	}
	score -= (100 - memoryScore) * 0.25

	// 问题严重度评分（权重20%）
	issueScore := 100.0
	for _, issue := range analysis.Issues {
		if issue.Severity == "critical" {
			issueScore -= 20
		} else if issue.Severity == "warning" {
			issueScore -= 10
		} else {
			issueScore -= 5
		}
	}
	if issueScore < 0 {
		issueScore = 0
	}
	score -= (100 - issueScore) * 0.2

	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}

	return score
}

// getPerformanceLevel 获取性能等级
func (ta *trainingAnalyzer) getPerformanceLevel(score float64) string {
	if score >= 90 {
		return "excellent"
	} else if score >= 75 {
		return "good"
	} else if score >= 60 {
		return "average"
	} else {
		return "poor"
	}
}

// AnalyzeBenchmark 分析性能测试结果
func (ta *trainingAnalyzer) AnalyzeBenchmark(ctx context.Context, result *workflow.BenchmarkResult) (*AnalysisResult, error) {
	ta.logger.Info("开始分析性能测试结果",
		zap.String("workflow_id", result.WorkflowID),
		zap.String("test_type", result.TestType),
	)

	analysis := &AnalysisResult{
		WorkflowID:      result.WorkflowID,
		AnalyzedAt:      time.Now(),
		AnalysisType:    "benchmark",
		Issues:          []Issue{},
		Recommendations: []Recommendation{},
	}

	// 基于规则的性能测试分析
	ta.analyzeBenchmarkRules(result, analysis)

	// 计算综合评分
	analysis.PerformanceScore = result.OverallScore
	analysis.PerformanceLevel = ta.getPerformanceLevel(analysis.PerformanceScore)
	analysis.IssueCount = len(analysis.Issues)

	ta.logger.Info("性能测试结果分析完成",
		zap.String("workflow_id", result.WorkflowID),
		zap.Float64("performance_score", analysis.PerformanceScore),
	)

	return analysis, nil
}

// analyzeBenchmarkRules 基于规则的性能测试分析
func (ta *trainingAnalyzer) analyzeBenchmarkRules(result *workflow.BenchmarkResult, analysis *AnalysisResult) {
	// GPU测试分析
	if result.GPUTest != nil {
		if result.GPUTest.Status != "completed" {
			analysis.Issues = append(analysis.Issues, Issue{
				Severity:    "critical",
				Category:    "gpu",
				Description: "GPU测试未通过",
				Evidence:    fmt.Sprintf("GPU: %s, 状态: %s", result.GPUTest.GPUName, result.GPUTest.Status),
				Impact:      "GPU可能存在硬件故障",
			})

			analysis.Recommendations = append(analysis.Recommendations, Recommendation{
				Priority:    "high",
				Category:    "hardware",
				Title:       "检查GPU硬件",
				Description: "GPU测试失败，建议检查GPU驱动、温度、供电等",
			})
		}
	}

	// CPU测试分析
	if result.CPUTest != nil && result.CPUTest.OpsPerSecond > 0 {
		// 这里可以添加CPU性能基准对比
	}

	// 存储测试分析
	if result.StorageTest != nil {
		if result.StorageTest.SeqReadBandwidth < 500 { // MB/s
			analysis.Issues = append(analysis.Issues, Issue{
				Severity:    "warning",
				Category:    "storage",
				Description: "存储读取速度较慢",
				Evidence:    fmt.Sprintf("顺序读取: %.0f MB/s", result.StorageTest.SeqReadBandwidth),
				Impact:      "数据加载可能成为训练瓶颈",
			})

			analysis.Recommendations = append(analysis.Recommendations, Recommendation{
				Priority:    "medium",
				Category:    "storage",
				Title:       "优化存储配置",
				Description: "考虑使用SSD或增加数据缓存",
				Expected:    "训练时数据加载速度提升",
			})
		}
	}
}

// 辅助函数：计算平均值
func average(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range values {
		sum += v
	}
	return sum / float64(len(values))
}

// 辅助函数：检测是否震荡
func isOscillating(values []float64) bool {
	if len(values) < 3 {
		return false
	}

	// 计算相邻值的变化方向
	increases := 0
	decreases := 0

	for i := 1; i < len(values); i++ {
		diff := values[i] - values[i-1]
		if diff > 0.001 {
			increases++
		} else if diff < -0.001 {
			decreases++
		}
	}

	// 如果增减次数都大于0，说明存在震荡
	return increases > 0 && decreases > 0 && (increases+decreases) > len(values)/2
}

// 辅助函数：检测是否停滞
func isStagnant(values []float64) bool {
	if len(values) < 2 {
		return false
	}

	// 计算最近几个值的变化幅度
	maxDiff := 0.0
	for i := 1; i < len(values); i++ {
		diff := abs(values[i] - values[i-1])
		if diff > maxDiff {
			maxDiff = diff
		}
	}

	// 如果变化幅度极小，认为停滞
	return maxDiff < 0.001
}

// 辅助函数：绝对值
func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
