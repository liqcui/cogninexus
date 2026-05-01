package report

import (
	"context"
	"fmt"
	"time"

	"github.com/jung-kurt/gofpdf"
)

// PDFGenerator defines the interface for PDF report generation
type PDFGenerator interface {
	Generate(ctx context.Context, data *AnalysisResult, outputPath string) error
}

// pdfGenerator is the default PDF generator implementation
type pdfGenerator struct {
	pdf *gofpdf.Fpdf
}

// NewPDFGenerator creates a new PDF generator
func NewPDFGenerator() PDFGenerator {
	return &pdfGenerator{}
}

// Generate generates a PDF report
func (pg *pdfGenerator) Generate(ctx context.Context, data *AnalysisResult, outputPath string) error {
	// Initialize PDF
	pg.pdf = gofpdf.New("P", "mm", "A4", "")
	pg.pdf.SetMargins(20, 20, 20)
	pg.pdf.SetAutoPageBreak(true, 25)

	// Generate report sections
	pg.addCoverPage(data)
	pg.addExecutiveSummary(data)
	pg.addDetailedAnalysis(data)
	pg.addIssuesAndRecommendations(data)
	if data.ResourceUsage != nil {
		pg.addResourceUsage(data)
	}
	if data.Predictions != nil {
		pg.addPredictions(data)
	}
	pg.addConclusion(data)

	// Save to file
	if err := pg.pdf.OutputFileAndClose(outputPath); err != nil {
		return fmt.Errorf("failed to save PDF: %w", err)
	}

	return nil
}

// addCoverPage adds the cover page
func (pg *pdfGenerator) addCoverPage(data *AnalysisResult) {
	pg.pdf.AddPage()

	// Title
	pg.pdf.SetFont("Arial", "B", 32)
	pg.pdf.SetY(80)
	pg.pdf.CellFormat(0, 20, "CogniNexus", "", 1, "C", false, 0, "")

	pg.pdf.SetFont("Arial", "", 24)
	pg.pdf.CellFormat(0, 15, "Analysis Report", "", 1, "C", false, 0, "")

	// Report type
	pg.pdf.SetY(130)
	pg.pdf.SetFont("Arial", "", 16)
	reportType := "Training Analysis"
	if data.AnalysisType == "benchmark" {
		reportType = "Benchmark Analysis"
	}
	pg.pdf.CellFormat(0, 10, reportType, "", 1, "C", false, 0, "")

	// Workflow ID
	pg.pdf.SetY(150)
	pg.pdf.SetFont("Arial", "", 12)
	pg.pdf.CellFormat(0, 8, fmt.Sprintf("Workflow ID: %s", data.WorkflowID), "", 1, "C", false, 0, "")

	// Date
	pg.pdf.SetY(170)
	pg.pdf.CellFormat(0, 8, fmt.Sprintf("Generated: %s", data.AnalyzedAt.Format("2006-01-02 15:04:05")), "", 1, "C", false, 0, "")

	// Performance Level Badge
	pg.pdf.SetY(200)
	pg.setPerformanceLevelColor(data.PerformanceLevel)
	pg.pdf.SetFont("Arial", "B", 20)
	pg.pdf.CellFormat(0, 12, fmt.Sprintf("Performance: %s", data.PerformanceLevel), "", 1, "C", false, 0, "")

	// Score
	pg.pdf.SetTextColor(0, 0, 0)
	pg.pdf.SetFont("Arial", "", 16)
	pg.pdf.CellFormat(0, 10, fmt.Sprintf("Score: %.1f/100", data.PerformanceScore), "", 1, "C", false, 0, "")
}

// addExecutiveSummary adds the executive summary section
func (pg *pdfGenerator) addExecutiveSummary(data *AnalysisResult) {
	pg.pdf.AddPage()

	// Section title
	pg.addSectionTitle("Executive Summary")

	// Performance overview
	pg.pdf.SetFont("Arial", "", 11)
	pg.pdf.MultiCell(0, 6, fmt.Sprintf("Workflow %s has been analyzed and achieved a performance score of %.1f/100, "+
		"which is classified as \"%s\" performance level.", data.WorkflowID, data.PerformanceScore, data.PerformanceLevel), "", "", false)

	pg.pdf.Ln(5)

	// Issues summary
	if data.IssueCount > 0 {
		pg.pdf.SetFont("Arial", "B", 11)
		pg.pdf.Cell(0, 6, fmt.Sprintf("Issues Found: %d", data.IssueCount))
		pg.pdf.Ln(8)

		pg.pdf.SetFont("Arial", "", 11)
		criticalCount := 0
		warningCount := 0
		infoCount := 0
		for _, issue := range data.Issues {
			switch issue.Severity {
			case "critical":
				criticalCount++
			case "warning":
				warningCount++
			case "info":
				infoCount++
			}
		}

		pg.pdf.Cell(0, 6, fmt.Sprintf("  - Critical: %d", criticalCount))
		pg.pdf.Ln(6)
		pg.pdf.Cell(0, 6, fmt.Sprintf("  - Warning: %d", warningCount))
		pg.pdf.Ln(6)
		pg.pdf.Cell(0, 6, fmt.Sprintf("  - Info: %d", infoCount))
		pg.pdf.Ln(8)
	} else {
		pg.pdf.SetFont("Arial", "B", 11)
		pg.pdf.Cell(0, 6, "No issues found. Excellent performance!")
		pg.pdf.Ln(8)
	}

	// Recommendations summary
	if len(data.Recommendations) > 0 {
		pg.pdf.SetFont("Arial", "B", 11)
		pg.pdf.Cell(0, 6, fmt.Sprintf("Recommendations: %d", len(data.Recommendations)))
		pg.pdf.Ln(8)

		pg.pdf.SetFont("Arial", "", 11)
		for i, rec := range data.Recommendations {
			if i >= 3 { // Show top 3 recommendations in summary
				pg.pdf.Cell(0, 6, fmt.Sprintf("... and %d more recommendations", len(data.Recommendations)-3))
				break
			}
			pg.pdf.Cell(0, 6, fmt.Sprintf("%d. [%s] %s", i+1, rec.Priority, rec.Title))
			pg.pdf.Ln(6)
		}
	}
}

// addDetailedAnalysis adds the detailed analysis section
func (pg *pdfGenerator) addDetailedAnalysis(data *AnalysisResult) {
	pg.pdf.AddPage()
	pg.addSectionTitle("Detailed Analysis")

	pg.pdf.SetFont("Arial", "", 11)
	pg.pdf.MultiCell(0, 6, data.DetailedAnalysis, "", "", false)
}

// addIssuesAndRecommendations adds issues and recommendations
func (pg *pdfGenerator) addIssuesAndRecommendations(data *AnalysisResult) {
	pg.pdf.AddPage()

	// Issues section
	if len(data.Issues) > 0 {
		pg.addSectionTitle("Issues Detected")

		for i, issue := range data.Issues {
			pg.pdf.SetFont("Arial", "B", 11)
			pg.setSeverityColor(issue.Severity)
			pg.pdf.Cell(0, 6, fmt.Sprintf("%d. [%s] %s", i+1, issue.Severity, issue.Category))
			pg.pdf.Ln(7)

			pg.pdf.SetTextColor(0, 0, 0)
			pg.pdf.SetFont("Arial", "", 10)
			pg.pdf.MultiCell(0, 5, fmt.Sprintf("Description: %s", issue.Description), "", "", false)
			pg.pdf.Ln(2)

			if issue.Evidence != "" {
				pg.pdf.MultiCell(0, 5, fmt.Sprintf("Evidence: %s", issue.Evidence), "", "", false)
				pg.pdf.Ln(2)
			}

			if issue.Impact != "" {
				pg.pdf.MultiCell(0, 5, fmt.Sprintf("Impact: %s", issue.Impact), "", "", false)
			}

			pg.pdf.Ln(5)
		}
	}

	// Recommendations section
	if len(data.Recommendations) > 0 {
		pg.addSectionTitle("Optimization Recommendations")

		for i, rec := range data.Recommendations {
			pg.pdf.SetFont("Arial", "B", 11)
			pg.setPriorityColor(rec.Priority)
			pg.pdf.Cell(0, 6, fmt.Sprintf("%d. [%s] %s", i+1, rec.Priority, rec.Title))
			pg.pdf.Ln(7)

			pg.pdf.SetTextColor(0, 0, 0)
			pg.pdf.SetFont("Arial", "", 10)
			pg.pdf.MultiCell(0, 5, fmt.Sprintf("Description: %s", rec.Description), "", "", false)
			pg.pdf.Ln(2)

			if rec.Expected != "" {
				pg.pdf.MultiCell(0, 5, fmt.Sprintf("Expected Result: %s", rec.Expected), "", "", false)
				pg.pdf.Ln(2)
			}

			if rec.CodeExample != "" {
				pg.pdf.SetFont("Courier", "", 9)
				pg.pdf.SetFillColor(240, 240, 240)
				pg.pdf.MultiCell(0, 4, rec.CodeExample, "", "", true)
				pg.pdf.SetFont("Arial", "", 10)
			}

			pg.pdf.Ln(5)
		}
	}
}

// addResourceUsage adds resource usage information
func (pg *pdfGenerator) addResourceUsage(data *AnalysisResult) {
	pg.pdf.AddPage()
	pg.addSectionTitle("Resource Usage")

	pg.pdf.SetFont("Arial", "", 11)

	// GPU utilization
	pg.pdf.SetFont("Arial", "B", 11)
	pg.pdf.Cell(0, 6, "GPU Utilization")
	pg.pdf.Ln(7)
	pg.pdf.SetFont("Arial", "", 10)
	pg.pdf.Cell(0, 5, fmt.Sprintf("  Average: %.1f%%", data.ResourceUsage.AverageGPUUtilization))
	pg.pdf.Ln(5)
	if data.ResourceUsage.PeakGPUUtilization > 0 {
		pg.pdf.Cell(0, 5, fmt.Sprintf("  Peak: %.1f%%", data.ResourceUsage.PeakGPUUtilization))
		pg.pdf.Ln(5)
	}
	pg.pdf.Ln(3)

	// GPU memory
	pg.pdf.SetFont("Arial", "B", 11)
	pg.pdf.Cell(0, 6, "GPU Memory")
	pg.pdf.Ln(7)
	pg.pdf.SetFont("Arial", "", 10)
	pg.pdf.Cell(0, 5, fmt.Sprintf("  Average Used: %.1f GB / %.1f GB (%.1f%%)",
		data.ResourceUsage.AverageGPUMemoryUsed,
		data.ResourceUsage.GPUMemoryTotal,
		(data.ResourceUsage.AverageGPUMemoryUsed/data.ResourceUsage.GPUMemoryTotal)*100))
	pg.pdf.Ln(5)
	if data.ResourceUsage.PeakGPUMemoryUsed > 0 {
		pg.pdf.Cell(0, 5, fmt.Sprintf("  Peak Used: %.1f GB (%.1f%%)",
			data.ResourceUsage.PeakGPUMemoryUsed,
			(data.ResourceUsage.PeakGPUMemoryUsed/data.ResourceUsage.GPUMemoryTotal)*100))
		pg.pdf.Ln(5)
	}
	pg.pdf.Ln(3)

	// CPU utilization (if available)
	if data.ResourceUsage.AverageCPUUtilization > 0 {
		pg.pdf.SetFont("Arial", "B", 11)
		pg.pdf.Cell(0, 6, "CPU Utilization")
		pg.pdf.Ln(7)
		pg.pdf.SetFont("Arial", "", 10)
		pg.pdf.Cell(0, 5, fmt.Sprintf("  Average: %.1f%%", data.ResourceUsage.AverageCPUUtilization))
		pg.pdf.Ln(5)
		if data.ResourceUsage.PeakCPUUtilization > 0 {
			pg.pdf.Cell(0, 5, fmt.Sprintf("  Peak: %.1f%%", data.ResourceUsage.PeakCPUUtilization))
			pg.pdf.Ln(5)
		}
	}
}

// addPredictions adds predictions section
func (pg *pdfGenerator) addPredictions(data *AnalysisResult) {
	pg.pdf.AddPage()
	pg.addSectionTitle("Predictions and Recommendations")

	pg.pdf.SetFont("Arial", "", 11)

	if data.Predictions.EstimatedImprovementPercent > 0 {
		pg.pdf.Cell(0, 6, fmt.Sprintf("Estimated Performance Improvement: %.1f%%", data.Predictions.EstimatedImprovementPercent))
		pg.pdf.Ln(7)
	}

	if data.Predictions.OptimalGPUCount > 0 {
		pg.pdf.Cell(0, 6, fmt.Sprintf("Recommended GPU Count: %d", data.Predictions.OptimalGPUCount))
		pg.pdf.Ln(6)
	}

	if data.Predictions.OptimalBatchSize > 0 {
		pg.pdf.Cell(0, 6, fmt.Sprintf("Recommended Batch Size: %d", data.Predictions.OptimalBatchSize))
		pg.pdf.Ln(6)
	}

	if data.Predictions.EstimatedBestAccuracy > 0 {
		pg.pdf.Cell(0, 6, fmt.Sprintf("Estimated Best Accuracy: %.4f", data.Predictions.EstimatedBestAccuracy))
		pg.pdf.Ln(6)
	}
}

// addConclusion adds the conclusion section
func (pg *pdfGenerator) addConclusion(data *AnalysisResult) {
	pg.pdf.AddPage()
	pg.addSectionTitle("Conclusion")

	pg.pdf.SetFont("Arial", "", 11)

	conclusion := fmt.Sprintf("The analysis of workflow %s has been completed with a performance score of %.1f/100, "+
		"classified as \"%s\" performance. ", data.WorkflowID, data.PerformanceScore, data.PerformanceLevel)

	if data.IssueCount > 0 {
		conclusion += fmt.Sprintf("A total of %d issues were detected. ", data.IssueCount)
	} else {
		conclusion += "No significant issues were detected. "
	}

	if len(data.Recommendations) > 0 {
		conclusion += fmt.Sprintf("We have provided %d optimization recommendations to improve performance. ", len(data.Recommendations))
	}

	conclusion += "\n\nPlease review the detailed analysis and recommendations to optimize your workflow configuration and achieve better performance."

	pg.pdf.MultiCell(0, 6, conclusion, "", "", false)

	// Footer
	pg.pdf.Ln(15)
	pg.pdf.SetFont("Arial", "I", 9)
	pg.pdf.SetTextColor(128, 128, 128)
	pg.pdf.Cell(0, 5, "Generated by CogniNexus AI-Powered Analysis Platform")
	pg.pdf.Ln(4)
	pg.pdf.Cell(0, 5, time.Now().Format("2006-01-02 15:04:05 MST"))
}

// Helper functions

func (pg *pdfGenerator) addSectionTitle(title string) {
	pg.pdf.SetFont("Arial", "B", 16)
	pg.pdf.SetTextColor(0, 102, 204)
	pg.pdf.Cell(0, 10, title)
	pg.pdf.Ln(12)
	pg.pdf.SetTextColor(0, 0, 0)
}

func (pg *pdfGenerator) setPerformanceLevelColor(level string) {
	switch level {
	case "excellent":
		pg.pdf.SetTextColor(0, 153, 0) // Green
	case "good":
		pg.pdf.SetTextColor(51, 153, 255) // Blue
	case "average":
		pg.pdf.SetTextColor(255, 153, 0) // Orange
	case "poor":
		pg.pdf.SetTextColor(204, 0, 0) // Red
	default:
		pg.pdf.SetTextColor(0, 0, 0) // Black
	}
}

func (pg *pdfGenerator) setSeverityColor(severity string) {
	switch severity {
	case "critical":
		pg.pdf.SetTextColor(204, 0, 0) // Red
	case "warning":
		pg.pdf.SetTextColor(255, 153, 0) // Orange
	case "info":
		pg.pdf.SetTextColor(51, 153, 255) // Blue
	default:
		pg.pdf.SetTextColor(0, 0, 0) // Black
	}
}

func (pg *pdfGenerator) setPriorityColor(priority string) {
	switch priority {
	case "high":
		pg.pdf.SetTextColor(204, 0, 0) // Red
	case "medium":
		pg.pdf.SetTextColor(255, 153, 0) // Orange
	case "low":
		pg.pdf.SetTextColor(51, 153, 255) // Blue
	default:
		pg.pdf.SetTextColor(0, 0, 0) // Black
	}
}
