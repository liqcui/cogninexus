package workflow

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/liqcui/cogninexus/pkg/logger"
)

// ResultHandler Result Collector的HTTP处理器
type ResultHandler struct {
	collector ResultCollector
	logger    *zap.Logger
}

// NewResultHandler 创建Result Handler
func NewResultHandler(collector ResultCollector) *ResultHandler {
	return &ResultHandler{
		collector: collector,
		logger:    logger.Get(),
	}
}

// CollectTrainingResultRequest 收集训练结果请求
type CollectTrainingResultRequest struct {
	WorkflowID string `json:"workflow_id" binding:"required"`
}

// CollectBenchmarkResultRequest 收集基准测试结果请求
type CollectBenchmarkResultRequest struct {
	WorkflowID string `json:"workflow_id" binding:"required"`
}

// CollectTrainingResult 收集训练结果
// @Summary 收集训练结果
// @Description 从工作流artifacts中收集训练结果数据
// @Tags results
// @Accept json
// @Produce json
// @Param workflow_id path string true "工作流ID"
// @Success 200 {object} TrainingResult
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/results/training/{workflow_id}/collect [post]
func (h *ResultHandler) CollectTrainingResult(c *gin.Context) {
	workflowID := c.Param("workflow_id")

	h.logger.Info("收集训练结果请求",
		zap.String("workflow_id", workflowID),
		zap.String("client_ip", c.ClientIP()),
	)

	// 收集结果
	result, err := h.collector.CollectTrainingResult(c.Request.Context(), workflowID)
	if err != nil {
		h.logger.Error("收集训练结果失败",
			zap.String("workflow_id", workflowID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "收集训练结果失败",
			"details": err.Error(),
		})
		return
	}

	// 保存结果到存储
	if err := h.collector.SaveResult(c.Request.Context(), result); err != nil {
		h.logger.Error("保存训练结果失败",
			zap.String("workflow_id", workflowID),
			zap.Error(err),
		)
		// 注意：即使保存失败，仍然返回收集到的结果
		c.JSON(http.StatusOK, gin.H{
			"warning": "结果收集成功但保存失败",
			"data":    result,
		})
		return
	}

	h.logger.Info("训练结果收集成功",
		zap.String("workflow_id", workflowID),
		zap.String("status", result.Status),
	)

	c.JSON(http.StatusOK, result)
}

// CollectBenchmarkResult 收集基准测试结果
// @Summary 收集基准测试结果
// @Description 从工作流artifacts中收集基准测试结果数据
// @Tags results
// @Accept json
// @Produce json
// @Param workflow_id path string true "工作流ID"
// @Success 200 {object} BenchmarkResult
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/results/benchmark/{workflow_id}/collect [post]
func (h *ResultHandler) CollectBenchmarkResult(c *gin.Context) {
	workflowID := c.Param("workflow_id")

	h.logger.Info("收集基准测试结果请求",
		zap.String("workflow_id", workflowID),
		zap.String("client_ip", c.ClientIP()),
	)

	// 收集结果
	result, err := h.collector.CollectBenchmarkResult(c.Request.Context(), workflowID)
	if err != nil {
		h.logger.Error("收集基准测试结果失败",
			zap.String("workflow_id", workflowID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "收集基准测试结果失败",
			"details": err.Error(),
		})
		return
	}

	// 保存结果到存储
	if err := h.collector.SaveResult(c.Request.Context(), result); err != nil {
		h.logger.Error("保存基准测试结果失败",
			zap.String("workflow_id", workflowID),
			zap.Error(err),
		)
		c.JSON(http.StatusOK, gin.H{
			"warning": "结果收集成功但保存失败",
			"data":    result,
		})
		return
	}

	h.logger.Info("基准测试结果收集成功",
		zap.String("workflow_id", workflowID),
		zap.Float64("overall_score", result.OverallScore),
	)

	c.JSON(http.StatusOK, result)
}

// GetResult 获取已保存的结果
// @Summary 获取工作流结果
// @Description 获取已收集和保存的工作流结果
// @Tags results
// @Accept json
// @Produce json
// @Param workflow_id path string true "工作流ID"
// @Success 200 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/results/{workflow_id} [get]
func (h *ResultHandler) GetResult(c *gin.Context) {
	workflowID := c.Param("workflow_id")

	h.logger.Info("获取工作流结果请求",
		zap.String("workflow_id", workflowID),
	)

	result, err := h.collector.GetResult(c.Request.Context(), workflowID)
	if err != nil {
		h.logger.Warn("未找到工作流结果",
			zap.String("workflow_id", workflowID),
			zap.Error(err),
		)
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "未找到工作流结果",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, result)
}

// ListResults 列出所有结果
// @Summary 列出所有结果
// @Description 列出所有已收集的工作流结果
// @Tags results
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Router /api/v1/results [get]
func (h *ResultHandler) ListResults(c *gin.Context) {
	// TODO: 实现列表功能
	c.JSON(http.StatusOK, gin.H{
		"message": "列表功能待实现",
		"results": []interface{}{},
	})
}

// RegisterRoutes 注册路由
func (h *ResultHandler) RegisterRoutes(router *gin.RouterGroup) {
	results := router.Group("/results")
	{
		// 收集结果
		results.POST("/training/:workflow_id/collect", h.CollectTrainingResult)
		results.POST("/benchmark/:workflow_id/collect", h.CollectBenchmarkResult)

		// 查询结果
		results.GET("/:workflow_id", h.GetResult)
		results.GET("", h.ListResults)
	}
}
