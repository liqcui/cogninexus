package ai

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/liqcui/cogninexus/internal/workflow"
	"github.com/liqcui/cogninexus/pkg/logger"
)

// AnalyzerHandler Training Analyzer的HTTP处理器
type AnalyzerHandler struct {
	analyzer TrainingAnalyzer
	logger   *zap.Logger
}

// NewAnalyzerHandler 创建Analyzer Handler
func NewAnalyzerHandler(analyzer TrainingAnalyzer) *AnalyzerHandler {
	return &AnalyzerHandler{
		analyzer: analyzer,
		logger:   logger.Get(),
	}
}

// AnalyzeTrainingRequest 分析训练结果请求
type AnalyzeTrainingRequest struct {
	workflow.TrainingResult
}

// AnalyzeBenchmarkRequest 分析基准测试结果请求
type AnalyzeBenchmarkRequest struct {
	workflow.BenchmarkResult
}

// AnalyzeTraining 分析训练结果
// @Summary 分析训练结果
// @Description 使用AI和规则分析训练结果，提供性能评分、问题诊断和优化建议
// @Tags analysis
// @Accept json
// @Produce json
// @Param request body AnalyzeTrainingRequest true "训练结果数据"
// @Success 200 {object} AnalysisResult
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/analysis/training [post]
func (h *AnalyzerHandler) AnalyzeTraining(c *gin.Context) {
	var req AnalyzeTrainingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("解析训练结果数据失败",
			zap.Error(err),
		)
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "无效的请求数据",
			"details": err.Error(),
		})
		return
	}

	h.logger.Info("收到训练分析请求",
		zap.String("workflow_id", req.WorkflowID),
		zap.String("job_type", req.JobType),
		zap.String("client_ip", c.ClientIP()),
	)

	// 执行分析
	result := workflow.TrainingResult(req.TrainingResult)
	analysis, err := h.analyzer.AnalyzeTraining(c.Request.Context(), &result)
	if err != nil {
		h.logger.Error("训练分析失败",
			zap.String("workflow_id", req.WorkflowID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "训练分析失败",
			"details": err.Error(),
		})
		return
	}

	h.logger.Info("训练分析成功",
		zap.String("workflow_id", req.WorkflowID),
		zap.Float64("performance_score", analysis.PerformanceScore),
		zap.String("performance_level", analysis.PerformanceLevel),
		zap.Int("issue_count", analysis.IssueCount),
	)

	c.JSON(http.StatusOK, analysis)
}

// AnalyzeBenchmark 分析基准测试结果
// @Summary 分析基准测试结果
// @Description 使用AI和规则分析基准测试结果，提供性能评分、问题诊断和优化建议
// @Tags analysis
// @Accept json
// @Produce json
// @Param request body AnalyzeBenchmarkRequest true "基准测试结果数据"
// @Success 200 {object} AnalysisResult
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/analysis/benchmark [post]
func (h *AnalyzerHandler) AnalyzeBenchmark(c *gin.Context) {
	var req AnalyzeBenchmarkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("解析基准测试结果数据失败",
			zap.Error(err),
		)
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "无效的请求数据",
			"details": err.Error(),
		})
		return
	}

	h.logger.Info("收到基准测试分析请求",
		zap.String("workflow_id", req.WorkflowID),
		zap.String("test_type", req.TestType),
		zap.String("client_ip", c.ClientIP()),
	)

	// 执行分析
	result := workflow.BenchmarkResult(req.BenchmarkResult)
	analysis, err := h.analyzer.AnalyzeBenchmark(c.Request.Context(), &result)
	if err != nil {
		h.logger.Error("基准测试分析失败",
			zap.String("workflow_id", req.WorkflowID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "基准测试分析失败",
			"details": err.Error(),
		})
		return
	}

	h.logger.Info("基准测试分析成功",
		zap.String("workflow_id", req.WorkflowID),
		zap.Float64("performance_score", analysis.PerformanceScore),
		zap.String("performance_level", analysis.PerformanceLevel),
		zap.Int("issue_count", analysis.IssueCount),
	)

	c.JSON(http.StatusOK, analysis)
}

// AnalyzeTrainingByWorkflowID 根据workflow ID分析训练结果
// @Summary 根据workflow ID分析训练结果
// @Description 从Result Collector获取训练结果并分析
// @Tags analysis
// @Accept json
// @Produce json
// @Param workflow_id path string true "工作流ID"
// @Success 200 {object} AnalysisResult
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/analysis/training/{workflow_id} [post]
func (h *AnalyzerHandler) AnalyzeTrainingByWorkflowID(c *gin.Context) {
	workflowID := c.Param("workflow_id")

	h.logger.Info("根据workflow ID分析训练结果",
		zap.String("workflow_id", workflowID),
	)

	// TODO: 调用Result Collector获取训练结果
	// 这里需要注入ResultCollector或通过HTTP调用workflow-service

	c.JSON(http.StatusNotImplemented, gin.H{
		"error":   "功能未实现",
		"message": "请使用POST /api/v1/analysis/training并直接提供训练结果数据",
	})
}

// RegisterRoutes 注册路由
func (h *AnalyzerHandler) RegisterRoutes(router *gin.RouterGroup) {
	analysis := router.Group("/analysis")
	{
		// 直接提供数据进行分析
		analysis.POST("/training", h.AnalyzeTraining)
		analysis.POST("/benchmark", h.AnalyzeBenchmark)

		// 根据workflow ID分析（未来实现）
		analysis.POST("/training/:workflow_id", h.AnalyzeTrainingByWorkflowID)
	}
}
