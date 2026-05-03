package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/liqcui/cogninexus/pkg/analysis"
	"github.com/liqcui/cogninexus/pkg/metrics"
)

// AITestAnalyzer AI测试分析器
type AITestAnalyzer struct {
	llmClient LLMClient
}

// NewAITestAnalyzer 创建AI测试分析器
func NewAITestAnalyzer(llmClient LLMClient) *AITestAnalyzer {
	return &AITestAnalyzer{
		llmClient: llmClient,
	}
}

// AnalyzeTestResults AI分析测试结果
func (a *AITestAnalyzer) AnalyzeTestResults(
	ctx context.Context,
	coreMetrics *metrics.CoreMetrics,
	comparison *analysis.StandardsComparison,
) (*analysis.AIOptimizationSuggestion, error) {
	// 构建分析提示词
	prompt := a.buildAnalysisPrompt(coreMetrics, comparison)

	chatReq := &ChatRequest{
		Messages: []Message{
			{
				Role:    "system",
				Content: CreateSystemPrompt("test_analyzer"),
			},
			{
				Role:    "user",
				Content: prompt,
			},
		},
	}

	response, err := a.llmClient.Chat(ctx, chatReq)
	if err != nil {
		return nil, fmt.Errorf("LLM analysis failed: %w", err)
	}

	// 解析AI响应
	return a.parseAnalysisResponse(response.Content)
}

// buildAnalysisPrompt 构建分析提示词
func (a *AITestAnalyzer) buildAnalysisPrompt(
	coreMetrics *metrics.CoreMetrics,
	comparison *analysis.StandardsComparison,
) string {
	var sb strings.Builder

	sb.WriteString("Please analyze the following GPU performance test results and provide optimization recommendations.\n\n")

	// 添加测试信息
	sb.WriteString(fmt.Sprintf("Test ID: %s\n", coreMetrics.TestID))
	sb.WriteString(fmt.Sprintf("Test Name: %s\n", coreMetrics.TestName))
	sb.WriteString(fmt.Sprintf("Category: %s\n\n", coreMetrics.TestCategory))

	// 添加CPU指标
	if coreMetrics.CPU != nil {
		sb.WriteString("CPU Metrics:\n")
		sb.WriteString(fmt.Sprintf("- Usage: %.2f%%\n", coreMetrics.CPU.UsagePercent))
		sb.WriteString(fmt.Sprintf("- Idle: %.2f%%\n", coreMetrics.CPU.IdlePercent))
		sb.WriteString(fmt.Sprintf("- IO Wait: %.2f%%\n", coreMetrics.CPU.IOWaitPercent))
		if len(coreMetrics.CPU.BenchmarkScores) > 0 {
			sb.WriteString("- Benchmark Scores:\n")
			for name, score := range coreMetrics.CPU.BenchmarkScores {
				sb.WriteString(fmt.Sprintf("  * %s: %.2f\n", name, score))
			}
		}
		sb.WriteString("\n")
	}

	// 添加GPU指标
	if coreMetrics.GPU != nil {
		sb.WriteString("GPU Metrics:\n")
		sb.WriteString(fmt.Sprintf("- Count: %d\n", coreMetrics.GPU.GPUCount))
		sb.WriteString(fmt.Sprintf("- Average Utilization: %.2f%%\n", coreMetrics.GPU.AverageUtilization))
		sb.WriteString(fmt.Sprintf("- Average Temperature: %.2f°C\n", coreMetrics.GPU.AverageTemperature))
		sb.WriteString(fmt.Sprintf("- Average Power: %.2fW\n", coreMetrics.GPU.AveragePowerWatts))

		if len(coreMetrics.GPU.GPUs) > 0 {
			sb.WriteString("- Individual GPUs:\n")
			for _, gpu := range coreMetrics.GPU.GPUs {
				sb.WriteString(fmt.Sprintf("  * GPU %d (%s):\n", gpu.Index, gpu.Name))
				sb.WriteString(fmt.Sprintf("    - Utilization: %.2f%%\n", gpu.GPUUtilization))
				sb.WriteString(fmt.Sprintf("    - Memory: %dMB / %dMB (%.2f%%)\n",
					gpu.UsedMemoryMB, gpu.TotalMemoryMB, gpu.MemoryUtilization))
				sb.WriteString(fmt.Sprintf("    - Temperature: %.2f°C\n", gpu.TemperatureCelsius))
				sb.WriteString(fmt.Sprintf("    - Power: %.2fW / %.2fW\n", gpu.PowerUsageWatts, gpu.PowerLimitWatts))
			}
		}
		sb.WriteString("\n")
	}

	// 添加内存指标
	if coreMetrics.Memory != nil {
		sb.WriteString("Memory Metrics:\n")
		sb.WriteString(fmt.Sprintf("- Total: %dMB\n", coreMetrics.Memory.TotalMB))
		sb.WriteString(fmt.Sprintf("- Used: %dMB (%.2f%%)\n", coreMetrics.Memory.UsedMB, coreMetrics.Memory.UsagePercent))
		sb.WriteString(fmt.Sprintf("- Available: %dMB\n", coreMetrics.Memory.AvailableMB))
		if coreMetrics.Memory.BandwidthMBs > 0 {
			sb.WriteString(fmt.Sprintf("- Bandwidth: %.2f MB/s\n", coreMetrics.Memory.BandwidthMBs))
		}
		sb.WriteString("\n")
	}

	// 添加质量指标
	if coreMetrics.Quality != nil {
		sb.WriteString("Quality Metrics:\n")
		sb.WriteString(fmt.Sprintf("- Status: %s\n", coreMetrics.Quality.Status))
		sb.WriteString(fmt.Sprintf("- Success Rate: %.2f%%\n", coreMetrics.Quality.SuccessRate))
		sb.WriteString(fmt.Sprintf("- Overall Score: %.2f\n", coreMetrics.Quality.OverallScore))
		sb.WriteString(fmt.Sprintf("- Grade: %s\n\n", coreMetrics.Quality.PerformanceGrade))
	}

	// 添加标准对比结果
	if comparison != nil {
		sb.WriteString("Industry Standards Comparison:\n")
		sb.WriteString(fmt.Sprintf("Overall Grade: %s\n", comparison.OverallGrade))
		sb.WriteString(fmt.Sprintf("Summary: %s\n\n", comparison.Summary))

		if len(comparison.ComparisonResults) > 0 {
			sb.WriteString("Detailed Comparison:\n")
			for metricName, result := range comparison.ComparisonResults {
				sb.WriteString(fmt.Sprintf("- %s:\n", metricName))
				sb.WriteString(fmt.Sprintf("  * Test Value: %.2f\n", result.TestValue))
				sb.WriteString(fmt.Sprintf("  * Standard: %.2f\n", result.StandardValue))
				sb.WriteString(fmt.Sprintf("  * Difference: %.2f%%\n", result.Difference))
				sb.WriteString(fmt.Sprintf("  * Grade: %s (%s)\n", result.Grade, result.Status))
			}
			sb.WriteString("\n")
		}
	}

	sb.WriteString("Based on this data, please provide:\n")
	sb.WriteString("1. Performance Analysis:\n")
	sb.WriteString("   - Identify bottlenecks with severity and impact\n")
	sb.WriteString("   - Calculate efficiency score (0-100)\n")
	sb.WriteString("   - Detect anomalies\n")
	sb.WriteString("   - Analyze resource utilization\n\n")

	sb.WriteString("2. Optimization Suggestions:\n")
	sb.WriteString("   - Categorize by: HYPERPARAMETER, ARCHITECTURE, DATA, or INFRASTRUCTURE\n")
	sb.WriteString("   - Prioritize: HIGH, MEDIUM, or LOW\n")
	sb.WriteString("   - Provide current and suggested configurations\n")
	sb.WriteString("   - Estimate expected improvement percentage\n")
	sb.WriteString("   - Assess confidence level (0.0-1.0)\n")
	sb.WriteString("   - Rate implementation complexity: EASY, MEDIUM, or HARD\n")
	sb.WriteString("   - Explain your reasoning\n\n")

	sb.WriteString("3. Expected Improvements:\n")
	sb.WriteString("   - Quantify potential gains for each metric\n\n")

	sb.WriteString("4. Risk Assessment:\n")
	sb.WriteString("   - Identify potential risks\n")
	sb.WriteString("   - Rate probability and impact\n")
	sb.WriteString("   - Suggest mitigation strategies\n\n")

	sb.WriteString("5. Implementation Plan:\n")
	sb.WriteString("   - Break down into phases\n")
	sb.WriteString("   - Estimate time for each phase\n")
	sb.WriteString("   - Define tasks and success criteria\n")
	sb.WriteString("   - Specify prerequisites and rollback strategy\n\n")

	sb.WriteString("Format your response as JSON with this structure:\n")
	sb.WriteString("{\n")
	sb.WriteString("  \"analysis\": {\n")
	sb.WriteString("    \"bottlenecks\": [...],\n")
	sb.WriteString("    \"efficiency_score\": 0.0,\n")
	sb.WriteString("    \"anomalies\": [...],\n")
	sb.WriteString("    \"resource_utilization\": {...}\n")
	sb.WriteString("  },\n")
	sb.WriteString("  \"suggestions\": [...],\n")
	sb.WriteString("  \"expected_improvements\": {...},\n")
	sb.WriteString("  \"risks\": [...],\n")
	sb.WriteString("  \"implementation_plan\": {...}\n")
	sb.WriteString("}\n")

	return sb.String()
}

// parseAnalysisResponse 解析分析响应
func (a *AITestAnalyzer) parseAnalysisResponse(content string) (*analysis.AIOptimizationSuggestion, error) {
	jsonContent := extractJSON(content)
	if jsonContent == "" {
		return nil, fmt.Errorf("no valid JSON found in response")
	}

	var suggestion analysis.AIOptimizationSuggestion
	if err := json.Unmarshal([]byte(jsonContent), &suggestion); err != nil {
		return nil, fmt.Errorf("failed to parse JSON response: %w", err)
	}

	return &suggestion, nil
}

// OptimizeParameters AI优化参数
func (a *AITestAnalyzer) OptimizeParameters(
	ctx context.Context,
	currentConfig map[string]interface{},
	performanceMetrics *metrics.CoreMetrics,
	goal string,
) (map[string]interface{}, error) {
	prompt := a.buildParameterOptimizationPrompt(currentConfig, performanceMetrics, goal)

	chatReq := &ChatRequest{
		Messages: []Message{
			{
				Role:    "system",
				Content: CreateSystemPrompt("parameter_optimizer"),
			},
			{
				Role:    "user",
				Content: prompt,
			},
		},
	}

	response, err := a.llmClient.Chat(ctx, chatReq)
	if err != nil {
		return nil, fmt.Errorf("LLM optimization failed: %w", err)
	}

	return a.parseParameterOptimizationResponse(response.Content)
}

// buildParameterOptimizationPrompt 构建参数优化提示词
func (a *AITestAnalyzer) buildParameterOptimizationPrompt(
	currentConfig map[string]interface{},
	performanceMetrics *metrics.CoreMetrics,
	goal string,
) string {
	var sb strings.Builder

	sb.WriteString("Please optimize the following configuration to achieve the goal.\n\n")

	sb.WriteString(fmt.Sprintf("Goal: %s\n\n", goal))

	sb.WriteString("Current Configuration:\n")
	configJSON, _ := json.MarshalIndent(currentConfig, "", "  ")
	sb.WriteString(string(configJSON))
	sb.WriteString("\n\n")

	if performanceMetrics != nil {
		sb.WriteString("Current Performance:\n")
		if performanceMetrics.CPU != nil {
			sb.WriteString(fmt.Sprintf("- CPU Usage: %.2f%%\n", performanceMetrics.CPU.UsagePercent))
		}
		if performanceMetrics.GPU != nil {
			sb.WriteString(fmt.Sprintf("- GPU Utilization: %.2f%%\n", performanceMetrics.GPU.AverageUtilization))
		}
		if performanceMetrics.Memory != nil {
			sb.WriteString(fmt.Sprintf("- Memory Usage: %.2f%%\n", performanceMetrics.Memory.UsagePercent))
		}
		if performanceMetrics.Quality != nil {
			sb.WriteString(fmt.Sprintf("- Quality Score: %.2f\n", performanceMetrics.Quality.OverallScore))
		}
		sb.WriteString("\n")
	}

	sb.WriteString("Please provide optimized configuration values in JSON format:\n")
	sb.WriteString("{\n")
	sb.WriteString("  \"optimized_config\": {...},\n")
	sb.WriteString("  \"reasoning\": \"...\",\n")
	sb.WriteString("  \"expected_impact\": \"...\"\n")
	sb.WriteString("}\n")

	return sb.String()
}

// parseParameterOptimizationResponse 解析参数优化响应
func (a *AITestAnalyzer) parseParameterOptimizationResponse(content string) (map[string]interface{}, error) {
	jsonContent := extractJSON(content)
	if jsonContent == "" {
		return nil, fmt.Errorf("no valid JSON found in response")
	}

	var result struct {
		OptimizedConfig map[string]interface{} `json:"optimized_config"`
		Reasoning       string                 `json:"reasoning"`
		ExpectedImpact  string                 `json:"expected_impact"`
	}

	if err := json.Unmarshal([]byte(jsonContent), &result); err != nil {
		return nil, fmt.Errorf("failed to parse JSON response: %w", err)
	}

	return result.OptimizedConfig, nil
}

// ExplainResults 解释测试结果
func (a *AITestAnalyzer) ExplainResults(
	ctx context.Context,
	coreMetrics *metrics.CoreMetrics,
	userQuestion string,
) (string, error) {
	prompt := fmt.Sprintf(`The user has a question about their test results:

Question: %s

Test Results Summary:
- Test ID: %s
- Test Name: %s
- Status: %s

`, userQuestion, coreMetrics.TestID, coreMetrics.TestName, coreMetrics.Quality.Status)

	if coreMetrics.CPU != nil {
		prompt += fmt.Sprintf("- CPU Usage: %.2f%%\n", coreMetrics.CPU.UsagePercent)
	}
	if coreMetrics.GPU != nil {
		prompt += fmt.Sprintf("- GPU Utilization: %.2f%%\n", coreMetrics.GPU.AverageUtilization)
	}
	if coreMetrics.Quality != nil {
		prompt += fmt.Sprintf("- Overall Score: %.2f (Grade: %s)\n", coreMetrics.Quality.OverallScore, coreMetrics.Quality.PerformanceGrade)
	}

	prompt += "\nPlease provide a clear, helpful explanation."

	chatReq := &ChatRequest{
		Messages: []Message{
			{
				Role:    "system",
				Content: CreateSystemPrompt("test_analyzer"),
			},
			{
				Role:    "user",
				Content: prompt,
			},
		},
	}

	response, err := a.llmClient.Chat(ctx, chatReq)
	if err != nil {
		return "", fmt.Errorf("LLM explanation failed: %w", err)
	}

	return response.Content, nil
}
