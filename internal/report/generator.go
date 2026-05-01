package report

import (
	"context"
	"time"
)

// ReportGenerator defines the interface for report generation
type ReportGenerator interface {
	GeneratePDF(ctx context.Context, data *AnalysisResult, outputPath string) error
	GenerateHTML(ctx context.Context, data *AnalysisResult, outputPath string) error
	Generate(ctx context.Context, data *AnalysisResult, config *ReportConfig) (*ReportOutput, error)
}

// AnalysisResult represents the analysis data for report generation
type AnalysisResult struct {
	WorkflowID       string                 `json:"workflow_id"`
	WorkflowName     string                 `json:"workflow_name,omitempty"`
	AnalyzedAt       time.Time              `json:"analyzed_at"`
	AnalysisType     string                 `json:"analysis_type"` // training, benchmark
	PerformanceScore float64                `json:"performance_score"`
	PerformanceLevel string                 `json:"performance_level"` // excellent, good, average, poor
	Issues           []Issue                `json:"issues"`
	IssueCount       int                    `json:"issue_count"`
	Recommendations  []Recommendation       `json:"recommendations"`
	DetailedAnalysis string                 `json:"detailed_analysis"`
	Predictions      *Predictions           `json:"predictions,omitempty"`
	Metrics          map[string]interface{} `json:"metrics,omitempty"`
	ResourceUsage    *ResourceUsage         `json:"resource_usage,omitempty"`
	Parameters       map[string]interface{} `json:"parameters,omitempty"`
}

// Issue represents a problem detected during analysis
type Issue struct {
	Severity    string `json:"severity"`    // critical, warning, info
	Category    string `json:"category"`    // gpu_utilization, memory, speed, convergence
	Description string `json:"description"` // 问题描述
	Evidence    string `json:"evidence"`    // 证据数据
	Impact      string `json:"impact"`      // 影响说明
}

// Recommendation represents an optimization suggestion
type Recommendation struct {
	Priority    string `json:"priority"`     // high, medium, low
	Category    string `json:"category"`     // performance, stability, convergence
	Title       string `json:"title"`        // 建议标题
	Description string `json:"description"`  // 详细描述
	Expected    string `json:"expected"`     // 预期效果
	CodeExample string `json:"code_example"` // 代码示例（可选）
}

// Predictions contains performance predictions and recommendations
type Predictions struct {
	EstimatedImprovementPercent float64 `json:"estimated_improvement_percent"`
	OptimalGPUCount             int     `json:"optimal_gpu_count,omitempty"`
	OptimalBatchSize            int     `json:"optimal_batch_size,omitempty"`
	EstimatedBestAccuracy       float64 `json:"estimated_best_accuracy,omitempty"`
}

// ResourceUsage contains resource utilization information
type ResourceUsage struct {
	AverageGPUUtilization  float64 `json:"average_gpu_utilization"`
	PeakGPUUtilization     float64 `json:"peak_gpu_utilization,omitempty"`
	AverageGPUMemoryUsed   float64 `json:"average_gpu_memory_used"`
	PeakGPUMemoryUsed      float64 `json:"peak_gpu_memory_used,omitempty"`
	GPUMemoryTotal         float64 `json:"gpu_memory_total"`
	AverageCPUUtilization  float64 `json:"average_cpu_utilization,omitempty"`
	PeakCPUUtilization     float64 `json:"peak_cpu_utilization,omitempty"`
	AverageMemoryUsed      float64 `json:"average_memory_used,omitempty"`
	PeakMemoryUsed         float64 `json:"peak_memory_used,omitempty"`
}

// ReportConfig contains configuration for report generation
type ReportConfig struct {
	Format    string // pdf, html, both
	Template  string // default, minimal, detailed
	OutputDir string
	Title     string
	Author    string
	Company   string
}

// ReportOutput contains paths to generated reports
type ReportOutput struct {
	PDFPath     string    `json:"pdf_path,omitempty"`
	HTMLPath    string    `json:"html_path,omitempty"`
	GeneratedAt time.Time `json:"generated_at"`
}

// reportGenerator is the default implementation
type reportGenerator struct {
	pdfGen  PDFGenerator
	htmlGen HTMLGenerator
}

// NewReportGenerator creates a new report generator
func NewReportGenerator() ReportGenerator {
	return &reportGenerator{
		pdfGen:  NewPDFGenerator(),
		htmlGen: NewHTMLGenerator(),
	}
}

// Generate generates reports based on configuration
func (rg *reportGenerator) Generate(ctx context.Context, data *AnalysisResult, config *ReportConfig) (*ReportOutput, error) {
	output := &ReportOutput{
		GeneratedAt: time.Now(),
	}

	// Generate PDF if requested
	if config.Format == "pdf" || config.Format == "both" {
		pdfPath := config.OutputDir + "/report.pdf"
		if err := rg.GeneratePDF(ctx, data, pdfPath); err != nil {
			return nil, err
		}
		output.PDFPath = pdfPath
	}

	// Generate HTML if requested
	if config.Format == "html" || config.Format == "both" {
		htmlPath := config.OutputDir + "/report.html"
		if err := rg.GenerateHTML(ctx, data, htmlPath); err != nil {
			return nil, err
		}
		output.HTMLPath = htmlPath
	}

	return output, nil
}

// GeneratePDF generates a PDF report
func (rg *reportGenerator) GeneratePDF(ctx context.Context, data *AnalysisResult, outputPath string) error {
	return rg.pdfGen.Generate(ctx, data, outputPath)
}

// GenerateHTML generates an HTML report
func (rg *reportGenerator) GenerateHTML(ctx context.Context, data *AnalysisResult, outputPath string) error {
	return rg.htmlGen.Generate(ctx, data, outputPath)
}
