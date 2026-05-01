package report

import (
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/liqcui/cogninexus/pkg/logger"
)

// Handler handles HTTP requests for report generation
type Handler struct {
	generator ReportGenerator
	storage   Storage
	logger    *zap.Logger
}

// NewHandler creates a new report handler
func NewHandler(generator ReportGenerator, storage Storage) *Handler {
	return &Handler{
		generator: generator,
		storage:   storage,
		logger:    logger.Get(),
	}
}

// RegisterRoutes registers the report routes
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	reports := router.Group("/reports")
	{
		reports.POST("/generate", h.GenerateReport)
	}
}

// GenerateReportRequest represents the request for report generation
type GenerateReportRequest struct {
	Data      *AnalysisResult `json:"data" binding:"required"`
	Format    string          `json:"format"`    // pdf, html, both (default: both)
	Template  string          `json:"template"`  // default, minimal, detailed (default: default)
	OutputDir string          `json:"output_dir"` // default: /output
}

// GenerateReportResponse represents the response for report generation
type GenerateReportResponse struct {
	PDFPath     string `json:"pdf_path,omitempty"`
	HTMLPath    string `json:"html_path,omitempty"`
	PDFURL      string `json:"pdf_url,omitempty"`      // URL for downloading PDF
	HTMLURL     string `json:"html_url,omitempty"`     // URL for downloading HTML
	GeneratedAt string `json:"generated_at"`
	Message     string `json:"message"`
}

// GenerateReport generates a report
// @Summary Generate analysis report
// @Description Generate PDF and/or HTML reports from analysis data
// @Tags reports
// @Accept json
// @Produce json
// @Param request body GenerateReportRequest true "Report generation request"
// @Success 200 {object} GenerateReportResponse
// @Failure 400 {object} map[string]string "Invalid request"
// @Failure 500 {object} map[string]string "Report generation failed"
// @Router /api/v1/reports/generate [post]
func (h *Handler) GenerateReport(c *gin.Context) {
	var req GenerateReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("Invalid request data", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "无效的请求数据",
			"details": err.Error(),
		})
		return
	}

	// Set defaults
	if req.Format == "" {
		req.Format = "both"
	}
	if req.Template == "" {
		req.Template = "default"
	}
	if req.OutputDir == "" {
		req.OutputDir = "/output"
	}

	// Validate format
	if req.Format != "pdf" && req.Format != "html" && req.Format != "both" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid format, must be: pdf, html, or both",
		})
		return
	}

	// Create output directory if it doesn't exist
	if err := os.MkdirAll(req.OutputDir, 0755); err != nil {
		h.logger.Error("Failed to create output directory",
			zap.String("dir", req.OutputDir),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "创建输出目录失败",
			"details": err.Error(),
		})
		return
	}

	h.logger.Info("Generating report",
		zap.String("workflow_id", req.Data.WorkflowID),
		zap.String("format", req.Format),
		zap.String("output_dir", req.OutputDir),
	)

	// Prepare config
	config := &ReportConfig{
		Format:    req.Format,
		Template:  req.Template,
		OutputDir: req.OutputDir,
		Title:     "CogniNexus Analysis Report",
		Author:    "CogniNexus AI Platform",
		Company:   "CogniNexus",
	}

	// Generate report
	output, err := h.generator.Generate(c.Request.Context(), req.Data, config)
	if err != nil {
		h.logger.Error("Report generation failed",
			zap.String("workflow_id", req.Data.WorkflowID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "报告生成失败",
			"details": err.Error(),
		})
		return
	}

	h.logger.Info("Report generated successfully",
		zap.String("workflow_id", req.Data.WorkflowID),
		zap.String("pdf_path", output.PDFPath),
		zap.String("html_path", output.HTMLPath),
	)

	// Upload to storage if configured
	var pdfURL, htmlURL string
	if h.storage != nil {
		if output.PDFPath != "" {
			remotePath := fmt.Sprintf("reports/%s/%s.pdf", req.Data.WorkflowID, req.Data.WorkflowID)
			url, err := h.storage.Upload(c.Request.Context(), output.PDFPath, remotePath)
			if err != nil {
				h.logger.Warn("Failed to upload PDF to storage",
					zap.Error(err),
				)
			} else {
				pdfURL = url
				h.logger.Info("PDF uploaded to storage", zap.String("url", pdfURL))
			}
		}

		if output.HTMLPath != "" {
			remotePath := fmt.Sprintf("reports/%s/%s.html", req.Data.WorkflowID, req.Data.WorkflowID)
			url, err := h.storage.Upload(c.Request.Context(), output.HTMLPath, remotePath)
			if err != nil {
				h.logger.Warn("Failed to upload HTML to storage",
					zap.Error(err),
				)
			} else {
				htmlURL = url
				h.logger.Info("HTML uploaded to storage", zap.String("url", htmlURL))
			}
		}
	}

	// Prepare response
	response := GenerateReportResponse{
		PDFPath:     output.PDFPath,
		HTMLPath:    output.HTMLPath,
		PDFURL:      pdfURL,
		HTMLURL:     htmlURL,
		GeneratedAt: output.GeneratedAt.Format("2006-01-02T15:04:05Z07:00"),
		Message:     "报告生成成功",
	}

	c.JSON(http.StatusOK, response)
}

// ServeReport serves a generated report file
// @Summary Serve report file
// @Description Download a generated report file
// @Tags reports
// @Produce application/pdf,text/html
// @Param filepath query string true "File path"
// @Success 200 {file} file
// @Failure 400 {object} map[string]string "Invalid file path"
// @Failure 404 {object} map[string]string "File not found"
// @Router /api/v1/reports/download [get]
func (h *Handler) ServeReport(c *gin.Context) {
	filePath := c.Query("filepath")
	if filePath == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "File path is required",
		})
		return
	}

	// Security: ensure file path is within allowed directory
	allowedDir := "/output"
	absPath, err := filepath.Abs(filePath)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid file path",
		})
		return
	}

	allowedAbsDir, _ := filepath.Abs(allowedDir)
	if !filepath.HasPrefix(absPath, allowedAbsDir) {
		h.logger.Warn("Attempted access to file outside allowed directory",
			zap.String("requested_path", filePath),
			zap.String("absolute_path", absPath),
		)
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Access denied",
		})
		return
	}

	// Check if file exists
	if _, err := os.Stat(absPath); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "File not found",
		})
		return
	}

	h.logger.Info("Serving report file",
		zap.String("file_path", absPath),
	)

	c.File(absPath)
}
